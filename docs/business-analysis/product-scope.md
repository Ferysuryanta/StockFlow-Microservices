# StockFlow — Product Scope

## 1. Product Summary

StockFlow is intended to provide SMEs with connected workflows for managing products, inventory, purchasing, sales, and order fulfillment.

This document defines the current scope at capability level. It is not a detailed user-story backlog.

## 2. In-Scope Capabilities

| Capability | Description | Delivery direction |
|---|---|---|
| Catalog | Categories, products, variants, SKU, barcode, search | Current implementation |
| Inventory | Stock balances, movements, reservations, warehouse operations | Next core capability |
| Orders | Customer order lifecycle and order items | Planned core capability |
| Procurement | Supplier purchasing and goods receiving | Planned; may begin as a module |
| Pricing | Selling price and pricing rules | Planned |
| Costing | HPP / cost of goods, with moving weighted-average direction | Planned |
| Expenses | Business expense records | Planned |
| Profitability | Gross-profit visibility | Planned |
| Reporting | Operational dashboards and summaries | Planned |
| User management | User-related functionality | Planned User Service |

## 3. Initial Release Focus

The project is being delivered incrementally. The current focus is not a complete SME ERP release.

The current implementation focus is Catalog Service:

- Category management.
- Product management.
- Product variants.
- Product listing and search.
- Advanced filtering, sorting, and pagination.

The next core service direction is Inventory Service, followed by Order Service and service integration.

## 4. Out of Current Implementation Scope

The following may be considered in future phases but are not part of the currently validated Catalog implementation:

- Production cloud deployment.
- Managed cloud databases or messaging.
- Fully implemented payment provider integration.
- Complete accounting or tax engine.
- AI-based demand forecasting.
- Multi-warehouse operations in the initial warehouse model.

These are scope boundaries for the current stage, not necessarily permanent exclusions from the product vision.

## 5. Delivery Principles

1. Deliver useful business capabilities incrementally.
2. Validate domain rules before expanding service boundaries.
3. Keep service data ownership explicit.
4. Prefer local development and free tooling.
5. Keep planned features clearly distinguished from implemented features.
6. Revisit scope when new business requirements are established.

## 6. Dependencies and Follow-up

The Inventory and Order capabilities depend on clearly defined product identifiers, stock movement rules, reservation behavior, and order lifecycle states.

Before implementation, define the detailed workflows and acceptance criteria for each capability. The initial decisions—single warehouse, asynchronous payment, and 15-minute reservation expiration—should be reflected in the relevant architecture and service specifications.
