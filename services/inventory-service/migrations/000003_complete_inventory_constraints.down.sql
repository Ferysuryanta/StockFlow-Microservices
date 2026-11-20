
-- ============================================================
-- StockFlow: Inventory Database
-- Rollback: 000003_complete_inventory_constraints
-- ============================================================


-- Remove stock movement constraints.

ALTER TABLE stock_movements
    DROP CONSTRAINT chk_movement_metadata;

ALTER TABLE stock_movements
    DROP CONSTRAINT chk_movement_consistency;


-- Restore original reservation status constraint.

ALTER TABLE reservations
    DROP CONSTRAINT chk_reservation_status;

ALTER TABLE reservations
    ADD CONSTRAINT chk_reservation_status
        CHECK (
            status IN (
                       'PENDING',
                       'CONFIRMED',
                       'RELEASED',
                       'EXPIRED'
                )
            );


-- ============================================================
-- END OF ROLLBACK
-- ============================================================
