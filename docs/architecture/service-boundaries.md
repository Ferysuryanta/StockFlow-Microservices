# StockFlow — Service Boundaries

## 1. Purpose

This document defines candidate ownership boundaries for the Enterprise Inventory Management Platform. Capability domains and bounded contexts are not automatically microservices. Final decomposition requires E1/E2 validation.

## 2. Candidate context map

```mermaid
flowchart TB
    Client[Client Applications] --> Gateway[API Gateway]
    Gateway --> Catalog[Catalog]
    Gateway --> Inventory[Inventory Control]
    Gateway --> Sales[Sales Order]
    Gateway --> IAM[Identity and Access]

    Sales -->|product reference / contract| Catalog
    Sales -->|reservation request / result| Inventory
    Procurement[Procurement] -->|receipt advice| Fulfillment[Fulfillment]
    Fulfillment -->|goods receipt / stock posting contract| Inventory
    Pricing[Pricing] -->|quote / price contract| Sales
    Billing[Billing] -->|receivable / payable document| Payment[Payment]
    Payment -->|settlement status| Billing
    Catalog -. events .-> Bus[Event Backbone]
    Inventory -. events .-> Bus
    Sales -. events .-> Bus
    Fulfillment -. events .-> Bus
```

Dashed event lines are target direction only. No Kafka integration is claimed as implemented.

## 3. Capability and ownership candidates

| Capability / context | Owns | Does not own | Initial deployment direction |
|---|---|---|---|
| Catalog | Product, product variant, category and catalog attributes | Stock quantity, order lifecycle | Existing Go service |
| Inventory Control | Stock balance, movement ledger, reservation, count | Product master, sales order | Existing Go service foundation |
| Sales Order | Customer sales order, items, lifecycle, commercial snapshots | Catalog master, stock ledger | Existing database foundation; application pending |
| Party Foundation | Party, person/organization identity, business party roles, contact and relationships | Login credentials and application permissions | Model first; deployment TBD |
| IAM | Principal, credentials, authentication, permissions and service identity | Business Party Role | Separate security boundary |
| Procurement | Supplier purchasing lifecycle, purchase orders, supplier quotation | Customer sales orders | Module first |
| Fulfillment | Pick/pack, shipment, packages, delivery, returns | Stock balance ownership | Module first |
| Pricing | Price lists, effective dates, discount/tax rules and evaluation | Historical order totals after snapshot | Module first |
| Billing | Billing documents, billing items, receivable/payable obligations | Payment-provider execution | Separate bounded context; deployment TBD |
| Payment | Payment intent/transaction, status, application/allocation and reversal | Billing document ownership | Async direction; deployment TBD |
| Work Management | Work orders/tasks and execution assignments | Commercial order ownership | Module first |
| Reporting | Read models and analytical projections | Transactional source-of-truth writes | Read-model boundary |

## 4. Boundary rules

1. Each bounded context owns its invariants and transactional writes.
2. No service directly writes another service's database.
3. Party Role is a business role; IAM Role is an authorization construct.
4. Sales Order and Purchase Order have separate lifecycles and aggregate ownership.
5. Inventory Movement is a stock ledger record, not a shipment or product attribute.
6. Shipment, receipt and inventory posting are linked records with distinct responsibilities.
7. Billing and Payment have distinct state machines and must support partial allocation/reversal as business rules require.
8. Cross-context references use stable IDs and versioned contracts; no cross-database foreign keys.
9. Use events for asynchronous integration only after outbox/inbox, idempotency, retry and replay behavior are designed.
10. Extract a capability into a separate service only when lifecycle, data ownership, scale, team autonomy or reliability requirements justify it.

## 5. Open questions for E1/E2

- Party/customer/supplier master ownership and multi-company model.
- Warehouse, facility, location/bin, container and inventory balance grain.
- Procurement and sales lifecycle state machines.
- Fulfillment and return processes.
- Pricing, tax, currency and cost valuation requirements.
- IAM user-to-party association.
- Which workflows require synchronous orchestration vs asynchronous events.
- Which contexts should remain modules in the first release.

## 6. Status

This is a candidate boundary map. It must be reconciled with the complete source entity/relationship catalogue and business process analysis before service decomposition is approved.
