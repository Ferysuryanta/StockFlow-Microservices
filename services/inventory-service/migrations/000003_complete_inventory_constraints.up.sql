
-- ============================================================
-- StockFlow: Inventory Database
-- Migration: 000003_complete_inventory_constraints
--
-- Changes:
-- 1. Add CANCELLED reservation status.
-- 2. Validate stock movement delta consistency.
-- 3. Validate stock movement metadata JSON structure.
--
-- Remediation note (2026-12-18, see ADR-008):
-- Commit 6e41251 edited 000001 in place so that it already creates
-- these three constraints. The original form of this migration used a
-- plain ADD CONSTRAINT and therefore failed on every clean install
-- ("constraint chk_movement_consistency already exists").
--
-- This migration is now idempotent: each constraint is dropped if
-- present and re-created with the definition that 000001 declares.
-- The end state is identical for both possible histories:
--   a) databases created from the original 000001 (without these
--      constraints) that applied this migration successfully;
--   b) clean installs from the current 000001.
-- Re-adding a CHECK constraint validates existing rows, so the
-- migration fails loudly (and rolls back) if a database contains rows
-- that violate the rules, instead of silently accepting them.
-- ============================================================


-- ============================================================
-- 1. RESERVATION STATUS
-- ============================================================

ALTER TABLE reservations
    DROP CONSTRAINT IF EXISTS chk_reservation_status;

ALTER TABLE reservations
    ADD CONSTRAINT chk_reservation_status
        CHECK (
            status IN (
                       'PENDING',
                       'CONFIRMED',
                       'RELEASED',
                       'EXPIRED',
                       'CANCELLED'
                )
            );


-- ============================================================
-- 2. STOCK MOVEMENT CONSISTENCY
-- ============================================================

ALTER TABLE stock_movements
    DROP CONSTRAINT IF EXISTS chk_movement_consistency;

ALTER TABLE stock_movements
    ADD CONSTRAINT chk_movement_consistency
        CHECK (
            CASE movement_type

                WHEN 'RECEIPT' THEN
                    on_hand_delta > 0
                        AND reserved_delta = 0

                WHEN 'RESERVE' THEN
                    on_hand_delta = 0
                        AND reserved_delta > 0

                WHEN 'RELEASE' THEN
                    on_hand_delta = 0
                        AND reserved_delta < 0

                WHEN 'FULFILL' THEN
                    on_hand_delta < 0
                        AND reserved_delta < 0
                        AND on_hand_delta = reserved_delta

                WHEN 'ADJUSTMENT' THEN
                    on_hand_delta <> 0
                        AND reserved_delta = 0

                ELSE FALSE

                END
            );


-- ============================================================
-- 3. STOCK MOVEMENT METADATA
-- ============================================================

ALTER TABLE stock_movements
    DROP CONSTRAINT IF EXISTS chk_movement_metadata;

ALTER TABLE stock_movements
    ADD CONSTRAINT chk_movement_metadata
        CHECK (
            jsonb_typeof(metadata) = 'object'
            );


-- ============================================================
-- END OF MIGRATION
-- ============================================================
