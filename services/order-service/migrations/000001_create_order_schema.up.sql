
-- =====================================================
-- StockFlow: Order Database
-- Migration: 000001_create_order_schema
-- =====================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =====================================================
-- ORDERS
-- =====================================================

CREATE TABLE orders (
                        id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                        order_number VARCHAR(50) NOT NULL UNIQUE,

                        customer_id UUID NOT NULL,

                        status VARCHAR(20) NOT NULL DEFAULT 'PENDING',

                        currency CHAR(3) NOT NULL DEFAULT 'IDR',

                        subtotal_amount NUMERIC(19,2) NOT NULL DEFAULT 0,
                        total_amount NUMERIC(19,2) NOT NULL DEFAULT 0,

                        idempotency_key VARCHAR(150) NOT NULL UNIQUE,

                        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                        CONSTRAINT chk_order_status
                            CHECK (
                                status IN (
                                           'PENDING',
                                           'CONFIRMED',
                                           'PROCESSING',
                                           'COMPLETED',
                                           'CANCELLED',
                                           'FAILED'
                                    )
                                ),

                        CONSTRAINT chk_order_amount
                            CHECK (
                                subtotal_amount >= 0
                                    AND total_amount >= 0
                                )
);

-- =====================================================
-- ORDER ITEMS
-- =====================================================

CREATE TABLE order_items (
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                             order_id UUID NOT NULL,

                             product_id UUID NOT NULL,
                             product_variant_id UUID,

                             sku VARCHAR(100) NOT NULL,
                             product_name VARCHAR(255) NOT NULL,

                             quantity BIGINT NOT NULL,

                             unit_price NUMERIC(19,2) NOT NULL,
                             subtotal_amount NUMERIC(19,2) NOT NULL,

                             created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                             CONSTRAINT fk_order_items_order
                                 FOREIGN KEY (order_id)
                                     REFERENCES orders(id)
                                     ON DELETE RESTRICT,

                             CONSTRAINT chk_order_item_quantity
                                 CHECK (quantity > 0),

                             CONSTRAINT chk_order_item_price
                                 CHECK (
                                     unit_price >= 0
                                         AND subtotal_amount >= 0
                                     ),

                             CONSTRAINT uq_order_item_product
                                 UNIQUE (order_id, product_id, product_variant_id)
);

-- =====================================================
-- INDEXES
-- =====================================================

CREATE INDEX idx_orders_customer_created
    ON orders(customer_id, created_at DESC);

CREATE INDEX idx_orders_status_created
    ON orders(status, created_at DESC);

CREATE INDEX idx_order_items_order
    ON order_items(order_id);

CREATE INDEX idx_order_items_product
    ON order_items(product_id);
