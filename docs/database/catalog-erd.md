# StockFlow — Catalog Entity Relationship Diagram

## 1. ERD

The diagram below reflects the three business tables inspected in `catalog_db`. `schema_migrations` is a migration metadata table and is not part of the Catalog business entity relationship.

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

## 2. Relationship Rules

| Parent | Child | Relationship | Delete behavior |
|---|---|---|---|
| `categories` | `products` | One-to-many | `ON DELETE RESTRICT` |
| `products` | `product_variants` | One-to-many | `ON DELETE RESTRICT` |

## 3. Interpretation

- A category can contain multiple products.
- A product belongs to one category through `category_id`.
- A product can have multiple variants.
- Each variant belongs to one product through `product_id`.
- Category or product deletion is restricted while dependent rows exist.

## 4. Accuracy Note

The ERD is based on the PostgreSQL schema output provided during the database audit. Update it whenever migrations change the actual schema.
