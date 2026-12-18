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
| DELETE | `/products/{id}` | Delete product (DRAFT only) |
| PATCH | `/products/{id}/status` | Change product lifecycle status |
| PATCH | `/products/{id}/variants/{variantId}/status` | Change variant lifecycle status |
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

Expected success status: `201 Created`. The product and its variants are created as **`DRAFT`** ([ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)) and must be released with `PATCH /products/{id}/status` before other services may use them.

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
- `status` (optional)

The update changes the descriptive fields only. The lifecycle status is changed with `PATCH /products/{id}/status`. `status` may be omitted, or repeated with the product's current value, for example after a GET. A *different* value returns `400`.

Expected success status: `200 OK`, with the updated product and its variants.

### 3.4 Delete Product

```http
DELETE /api/v1/products/{id}
```

Expected success status: `204 No Content`.

Only a **`DRAFT`** product can be deleted. Any other status returns `409 Conflict`, because a released product may be referenced by other services, which keep their own databases. A released product is retired with a status change instead. If the product does not exist, the handler returns `404`.

### 3.5 Product Lifecycle

Statuses for products and variants: `DRAFT`, `ACTIVE`, `DISCONTINUED` and `INACTIVE`. See [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md) for what each status allows.

```http
PATCH /api/v1/products/{id}/status
PATCH /api/v1/products/{id}/variants/{variantId}/status
Content-Type: application/json
```

```json
{ "status": "ACTIVE" }
```

Both endpoints return `200 OK` with the full product and its variants.

| From \ To | DRAFT | ACTIVE | DISCONTINUED | INACTIVE |
|---|---|---|---|---|
| DRAFT | no-op | ✅ | 409 | 409 |
| ACTIVE | 409 | no-op | ✅ | ✅ |
| DISCONTINUED | 409 | ✅ | no-op | ✅ |
| INACTIVE | 409 | ✅ | ✅ | no-op |

Rules:
- Activating a `DRAFT` product also activates its `DRAFT` variants.
- A variant of a `DRAFT` product cannot change status on its own.
- A variant can become `ACTIVE` only while its product is `ACTIVE`.
- Status values are case-insensitive. An unknown value returns `400`.
- A variant that does not belong to the product returns `404`.
- Repeating the current status is a no-op and returns `200`, so clients can safely retry.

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

Change note (2026-12-18, M1 / ADR-009): new products start as `DRAFT` instead of `ACTIVE`; `DELETE` is refused with `409` unless the product is `DRAFT`; `PUT` no longer changes the status; status filters accept the four lifecycle statuses. Request bodies are limited to 1 MiB. Variants of a product are returned ordered by creation time, then SKU.

Change note (2026-12-18, earlier): before this date, a duplicate SKU, an unknown category, a malformed UUID and an invalid category update returned 500; category create/read errors were plain text; list and search responses returned `"attributes": null` for every variant; and advanced search echoed `limit: 0` when the request omitted it.

Refer to the DTO and service source code for the exact current validation limits and error messages.

## 6. Planned (M3a, not implemented)

`GET /api/v1/variants/{id}` returns one variant with:
- `product_id`, `sku` and `base_uom`;
- the variant status, the product status and the effective status (ADR-009).

Inventory calls this endpoint before every stock posting ([ADR-006](../architecture/adr/ADR-006-inventory-ledger-and-balance.md) decision f). Variants also gain a `base_uom` attribute (UN/ECE Recommendation 20 code, default `H87`), added by Catalog migration `000004` in the [migration plan](../database/inventory-m3-migration-plan.md).
