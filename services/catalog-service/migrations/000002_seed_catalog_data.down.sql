
-- =====================================================
-- StockFlow: Catalog Seed Data Rollback
-- Migration: 000002_seed_catalog_data
-- =====================================================

-- Delete variants first because of foreign key dependency
DELETE FROM product_variants
WHERE id BETWEEN
          '30000000-0000-4000-8000-000000000001'::uuid
          AND
          '30000000-0000-4000-8000-000000000020'::uuid;

-- Delete products
DELETE FROM products
WHERE id BETWEEN
          '20000000-0000-4000-8000-000000000001'::uuid
          AND
          '20000000-0000-4000-8000-000000000010'::uuid;

-- Delete categories
DELETE FROM categories
WHERE id BETWEEN
          '10000000-0000-4000-8000-000000000001'::uuid
          AND
          '10000000-0000-4000-8000-000000000005'::uuid;
