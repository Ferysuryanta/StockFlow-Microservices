
-- ============================================================
-- StockFlow: Inventory Database
-- Migration: 000001_create_inventory_schema
-- PostgreSQL 18
--
-- Architecture:
-- - Database per Service
-- - Single Warehouse (Phase 1)
-- - Product Variant Based Inventory
-- - Reservation Lifecycle
-- - Stock Movement Ledger
-- - Idempotent Operations
-- ============================================================


-- ============================================================
-- 1. WAREHOUSES
-- ============================================================

CREATE TABLE warehouses (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                            code VARCHAR(50) NOT NULL UNIQUE,
                            name VARCHAR(150) NOT NULL,

                            status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',

                            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            CONSTRAINT chk_warehouse_status
                                CHECK (status IN ('ACTIVE', 'INACTIVE')),

                            CONSTRAINT chk_warehouse_code
                                CHECK (LENGTH(TRIM(code)) > 0),

                            CONSTRAINT chk_warehouse_name
                                CHECK (LENGTH(TRIM(name)) > 0)
);


-- ============================================================
-- 2. INVENTORIES
-- ============================================================

CREATE TABLE inventories (
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                             warehouse_id UUID NOT NULL
                                 REFERENCES warehouses(id)
                                     ON DELETE RESTRICT,

    -- Logical references to Catalog Service.
    -- No cross-database foreign keys.
                             product_id UUID NOT NULL,
                             product_variant_id UUID NOT NULL,

                             quantity_on_hand BIGINT NOT NULL DEFAULT 0,
                             quantity_reserved BIGINT NOT NULL DEFAULT 0,

                             quantity_available BIGINT
                                 GENERATED ALWAYS AS (
                                     quantity_on_hand - quantity_reserved
                                     ) STORED,

                             created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- One inventory record per warehouse and variant.
                             CONSTRAINT uq_inventory_warehouse_variant
                                 UNIQUE (warehouse_id, product_variant_id),

    -- Supports composite references when needed.
                             CONSTRAINT uq_inventory_id_variant
                                 UNIQUE (id, product_variant_id),

                             CONSTRAINT chk_inventory_on_hand
                                 CHECK (quantity_on_hand >= 0),

                             CONSTRAINT chk_inventory_reserved
                                 CHECK (quantity_reserved >= 0),

                             CONSTRAINT chk_inventory_available
                                 CHECK (quantity_reserved <= quantity_on_hand)
);


-- ============================================================
-- 3. RESERVATIONS
-- ============================================================

CREATE TABLE reservations (
                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- One reservation lifecycle per order.
                              order_id UUID NOT NULL UNIQUE,

                              idempotency_key VARCHAR(150) UNIQUE,

                              status VARCHAR(20) NOT NULL DEFAULT 'PENDING',

    -- Business rule: 15-minute expiration.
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
                                                 'EXPIRED',
                                                 'CANCELLED'
                                          )
                                      ),

                              CONSTRAINT chk_reservation_expiration
                                  CHECK (expires_at > created_at)
);


-- ============================================================
-- 4. RESERVATION ITEMS
-- ============================================================

CREATE TABLE reservation_items (
                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                   reservation_id UUID NOT NULL
                                       REFERENCES reservations(id)
                                           ON DELETE RESTRICT,

                                   inventory_id UUID NOT NULL,

                                   quantity BIGINT NOT NULL,

                                   created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                                   CONSTRAINT fk_reservation_inventory
                                       FOREIGN KEY (inventory_id)
                                           REFERENCES inventories(id)
                                           ON DELETE RESTRICT,

    -- Prevent duplicate inventory entries within one reservation.
                                   CONSTRAINT uq_reservation_inventory
                                       UNIQUE (reservation_id, inventory_id),

                                   CONSTRAINT chk_reservation_item_quantity
                                       CHECK (quantity > 0)
);


-- ============================================================
-- 5. STOCK MOVEMENTS
-- ============================================================

CREATE TABLE stock_movements (
                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                                 inventory_id UUID NOT NULL
                                     REFERENCES inventories(id)
                                         ON DELETE RESTRICT,

                                 reservation_id UUID
                                     REFERENCES reservations(id)
                                         ON DELETE RESTRICT,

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
                                         ),

    -- Validate movement direction and quantity consistency.
                                 CONSTRAINT chk_movement_consistency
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
                                         ),

                                 CONSTRAINT chk_movement_metadata
                                     CHECK (jsonb_typeof(metadata) = 'object')
);


-- ============================================================
-- 6. INDEXES
-- ============================================================

-- Inventory indexes
CREATE INDEX idx_inventories_product
    ON inventories(product_id);

CREATE INDEX idx_inventories_variant
    ON inventories(product_variant_id);

CREATE INDEX idx_inventories_warehouse
    ON inventories(warehouse_id);


-- Reservation indexes
CREATE INDEX idx_reservations_order
    ON reservations(order_id);

CREATE INDEX idx_reservations_expiration
    ON reservations(expires_at)
    WHERE status = 'PENDING';


-- Reservation item indexes
CREATE INDEX idx_reservation_items_reservation
    ON reservation_items(reservation_id);


-- Stock movement indexes
CREATE INDEX idx_stock_movements_inventory_created
    ON stock_movements(inventory_id, created_at DESC);

CREATE INDEX idx_stock_movements_reservation
    ON stock_movements(reservation_id)
    WHERE reservation_id IS NOT NULL;


-- ============================================================
-- END OF INVENTORY SCHEMA
-- ============================================================
