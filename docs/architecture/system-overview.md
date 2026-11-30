# StockFlow — System Overview

## 1. Purpose

This document describes the system-level architecture direction for StockFlow. It is the architectural overview for the project, not a claim that every depicted component is already deployed or implemented.

StockFlow is designed as a local-first business management platform for SMEs. The initial architecture separates Catalog, Inventory, Order, and User capabilities into services with explicit data ownership.

## 2. Architecture at a Glance

```mermaid
flowchart LR
    Client[Client Applications] --> Gateway[Envoy API Gateway]
    Gateway --> Catalog[Catalog Service<br/>Go]
    Gateway --> Inventory[Inventory Service<br/>Go]
    Gateway --> Order[Order Service<br/>Go]
    Gateway --> User[User Service<br/>Python]

    Catalog --> CatalogDB[(catalog_db)]
    Inventory --> InventoryDB[(inventory_db)]
    Order --> OrderDB[(order_db)]
    User --> UserDB[(user database)]

    Catalog -. domain events .-> Kafka[(Apache Kafka)]
    Inventory -. domain events .-> Kafka
    Order -. domain events .-> Kafka
    User -. domain events .-> Kafka
```

**Implementation status:** Catalog Service is the current implementation focus and has category/product CRUD, listing, basic search, and Advanced Product Search. Inventory, Order, User, Envoy integration, and Kafka event workflows are target architecture / planned work unless separately confirmed as implemented.

## 3. Architectural Style

- Domain-oriented service boundaries.
- Layered internal design: Handler → Service → Repository → Database.
- Database per service.
- REST for HTTP APIs.
- gRPC is a candidate for internal synchronous communication where useful.
- Kafka is planned for asynchronous domain-event communication.
- Docker Compose for local infrastructure.
- Local Kubernetes (kind or minikube) is planned for a later phase.

## 4. Initial Architecture Decisions

| Topic | Initial decision |
|---|---|
| Warehouse | Single warehouse initially |
| Payment | Asynchronous processing |
| Reservation expiry | 15 minutes |
| Data ownership | Database per service |
| Development | Local-first, no required paid cloud accounts |

These decisions should be changed through an explicit architecture decision record (ADR).

## 5. Quality Attributes

The design aims for:

- Maintainability through clear service and layer responsibilities.
- Data integrity within each service.
- Reliable order/inventory coordination.
- Evolvability without premature service proliferation.
- Local reproducibility for development and demonstration.

Detailed service-level SLOs, throughput targets, availability targets, and security requirements have not yet been specified.

## 6. Main Runtime Responsibilities

| Component | Responsibility | Status |
|---|---|---|
| Client applications | User-facing interaction | Not specified / future |
| Envoy Gateway | Routing and entry point | Planned |
| Catalog Service | Product catalog and variants | In progress / implemented capabilities documented |
| Inventory Service | Stock, movements, reservations | Planned |
| Order Service | Order lifecycle and orchestration | Planned |
| User Service | User-related functionality | Planned; Python direction |
| PostgreSQL databases | Service-owned persistence | Catalog DB used; other service DBs planned |
| Kafka | Asynchronous event transport | Planned |
| Redis | Cache / supporting infrastructure | Planned |

## 7. Related Documents

- [Architecture principles](architecture-principles.md)
- [Service boundaries](service-boundaries.md)
- [C4 context](c4-context.md)
- [C4 container](c4-container.md)
- [C4 component](c4-component.md)
- [Database per service](database-per-service.md)
- [Communication patterns](communication-patterns.md)
- [Payment flow](payment-flow.md)
- [Architecture decisions](adr/README.md)
