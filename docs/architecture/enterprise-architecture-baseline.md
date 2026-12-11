# StockFlow — Enterprise Architecture Baseline (Draft)

**Status:** Draft for E0/E1 review. Not an implementation authorization.  
**Architecture strategy:** Architecture-led Redesign with Incremental Implementation.  
**Deployment constraint:** Local-first; no paid cloud account required.

## 1. Product direction

StockFlow's target is an **Enterprise Inventory Management Platform**: a business platform that coordinates product master data, inventory, procurement, sales, fulfillment, pricing, finance, enterprise parties, workflows and reporting.

The current repository remains an early implementation baseline. The enterprise target must not be confused with the currently implemented feature set.

## 2. Enterprise capability domains

| ID | Capability | Core business outcomes |
|---|---|---|
| EC-01 | Enterprise Foundation & Party Management | Maintain people, organizations, business roles, relationships, contact points, addresses and geography |
| EC-02 | Identity & Access Management | Authenticate principals and authorize application actions |
| EC-03 | Product & Master Data Management | Maintain products, variants, categories, features, UOM and product identifiers |
| EC-04 | Inventory & Warehouse Management | Track stock by warehouse/location and maintain movement/reservation/count history |
| EC-05 | Procurement & Supplier Management | Manage supplier lifecycle, sourcing, purchase orders and goods receipt |
| EC-06 | Sales & Order Management | Manage customer quotes, sales orders, order items and commercial commitments |
| EC-07 | Fulfillment & Logistics | Pick, pack, ship, deliver, receive and process returns |
| EC-08 | Pricing & Costing | Manage price lists, effective dates, discounts, taxes and cost snapshots |
| EC-09 | Finance & Operational Management | Manage billing, payment, allocation, reconciliation, expenses and fixed assets |
| EC-10 | Enterprise Intelligence & Reporting | Provide operational and analytical read models |
| EC-11 | Cross-Domain Integration & Workflow | Manage approvals, rules, documents, communications and integration contracts |

These are capability domains, not a one-to-one list of microservices.

## 3. Candidate bounded-context direction

| Context | Initial ownership candidate | Notes |
|---|---|---|
| Product Catalog | Catalog Service | Existing Go service; product/category/variant master |
| Inventory Control | Inventory Service | Stock ledger, balance, reservation and count |
| Sales Order | Order Service | Customer order lifecycle; not procurement order lifecycle |
| Party Foundation | To be decided | Avoid premature shared database; identity and party ownership must be explicit |
| Procurement | Module first, service later if justified | Supplier and purchase order lifecycle |
| Fulfillment | Module first, service later if justified | Shipment, package, picking, delivery and returns |
| Pricing | Module first | Effective-dated rules and price snapshots |
| Billing & Payment | Separate bounded contexts; deployment split TBD | Different lifecycle and consistency concerns |
| Work Management | Module first | Warehouse tasks may adapt work-effort concepts |
| IAM | Separate security boundary | Authenticated principal and permissions, not business party role |
| Reporting | Read-model boundary | No transactional writes into source service databases |

## 4. Core domain invariants to establish

These are target design questions, not yet approved invariants:
- A product variant is the stockable/sellable catalog unit unless a business exception is documented.
- Inventory on-hand, reserved, available and in-transit quantities have explicit definitions.
- Every stock-changing operation has an immutable movement record and an idempotency strategy.
- Inventory balance grain is explicitly defined: warehouse, location/bin, product variant, lot/serial, owner and stock condition as applicable.
- A customer sales order and supplier purchase order have separate state machines and ownership.
- Order price and product description are snapshotted where historical commercial facts must remain stable.
- Shipment, receipt and inventory posting are linked but separate business records.
- Cross-service data is referenced by stable IDs and integration contracts, not cross-database foreign keys.
- Domain events are versioned and published reliably through an outbox or equivalent mechanism.
- Authorization decisions are based on IAM policy and are not inferred from a business Party Role.

## 5. Integration and reliability direction

- Synchronous REST/gRPC only where an immediate response is required.
- Kafka for asynchronous domain events once event contracts and operational support are ready.
- Transactional Outbox for reliable event publication from service-owned databases.
- Inbox/deduplication and idempotent consumers for at-least-once delivery.
- Saga/process manager only for workflows whose cross-context coordination requires it.
- Explicit timeout, retry, dead-letter and replay policies.
- Observability through structured logs, metrics, traces and correlation IDs.

These patterns are architecture direction; do not add infrastructure before a concrete workflow requires it.

## 6. Data architecture direction

- PostgreSQL database-per-service.
- Service-owned migrations; never modify an already-applied migration.
- Additive expand/migrate/contract changes with backfill and rollback strategy.
- No cross-service database writes.
- Master data and transaction ownership are explicit.
- Analytical projections are rebuilt from authoritative events/data contracts.
- UOM conversions, currency precision, tax and price validity require explicit business rules.

## 7. Local development topology

1. PostgreSQL + Catalog API.
2. PostgreSQL + Catalog + Inventory APIs.
3. Add Order API and contract-based coordination.
4. Add Kafka and outbox/inbox workflows.
5. Add local gateway, cache and observability.
6. Deploy to local kind/minikube only after Compose workflows are stable.

No cloud accounts are required.

## 8. Architecture decision gates

Before service implementation: E0 source model extraction and repository traceability; E1 business capabilities and processes; E2 bounded contexts and aggregates; E3 logical data model; E4 physical schema and migration strategy; E5 ADRs and API/event contracts; E6 implementation sequence and migration safety.

## 9. Open questions

- Is the target multi-company, multi-tenant, or single legal entity with multiple facilities?
- What is the authoritative inventory grain (warehouse/bin/lot/serial/owner/condition)?
- Are procurement and sales orders required in the first enterprise release?
- Does StockFlow require multi-currency, tax jurisdictions and landed cost?
- What are the expected returns, consignment, transfer and cross-docking processes?
- Which Party and IAM capabilities are required for internal and external users?
- Which source diagram variant is authoritative for each domain?

Until these questions and source evidence are resolved, this baseline remains draft.
