
-- ============================================================
-- StockFlow: Inventory Database
-- Rollback: 000002_refine_inventory_schema
-- ============================================================

-- 1. STOCK MOVEMENTS

ALTER TABLE stock_movements
    DROP CONSTRAINT chk_movement_metadata;

ALTER TABLE stock_movements
    DROP CONSTRAINT chk_movement_consistency;


-- 2. RESERVATIONS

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


-- 3. INVENTORIES: RESTORE OLD UNIQUE KEYS FIRST

ALTER TABLE inventories
    ADD CONSTRAINT uq_warehouse_product
        UNIQUE (warehouse_id, product_id);

ALTER TABLE inventories
    ADD CONSTRAINT uq_inventory_id_product
        UNIQUE (id, product_id);


-- 4. RESERVATION ITEMS

ALTER TABLE reservation_items
    DROP CONSTRAINT fk_reservation_inventory_variant;

ALTER TABLE reservation_items
    DROP CONSTRAINT uq_reservation_inventory_variant;

ALTER TABLE reservation_items
    ADD COLUMN product_id UUID;

UPDATE reservation_items ri
SET product_id = i.product_id
FROM inventories i
WHERE i.id = ri.inventory_id;

ALTER TABLE reservation_items
    ALTER COLUMN product_id SET NOT NULL;

ALTER TABLE reservation_items
    ADD CONSTRAINT fk_reservation_inventory_product
        FOREIGN KEY (inventory_id, product_id)
            REFERENCES inventories(id, product_id)
            ON DELETE RESTRICT;

ALTER TABLE reservation_items
    ADD CONSTRAINT uq_reservation_product
        UNIQUE (reservation_id, product_id);

ALTER TABLE reservation_items
    DROP COLUMN product_variant_id;


-- 5. INVENTORIES: REMOVE NEW VARIANT STRUCTURE

DROP INDEX idx_inventories_variant;

ALTER TABLE inventories
    DROP CONSTRAINT uq_inventory_warehouse_variant;

ALTER TABLE inventories
    DROP CONSTRAINT uq_inventory_id_variant;

ALTER TABLE inventories
    DROP COLUMN product_variant_id;


-- ============================================================
-- END OF ROLLBACK
-- ============================================================
