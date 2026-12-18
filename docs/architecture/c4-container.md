# StockFlow — C4 Level 2: Container View

## 1. Purpose

The container view describes the major deployable applications, data stores, and infrastructure components in the target architecture.

## 2. Container Diagram

```mermaid
flowchart TB
    Client[Web / Mobile Client<br/>future client applications]
    Gateway[Envoy API Gateway<br/>planned]

    Catalog[Catalog Service<br/>Go]
    Inventory[Inventory Service<br/>Go, health endpoint + schema]
    Order[Order Service<br/>Go, schema only]
    User[Identity and Access Service<br/>Python, planned]

    CatalogDB[(PostgreSQL<br/>catalog_db)]
    InventoryDB[(PostgreSQL<br/>inventory_db)]
    OrderDB[(PostgreSQL<br/>order_db)]
    UserDB[(PostgreSQL<br/>user database)]

    Kafka[(Apache Kafka<br/>planned)]
    Redis[(Redis<br/>planned)]

    Client --> Gateway
    Gateway --> Catalog
    Gateway --> Inventory
    Gateway --> Order
    Gateway --> User

    Catalog --> CatalogDB
    Inventory --> InventoryDB
    Order --> OrderDB
    User --> UserDB

    Catalog -. events .-> Kafka
    Inventory -. events .-> Kafka
    Order -. events .-> Kafka
    User -. events .-> Kafka

    Catalog -. optional cache use .-> Redis
    Inventory -. optional cache use .-> Redis
```

## 3. Containers

| Container | Technology | Responsibility | Status |
|---|---|---|---|
| Catalog Service | Go / REST | Product catalog | Current implementation |
| Inventory Service | Go / REST | Stock and reservation | Planned |
| Order Service | Go / REST | Order lifecycle | Planned |
| User Service | Python | User-related capabilities | Planned |
| Envoy Gateway | Envoy | API routing / gateway | Planned |
| Catalog database | PostgreSQL | Catalog persistence | Used locally |
| Inventory database | PostgreSQL | Inventory persistence | Planned |
| Order database | PostgreSQL | Order persistence | Planned |
| User database | PostgreSQL direction | User persistence | To be finalized |
| Kafka | Apache Kafka | Domain-event transport | Planned |
| Redis | Redis | Cache / supporting use cases | Planned |

## 4. Communication

- Client to services: through the gateway in the target deployment.
- Service APIs: REST initially; gRPC may be introduced for selected internal calls.
- Asynchronous integration: Kafka, planned.
- Persistence: each service accesses only its own database.

## 5. Deployment Notes

The initial deployment target is Docker Compose on a local machine. Kubernetes using local tooling is a later phase. No cloud account is required for development.

## 6. Status Caveat

This diagram is the target container architecture, not a snapshot of currently running containers. Update the status table as each component is implemented and validated.
