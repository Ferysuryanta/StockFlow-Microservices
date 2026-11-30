# StockFlow — C4 Level 3: Catalog Service Component View

## 1. Purpose

This component view describes the internal structure of the Catalog Service using the layered design currently implemented.

## 2. Component Diagram

```mermaid
flowchart TB
    Client[API Client / Postman]
    Router[HTTP Router<br/>net/http]
    Handler[ProductHandler / CategoryHandler]
    DTO[Request & Response DTOs]
    Service[ProductService / CategoryService]
    Domain[Domain Models<br/>Product, Variant, Category, Filters, Errors]
    Repository[ProductRepository / CategoryRepository]
    DB[(PostgreSQL catalog_db)]

    Client --> Router
    Router --> Handler
    Handler --> DTO
    Handler --> Service
    Service --> Domain
    Service --> Repository
    Repository --> DB
```

## 3. Components and Responsibilities

| Component | Responsibility |
|---|---|
| HTTP Router | Maps HTTP method/path to handler |
| Handler | Decodes requests, invokes service, maps errors and responses |
| DTO | Defines HTTP request and response payloads |
| Service | Validates input and coordinates business operations |
| Domain | Defines entities, filters, and domain errors |
| Repository | Executes SQL and maps database records |
| PostgreSQL | Persists categories, products, and variants |

## 4. Product Search Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant H as ProductHandler
    participant S as ProductService
    participant R as ProductRepository
    participant DB as PostgreSQL

    C->>H: POST /api/v1/products/search
    H->>H: Decode JSON request
    H->>S: AdvancedSearchProducts(ctx, request)
    S->>S: Normalize and validate filters
    S->>R: FindAllAdvanced(ctx, filter, limit, offset)
    R->>DB: COUNT query
    DB-->>R: Total matching rows
    R->>DB: SELECT products + variants
    DB-->>R: Product rows
    R-->>S: Products and total count
    S-->>H: ProductListResult
    H-->>C: 200 JSON response
```

## 5. Implementation Notes

The current Catalog Service uses Go packages for handler, service, repository, domain, and handler DTOs. The repository uses PostgreSQL through `pgxpool`.

The diagram reflects the current layered implementation direction. Exact type and function names should be kept synchronized with the code as it evolves.
