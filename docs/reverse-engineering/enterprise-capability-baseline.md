# Enterprise Capability Baseline

> **Historical (2026-12-18):** superseded by [Enterprise Business Capability and Process Baseline](../business-analysis/enterprise-capability-and-process-baseline.md) and the [E1 process validation register](../enterprise/e1-process-validation-register.md). Kept for traceability; do not update.

**Status:** Draft target taxonomy for source reconciliation.

This document defines the analysis categories for StockFlow's enterprise-wide target. It is not yet a final bounded-context or microservice decomposition. Each capability must be reconciled with H1/H2 and supplementary source diagrams during E0 and E1.

| ID | Capability domain | Scope to investigate | Initial direction |
|---|---|---|---|
| EC-01 | Enterprise Foundation & Party Management | Person, Organization, Party, Party Role, Relationship, Contact, Address, Registration | Shared enterprise identity/business foundation |
| EC-02 | Identity & Access Management | User, Role, Permission, Authentication, Authorization, Access Policy | Keep IAM distinct from business Party Role |
| EC-03 | Product & Master Data Management | Product, Product Type, Variant, Category, Feature, UOM, Packaging, Identifier | Evolve current Catalog foundation |
| EC-04 | Inventory & Warehouse Management | Warehouse, Facility, Location, Inventory, Movement, Reservation, Count, Lot, Serial | Evolve existing Inventory schema |
| EC-05 | Procurement & Supplier Management | Supplier, Requirement, RFQ, Quotation, Purchase Order, Goods Receipt | New business capability |
| EC-06 | Sales & Order Management | Customer, Quotation, Sales Order, Order Item, pricing snapshot, cancellation | Evolve existing Order foundation |
| EC-07 | Fulfillment & Logistics | Work Order, Shipment, Package, Shipment Item, Delivery, Receipt, Return | New business capability |
| EC-08 | Pricing & Costing | Price, Price Component, Price List, Discount, Tax, Cost, historical validity | New business capability |
| EC-09 | Finance & Operational Management | Billing, Payment, Agreement, Expense, Fixed Asset, reconciliation | New business capability |
| EC-10 | Enterprise Intelligence & Reporting | Operational metrics, inventory valuation, sales, procurement, finance reporting | Read models and analytical projections |
| EC-11 | Cross-Domain Integration & Workflow | Approval, Rule, Communication Event, Document, workflow, domain events | Cross-cutting capabilities with explicit ownership |

## Architecture principles for the baseline

- Domain ownership precedes service decomposition.
- Party Role is a business relationship; IAM Role is an access-control construct.
- Keep business aggregates bounded; do not create one generic Requirement aggregate for every process.
- Preserve transaction snapshots where historical commercial facts must remain stable.
- Separate inventory balance, movement ledger, reservation, warehouse location and fulfillment concepts.
- Prefer service-owned data and integration contracts over cross-service database foreign keys.
- Use explicit event contracts and reliable publication/consumption patterns when asynchronous integration is introduced.
- New enterprise capabilities must be added incrementally and locally runnable.

## Candidate adoption labels

- **ADOPT:** source concept directly fits StockFlow with minimal semantic change.
- **ADAPT:** useful concept requiring domain-specific changes.
- **DEFER:** valid capability but not required in the current implementation horizon.
- **REJECT:** source concept does not fit the StockFlow business model or duplicates a better-owned concept.

A decision is not final until it cites the source diagram, explains the business fit, identifies the owner, and considers existing repository implementation.
