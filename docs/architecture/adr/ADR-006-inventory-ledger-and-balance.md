# ADR-006: Inventory Movement Ledger and Balance Projection

- Status: **Accepted** for Phase 1. The project owner approved the M2 decisions on 2026-12-18 (see "Decision (M2)" below).
- Date: 2026-12-11 (proposal); 2026-12-18 (M2 decisions)
- Related: [ADR-009](ADR-009-product-lifecycle.md) (product lifecycle), [ADR-003](003-reservation-expiration.md) (reservation expiry), [migration plan](../../database/inventory-m3-migration-plan.md), [Inventory API draft](../../api/inventory-api-draft.yaml), [Architecture Audit v2 §M2](../../quality/architecture-audit-v2-2026-12-18.md)

## Context

Reference inventory models expose Inventory Item, Inventory Movement, statuses, adjustments, picking/moving slips, container/facility references and shipment/receipt relationships. Existing StockFlow migrations already declare inventory balances, reservations and stock movements, but the migration chain requires remediation.

## Decision proposal (2026-12-11, superseded in detail by "Decision (M2)")

1. Treat Inventory Movement as the auditable record of stock-changing business events.
2. Treat Inventory Balance as a current projection/aggregate, not the sole historical truth.
3. Keep reservation separate from physical on-hand quantity.
4. Model stock dimensions explicitly: organization/owner, facility, location, product variant, inventory status, and optionally lot/serial.
5. Define reversal/correction movements rather than silently editing posted movement history.
6. Reconcile balances against movement records.

## Consequences

- More reliable audit and reconciliation.
- Requires idempotent posting and concurrency controls.
- Balance update and movement persistence need an atomic local transaction.
- Cross-service references must be validated through contracts/events rather than cross-database foreign keys.

## Decision (M2, 2026-12-18)

### Current state these decisions start from

Verified on `main` at `5dc9550`:
- **Grain:** `UNIQUE (warehouse_id, product_variant_id)`.
- **Quantities:** `BIGINT` in Inventory and in Order (`order_items.quantity`).
- **Movements:**
  - one row per movement, with an untyped `reference_id`;
  - `idempotency_key` is globally `UNIQUE` per movement row;
  - CHECKs enforce direction and non-negative balances.
- **No triggers:** the Audit v2 schema probe showed two gaps:
  - a balance can be changed without a movement;
  - posted movements can be updated or deleted.

### Decisions

| ID | Decision | Source |
|---|---|---|
| **a** | **Stock grain for Phase 1:** warehouse + product variant. Location/bin, lot/batch and serial number are out of Phase 1. Adding one later changes the balance unique key, so it is a structural migration and needs its own ADR. | Recommendation approved by the owner |
| **b** | **Quantity and unit of measure** (common ERP pattern, chosen by the owner as "global standard"):<br>• quantities are `NUMERIC(18,3)` in the variant's **base unit of measure**;<br>• unit codes follow **UN/ECE Recommendation 20** (`H87` piece, `KGM` kilogram, `MTR` metre, `LTR` litre);<br>• quantities in count units (`H87`, `C62`) must be whole numbers, enforced by a database CHECK;<br>• the base unit is owned by Catalog (a new variant attribute, default `H87`);<br>• packaging conversions (box = 12) are Catalog master data and out of M3;<br>• Order's `order_items.quantity` changes type when Order is built (M5); until then Order can only express whole units, which is safe. | Owner: "follow the global standard pattern" |
| **c** | **Movement document model:** a light posting header `stock_postings` plus movement lines in `stock_movements`. One posting is one atomic business request: it has the idempotency key, a request fingerprint, the operation type and a typed source document reference (`source_type`, `source_id`). The source document replaces the untyped `reference_id`. Business documents such as a goods receipt stay owned by Procurement/Receiving. | Recommendation approved |
| **d** | **Ledger guarantees, enforced by PostgreSQL:**<br>• `stock_movements` is append-only: UPDATE, DELETE and TRUNCATE are rejected by triggers;<br>• the balance is a projection that only the movement-insert trigger may change: a direct INSERT with non-zero quantities or an UPDATE of quantity columns on `inventories` is rejected. The guard checks `pg_trigger_depth()`, which a client cannot set (a session flag was rejected because any client can set it; both were tested on PostgreSQL 16);<br>• limit: a role that owns the tables can still disable triggers. Running the service as a non-owner role is a later hardening step (role separation);<br>• corrections are new movements (`reverses_movement_id`), never edits;<br>• every adjustment carries a mandatory reason code;<br>• a reconciliation query (balance = Σ deltas per bucket) runs in CI and must return zero rows. | Recommendation approved |
| **e** | **Idempotency:**<br>• the key is unique per (operation type, key) on `stock_postings`, together with a SHA-256 fingerprint of the normalised request;<br>• replaying the same key and payload returns the original result (`200`) and posts nothing;<br>• the same key with a different payload returns `409`;<br>• keys are kept permanently, as part of the ledger;<br>• the scope widens to include the caller identity once Identity & Access exists (M5). | Recommendation approved |
| **f** | **Variant validation:**<br>• Inventory calls Catalog synchronously (`GET /api/v1/variants/{id}`, a new endpoint) before every posting, with a 2-second timeout;<br>• **fail-closed:** if Catalog is unreachable or times out, the posting is refused with `503` and `Retry-After`, and nothing is written. The safe retry is the idempotency key;<br>• `product_id` and the base unit are taken from Catalog's answer, never from the client;<br>• the ADR-009 operation table decides what each effective status allows;<br>• the rule applies to every posting type, returns included. | Owner: "reject" |
| **g** | **Concurrency:**<br>• the balance row is updated atomically (`SET qty = qty + delta`) inside the posting transaction, which takes the row lock; the CHECK constraints reject a negative result and the whole posting rolls back (`409`);<br>• a multi-line posting locks balance rows in ascending `inventory_id` order to prevent deadlocks;<br>• optimistic versioning is not used for the ledger. | Recommendation approved |
| **R** | **Customer returns require inspection** (part of BQ-010). The `inventories` row gets stock-type buckets, following the common ERP pattern of unrestricted / quality inspection / blocked stock:<br>• `quantity_on_hand` keeps its current meaning: **unrestricted** stock. It is not renamed, so existing queries keep working;<br>• new `quantity_in_inspection`: returns awaiting inspection, **not sellable**;<br>• new `quantity_blocked`: rejected by inspection, awaiting scrap, **not sellable**;<br>• `quantity_available = quantity_on_hand − quantity_reserved` is unchanged;<br>• total physical stock is the sum of the three buckets.<br>New movement types:<br>• `RETURN` (+inspection);<br>• `INSPECTION_ACCEPT` (inspection → unrestricted);<br>• `INSPECTION_REJECT` (inspection → blocked);<br>• `SCRAP` (blocked → out). | Owner: "yes, inspect first" |
| **BQ-011** | **Adjustments and cycle counts** are allowed for `ACTIVE`, `DISCONTINUED` and `INACTIVE` variants, each with a mandatory reason code (`CYCLE_COUNT`, `DAMAGE`, `EXPIRY`, `FOUND`, `CORRECTION`). A positive adjustment on an `INACTIVE` variant does not make it sellable. `DRAFT` variants are refused, because they can hold no stock. | Owner: "yes" |

