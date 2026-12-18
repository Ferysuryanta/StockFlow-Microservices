# StockFlow — Catalog Service API

## 1. Overview

The Catalog Service manages product categories, products, and product variants.

Local base URL:

```text
http://localhost:8081
```

API prefix:

```text
/api/v1
```

## 2. Category Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/categories` | Retrieve categories |
| GET | `/categories/{id}` | Retrieve a category |
| POST | `/categories` | Create a category |
| PUT | `/categories/{id}` | Update a category |
| DELETE | `/categories/{id}` | Delete a category |

The category API supports CRUD operations. Duplicate slug errors are mapped to conflict responses. Deleting a category referenced by products is restricted and mapped to a conflict response.

### Example — Create Category

The exact DTO fields should be verified against `internal/handler/dto` before treating this example as a final contract. The known category domain fields include name, slug, and status.

```http
POST /api/v1/categories
Content-Type: application/json
```

```json
{
  "name": "Electronics",
  "slug": "electronics"
}
```

## 3. Product Endpoints

| Method | Path | Description |
|---|---|---|
| POST | `/products` | Create product and variants |
| GET | `/products/{id}` | Retrieve product and variants |
| PUT | `/products/{id}` | Update product fields |
| DELETE | `/products/{id}` | Delete product |
| GET | `/products` | List and basic search |
| POST | `/products/search` | Advanced search |

### 3.1 Create Product

```http
POST /api/v1/products
Content-Type: application/json
```

Request shape recorded in the implementation:

```json
{
  "category_id": "10000000-0000-4000-8000-000000000002",
  "name": "Samsung Galaxy S25",
  "description": "Example product description",
  "variants": [
    {
      "sku": "SGS25-BLK-128",
      "barcode": "8991234567001",
      "attributes": {
        "color": "Black",
        "storage": "128GB"
      }
    }
  ]
}
```

Expected success status: `201 Created`.

### 3.2 Get Product by ID

```http
GET /api/v1/products/{id}
```

Returns the product and its variants.

Expected success status: `200 OK`.

### 3.3 Update Product

```http
PUT /api/v1/products/{id}
Content-Type: application/json
```

The update request DTO includes:
- `category_id`
- `name`
- `description`
- `status`

Expected success status: `200 OK`. The implementation was adjusted to return the updated product with its variants.

### 3.4 Delete Product

```http
DELETE /api/v1/products/{id}
```

Expected success status: `204 No Content`.

If the product does not exist, the handler returns `404`. If another record prevents deletion, the domain error is mapped to `409 Conflict`.

## 4. Product Response Shape

The product response contains:
- `id`
- `category_id`
- `name`
- `description`
- `status`
- `variants`
- `created_at`
- `updated_at`

Each variant response contains:
- `id`
- `product_id`
- `sku`
- `barcode`
- `attributes`
- `status`
- `created_at`
- `updated_at`

Timestamps are serialized as RFC 3339-compatible JSON strings by Go's time handling.

## 5. Validation and Error Mapping

The service validates product name, category ID, status, variants, SKU, and barcode. Path and body identifiers must be canonical UUIDs; a malformed UUID returns `400` and never reaches the database. Known errors are mapped by the handler to 400, 404, or 409 responses, always as a JSON `{"error": "..."}` body. Unexpected errors return 500 and are logged. See the error table in [API overview](api-overview.md#4-error-handling).

Change note (2026-12-18): before this date, a duplicate SKU, an unknown category, a malformed UUID and an invalid category update returned 500; category create/read errors were plain text; list and search responses returned `"attributes": null` for every variant; and advanced search echoed `limit: 0` when the request omitted it.

Refer to the DTO and service source code for the exact current validation limits and error messages.
