
-- ============================================================
-- StockFlow: Inventory Database
-- Rollback: 000001_create_inventory_schema
-- ============================================================

-- Drop child tables before parent tables
-- to respect foreign key dependencies.

DROP TABLE IF EXISTS stock_movements;

DROP TABLE IF EXISTS reservation_items;

DROP TABLE IF EXISTS reservations;

DROP TABLE IF EXISTS inventories;

DROP TABLE IF EXISTS warehouses;


-- ============================================================
-- END OF INVENTORY SCHEMA ROLLBACK
-- ============================================================
