# StockFlow — Database per Service

## 1. Purpose

This document records the database ownership strategy for StockFlow.

## 2. Principle

Each service owns its database and is responsible for its schema, migrations, and data integrity. Other services must not directly query or modify that database.

## 3. Initial Database Allocation

| Service | Database name | Status |
|---|---|---|
| Catalog Service | `catalog_db` | Used by current local implementation |
| Inventory Service | `inventory_db` | Planned |
| Order Service | `order_db` | Planned |
| User Service | To be finalized | Planned |

The local PostgreSQL environment has been run in Docker. The recorded development container is `stockflow-postgres`, with host port `55432`. Confirm current Compose configuration for authoritative values.

## 4. Ownership Rules

- Catalog owns category, product, and product-variant records.
- Inventory owns stock balances, stock movements, and reservations.
- Order owns order headers, order items, and order lifecycle state.
- User owns user-related records, subject to final User Service design.

## 5. Cross-Service Data Access

A service needing another service's data should use:
- A synchronous API when an immediate response is required.
- An event-driven integration when asynchronous propagation is acceptable.

Do not create cross-service SQL joins across service databases.

## 6. Transactions and Distributed Workflows

Use PostgreSQL transactions for atomic operations inside one service, such as creating a product with its variants.

Do not assume a single ACID transaction can span independent service databases. For multi-service workflows, use explicit orchestration/choreography, idempotency, and compensating actions where appropriate.

## 7. Schema Evolution

Each service should own its migration scripts and evolve its schema independently. Schema changes that affect API/event contracts must be coordinated through versioned contracts rather than direct database coupling.

## 8. Open Questions

- Final database and schema naming convention for User Service.
- Whether any service needs read models for reporting.
- Backup, restore, retention, and migration rollback policies.
- Production connection-pool and resource limits.
