
-- Rollback: Restore default NULL uniqueness behavior

DROP INDEX IF EXISTS uq_order_item_product;

ALTER TABLE order_items
    ADD CONSTRAINT uq_order_item_product
        UNIQUE (
                order_id,
                product_id,
                product_variant_id
            );
