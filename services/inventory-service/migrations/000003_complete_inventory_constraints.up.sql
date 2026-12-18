-- ============================================================
-- StockFlow: Inventory Database
-- Migration: 000003_complete_inventory_constraints
--
-- DOCUMENTED NO-OP (verification only). See ADR-008.
--
-- Original intent (commit 6e41251):
--   1. Add CANCELLED to chk_reservation_status.
--   2. Add chk_movement_consistency to stock_movements.
--   3. Add chk_movement_metadata to stock_movements.
--
-- In the same commit, 000001_create_inventory_schema was edited in place
-- to declare all three constraints itself. The original 000003 therefore
-- failed on every clean install:
--   ERROR: constraint "chk_movement_consistency" for relation
--          "stock_movements" already exists
--
-- Verified on 2026-12-18: the schema produced by the current 000001 is
-- identical (pg_dump --schema-only, normalized) to the schema produced by
-- the current 000001 without these constraints plus the original 000003.
-- Every intended effect of this migration is already in the baseline.
--
-- This migration makes NO schema change (no DDL, no DROP). It only
-- asserts that the baseline constraints exist, so a database that reached
-- version 2 through the original, pre-6e41251 history cannot silently
-- advance to version 3+ without them. If the assertion fails, the
-- transaction rolls back and golang-migrate marks version 3 dirty; follow
-- the inspection procedure in ADR-008 instead of forcing past it.
--
-- Migration numbering and file names are preserved intentionally.
-- ============================================================

DO $$
DECLARE
    missing text[] := ARRAY[]::text[];
BEGIN
    IF NOT EXISTS (
        SELECT 1
          FROM pg_constraint
         WHERE conrelid = 'reservations'::regclass
           AND conname = 'chk_reservation_status'
           AND contype = 'c'
           AND pg_get_constraintdef(oid) LIKE '%CANCELLED%'
    ) THEN
        missing := array_append(missing, 'reservations.chk_reservation_status (with CANCELLED)'::text);
    END IF;

    IF NOT EXISTS (
        SELECT 1
          FROM pg_constraint
         WHERE conrelid = 'stock_movements'::regclass
           AND conname = 'chk_movement_consistency'
           AND contype = 'c'
    ) THEN
        missing := array_append(missing, 'stock_movements.chk_movement_consistency'::text);
    END IF;

    IF NOT EXISTS (
        SELECT 1
          FROM pg_constraint
         WHERE conrelid = 'stock_movements'::regclass
           AND conname = 'chk_movement_metadata'
           AND contype = 'c'
    ) THEN
        missing := array_append(missing, 'stock_movements.chk_movement_metadata'::text);
    END IF;

    IF cardinality(missing) > 0 THEN
        RAISE EXCEPTION
            'Inventory schema does not match the 000001 baseline; missing: %. '
            'This database has a diverged migration history. Do not force the '
            'version; inspect it using the procedure in ADR-008.',
            array_to_string(missing, ', ');
    END IF;
END
$$;
