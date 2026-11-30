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
