# StockFlow — Distributed Inventory & Order Fulfillment Platform

StockFlow is a local-first business management platform designed to help small and medium-sized businesses manage product catalogs, inventory, purchasing, sales orders, and operational workflows.

The project is also an architecture and engineering learning initiative focused on building production-minded backend systems with Go, Python, PostgreSQL, Kafka, and containerized infrastructure.

> **Project status:** Active development. The Catalog Service is the only service with a documented business API implementation. Inventory and Order already contain database migrations; Inventory also has a minimal health-check runtime. Their business APIs and workflows remain unimplemented. User, event-driven workflows, gateway integration, and production deployment remain planned or in progress unless explicitly marked otherwise below.

---

## Table of Contents

- [Project Vision](#project-vision)
- [Business Scope](#business-scope)
- [Architecture Direction](#architecture-direction)
- [Technology Stack](#technology-stack)
- [Repository Structure](#repository-structure)
- [Services and Implementation Status](#services-and-implementation-status)
- [Catalog Service](#catalog-service)
- [API Overview](#api-overview)
- [Database Design](#database-design)
- [Key Architecture Decisions](#key-architecture-decisions)
- [Local Development Environment](#local-development-environment)
- [Development Roadmap](#development-roadmap)
- [Documentation](#documentation)
- [Enterprise Architecture Work](#enterprise-architecture-work)
- [Engineering Principles](#engineering-principles)
- [Current Limitations and Next Steps](#current-limitations-and-next-steps)

---

## Project Vision

Build a modular, resilient, and extensible business platform for SMEs, with a foundation that can evolve toward a multi-tenant SaaS product.

The platform is intended to support business operations such as:

- Product and category management.
- Product variants, SKU, barcode, and attributes.
- Inventory balances and stock movements.
- Stock reservation and fulfillment.
- Supplier and procurement workflows.
- Customer orders and order lifecycle.
- Product pricing and cost tracking.
- Expense recording and gross-profit visibility.
- Operational dashboards and reporting.

Advanced capabilities such as demand forecasting and AI-assisted business insights may be considered in later phases.

## Business Scope

The initial business scope is organized around these capabilities:

| Capability | Purpose | Status |
|---|---|---|
| Product Catalog | Maintain categories, products, and variants | Implemented foundation |
| Inventory Management | Track stock balances and movements | Database schema foundation present; business API pending |
| Stock Reservation | Reserve stock for order fulfillment | Database schema foundation present; business workflow/API pending |
| Procurement | Record supplier purchasing and goods received | Planned; may initially be a module |
| Sales & Orders | Manage customer orders and lifecycle | Database schema foundation present; business API pending |
| Payment Processing | Support asynchronous payment workflow | Architecture decision recorded; implementation pending |
| Cost and Profit | Track product cost and gross profit | Planned |
| Dashboard and Reporting | Provide operational visibility | Planned |

The business requirements and scope are documented in `docs/business-analysis/`.

---

## Architecture Direction

StockFlow is being developed using a service-oriented microservices architecture with clear business boundaries and database ownership.

### High-level service direction

```mermaid
flowchart TB
    Client[Web / Mobile Client] --> Gateway[API Gateway - Envoy]

    Gateway --> Catalog[Catalog Service - Go]
    Gateway --> Inventory[Inventory Service - Go]
    Gateway --> Order[Order Service - Go]
    Gateway --> User[User Service - Python]

    Catalog --> CatalogDB[(catalog_db)]
    Inventory --> InventoryDB[(inventory_db)]
    Order --> OrderDB[(order_db)]
    User --> UserDB[(User database - TBD)]

    Catalog <--> Kafka[(Apache Kafka)]
    Inventory <--> Kafka
    Order <--> Kafka
    User <--> Kafka
```

This diagram represents the **target architecture direction**. It does not mean every service, gateway route, or Kafka integration is already implemented.

### Architecture principles

- Database-per-service ownership.
- Clear bounded contexts and service responsibilities.
- REST APIs for HTTP-based client and service interactions.
- gRPC where synchronous service-to-service communication benefits from it.
- Kafka for asynchronous domain events and integration.
- Saga-based coordination for workflows spanning multiple services.
- Idempotency for operations that may be retried.
- Local-first development and reproducible infrastructure.

See `docs/architecture/` for C4 diagrams, service boundaries, communication patterns, architecture principles, payment flow, and Architecture Decision Records (ADRs).

---

## Technology Stack

| Area | Technology | Intended use |
|---|---|---|
| Catalog / Inventory / Order backend | Go | Backend services |
| User service | Python / FastAPI | User and identity-related service; planned |
| Relational database | PostgreSQL | Service-owned persistence |
| Messaging | Apache Kafka | Domain events and asynchronous integration |
| Cache | Redis | Caching and selected coordination use cases |
| API Gateway | Envoy | Gateway and routing |
| Synchronous API | REST / gRPC | Client and service communication |
| Containerization | Docker / Docker Compose | Local development environment |
| Orchestration | Kubernetes (kind or minikube) | Later local deployment phase |
| CI | GitHub Actions | Implemented baseline checks for Catalog, Inventory and PostgreSQL clean-install migrations |
| Observability | Prometheus / Grafana | Planned metrics and dashboards |

The project is designed to run locally without requiring paid cloud accounts or AWS, GCP, or Azure infrastructure.

---

## Repository Structure

The following is a logical overview. Individual files and service folders may evolve as implementation progresses.

```text
StockFlow/
├── cmd/                         # Root-level commands, if applicable
├── docs/
│   ├── api/                     # API contracts and endpoint documentation
│   ├── architecture/
│   │   └── adr/                 # Architecture Decision Records
│   ├── business-analysis/       # Business requirements and product scope
│   ├── database/                # Database design and schema documentation
│   ├── infrastructure/          # Infrastructure documentation
│   └── testing/                 # Test strategy and test documentation
├── infrastructure/
│   ├── docker/
│   ├── kafka/
│   └── postgres/
├── services/
│   ├── catalog-service/
│   ├── inventory-service/
│   ├── order-service/
│   └── user-service/             # Planned Python service
├── proto/
│   └── inventory/
│       └── v1/
├── docker-compose.yml            # If present in the current checkout
└── README.md
```

Use the actual repository tree as the source of truth when locating files. This structure describes the intended organization, not a guarantee that every directory already contains implementation.

---

## Services and Implementation Status

### 1. Catalog Service — Go

**Status: Implemented foundation; CRUD and search manually exercised.**

Responsibilities:

- Category management.
- Product management.
- Product variant management.
- Product listing and filtering.
- Advanced product search.
- Catalog data validation and persistence.

The service uses PostgreSQL database `catalog_db`.

### 2. Inventory Service — Go

**Status: Runtime foundation present (health endpoint) and database migrations present; inventory business APIs are not implemented.**

Intended responsibilities:

- Stock balances.
- Stock movements.
- Stock adjustments.
- Stock reservation.
- Reservation expiration.
- Fulfillment-related stock operations.

### 3. Order Service — Go

**Status: Database migrations present; no Order Service Go application/runtime or business API is currently implemented.**

Intended responsibilities:

- Customer orders.
- Order items.
- Order lifecycle and state transitions.
- Coordination with inventory and payment workflows.

### 4. User Service — Python

**Status: Planned.**

The planned implementation uses Python and FastAPI. Detailed service boundaries, persistence, and security contracts should be finalized before implementation.

---

## Catalog Service

### Project location

```text
services/catalog-service/
```

### Main internal layers

```text
internal/
├── config/
├── domain/
├── handler/
│   └── dto/
├── repository/
└── service/
```

The service follows a layered structure:

| Layer | Responsibility |
|---|---|
| Handler | HTTP routing, request decoding, response serialization |
| DTO | HTTP request and response structures |
| Service | Input validation and business operations |
| Domain | Business entities, filters, and domain errors |
| Repository | PostgreSQL queries and persistence |

### Implemented capabilities

- Category CRUD.
- Product CRUD.
- Product variants created with products.
- Product retrieval including variants.
- Product listing with pagination.
- Basic product search by product name, description, variant SKU, and barcode.
- Basic filtering by category and status.
- Advanced product search through a JSON request body.
- Advanced search filters for multiple category IDs and statuses.
- Sorting and pagination in the advanced search flow.
- PostgreSQL error mapping for known duplicate, foreign-key, and not-found conditions.
- Product and variant lifecycle (`DRAFT` → `ACTIVE` → `DISCONTINUED`/`INACTIVE`) with dedicated status endpoints; hard delete only while `DRAFT` ([ADR-009](docs/architecture/adr/ADR-009-product-lifecycle.md)).
- Runtime hardening (ENH-015): JSON structured logs, request logging, panic recovery, 1 MiB request-body limit, server timeouts and graceful shutdown on `SIGINT`/`SIGTERM`.

Automated coverage: handler tests with in-memory fakes, domain tests for the lifecycle matrix, and PostgreSQL integration tests for the repository (run in CI; see [Local quality checks](#local-quality-checks)).

---

## API Overview

Local Catalog Service base URL:

```text
http://localhost:8081
```

API prefix:

```text
/api/v1
```

### Category endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/api/v1/categories` | List categories |
| GET | `/api/v1/categories/{id}` | Get category by ID |
| POST | `/api/v1/categories` | Create category |
| PUT | `/api/v1/categories/{id}` | Update category |
| DELETE | `/api/v1/categories/{id}` | Delete category |

### Product endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/api/v1/products` | Create product and variants |
| GET | `/api/v1/products/{id}` | Get product by ID |
| PUT | `/api/v1/products/{id}` | Update product |
| DELETE | `/api/v1/products/{id}` | Delete product |
| GET | `/api/v1/products` | List and basic search |
| POST | `/api/v1/products/search` | Advanced product search |

### Basic product search example

```http
GET /api/v1/products?search=Samsung&page=1&limit=10
```

Optional filters include `category_id` and `status`.

### Advanced product search example

```http
POST /api/v1/products/search
Content-Type: application/json
```

```json
{
  "search": "Samsung",
  "category_ids": [
    "10000000-0000-4000-8000-000000000002"
  ],
  "statuses": [
    "ACTIVE"
  ],
  "sort_by": "name",
  "sort_order": "ASC",
  "page": 1,
  "limit": 10
}
```

The request fields shown reflect the advanced-search scenarios exercised during development. Check the current request DTO and validation code for the authoritative contract.

---

## Database Design

StockFlow follows the database-per-service architecture direction.

### Verified Catalog database

Database:

```text
catalog_db
```

Verified tables in schema `public`:

| Table | Purpose |
|---|---|
| `categories` | Category master |
| `products` | Product master |
| `product_variants` | Product variants, SKU, barcode, and attributes |
| `schema_migrations` | Migration tracking |

### Catalog entity relationships

```mermaid
erDiagram
    CATEGORIES ||--o{ PRODUCTS : categorizes
    PRODUCTS ||--o{ PRODUCT_VARIANTS : has

    CATEGORIES {
        uuid id PK
        varchar name
        varchar slug UK
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCTS {
        uuid id PK
        uuid category_id FK
        varchar name
        text description
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCT_VARIANTS {
        uuid id PK
        uuid product_id FK
        varchar sku UK
        varchar barcode UK
        jsonb attributes
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }
```

The Catalog schema uses UUID identifiers, foreign keys, unique constraints, CHECK constraints, and indexes. The detailed verified schema is documented in `docs/database/catalog-database.md`.

Inventory and Order have migration-defined schema foundations, but their runtime tables and migration histories must still be verified in a clean local database. This is not equivalent to completed service implementations.

---

## Key Architecture Decisions

The following initial decisions have been recorded in the architecture documentation:

| Decision | Recorded direction |
|---|---|
| Warehouse model | Single warehouse initially |
| Payment processing | Asynchronous |
| Reservation expiration | 15 minutes |
| Data ownership | Database per service |
| Procurement boundary | May initially be a module within an existing service |
| Order and inventory integration | Event-driven and/or API integration, to be implemented in later phases |

See `docs/architecture/adr/` for the decision records and their rationale.

---

## Local Development Environment

StockFlow is intended to run locally using Docker-based infrastructure.

### Prerequisites

- Linux or another supported development OS.
- Go toolchain for Go services.
- Docker Engine.
- Docker Compose.
- PostgreSQL client (`psql`) for database inspection.
- Postman or another HTTP client for manual API checks.
- Python environment when the User Service phase begins.

### Catalog database inspection

The local PostgreSQL container used during development is named:

```text
stockflow-postgres
```

The Catalog database is:

```text
catalog_db
```

Example command to list tables:

```bash
docker exec -it stockflow-postgres \
  psql -U stockflow_admin -d catalog_db \
  -c "\dt"
```

Example command to inspect the product table:

```bash
docker exec -it stockflow-postgres \
  psql -U stockflow_admin -d catalog_db \
  -c "\d products"
```

### Build the Catalog Service

Run from the Catalog Service module directory:

```bash
cd services/catalog-service

gofmt -w .
go build ./...
```

Use the service's current environment configuration to provide database connection settings. Do not commit `.env` files or credentials.

> The exact Docker Compose startup command and all environment variables should be taken from the current Compose and configuration files in the repository.

---

## Development Roadmap

The roadmap is incremental. A phase is not considered complete merely because its architecture is documented.

| Phase | Scope | Status |
|---|---|---|
| 1 | Business analysis and product discovery | Completed |
| 2 | Solution architecture | Completed as initial design |
| 3 | Database design and local infrastructure foundation | Initial foundation completed; service schemas continue to evolve |
| 4 | Go backend foundation | Foundation completed |
| 5.1 | Catalog Service | Implemented: CRUD, search, product lifecycle ([ADR-009](docs/architecture/adr/ADR-009-product-lifecycle.md)); handler and PostgreSQL integration tests in CI |
| 5.2 | Inventory Service | Partial: health endpoint and schema; business API not started |
| 5.3 | Order Service | Planned |
| 5.x | API Gateway and synchronous service integration | Planned |
| 6 | Kafka and event-driven architecture | Planned |
| 7 | Security and resilience | Planned |
| 8 | Automated testing and quality gates | Partial: Go checks and migration round-trip in CI; unit/integration test depth minimal |
| 9 | Observability | Planned |
| 10 | Kubernetes and local deployment | Planned |
| 11 | CI/CD automation | Partial: CI only; no CD |
| 12 | SaaS evolution and advanced business capabilities | Future direction |

### Upcoming engineering work

1. M2: Inventory decision gate (stock grain, quantity/UOM, ledger guarantees, how Inventory validates a variant's lifecycle status).
2. M3: Inventory stock ledger slice.
3. Implement Inventory Service business API.
4. Implement Order Service.
5. Add inter-service integration and Kafka workflows.
6. Introduce security, resilience, observability, and deployment automation.

---

## Documentation

Project documentation is maintained under `docs/`.

| Directory | Contents |
|---|---|
| `docs/business-analysis/` | Business requirements, overview, and product scope |
| `docs/architecture/` | Architecture principles, C4 diagrams, service boundaries, communication patterns, payment flow, ADRs |
| `docs/database/` | Database overview, database architecture, Catalog schema, ERD, migration strategy |
| `docs/api/` | API overview, Catalog API, product listing and search |
| `docs/testing/` | Testing documentation; to be expanded |
| `docs/infrastructure/` | Infrastructure documentation; to be expanded |

Useful starting points:

- `docs/business-analysis/business-overview.md`
- `docs/business-analysis/business-requirements.md`
- `docs/business-analysis/product-scope.md`
- `docs/architecture/README.md`
- `docs/architecture/system-overview.md`
- `docs/architecture/c4-context.md`
- `docs/architecture/c4-container.md`
- `docs/architecture/c4-component.md`
- `docs/architecture/service-boundaries.md`
- `docs/architecture/communication-patterns.md`
- `docs/architecture/payment-flow.md`
- `docs/database/database-overview.md`
- `docs/database/database-architecture.md`
- `docs/database/catalog-database.md`
- `docs/database/catalog-erd.md`
- `docs/database/migration-strategy.md`
- `docs/api/api-overview.md`
- `docs/api/catalog-api.md`
- `docs/api/product-search-api.md`

Some documentation files may still be under construction. Check the repository tree for the current set of files.

---

## Enterprise Architecture Work

The enterprise redesign is tracked separately from implemented runtime capability. Current working documents:

- `docs/reverse-engineering/README.md` — evidence index and reverse-engineering status.
- `docs/reverse-engineering/source-register.md` — consolidated source-family register and evidence status.
- `docs/reverse-engineering/h1-h2-visual-evidence-checkpoint.md` — partial H1/H2 visual extraction and open verification items.
- `docs/reverse-engineering/second-pass-audit.md` — current static code/configuration/migration findings.
- `docs/reverse-engineering/v0.2-package-reconciliation.md` — reconciliation of the uploaded enterprise design package.
- `docs/business-analysis/enterprise-capability-and-process-baseline.md` — E1 capability and process baseline.
- `docs/architecture/bounded-context-map.md` — proposed ownership boundaries.
- `docs/database/canonical-logical-data-model.md` — proposed logical domain catalogue.
- `docs/database/current-state-gap-and-migration.md` — repository gaps and safe migration approach.
- `docs/architecture/adr/ADR-005-enterprise-party-and-facility.md` through `ADR-007-domain-ownership-and-integration.md` — proposed decisions, not yet approved.

These documents are working proposals. They do not imply that the corresponding services, schemas, APIs, event contracts or workflows are implemented. See `docs/reverse-engineering/e0-definition-of-done.md` for evidence gates.

## Engineering Principles

- Prefer clear domain boundaries over premature service splitting.
- Keep each service responsible for its own data.
- Keep business rules in the service/domain layers rather than HTTP handlers.
- Keep SQL and persistence concerns in repositories.
- Validate untrusted input at service boundaries.
- Use explicit error handling and meaningful domain errors.
- Make retryable operations safe through idempotency.
- Design distributed workflows for partial failure.
- Measure performance with representative data and query plans rather than assumptions.
- Document architecture decisions and implementation status.
- Keep development reproducible and local-first.

## Current Limitations and Next Steps

StockFlow is an active engineering project, not yet a fully deployed production platform.

The current verified implementation focus is the Catalog Service. The following areas remain to be built or verified:

- Inventory and Order service implementation.
- Python User Service.
- Complete gateway routing and service integration.
- Kafka event contracts and consumers/producers.
- Saga orchestration and compensation.
- Outbox/Inbox and idempotency implementation.
- Automated unit, integration, contract, and performance tests.
- Security hardening and service-to-service authentication.
- Metrics, tracing, dashboards, and alerting.
- Kubernetes deployment and CI/CD workflows.

Contributions and future implementation should keep this README and the detailed documents under `docs/` aligned with the actual codebase.


## Local quality checks

Run `make check` from the repository root to check Go formatting, tests (race detector), and static analysis for Catalog and Inventory. `make fmt` formats Go source files. The current Order service is migration-only and is not yet included in Go checks.

Run `make migration-roundtrip DATABASE_BASE_URL=postgres://<user>:<password>@localhost:5433` to check every service's migration chain with [golang-migrate](https://github.com/golang-migrate/migrate) (`up` → `down -all` → `up`). Catalog repository integration tests run against a migrated database when `CATALOG_TEST_DATABASE_URL` is set (they are skipped otherwise): `cd services/catalog-service && CATALOG_TEST_DATABASE_URL=postgres://<user>:<password>@localhost:5433/<disposable_db>?sslmode=disable go test -run Integration ./internal/repository/...`. The migration round-trip uses temporary `<service>_migration_test` databases and does not touch `catalog_db`, `inventory_db` or `order_db`. Requires `migrate` built with the `postgres` tag (`go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1`) and `psql`. Before migrating an existing local Inventory database, follow the inspection procedure in [ADR-008](docs/architecture/adr/ADR-008-inventory-migration-000003-remediation.md).


- `docs/quality/engineering-quality-gate.md` — evidence-based assessment of current CI, testing, security, reliability and release gates.

## Enterprise Enhancement Workstream

The enterprise target is an **Enterprise Inventory Management Platform**. Source model identifiers such as H1 and H2 remain unchanged for traceability; project-aligned aliases are documented in `docs/reverse-engineering/source-register.md`. The consolidated enhancement programme, evidence standards, process validation, context ownership, and E3–E6 design gates are maintained in `docs/enterprise/`.

These are working design artefacts, not evidence that all enterprise capabilities have been implemented. See [Enterprise Enhancement](docs/enterprise/README.md) and the [prioritized enhancement backlog](docs/enterprise/enhancement-backlog.md).


## Quality evidence

- [Engineering Quality Gate](docs/quality/engineering-quality-gate.md)
- [Repository Traceability Revalidation](docs/quality/repository-traceability-revalidation.md)
- [Fresh Repository Audit (2026-12-18)](docs/quality/fresh-repository-audit-2026-12-18.md)
- [Architecture Audit v2 and Execution Plan (2026-12-18)](docs/quality/architecture-audit-v2-2026-12-18.md) — accepted milestone plan
- [Documentation index](docs/README.md) — which document is authoritative for each topic
