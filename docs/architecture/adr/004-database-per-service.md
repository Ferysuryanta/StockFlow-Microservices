# ADR-004: Database per Service

- **Status:** Accepted architecture direction
- **Decision:** Each service owns its database.

## Context

StockFlow is designed with domain-oriented service boundaries. Shared database writes would couple services and weaken ownership.

## Decision

Catalog, Inventory, Order, and User services each own their persistence boundary.

## Consequences

- Services do not directly access another service's database.
- Cross-service data is exchanged through APIs or events.
- Workflows spanning services require explicit consistency patterns.
- Each service manages its own migrations and schema evolution.

## Revisit When

A concrete operational or product constraint justifies changing the data ownership model.