Reasons for BQ-011, as presented to the owner:
- **For:**
  - the ledger must match physical stock;
  - discontinued goods are the most likely to need write-offs;
  - inspection results for returned INACTIVE goods need movements;
  - a stock count covers all goods;
  - the common ERP pattern blocks purchasing and sales by status, not inventory postings.
- **Against:** freezing INACTIVE goods completely; positive adjustments could create unexplained stock. Both are mitigated by mandatory reason codes and the permanent ledger.

### What each operation requires

| Operation | Variant effective status allowed | Buckets changed |
|---|---|---|
| Receipt (purchase/replenishment) | `ACTIVE` | +on_hand |
| Adjustment / cycle count | `ACTIVE`, `DISCONTINUED`, `INACTIVE` | ±on_hand, with reason code |
| Customer return | `ACTIVE`, `DISCONTINUED`, `INACTIVE` | +inspection |
| Inspection accept / reject | any non-DRAFT | inspection → on_hand / inspection → blocked |
| Scrap | any non-DRAFT | −blocked |
| Reserve / release / fulfil | M4 decides the reservation flow; status rules from ADR-009 apply | reserved / on_hand |

## Consequences of the M2 decisions

- **Balances become trustworthy:** no path can change a balance without a movement. This is enforced in the database, so it is independent of application code.
- **The quantity type changes** in Inventory (M3) and later in Order (M5). These are forward migrations. They are lossless, but they rewrite the affected tables.
- **Catalog availability** becomes a precondition for every stock posting (fail-closed). This is accepted by the owner.
- **Catalog gains a small read endpoint** (`GET /api/v1/variants/{id}`) and a `base_uom` attribute.
- The work is larger than the original M3 plan, so M3 is split:
  - **M3a:** core ledger, quantity type, Catalog variant endpoint, receipts and adjustments;
  - **M3b:** returns, inspection buckets, scrap.

## Open decisions

| Topic | Status |
|---|---|
| Whether InventoryItem means a serialized unit or a quantity record | **Answered for Phase 1:** a quantity-bearing record per warehouse + variant (decision a) |
| Lot/batch and serial tracking | Out of Phase 1 (decision a) |
| Costing method and valuation ownership | Open (BQ-007) |
| Whether reservations are location-specific | Not applicable in Phase 1 (no locations) |
| Whether multiple active reservation attempts are allowed per order | Open; M4 (the schema currently allows one reservation per order) |
| Return refund timing, inspection authority and inspection SLA | Open (BQ-010) |
