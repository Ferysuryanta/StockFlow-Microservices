
-- =====================================================
-- StockFlow: Catalog Database
-- Migration: 000001_create_catalog_schema
-- =====================================================

-- 1. CATEGORIES
CREATE TABLE categories (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                            name VARCHAR(100) NOT NULL,
                            slug VARCHAR(120) NOT NULL UNIQUE,

                            status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',

                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            CONSTRAINT chk_category_status
                                CHECK (status IN ('ACTIVE', 'INACTIVE')),

                            CONSTRAINT chk_category_name
                                CHECK (LENGTH(TRIM(name)) > 0)
);

-- 2. PRODUCTS
CREATE TABLE products (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                          category_id UUID NOT NULL
                              REFERENCES categories(id) ON DELETE RESTRICT,

                          name VARCHAR(200) NOT NULL,
                          description TEXT,

                          status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',

                          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                          updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                          CONSTRAINT chk_product_status
                              CHECK (status IN ('ACTIVE', 'INACTIVE')),

                          CONSTRAINT chk_product_name
                              CHECK (LENGTH(TRIM(name)) > 0)
);

-- 3. PRODUCT VARIANTS
CREATE TABLE product_variants (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                  product_id UUID NOT NULL
                                      REFERENCES products(id) ON DELETE RESTRICT,

                                  sku VARCHAR(100) NOT NULL UNIQUE,
                                  barcode VARCHAR(100) UNIQUE,

                                  attributes JSONB NOT NULL DEFAULT '{}'::jsonb,

                                  status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',

                                  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                                  CONSTRAINT chk_variant_status
                                      CHECK (status IN ('ACTIVE', 'INACTIVE')),

                                  CONSTRAINT chk_variant_sku
                                      CHECK (LENGTH(TRIM(sku)) > 0)
);

-- =====================================================
-- INDEXES
-- =====================================================

CREATE INDEX idx_products_category
    ON products(category_id);

CREATE INDEX idx_products_status
    ON products(status);

CREATE INDEX idx_product_variants_product
    ON product_variants(product_id);

CREATE INDEX idx_product_variants_status
    ON product_variants(status);
