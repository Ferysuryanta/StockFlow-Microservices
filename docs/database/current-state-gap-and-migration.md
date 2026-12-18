# Current-State Gap and Incremental Migration Strategy

**Status:** Working proposal. The "Current repository facts" were originally a static inspection; they were re-verified by executing every migration with golang-migrate on 2026-12-18 (see the checkpoint at the end and ADR-008).

## Current repository facts

### Catalog

- `categories`: UUID identity, name, unique slug, status and timestamps.
- `products`: category reference, name, description, status and timestamps.
- `product_variants`: product reference, unique SKU/barcode, JSONB attributes, status and timestamps.
- Catalog is the only service with a documented business API implementation in the current repository.

### Inventory

Current migration 000001 declares `warehouses`, variant-oriented `inventories`, `reservations`, `reservation_items`, and `stock_movements`. It already declares `product_variant_id`, unique (warehouse, variant), and inventory/variant composite uniqueness.

Migration 000002_refine_inventory_schema is a documented no-op (reconciled on 2026-12-11).

Migration 000003_complete_inventory_constraints exists. Before 2026-12-18 it failed on every clean install because 000001 had been edited in place to contain the same constraints. It is now a documented no-op. Its `up` makes no schema change and only verifies that the `000001` baseline constraints exist; its `down` is a pure no-op (ADR-008). Every intended effect of the original `000003` is already produced by `000001`, as verified by a normalised `pg_dump` comparison.

Migration 000004 seeds a warehouse; 000005 seeds 20 inventory balances and 20 receipt movements.

Inventory has a minimal Go health endpoint; business inventory APIs are not implemented.

### Order

- `orders` and `order_items` are migration-defined.
- Orders contain customer reference, status, currency, subtotal/total and idempotency key.
- Order items retain product/variant IDs and SKU/product-name/quantity/unit-price snapshots.
- Migration 000002 changes NULL uniqueness semantics using `NULLS NOT DISTINCT`.
- Migration 000003 seed SQL was corrupted historically and was repaired on 2026-12-11; it now applies and rolls back cleanly.
- No Order Go runtime or business API is present in the audited tree.

## Gap summary

| Capability | Current evidence | Target gap |
|---|---|---|
| Party | No canonical Party service/schema confirmed | Party, Person, Organization, roles, contacts, relationships |
| Facility | Warehouse-centric foundation | Facility hierarchy/types, party assignment, storage locations |
| Product | Category/Product/Variant | Product type, feature, UOM, identifiers, packaging, documents |
| Inventory | Variant balance, reservation, movement tables declared | Locations, ownership, status, count/adjustment/transfer, lot/serial and valuation policies |
| Procurement | Not confirmed implemented | Requisition, RFQ, supplier quotation, PO, receipt, agreement |
| Sales/Order | Basic Order/OrderItem schema | Sales quotation, order lifecycle/history, richer snapshots, returns |
| Fulfillment | Not confirmed implemented | Shipment, package, receipt, delivery and returns |
| Finance | Not confirmed implemented | Billing, payment, payment application, AP/AR readiness |
| IAM | No enterprise IAM context confirmed | Organization/facility scoped authorization |
| Platform | Compose only starts PostgreSQL; CI runs Go checks and migration round-trips | Service runtime, messaging, gateway, test and observability automation |

## Safe migration approach

1. Establish whether local/shared databases have applied each migration; inspect migration version tables and actual schemas before changing migration history.
2. Never rewrite a historical migration that may have been applied in a persistent environment.
3. For disposable local databases only, choose a single canonical baseline and rebuild all up/down migrations coherently; validate from an empty database.
4. For persistent environments, preserve applied history and use forward-only corrective migrations with explicit data-preservation/backfill steps.
5. Use expand-and-contract for breaking changes: add, backfill, dual-validate, switch consumers, then retire old structures only after evidence.
6. Preserve Catalog API compatibility or introduce explicit versioning.
7. Do not add cross-service foreign keys; validate external IDs through contracts/events and reconciliation.
8. Add reconciliation reports for migrated counts, references, stock totals and ledger/balance agreement.
9. Keep Docker Compose as the local integration environment.

No DDL in this document is executable or approved. Physical schema design belongs to E4 after business rules and cardinalities are validated.


## Remediation checkpoint (2026-12-11)

The continuation branch contains these targeted corrections:
- Order seed 000003: restored the A5 Notebook numeric tuple (quantity 2, unit price 100000, subtotal 200000).
- Inventory migration 000002: converted the conflicting duplicate variant transition to a documented no-op because migration 000001 already creates the variant-oriented schema in the current repository baseline.
- This no-op is a clean-install sequence reconciliation only. It does not repair a database whose migration history/schema has diverged. Before applying on any persistent database, inspect the migration version table and actual DDL; use a forward-only environment-specific correction where required.
- Catalog pagination: centralized total-page calculation using the page size.
- Catalog update handler: returns immediately after writing an error response.
- Catalog PostgreSQL default port: aligned to Compose/.env.example (5433).
- Inventory health server: configurable port default 8082, avoiding Catalog's 8081 default.
- Inventory Go module path: aligned with the repository import namespace.

## Verification status

- Unit test added for pagination page-count boundaries.
- CI workflow added for gofmt, `go test -race`, and `go vet` in Catalog and Inventory.
- The changes have not yet been executed in a local runtime or verified by a completed GitHub Actions run at the time of this update.


## Migration chain checkpoint (2026-12-18)

- Executed with golang-migrate v4.20.1 on PostgreSQL 16.15 (disposable): Catalog (v2), Inventory (v5) and Order (v3) all pass `up` → `down -all` → `up`.
- Inventory 000003 remediated per ADR-008 as a documented no-op: no DDL; `up` asserts the baseline constraints, `down` is empty. `000001` and `000002` unchanged. (An intermediate idempotent drop-and-re-add version, `1ae9dab`, was superseded the same day.)
- Verified with golang-migrate: clean install; recovery from dirty v3; databases already at v5 via the idempotent version; v2 → v5; rollback to v2 with `CANCELLED` rows. In each case the schema is identical to the `000001` baseline (`pg_dump`). A legacy, diverged v2 database is stopped at v3 with an explicit message, and no DDL is executed.
- CI now discovers migrations from each directory and runs `scripts/migration-roundtrip.sh`, replacing the hand-written file list that skipped Inventory 000003.
- Still unverified: PostgreSQL 18 (pending the CI run), and any developer's persistent database. Use the read-only procedure in ADR-008 before migrating one.
