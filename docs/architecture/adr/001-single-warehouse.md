# ADR-001: Start with a Single Warehouse

- **Status:** Accepted initial direction
- **Decision:** Start the initial StockFlow warehouse model with one warehouse.

## Context

The initial product scope needs stock tracking but should avoid unnecessary operational complexity in the first implementation.

## Decision

The initial model assumes a single warehouse.

## Consequences

- Initial inventory workflows can focus on stock balances, movements, and reservations within one warehouse.
- The data model should avoid blocking a future multi-warehouse extension.
- Multi-warehouse transfers and allocation rules are outside the initial scope.

## Revisit When

Business requirements demonstrate a need for multiple physical or logical warehouses.

## Clarification (2026-12-18, Architecture Audit v2 DI-1)

The decision is unchanged. This note removes an apparent conflict with E1 question BQ-001.

- "Single warehouse" is the **Phase 1 operating assumption**: workflows, seed data and acceptance tests assume one active warehouse.
- The Inventory schema is already keyed by `warehouse_id` (`uq_inventory_warehouse_variant`), so adding warehouses later needs no balance-table redesign. This satisfies the consequence "avoid blocking a future multi-warehouse extension".
- Out of Phase 1 scope: inter-warehouse transfers, allocation across warehouses, and the Facility hierarchy proposed in ADR-005 (Warehouse as a facility type).
- BQ-001 in the E1 register now references this ADR for Phase 1; the multi-site question remains open for later releases.
