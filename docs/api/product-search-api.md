# StockFlow — Product Listing and Search API

## 1. Overview

Catalog Service exposes two search styles:

1. `GET /api/v1/products` for straightforward listing and query-parameter filtering.
2. `POST /api/v1/products/search` for structured advanced search using a JSON request body.

Both paths reuse the Catalog Service business and persistence layers rather than maintaining separate product-search business rules.

## 2. GET Product Listing and Basic Search

```http
GET /api/v1/products
```

Supported query parameters:

| Parameter | Type | Description |
|---|---|---|
| `page` | integer | Page number; default `1` |
| `limit` | integer | Page size; default `10`; service validation caps it at `100` |
| `search` | string | Searches product name, description, variant SKU, and barcode |
| `category_id` | UUID string | Filters by one category |
| `status` | string | `DRAFT`, `ACTIVE`, `DISCONTINUED` or `INACTIVE` (case-insensitive; [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)). Filters on the **product** status. |

### Examples

```http
GET /api/v1/products?page=1&limit=10
```

```http
GET /api/v1/products?search=Samsung&page=1&limit=10
```

```http
GET /api/v1/products?category_id=10000000-0000-4000-8000-000000000002&status=ACTIVE
```

### Response shape

```json
{
  "data": [
    {
      "id": "20000000-0000-4000-8000-000000000008",
      "category_id": "10000000-0000-4000-8000-000000000004",
      "name": "A5 Notebook",
      "description": "A5 notebook for writing and documentation.",
      "status": "ACTIVE",
      "variants": [],
      "created_at": "2026-11-19T17:11:54.156729Z",
      "updated_at": "2026-11-19T17:11:54.156729Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total_data": 1,
    "total_pages": 1
  }
}
```

The example values are illustrative and not guaranteed current database records.

## 3. POST Advanced Product Search

```http
POST /api/v1/products/search
Content-Type: application/json
```

The advanced search request supports the fields exercised during implementation:

| Field | Type | Description |
|---|---|---|
| `search` | string | Search text |
| `category_ids` | string array | Filter by multiple category UUIDs |
| `statuses` | string array | Filter by multiple product statuses: `DRAFT`, `ACTIVE`, `DISCONTINUED`, `INACTIVE` |
| `sort_by` | string | Sort field; must be validated/whitelisted by service |
| `sort_order` | string | Sort direction such as `ASC` or `DESC` |
| `page` | integer | Page number |
| `limit` | integer | Page size |

### Example — Search by text and categories

```json
{
  "search": "Samsung",
  "category_ids": [
    "10000000-0000-4000-8000-000000000002"
  ],
  "page": 1,
  "limit": 10
}
```

### Example — Filter by multiple statuses

```json
{
  "statuses": [
    "ACTIVE",
    "DISCONTINUED"
  ],
  "page": 1,
  "limit": 10
}
```

### Example — Search with sorting

```json
{
  "search": "NOTEBOOK",
  "sort_by": "name",
  "sort_order": "ASC",
  "page": 1,
  "limit": 10
}
```

### Response

The advanced search returns the same general list response structure:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total_data": 0,
    "total_pages": 0
  }
}
```

## 4. Search Behavior

The basic search implementation checks product name, product description, variant SKU, and barcode. Variant matching uses an `EXISTS` condition in the repository query so a product is not duplicated merely because multiple variants match.

The advanced search supports multiple category IDs and statuses, sorting, and pagination as exercised during development.

## 5. Validation

The service validates pagination, category UUID formats, allowed statuses, and sorting inputs. Invalid JSON bodies are rejected by the handler. Unknown JSON fields are disallowed by the request decoder.

Exact sort-field whitelist and all edge-case validation rules should be checked against the current `AdvancedProductSearchRequest` and normalization function before extending this contract.

## 6. Performance Notes

- `ILIKE '%term%'` is convenient for substring search but a conventional B-tree index generally does not accelerate arbitrary leading-wildcard matching.
- PostgreSQL `pg_trgm` indexes may be evaluated if search volume and query profiling justify them.
- Category/status indexes should be reviewed against actual query plans.
- Use `EXPLAIN (ANALYZE, BUFFERS)` with representative data before making performance claims.
