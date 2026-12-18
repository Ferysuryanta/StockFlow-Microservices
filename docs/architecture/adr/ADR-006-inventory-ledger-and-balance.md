# ADR-006: Inventory Movement Ledger and Balance Projection

- Status: **Accepted** for Phase 1. The project owner approved the M2 decisions on 2026-12-18 (see "Decision (M2)" below).
- Date: 2026-12-11 (proposal); 2026-12-18 (M2 decisions)
- Related: [ADR-009](ADR-009-product-lifecycle.md) (product lifecycle), [ADR-003](003-reservation-expiration.md) (reservation expiry), [migration plan](../../database/inventory-m3-migration-plan.md), [Inventory API draft](../../api/inventory-api-draft.yaml), [Architecture Audit v2 §M2](../../quality/architecture-audit-v2-2026-12-18.md)

## Context

Reference inventory models expose Inventory Item, Inventory Movement, statuses, adjustments, picking/moving slips, container/facility references and shipment/receipt relationships. Existing StockFlow migrations already declare inventory balances, reservations and stock movements, but the migration chain requires remediation.

## Decision proposal

1. Treat Inventory Movement as the auditable record of stock-changing business events.
2. Treat Inventory Balance as a current projection/aggregate, not the sole historical truth.
3. Keep reservation separate from physical on-hand quantity.
4. Model stock dimensions explicitly: organization/owner, facility, location, product variant, inventory status, and optionally lot/serial.
5. Define reversal/correction movements rather than silently editing posted movement history.
6. Reconcile balances against movement records.

## Consequences

- More reliable audit and reconciliation.
- Requires idempotent posting and concurrency controls.
- Balance update and movement persistence need an atomic local transaction.
- Cross-service references must be validated through contracts/events rather than cross-database foreign keys.

## Open decisions

- Whether InventoryItem means a serialized physical unit or a quantity-bearing stock record.
- Lot/batch and serial tracking policy.
- Costing method and valuation ownership.
- Whether reservations are location-specific at creation time.
- Whether multiple active reservation attempts are allowed for one order.
