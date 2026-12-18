# StockFlow API Documentation

## 1. Purpose

This folder documents the HTTP API contracts currently implemented in StockFlow. The initial documented API belongs to the Catalog Service.

## 2. API Conventions

- Base URL for local Catalog Service: `http://localhost:8081`
- API prefix: `/api/v1`
- Content type for JSON requests: `application/json`
- Product and category identifiers: UUID strings.
- Successful list responses use a `data` collection and pagination metadata where applicable.

## 3. Catalog Service Endpoints

### Categories

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/api/v1/categories` | List categories |
| GET | `/api/v1/categories/{id}` | Get category by ID |
| POST | `/api/v1/categories` | Create category |
| PUT | `/api/v1/categories/{id}` | Update category |
| DELETE | `/api/v1/categories/{id}` | Delete category |

### Products

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/api/v1/products` | Create product and variants |
| GET | `/api/v1/products/{id}` | Get product by ID |
| PUT | `/api/v1/products/{id}` | Update product |
| DELETE | `/api/v1/products/{id}` | Delete product |
| GET | `/api/v1/products` | List/search products with query parameters |
| POST | `/api/v1/products/search` | Advanced product search using JSON body |

## 4. Error Handling

The Catalog handler maps known domain errors to HTTP responses (verified 2026-12-18):

| Condition | HTTP status |
|---|---:|
| Malformed JSON body | 400 |
| Invalid product/category input, including malformed UUID in path or body | 400 |
| Product references a category that does not exist | 400 |
| Product/category not found | 404 |
| Product variant not found, or it belongs to another product | 404 |
| Duplicate product SKU or barcode | 409 |
| Duplicate category slug | 409 |
| Product/category cannot be deleted because it is in use | 409 |
| Product is not `DRAFT` and cannot be hard deleted ([ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)) | 409 |
| Status transition not allowed by the lifecycle (ADR-009) | 409 |
| Request body larger than 1 MiB | 400 |
| Unexpected internal error | 500 |

Every Catalog endpoint returns errors as a JSON object with `Content-Type: application/json`:

```json
{ "error": "invalid product input: invalid product ID format" }
```

These mappings are covered by handler tests (`internal/handler/handler_test.go`) and, for PostgreSQL constraint mapping, by repository integration tests run in CI (`internal/repository/product_repository_integration_test.go`).

## 5. Scope and Accuracy

This documentation describes the endpoints and behavior recorded as implemented and manually exercised during development. It does not specify unimplemented Inventory, Order, User, payment, or gateway APIs.

For exact request/response field names, use the DTO definitions in the Catalog Service as the source of truth and update this document whenever those DTOs change.
