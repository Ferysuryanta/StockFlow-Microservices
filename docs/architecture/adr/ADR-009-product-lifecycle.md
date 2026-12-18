# ADR-009: Product and Variant Lifecycle

- **Status:** Accepted. The project owner approved the four lifecycle rules on 2026-12-18 (milestone M1 of the [Audit v2 execution plan](../../quality/architecture-audit-v2-2026-12-18.md)).
- **Date:** 2026-12-18
- **Related:** ADR-004 (database per service), ADR-006 (inventory ledger), Audit v2 TD-1 / CR-4, fresh-repository audit finding C7, [E5 Catalog events](../../enterprise/e5-catalog-events.md)

## Context

Before this decision, Catalog products and variants had two statuses (`ACTIVE`, `INACTIVE`) and `DELETE /api/v1/products/{id}` physically deleted any product and its variants.

Under ADR-004, Inventory and Order keep their own databases and reference a variant by ID with **no cross-database foreign key**. A hard delete in Catalog can therefore orphan stock balances, movements, reservations and order lines in other services, and nothing in PostgreSQL can stop it. Retiring a SKU also needs more states than on/off: a product can stop being purchased while its remaining stock is still sold.

## Decision

The project owner approved four rules:

1. **Hard delete only while DRAFT.** A product can be physically deleted only while it is `DRAFT`, that is, before it was ever released. Otherwise the API answers `409 Conflict`.
2. **Four statuses:** `DRAFT`, `ACTIVE`, `DISCONTINUED`, `INACTIVE`, for both products and variants. New products and their variants are created as `DRAFT`.
3. **Sales rules for remaining stock:**
   - `DISCONTINUED` stock can still be sold;
   - `INACTIVE` blocks new transactions;
   - returns are accepted in both cases.
4. **No reuse.** A SKU or barcode is never reused. Retired products keep their rows, so the existing `UNIQUE` constraints keep enforcing this.

### Status transitions

The approved rules do not fix the transition graph; this ADR does. Any change to the current status is an idempotent no-op and returns `200`.

| From \ To | DRAFT | ACTIVE | DISCONTINUED | INACTIVE |
|---|---|---|---|---|
| **DRAFT** | no-op | ✅ release | ❌ | ❌ |
| **ACTIVE** | ❌ | no-op | ✅ | ✅ |
| **DISCONTINUED** | ❌ | ✅ reverse | no-op | ✅ |
| **INACTIVE** | ❌ | ✅ reactivate | ✅ | no-op |

The reasons for the graph:
- **Nothing returns to DRAFT.** Once released, a variant may be referenced by other services. Returning to DRAFT would make it deletable again, which breaks rule 1.
- **DRAFT only moves to ACTIVE.** A product that was never released is deleted instead of retired.

Invalid transitions return `409 Conflict`. Unknown status values return `400 Bad Request`.

### Product and variant together

- **Release:** activating a `DRAFT` product sets all of its `DRAFT` variants to `ACTIVE` in the same transaction.
- **Variants of a DRAFT product** cannot change status on their own. They are released together with the product.
- **Activating a variant** is allowed only while its product is `ACTIVE`.
- **A product status change does not cascade** to non-DRAFT variants. The variant keeps its own decision, for example one discontinued colour.
- **Effective status:** consumers use the more restrictive of the product and variant statuses, in the order `ACTIVE` < `DISCONTINUED` < `INACTIVE`.

### What consumers may do with a variant (rule 3)

Operations by effective status:

| Operation | ACTIVE | DISCONTINUED | INACTIVE | DRAFT |
|---|---|---|---|---|
| New purchase / replenishment receipt | ✅ | ❌ | ❌ | ❌ |
| Sale, order line, stock reservation | ✅ | ✅ remaining stock | ❌ | ❌ |
| Customer return | ✅ | ✅ | ✅ | n/a |
| Inventory adjustment / cycle count (reason code required; BQ-011, [ADR-006](ADR-006-inventory-ledger-and-balance.md)) | ✅ | ✅ | ✅ | ❌ |

Inventory and Order are not implemented yet, so nothing enforces this table today. M3 (Inventory) and M5 (Order) must enforce it. How they learn the status (synchronous call or local projection) is M2 decision (f).

## Implementation (M1)

| Area | Change |
|---|---|
| Migration | Catalog `000003_product_lifecycle_status`: widens `chk_product_status` and `chk_variant_status` to the four statuses and sets the default to `DRAFT`. No row is rewritten; the seed stays `ACTIVE` (10 products, 20 variants). Categories are unchanged (`ACTIVE`/`INACTIVE`). |
| Rollback | `000003.down` **refuses** to run while any product or variant is `DRAFT` or `DISCONTINUED`. It raises an explicit error and changes nothing. It never rewrites data. |
| API | `PATCH /api/v1/products/{id}/status` and `PATCH /api/v1/products/{id}/variants/{variantId}/status`. `PUT /api/v1/products/{id}` no longer changes status: sending a *different* status returns `400`; sending the current one is accepted. `DELETE` returns `409` unless the product is `DRAFT`. |
| Concurrency | Each change locks the product row with `SELECT … FOR UPDATE`, or `FOR SHARE` for a variant change, then validates the transition against the committed status. A concurrent activate and delete on the same DRAFT product has exactly one winner (integration test `TestIntegrationLifecycleActivateDeleteRace`). |
| Domain | `internal/domain/lifecycle.go` holds the rules as pure functions, with a full transition-matrix test. |

**Rollback recovery.** When the guarded rollback refuses, golang-migrate records the database as dirty at version 2, but the schema is still version 3. Do **not** delete data to get past the guard. The steps:
1. Run `migrate force 3`. The schema really is version 3.
2. Decide what the `DRAFT`/`DISCONTINUED` rows should become.
3. Run `down 1` again.

This was verified on a disposable database.

## Consequences

- Catalog master data that was released is never physically deleted through the API. A retired SKU stays visible with its status, so history in other services keeps resolving.
- Clients that created products and expected them to be `ACTIVE` immediately must now release them with `PATCH …/status`. This is a **behavioural API change** and is recorded in the [Catalog API](../../api/catalog-api.md).
- Clients that changed status through `PUT` must switch to the status endpoint.
- The delete guard is enforced by the application under a row lock, not by a database trigger. That meets the M1 acceptance criterion: hard delete of a non-DRAFT product is impossible *through the API*. A trigger would also block deliberate operator corrections and the seed rollback; revisit it if a second writer to `catalog_db` ever appears.

## Alternatives considered

| Alternative | Why not chosen |
|---|---|
| Keep hard delete and rely on consumers | Impossible to enforce across databases (ADR-004); orphans references. |
| Soft delete flag (`deleted_at`) | A second, overlapping lifecycle; it does not express "discontinued but sellable". |
| Cascade product status to all variants | Loses per-variant decisions on reactivation. |
| Map old statuses during rollback | Silent data rewriting during a rollback; rejected in favour of an explicit refusal. |

## Follow-ups

- **E5:** the `ProductVariantStatusChanged` event is *specified* in [e5-catalog-events.md](../../enterprise/e5-catalog-events.md) but not implemented. There is no broker yet, per the "no decorative technology" constraint.
- **M2 (decided 2026-12-18, ADR-006):** adjustments and counts are allowed for non-DRAFT stock with a reason code (BQ-011). Customer returns go to inspection stock first. Inventory validates the variant status by calling Catalog synchronously, fail-closed.
- **Not decided here:** category lifecycle.
