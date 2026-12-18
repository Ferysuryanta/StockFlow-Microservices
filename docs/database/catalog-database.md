# StockFlow — Catalog Database Schema

## 1. Overview

This document records the Catalog schema inspected in PostgreSQL `catalog_db` using `\dt`, `\d products`, `\d categories`, and the previously inspected `\d product_variants`.

Schema: `public`

Verified tables:
- `categories`
- `products`
- `product_variants`
- `schema_migrations`

## 2. `categories`

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | No | `gen_random_uuid()` |
| `name` | `varchar(100)` | No | — |
| `slug` | `varchar(120)` | No | — |
| `status` | `varchar(20)` | No | `'ACTIVE'` |
| `created_at` | `timestamp with time zone` | No | `now()` |
| `updated_at` | `timestamp with time zone` | No | `now()` |

Indexes and constraints observed:
- Primary key: `categories_pkey` on `id`.
- Unique constraint/index: `categories_slug_key` on `slug`.
- CHECK `chk_category_name`: trimmed name must not be empty.
- CHECK `chk_category_status`: status must be `ACTIVE` or `INACTIVE`.
- Referenced by `products.category_id` with `ON DELETE RESTRICT`.

## 3. `products`

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | No | `gen_random_uuid()` |
| `category_id` | `uuid` | No | — |
| `name` | `varchar(200)` | No | — |
| `description` | `text` | Yes | — |
| `status` | `varchar(20)` | No | `'DRAFT'` (since migration 000003; was `'ACTIVE'`) |
| `created_at` | `timestamp with time zone` | No | `now()` |
| `updated_at` | `timestamp with time zone` | No | `now()` |

Indexes and constraints observed:
- Primary key: `products_pkey` on `id`.
- Index: `idx_products_category` on `category_id`.
- Index: `idx_products_status` on `status`.
- CHECK `chk_product_name`: trimmed name must not be empty.
- CHECK `chk_product_status`: status must be `DRAFT`, `ACTIVE`, `DISCONTINUED` or `INACTIVE` (migration 000003, [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)).
- Foreign key `products_category_id_fkey`: `category_id` references `categories(id)` with `ON DELETE RESTRICT`.

## 4. `product_variants`

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | No | `gen_random_uuid()` |
| `product_id` | `uuid` | No | — |
| `sku` | `varchar(100)` | No | — |
| `barcode` | `varchar(100)` | Yes | — |
| `attributes` | `jsonb` | No | `'{}'::jsonb` |
| `status` | `varchar(20)` | No | `'DRAFT'` (since migration 000003; was `'ACTIVE'`) |
| `created_at` | `timestamp with time zone` | No | `now()` |
| `updated_at` | `timestamp with time zone` | No | `now()` |

Indexes and constraints observed:
- Primary key: `product_variants_pkey` on `id`.
- Index: `idx_product_variants_product` on `product_id`.
- Index: `idx_product_variants_status` on `status`.
- Unique constraint/index: `product_variants_barcode_key` on `barcode`.
- Unique constraint/index: `product_variants_sku_key` on `sku`.
- CHECK `chk_variant_sku`: trimmed SKU must not be empty.
- CHECK `chk_variant_status`: status must be `DRAFT`, `ACTIVE`, `DISCONTINUED` or `INACTIVE` (migration 000003).
- Foreign key `product_variants_product_id_fkey`: `product_id` references `products(id)` with `ON DELETE RESTRICT`.

## 5. `schema_migrations`

The table exists in `public`. Its column definitions were not included in the screenshots used for this document, so they are intentionally not guessed. Inspect it with:

```sql
\d schema_migrations
```

## 6. Relationships

- One category can be associated with many products.
- Each product references one category.
- One product can have many variants.
- Each variant references one product.
- The observed foreign keys use `ON DELETE RESTRICT`.

## 7. Notes and Follow-up Audit

- The schema inspection showed `barcode` as NOT NULL in `product_variants`; the application behavior should remain consistent with this constraint.
- The schema inspection showed `description` nullable in `products`.
- `attributes` is JSONB and defaults to an empty JSON object in the database.
- Verify whether the application normalizes nullable values consistently in API responses.
- Capture `\d schema_migrations` and full index definitions if a complete migration audit is required.

## Change note (2026-12-18)

Migration `000003_product_lifecycle_status` widened both status CHECKs and changed both defaults to `DRAFT` ([ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)); existing rows kept their status. The same review corrected three statements above against the live schema: `barcode` is nullable, and the indexes are named `idx_products_category` and `idx_product_variants_product`. Categories keep `ACTIVE`/`INACTIVE`.
