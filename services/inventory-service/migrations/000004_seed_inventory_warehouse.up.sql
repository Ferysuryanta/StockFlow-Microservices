-- ============================================================
-- StockFlow: Inventory Database
-- Migration: 000004_seed_inventory_warehouse
-- ============================================================

INSERT INTO warehouses (
    id,
    code,
    name,
    status,
    created_at,
    updated_at
)
VALUES (
           '40000000-0000-4000-8000-000000000001',
           'WH-BOGOR-001',
           'StockFlow Main Warehouse',
           'ACTIVE',
           NOW(),
           NOW()
       );
