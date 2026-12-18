# StockFlow — Database Architecture

## 1. Ownership Model

StockFlow follows a database-per-service architecture direction. Each service is responsible for its own database and schema lifecycle.

```mermaid
flowchart TB
    Catalog[Catalog Service] --> CatalogDB[(catalog_db)]
    Inventory[Inventory Service] --> InventoryDB[(inventory_db)]
    Order[Order Service] --> OrderDB[(order_db)]
    User[User Service] --> UserDB[(User database - TBD)]

    Catalog -. API / events .-> Inventory
    Order -. API / events .-> Catalog
    Order -. API / events .-> Inventory
    User -. identity contract .-> Order
```

The cross-service arrows represent intended integration paths, not currently verified runtime integrations.

## 2. Database Ownership

| Service | Owns | Status |
|---|---|---|
| Catalog | Categories, products, product variants | Implemented schema |
| Inventory | Stock balances, stock movements, reservations | Schema implemented (migrations verified in CI); business API not implemented |
| Order | Order headers, order items, order lifecycle | Schema implemented (migrations verified in CI); runtime not implemented |
| Identity & Access (User) | Authentication identities, credentials, IAM roles and memberships only (ADR-004 clarification) | Planned; database naming/design TBD |

## 3. Rules

1. A service accesses only its own database.
2. Cross-service data is obtained through APIs or events.
3. Do not create cross-service SQL joins.
4. Use local database transactions for atomic operations inside a service.
5. For workflows spanning services, design explicit eventual-consistency and compensation behavior.
6. Each service owns its migrations and schema evolution.

## 4. Local Development

The Catalog Service connects to PostgreSQL locally through the project Docker environment. The recorded database is `catalog_db`.

Do not put credentials in this document. Keep credentials in local environment configuration and never commit secrets.

## 5. Future Considerations

- Backup and restore per service.
- Migration rollback and recovery policy.
- Connection-pool sizing.
- Database monitoring and slow-query analysis.
- Reporting/read-model strategy without breaking service ownership.
