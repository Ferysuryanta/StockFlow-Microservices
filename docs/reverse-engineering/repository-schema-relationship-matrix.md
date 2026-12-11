# Repository Schema Relationship Matrix

**Status:** Static inspection only; no migration was executed. The Inventory migration sequence is internally inconsistent, so its final effective schema cannot be stated as verified.  
**Purpose:** Separate physical repository constraints from logical relationships suggested by the source PDFs.

## 1. Catalog database

Source: `services/catalog-service/migrations/000001_create_catalog_schema.up.sql`

| Parent | Child | Key relationship | Enforcement |
|---|---|---|---|
| categories | products | products.category_id → categories.id | PostgreSQL FK, ON DELETE RESTRICT |
| products | product_variants | product_variants.product_id → products.id | PostgreSQL FK, ON DELETE RESTRICT |

Primary keys:
- categories.id
- products.id
- product_variants.id

Other uniqueness constraints:
- categories.slug
- product_variants.sku
- product_variants.barcode (nullable)

## 2. Inventory database

Sources: `services/inventory-service/migrations/000001_create_inventory_schema.up.sql`, `000002_refine_inventory_schema.up.sql`, and seed migration 000005. **Important:** 000001 and 000002 conflict; this section records declarations, not a successfully applied final schema.

| Parent | Child | Key relationship | Enforcement |
|---|---|---|---|
| warehouses | inventories | inventories.warehouse_id → warehouses.id | PostgreSQL FK, ON DELETE RESTRICT |
| reservations | reservation_items | reservation_items.reservation_id → reservations.id | PostgreSQL FK, ON DELETE RESTRICT |
| inventories | reservation_items | reservation_items.inventory_id → inventories.id | PostgreSQL FK, ON DELETE RESTRICT |
| inventories | stock_movements | stock_movements.inventory_id → inventories.id | PostgreSQL FK, ON DELETE RESTRICT |
| reservations | stock_movements | stock_movements.reservation_id → reservations.id | PostgreSQL FK, ON DELETE RESTRICT; nullable |

Logical cross-service references, not PostgreSQL FKs:
- inventories.product_id and inventories.product_variant_id refer to Catalog identifiers.
- reservations.order_id refers to an Order identifier.
- stock_movements.reference_id is a generic external reference and has no declared FK in the inspected migration.

Constraints visible in the inspected migration:
- one inventory balance per (warehouse_id, product_variant_id);
- quantity_on_hand and quantity_reserved are nonnegative;
- reserved quantity cannot exceed on-hand quantity;
- quantity_available is generated as on-hand minus reserved;
- reservation.order_id is unique;
- reservation and stock movement idempotency keys are unique when supplied;
- movement type/delta consistency is enforced by a CHECK expression;
- stock movement metadata must be a JSON object.

## 3. Order database

Source: `services/order-service/migrations/000001_create_order_schema.up.sql`

| Parent | Child | Key relationship | Enforcement |
|---|---|---|---|
| orders | order_items | order_items.order_id → orders.id | PostgreSQL FK, ON DELETE RESTRICT |

Logical cross-service references, not PostgreSQL FKs:
- orders.customer_id refers to a customer identity outside this database.
- order_items.product_id and product_variant_id refer to Catalog identities.

Order fields preserve SKU and product_name snapshots. Monetary values use NUMERIC(19,2), with a three-character currency code. The order idempotency_key is required and unique.

## 4. Cross-database ownership boundary

The absence of physical foreign keys between Catalog, Inventory and Order is consistent with database-per-service ownership. Referential validity must be enforced through service contracts, event-driven projections, or explicit reconciliation—not by adding cross-database SQL constraints.

### Inventory migration-chain defect\n\nThe current 000001 creates the variant-oriented inventory schema, while 000002_refine_inventory_schema.up.sql appears written against an older product-only schema. It attempts to add an already-existing column and drop legacy constraints/columns that 000001 does not declare. Therefore the migration sequence is not clean-install safe as currently checked in. See [second-pass audit](second-pass-audit.md).\n\n## 5. Relationship questions that remain open

- Should an inventory balance be keyed by warehouse + location/bin + product variant + lot/serial + owner + stock condition?
- Should reservation be one active lifecycle per order, or can an order have multiple reservation attempts/allocations over time?
- Should order items allow a nullable product_variant_id? If yes, which product types can be ordered without a variant?
- How should order snapshots retain price, currency, discount, tax, UOM and product descriptions?
- Should order lifecycle history be a separate append-only status/event table?
- How do procurement orders and sales orders differ in aggregate, state machine and fulfillment?
- Which source-model entities map to receiving, inventory posting, shipment, billing and payment?

## 6. Critical migration artifact issue

The inspected file `services/order-service/migrations/000003_seed_order_data.up.sql` contains a shell command and unrelated SQL text embedded inside the SQL values section (including a `docker exec` command). This is a confirmed static file-content defect and is likely to make the seed migration fail. It must be corrected in a dedicated migration-quality change, then validated by executing all Order migrations against a clean local PostgreSQL database. The existing migration must not be silently rewritten if it may already have been applied in a shared environment; first determine whether it is safe to amend or whether a corrective migration is required.

## 7. Verification status

This matrix records declared constraints from migration text. It does not prove that migrations currently apply successfully, that seed data is valid, or that existing local databases match these definitions. Clean-install and upgrade tests remain required.
