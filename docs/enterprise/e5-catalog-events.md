# E5 — Catalog Event Specification

- **Status:** Specified, **not implemented**. StockFlow has no message broker yet. Per the "no decorative technology" constraint, Kafka and the outbox are introduced only when a consumer needs asynchronous delivery. Until then, consumers read status synchronously from Catalog; the M2 decision (f) chooses the mechanism.
- **Owner:** Catalog (Product Information Management)
- **Related:** [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md), [ADR-007](../architecture/adr/ADR-007-domain-ownership-and-integration.md), [E3–E6 design gate](e3-e6-design-gate-checklist.md#e5--api-and-event-architecture)

## `ProductVariantStatusChanged` (version 1)

**Business meaning:** the *effective* lifecycle status of a variant changed. Consumers use it to decide what they may do with the variant (ADR-009, rule 3).

| Item | Specification |
|---|---|
| Producer | Catalog Service |
| Eligible consumers | Inventory (accept or refuse receipts and reservations), Order (accept or refuse new order lines), Reporting |
| Emitted when | (a) a variant status change; (b) a product status change that changes a variant's effective status; (c) product release (DRAFT → ACTIVE), once per released variant |
| Not emitted | No-op changes (same status); changes of a variant whose effective status does not change |
| Partition key | `variant_id`. Events of one variant are ordered; there is no ordering across variants. |
| Delivery | At least once. Consumers deduplicate on `event_id`. |
| Publication | Transactional outbox, written in the same transaction as the status change (when implemented). |

Example payload:

```json
{
  "event_id": "uuid",
  "event_type": "ProductVariantStatusChanged",
  "event_version": 1,
  "occurred_at": "2026-12-18T06:00:00Z",
  "product_id": "uuid",
  "variant_id": "uuid",
  "sku": "SGS25-BLK-128",
  "product_status": "ACTIVE",
  "variant_status": "DISCONTINUED",
  "previous_effective_status": "ACTIVE",
  "effective_status": "DISCONTINUED",
  "cause": "VARIANT_STATUS_CHANGED"
}
```

| Field | Meaning |
|---|---|
| `cause` | `VARIANT_STATUS_CHANGED`, `PRODUCT_STATUS_CHANGED` or `PRODUCT_RELEASED` |
| `effective_status` | The more restrictive of product and variant status: `ACTIVE` < `DISCONTINUED` < `INACTIVE` |
| `previous_effective_status` | `DRAFT` only when `cause` is `PRODUCT_RELEASED` |

**Schema evolution:** additive fields keep `event_version` 1. Removing or renaming a field, or changing its meaning, requires version 2, with both versions published during the migration window.

### Open before implementation

- Retry, DLQ and replay policy, which depends on the broker choice.
- ~~Whether Inventory keeps a local projection or calls Catalog synchronously.~~ **Decided in M2** ([ADR-006](../architecture/adr/ADR-006-inventory-ledger-and-balance.md) decision f): synchronous call to a new Catalog endpoint `GET /api/v1/variants/{id}`, fail-closed. This event becomes relevant only if a local projection is introduced later.
