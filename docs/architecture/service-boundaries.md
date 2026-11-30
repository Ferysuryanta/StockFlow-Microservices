# StockFlow — Service Boundaries

## 1. Purpose

This document records the intended ownership boundaries for the initial StockFlow services. Boundaries are design direction and may be refined as detailed business workflows are implemented.

## 2. Context Map

```mermaid
flowchart TB
    User[User Service]
    Catalog[Catalog Service]
    Inventory[Inventory Service]
    Order[Order Service]

    Order -->|reads product information through API/event contract| Catalog
    Order -->|requests stock reservation / receives result| Inventory
    User -->|identity and user information contract| Order
    User -->|identity and user information contract| Catalog
```

The arrows indicate possible integration responsibilities, not verified live integrations. Exact API contracts and event names remain to be defined.

## 3. Ownership Matrix

| Service | Owns | Excludes |
|---|---|---|
| Catalog | Categories, products, variants, SKU, barcode, catalog search | Stock balances, order lifecycle |
| Inventory | Stock balances, stock movements, reservations, warehouse operations | Product master ownership, order master ownership |
| Order | Customer order lifecycle, order items, order processing state | Catalog master data, inventory ledger ownership |
| User | User-related functionality and identity/profile data | Product, inventory, and order business records |

## 4. Supporting Business Modules

Procurement, Pricing, Finance/Costing, Expenses, and Reporting are business capabilities in the product vision. They are not automatically separate services.

Initial direction:
- Keep service count manageable.
- Place capabilities according to domain ownership.
- Extract a capability into a service only when its lifecycle, data ownership, scaling, or integration needs justify it.

## 5. Key Ownership Rules

1. Catalog is the source of truth for product master data.
2. Inventory is the source of truth for stock quantities and movements.
3. Order is the source of truth for order lifecycle.
4. User is the source of truth for user-related records.
5. A service must not directly write another service's database.
6. Cross-service operations use APIs or messages with explicit contracts.

## 6. Open Questions

- Whether Supplier and Procurement become a dedicated bounded context.
- Where customer master data should live.
- Whether Pricing and Costing should remain modules or become independent services.
- Exact ownership of payment records and payment-provider integration.
- Whether reporting uses read models or a separate analytics store.
