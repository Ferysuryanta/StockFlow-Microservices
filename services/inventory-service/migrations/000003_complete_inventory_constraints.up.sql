
-- ============================================================
-- StockFlow: Inventory Database
-- Migration: 000003_complete_inventory_constraints
--
-- Changes:
-- 1. Add CANCELLED reservation status.
-- 2. Validate stock movement delta consistency.
-- 3. Validate stock movement metadata JSON structure.
-- ============================================================


-- ============================================================
-- 1. RESERVATION STATUS
-- ============================================================

ALTER TABLE reservations
    DROP CONSTRAINT chk_reservation_status;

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
    ADD CONSTRAINT chk_movement_metadata
        CHECK (
            jsonb_typeof(metadata) = 'object'
            );


-- ============================================================
-- END OF MIGRATION
-- ============================================================
