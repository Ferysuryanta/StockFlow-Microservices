# StockFlow — Business Overview

## 1. Purpose

StockFlow is a business management platform being designed for small and medium-sized businesses (SMEs). The project aims to connect core operational activities—product catalog, inventory, purchasing, sales, and order fulfillment—so that business data can be managed consistently.

StockFlow is also a personal architecture and engineering project. It is being implemented incrementally to develop practical skills in Go, Python, PostgreSQL, API design, and distributed systems.

## 2. Business Context

SMEs commonly need to maintain product information, track stock, receive goods from suppliers, process customer orders, and understand product costs and profitability. StockFlow is intended to support these activities through clearly separated business capabilities.

The initial product direction includes:

- Product and category management.
- Product variants, SKU, and barcode management.
- Inventory and stock movement management.
- Procurement and goods receiving.
- Sales and order processing.
- Stock reservation and order fulfillment.
- Pricing and cost tracking.
- Expense and gross-profit visibility.
- Operational dashboards and reporting.

These are the intended business capabilities. They should not be interpreted as all being implemented in the current software.

## 3. Product Vision

Build a maintainable, extensible platform that helps SMEs manage product and inventory operations and connect those operations to purchasing and sales workflows.

The platform should prioritize:

1. Correct business rules and data integrity.
2. Clear ownership of business data.
3. Reliable order and inventory workflows.
4. Traceable product cost and profitability information.
5. Incremental implementation that avoids unnecessary distributed complexity.

## 4. Target Users and Actors

The primary target segment is small and medium-sized businesses.

The following are business actors implied by the planned capabilities. Detailed personas, permissions, and role definitions remain to be specified:

| Actor | Expected interaction |
|---|---|
| Business owner / manager | Review operational information and business performance |
| Catalog operator | Maintain categories, products, and variants |
| Inventory operator | Record and review stock operations |
| Purchasing operator | Manage supplier purchasing and goods receiving |
| Sales operator | Create and process customer orders |

## 5. Business Outcomes

The intended outcomes are:

- More consistent product information.
- Better visibility into stock and stock movements.
- More controlled purchasing and receiving processes.
- More reliable order fulfillment.
- Better visibility into product cost and gross profit.
- A foundation that can grow with additional SME workflows.

No quantified business KPIs or adoption targets have been established in the available project decisions. They should be defined when the product requirements are refined.

## 6. Scope Boundaries

The initial platform direction focuses on catalog, inventory, and order-related workflows. Procurement, pricing, finance, supplier management, dashboards, and forecasting are part of the broader product vision.

Not every business capability needs its own microservice. Procurement, Pricing, and Finance may initially be implemented as modules within existing services until domain ownership and integration needs justify separate services.

## 7. Current Product Status

The Catalog Service is the current implementation focus. Category CRUD, Product CRUD, product listing, basic search, and Advanced Product Search have been implemented and manually exercised.

Inventory Service, Order Service, User Service, API Gateway integration, and Kafka-based workflows are part of the intended architecture or roadmap and must be tracked as planned until implemented.

## 8. Open Business Questions

The following topics require further product decisions:

- Detailed user roles and access permissions.
- Supplier and customer lifecycle requirements.
- Multiple warehouse support and its rollout.
- Returns, cancellations, and stock adjustment policies.
- Tax, discount, and payment requirements.
- Detailed costing and HPP rules.
- Reporting metrics and dashboard definitions.
- Business-specific acceptance criteria.
