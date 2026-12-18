# StockFlow — Database Overview

## 1. Purpose

This document describes the database direction and the currently verified database implementation for StockFlow.

## 2. Database Technology

StockFlow uses PostgreSQL for relational persistence. The local development environment runs PostgreSQL in Docker.

Recorded local environment:
- Docker container: `stockflow-postgres`
- Host port: `55432`
- Catalog database: `catalog_db`
- Catalog database owner shown by PostgreSQL: `catalog_user`

Confirm the current Compose and environment configuration before relying on these values in another environment.

## 3. Database-per-Service Direction

The target architecture uses database-per-service:

| Service | Database | Status |
|---|---|---|
| Catalog Service | `catalog_db` | Exists and is used |
| Inventory Service | `inventory_db` | Schema and seed migrations exist and are verified in CI (v5); no business API uses it yet |
| Order Service | `order_db` | Schema and seed migrations exist and are verified in CI (v3); no service runtime yet |
| Identity & Access (User) Service | To be finalized | Planned; scope is IAM only (ADR-004 clarification) |

Each service owns its schema, migrations, and persistence operations. Other services should not directly read or write its database.

## 4. Verified Catalog Tables

The `catalog_db` database currently contains these tables in the `public` schema:

| Table | Purpose |
|---|---|
| `categories` | Product category master |
| `products` | Product master |
| `product_variants` | Product variants, SKU, barcode, and attributes |
| `schema_migrations` | Migration version tracking |

The first three tables and their columns/constraints were inspected using PostgreSQL `\d`. The detailed structure is in [Catalog Database](catalog-database.md).

## 5. Data Integrity

The verified Catalog schema uses:
- UUID primary keys.
- Foreign keys with `ON DELETE RESTRICT`.
- NOT NULL constraints.
- CHECK constraints for non-empty names/SKUs and allowed statuses.
- Unique constraints for category slug, variant SKU, and variant barcode.
- Indexes for selected lookup and filtering columns.

## 6. Scope and Accuracy

This document distinguishes verified Catalog schema from planned Inventory and Order databases. Do not treat the planned database names or future entities as existing tables until migrations have been inspected.
