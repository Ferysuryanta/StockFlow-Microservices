# StockFlow — Architecture Principles

## 1. Purpose

These principles guide architecture and implementation decisions across StockFlow services.

## 2. Principles

### AP-001 — Domain ownership

Each service owns a distinct business capability and its data. A service should expose behavior through its API or events rather than allowing another service to modify its database directly.

### AP-002 — Database per service

Each service owns its persistence boundary. The initial service database direction is Catalog, Inventory, Order, and User databases.

### AP-003 — Layered service implementation

Within a service, separate:
- Handler: HTTP transport, request decoding, response mapping.
- Service: business rules, validation, orchestration.
- Repository: persistence and database access.
- Domain: entities, value concepts, and domain errors.
- DTO: transport request/response shapes.

### AP-004 — Local-first development

The project must be buildable and runnable locally without a dependency on paid AWS, GCP, or Azure accounts.

### AP-005 — Incremental distributed complexity

Do not add a separate microservice for every business noun. Procurement, Pricing, and Finance may initially be modules within existing services until business ownership and integration needs justify extraction.

### AP-006 — Explicit data consistency

Use database transactions for atomic changes within a service. For workflows spanning services, use explicit coordination and event patterns rather than distributed database transactions.

### AP-007 — Reliable asynchronous processing

When Kafka is introduced, design consumers for duplicate delivery, retries, idempotency, and failure recovery.

### AP-008 — Safe API and SQL design

Validate input at service boundaries, parameterize SQL values, and whitelist dynamic SQL identifiers such as sort columns.

### AP-009 — Document decisions

Record meaningful architectural decisions in ADRs, including context, decision, consequences, and status.

## 3. Technology Direction

- Go: Catalog, Inventory, and Order service implementation direction.
- Python: User Service direction.
- PostgreSQL: relational persistence.
- Kafka: asynchronous event transport, planned.
- Redis: supporting cache, planned.
- Envoy: API gateway, planned.
- Docker Compose: local infrastructure.
- Kubernetes: later local deployment phase.

## 4. Trade-offs

Microservices provide independent ownership and deployment boundaries, but introduce network failure, eventual consistency, observability, and operational overhead. StockFlow therefore implements the platform incrementally and should validate service boundaries against real business workflows.
