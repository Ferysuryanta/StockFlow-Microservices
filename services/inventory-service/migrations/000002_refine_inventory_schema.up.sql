
-- ============================================================
-- 1. INVENTORIES
-- ============================================================

ALTER TABLE inventories
    ADD COLUMN product_variant_id UUID NOT NULL;

ALTER TABLE inventories
    DROP CONSTRAINT uq_inventory_warehouse_product;

ALTER TABLE inventories
    ADD CONSTRAINT uq_inventory_warehouse_variant
        UNIQUE (warehouse_id, product_variant_id);

CREATE INDEX idx_inventories_variant
    ON inventories(product_variant_id);


-- ============================================================
-- 2. RESERVATION ITEMS
-- ============================================================

-- Drop dependent FK before dropping referenced unique key.
ALTER TABLE reservation_items
    DROP CONSTRAINT fk_reservation_inventory_product;

ALTER TABLE reservation_items
    DROP CONSTRAINT uq_reservation_product;

ALTER TABLE reservation_items
    DROP COLUMN product_id;

ALTER TABLE reservation_items
    ADD COLUMN product_variant_id UUID NOT NULL;


-- ============================================================
-- 3. INVENTORY VARIANT COMPOSITE KEY
-- ============================================================

ALTER TABLE inventories
    DROP CONSTRAINT uq_inventory_id_product;

ALTER TABLE inventories
    ADD CONSTRAINT uq_inventory_id_variant
        UNIQUE (id, product_variant_id);


-- ============================================================
-- 4. RESERVATION ITEM VARIANT RELATIONSHIP
-- ============================================================

ALTER TABLE reservation_items
    ADD CONSTRAINT fk_reservation_inventory_variant
        FOREIGN KEY (inventory_id, product_variant_id)
            REFERENCES inventories(id, product_variant_id)
            ON DELETE RESTRICT;

ALTER TABLE reservation_items
    ADD CONSTRAINT uq_reservation_inventory_variant
        UNIQUE (reservation_id, product_variant_id);
