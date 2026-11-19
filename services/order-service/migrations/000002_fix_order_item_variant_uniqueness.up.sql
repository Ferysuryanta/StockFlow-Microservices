
-- StockFlow: Fix Order Item Variant Uniqueness
-- PostgreSQL 15+

ALTER TABLE order_items
    DROP CONSTRAINT IF EXISTS uq_order_item_product;

CREATE UNIQUE INDEX uq_order_item_product
    ON order_items (
                    order_id,
                    product_id,
                    product_variant_id
        )
    NULLS NOT DISTINCT;
