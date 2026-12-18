-- =====================================================
-- StockFlow: Catalog Database
-- Migration: 000003_product_lifecycle_status
--
-- Product lifecycle (ADR-009):
--   * products and product_variants accept DRAFT, ACTIVE, DISCONTINUED and
--     INACTIVE;
--   * new rows default to DRAFT.
--
-- Existing rows keep their current status (the seed data stays ACTIVE).
-- No data is rewritten: only CHECK constraints and column defaults change.
-- Categories keep ACTIVE/INACTIVE; ADR-009 does not cover them.
-- =====================================================

ALTER TABLE products
    DROP CONSTRAINT chk_product_status,
    ADD CONSTRAINT chk_product_status
        CHECK (status IN ('DRAFT', 'ACTIVE', 'DISCONTINUED', 'INACTIVE')),
    ALTER COLUMN status SET DEFAULT 'DRAFT';

ALTER TABLE product_variants
    DROP CONSTRAINT chk_variant_status,
    ADD CONSTRAINT chk_variant_status
        CHECK (status IN ('DRAFT', 'ACTIVE', 'DISCONTINUED', 'INACTIVE')),
    ALTER COLUMN status SET DEFAULT 'DRAFT';
