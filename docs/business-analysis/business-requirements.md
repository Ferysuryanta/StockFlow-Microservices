# StockFlow — Business Requirements

## 1. Document Purpose

This document records the business requirements and capability direction currently established for StockFlow. It separates confirmed project decisions from requirements that still need detailed analysis.

## 2. Functional Requirements

### BR-001 — Product Categories

The platform must support maintaining product categories.

**Current implementation:** Category CRUD exists in Catalog Service and has been manually validated.

### BR-002 — Product Catalog

The platform must support creating, viewing, updating, and deleting products.

Product information includes category association, name, description, status, and timestamps.

**Current implementation:** Product CRUD exists in Catalog Service and has been manually validated.

### BR-003 — Product Variants

A product may have multiple variants. A variant includes SKU, optional barcode, attributes, status, and timestamps.

**Current implementation:** Product variants are persisted and returned with product retrieval and listing operations.

### BR-004 — Product Listing and Search

Users must be able to list products and search catalog information.

The search scope implemented so far includes product name, description, variant SKU, and barcode.

**Current implementation:** GET product listing/search and pagination have been manually exercised.

### BR-005 — Advanced Product Search

The API must support structured search criteria, including multiple category IDs, multiple statuses, sorting, and pagination.

**Current implementation:** POST `/api/v1/products/search` has been implemented. Search, category filtering, status filtering, sorting, and pagination have been exercised to varying degrees. Remaining edge-case validation is tracked separately.

### BR-006 — Inventory Management

The platform is intended to manage stock balances, stock movements, reservations, and warehouse operations.

**Status:** Planned. Detailed inventory business rules and acceptance criteria remain to be specified.

### BR-007 — Procurement and Goods Receiving

The platform is intended to support purchasing goods from suppliers and recording goods received.

**Status:** Planned. Procurement may initially be a module within an existing service rather than a separate microservice.

### BR-008 — Sales and Order Processing

The platform is intended to support customer orders and their lifecycle.

**Status:** Planned. Order lifecycle states and detailed rules remain to be specified.

### BR-009 — Stock Reservation and Fulfillment

The platform is intended to reserve stock for order fulfillment and handle reservation expiration.

**Recorded initial decision:** Reservation expiration is 15 minutes.

**Status:** Design direction; implementation remains planned.

### BR-010 — Payment Processing

The initial architecture decision is to process payment asynchronously.

**Status:** Design direction; payment provider, payment states, and detailed failure handling remain to be specified.

### BR-011 — Pricing and Costing

The broader product scope includes selling price management and product cost / HPP visibility. Moving weighted-average costing has been discussed as a costing direction.

**Status:** Planned. Formula, accounting treatment, rounding, and adjustment rules require detailed specification.

### BR-012 — Expenses and Profitability

The platform is intended to provide expense recording and gross-profit visibility.

**Status:** Planned. Detailed financial requirements remain to be specified.

### BR-013 — Operational Reporting

The platform is intended to provide dashboards and operational summaries.

**Status:** Planned. Metrics and report definitions remain to be specified.

## 3. Initial Business Rules and Decisions

| ID | Decision | Recorded value |
|---|---|---|
| DEC-001 | Initial warehouse model | Single warehouse |
| DEC-002 | Payment processing | Asynchronous |
| DEC-003 | Stock reservation expiration | 15 minutes |

These decisions establish the initial implementation direction. Changes should be recorded and justified rather than silently changing behavior.

## 4. Non-Functional Requirements and Constraints

### NFR-001 — Local-first development

The project must be buildable and runnable locally without requiring AWS, GCP, or Azure accounts.

### NFR-002 — Free development tooling

Prefer free local tooling for development and demonstration.

### NFR-003 — Data ownership

The intended architecture uses database-per-service. Each service owns its data; other services should use APIs or events rather than directly accessing that service's database.

### NFR-004 — Data integrity

Use relational constraints and database transactions where required to protect data consistency within a service.

### NFR-005 — Incremental architecture

Introduce distributed infrastructure only when required by the business workflow and service boundaries.

### NFR-006 — Maintainability

Keep transport handling, business logic, and persistence responsibilities separated within services.

## 5. Requirement Status Convention

Use these labels when maintaining this document:

- **Implemented:** code exists.
- **Manually validated:** a developer has exercised the behavior, for example through Postman.
- **Planned:** included in the product or architecture direction but not implemented.
- **Needs specification:** the business behavior is not yet detailed enough to implement safely.

## 6. Outstanding Requirement Analysis

Before implementing the planned business capabilities, define:

- User roles, permissions, and approval rules.
- Product lifecycle and archival rules.
- Stock adjustment and stocktake processes.
- Reservation concurrency and expiration behavior.
- Order cancellation and return behavior.
- Procurement approval and receiving discrepancies.
- Payment success, failure, timeout, and refund behavior.
- HPP calculation and historical cost treatment.
- Tax, discount, and expense handling.
- Reporting definitions and acceptance criteria.
