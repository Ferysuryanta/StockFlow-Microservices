-- =====================================================
-- StockFlow: Catalog Database
-- Rollback: 000003_product_lifecycle_status
--
-- Restores the ACTIVE/INACTIVE constraints and the ACTIVE default.
--
-- This rollback never rewrites data. If any product or variant is DRAFT or
-- DISCONTINUED, it stops with an explicit error and changes nothing; the
-- operator must decide what those rows should become before rolling back.
-- =====================================================

DO $$
DECLARE
    product_rows bigint;
    variant_rows bigint;
BEGIN
    SELECT count(*) INTO product_rows
    FROM products
    WHERE status NOT IN ('ACTIVE', 'INACTIVE');

    SELECT count(*) INTO variant_rows
    FROM product_variants
    WHERE status NOT IN ('ACTIVE', 'INACTIVE');

    IF product_rows > 0 OR variant_rows > 0 THEN
        RAISE EXCEPTION
            'Cannot roll back 000003_product_lifecycle_status: % product(s) and % variant(s) are DRAFT or DISCONTINUED. Resolve them first (see ADR-009); no data was changed.',
            product_rows, variant_rows;
    END IF;
END
$$;

ALTER TABLE product_variants
    DROP CONSTRAINT chk_variant_status,
    ADD CONSTRAINT chk_variant_status
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    ALTER COLUMN status SET DEFAULT 'ACTIVE';

ALTER TABLE products
    DROP CONSTRAINT chk_product_status,
    ADD CONSTRAINT chk_product_status
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    ALTER COLUMN status SET DEFAULT 'ACTIVE';
