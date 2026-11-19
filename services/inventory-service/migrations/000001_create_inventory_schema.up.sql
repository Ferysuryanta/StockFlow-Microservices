
-- =====================================================
-- StockFlow: Inventory Database
-- Migration: 000001_create_inventory_schema
-- =====================================================

-- 1. WAREHOUSES
CREATE TABLE warehouses (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                            code VARCHAR(50) NOT NULL UNIQUE,
                            name VARCHAR(150) NOT NULL,
                            status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            CONSTRAINT chk_warehouse_status
                                CHECK (status IN ('ACTIVE', 'INACTIVE'))
);

-- 2. INVENTORIES
CREATE TABLE inventories (
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                             warehouse_id UUID NOT NULL
                                 REFERENCES warehouses(id) ON DELETE RESTRICT,

                             product_id UUID NOT NULL,

                             quantity_on_hand BIGINT NOT NULL DEFAULT 0,
                             quantity_reserved BIGINT NOT NULL DEFAULT 0,

                             quantity_available BIGINT
                                 GENERATED ALWAYS AS (
                                     quantity_on_hand - quantity_reserved
                                     ) STORED,

                             created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                             CONSTRAINT uq_inventory_warehouse_product
                                 UNIQUE (warehouse_id, product_id),

                             CONSTRAINT uq_inventory_id_product
                                 UNIQUE (id, product_id),

                             CONSTRAINT chk_inventory_on_hand
                                 CHECK (quantity_on_hand >= 0),

                             CONSTRAINT chk_inventory_reserved
                                 CHECK (quantity_reserved >= 0),

                             CONSTRAINT chk_inventory_available
                                 CHECK (quantity_reserved <= quantity_on_hand)
);

-- 3. RESERVATIONS
CREATE TABLE reservations (
                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                              order_id UUID NOT NULL UNIQUE,

                              warehouse_id UUID NOT NULL
                                  REFERENCES warehouses(id) ON DELETE RESTRICT,

                              idempotency_key VARCHAR(150) UNIQUE,

                              status VARCHAR(20) NOT NULL DEFAULT 'PENDING',

                              expires_at TIMESTAMPTZ NOT NULL,

                              confirmed_at TIMESTAMPTZ,
                              released_at TIMESTAMPTZ,

                              created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                              updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                              CONSTRAINT chk_reservation_status
                                  CHECK (
                                      status IN (
                                                 'PENDING',
                                                 'CONFIRMED',
                                                 'RELEASED',
                                                 'EXPIRED'
                                          )
                                      ),

                              CONSTRAINT chk_reservation_expiration
                                  CHECK (expires_at > created_at)
);

-- 4. RESERVATION ITEMS
CREATE TABLE reservation_items (
                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                   reservation_id UUID NOT NULL
                                       REFERENCES reservations(id) ON DELETE RESTRICT,

                                   inventory_id UUID NOT NULL,

                                   product_id UUID NOT NULL,

                                   quantity BIGINT NOT NULL,

                                   created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                                   CONSTRAINT fk_reservation_inventory_product
                                       FOREIGN KEY (inventory_id, product_id)
                                           REFERENCES inventories(id, product_id)
                                           ON DELETE RESTRICT,

                                   CONSTRAINT uq_reservation_product
                                       UNIQUE (reservation_id, product_id),

                                   CONSTRAINT chk_reservation_item_quantity
                                       CHECK (quantity > 0)
);

-- 5. STOCK MOVEMENTS
CREATE TABLE stock_movements (
                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                 inventory_id UUID NOT NULL
                                     REFERENCES inventories(id) ON DELETE RESTRICT,

                                 reservation_id UUID
                                     REFERENCES reservations(id) ON DELETE RESTRICT,

                                 reference_id UUID,

                                 movement_type VARCHAR(20) NOT NULL,

                                 on_hand_delta BIGINT NOT NULL DEFAULT 0,

                                 reserved_delta BIGINT NOT NULL DEFAULT 0,

                                 idempotency_key VARCHAR(150) UNIQUE,

                                 metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

                                 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                                 CONSTRAINT chk_movement_type
                                     CHECK (
                                         movement_type IN (
                                                           'RECEIPT',
                                                           'RESERVE',
                                                           'RELEASE',
                                                           'FULFILL',
                                                           'ADJUSTMENT'
                                             )
                                         ),

                                 CONSTRAINT chk_movement_delta
                                     CHECK (
                                         on_hand_delta <> 0
                                             OR reserved_delta <> 0
                                         )
);

-- =====================================================
-- INDEXES
-- =====================================================

CREATE INDEX idx_inventories_product
    ON inventories(product_id);

CREATE INDEX idx_inventories_warehouse
    ON inventories(warehouse_id);

CREATE INDEX idx_reservations_order
    ON reservations(order_id);

CREATE INDEX idx_reservations_expiration
    ON reservations(expires_at)
    WHERE status = 'PENDING';

CREATE INDEX idx_reservation_items_reservation
    ON reservation_items(reservation_id);

CREATE INDEX idx_stock_movements_inventory_created
    ON stock_movements(inventory_id, created_at DESC);

CREATE INDEX idx_stock_movements_reservation
    ON stock_movements(reservation_id)
    WHERE reservation_id IS NOT NULL;
