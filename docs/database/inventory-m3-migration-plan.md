# Inventory M3 — Forward Migration Plan

- **Status:** Draft for review (M2 deliverable). **No migration file has been written yet.** The files are created in M3 after the implementation plan is approved.
- **Date:** 2026-12-18
- **Decisions implemented:** [ADR-006 "Decision (M2)"](../architecture/adr/ADR-006-inventory-ledger-and-balance.md#decision-m2-2026-12-18), [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)
- **Rules followed:** [migration-strategy.md](migration-strategy.md) and [ADR-008](../architecture/adr/ADR-008-inventory-migration-000003-remediation.md):
  - forward-only; `000001`–`000005` are never edited;
  - every `down` either restores the previous schema exactly, or **refuses with an explicit error and changes nothing** when that would lose data;
  - no `down` ever rewrites or deletes business data to make itself succeed.

## 1. Starting point

Inventory is at version **5**. Its seed:
- 1 warehouse (`WH-BOGOR-001`);
- 20 balance rows;
- 20 `RECEIPT` movements, with idempotency keys `INITIAL-STOCK-001…020` and `metadata.source = 'INITIAL_SEED'`.

The seed balances reconcile to their movements (verified in Audit v2). Catalog is at version **3** (ADR-009).

Before upgrading any **existing** local Inventory database, run the read-only inspection in ADR-008.

## 2. Migration sequence

| Version | Service | Milestone | Purpose |
|---|---|---|---|
| Catalog `000004` | Catalog | M3a | Variant `base_uom` (decision b) |
| Inventory `000006` | Inventory | M3a | Quantity type `NUMERIC(18,3)` and base unit on balances (decision b) |
| Inventory `000007` | Inventory | M3a | Posting header, typed source document, reason codes, reversal link (decisions c, e, BQ-011) |
| Inventory `000008` | Inventory | M3a | Ledger guarantees in PostgreSQL (decision d) |
| Inventory `000009` | Inventory | M3b | Inspection and blocked stock; return/inspection/scrap movement types (decision R) |

Version numbers are indicative; the next free number at implementation time is used.

## 3. Details

### Catalog `000004_variant_base_uom`

**Up:**
- `product_variants.base_uom VARCHAR(3) NOT NULL DEFAULT 'H87'`;
- `CHECK (base_uom ~ '^[A-Z0-9]{2,3}$')`, the UN/ECE Recommendation 20 code format.

Existing variants become `H87` (piece). That matches today's integer quantities, so no information is invented.

**Down:** refuses if any variant has a `base_uom` other than `H87` (dropping the column would lose it); otherwise drops the column.

### Inventory `000006_quantity_numeric`

**Up:**
1. Drop the generated column `inventories.quantity_available`. It depends on the columns whose type changes.
2. Change the type of `inventories.quantity_on_hand`, `inventories.quantity_reserved`, `stock_movements.on_hand_delta`, `stock_movements.reserved_delta` and `reservation_items.quantity` from `BIGINT` to `NUMERIC(18,3)`. This is lossless, but each table is rewritten.
3. Re-create `quantity_available` as `GENERATED ALWAYS AS (quantity_on_hand - quantity_reserved) STORED`.
4. Add `inventories.base_uom VARCHAR(3) NOT NULL DEFAULT 'H87'`, copied from Catalog when a balance row is created.
5. Add a count-unit CHECK: `base_uom NOT IN ('H87','C62') OR (quantity_on_hand = trunc(quantity_on_hand) AND quantity_reserved = trunc(quantity_reserved))`.

The existing CHECKs (`chk_inventory_on_hand`, `chk_inventory_reserved`, `chk_inventory_available`, `chk_movement_*`) are kept and keep working on `NUMERIC`.

**Down:**
- refuses if any quantity or delta has a fractional part, because converting back to `BIGINT` would round it;
- otherwise drops the count-unit CHECK and `base_uom`, converts back to `BIGINT`, and re-creates `quantity_available`.

### Inventory `000007_stock_postings`

**Up:**

New table `stock_postings`:

| Column | Type | Rule |
|---|---|---|
| `id` | `UUID` PK | |
| `operation_type` | `VARCHAR(30)` | `RECEIPT`, `ADJUSTMENT`, `RETURN`, `INSPECTION`, `SCRAP`, `RESERVATION`, `INITIAL_LOAD` |
| `idempotency_key` | `VARCHAR(150) NOT NULL` | `UNIQUE (operation_type, idempotency_key)` |
| `request_fingerprint` | `CHAR(64)` | SHA-256 of the normalised request; `NULL` only for backfilled rows |
| `source_type` | `VARCHAR(30) NOT NULL` | e.g. `GOODS_RECEIPT`, `CYCLE_COUNT`, `CUSTOMER_RETURN`, `INITIAL_SEED`, `LEGACY` |
| `source_id` | `VARCHAR(100)` | External document number or ID |
| `backfilled` | `BOOLEAN NOT NULL DEFAULT false` | Marks rows created by this migration |
| `posted_at` | `TIMESTAMPTZ NOT NULL DEFAULT now()` | |
| `metadata` | `JSONB NOT NULL DEFAULT '{}'` | Object only |

New columns on `stock_movements`:
- `posting_id` (FK to `stock_postings`);
- `reason_code VARCHAR(30)`;
- `reverses_movement_id` (FK to `stock_movements`, `UNIQUE`, so a movement can be reversed at most once).

New CHECK: `movement_type <> 'ADJUSTMENT' OR reason_code IS NOT NULL`.

**Backfill**, in the same transaction:
- One posting per existing movement, with `backfilled = true` and `request_fingerprint = NULL`.
- **Seed rows** (`metadata.source = 'INITIAL_SEED'`):
  - `operation_type = 'INITIAL_LOAD'`, `source_type = 'INITIAL_SEED'`;
  - `idempotency_key` = the movement's key (`INITIAL-STOCK-nnn`).
- **Any other legacy row:**
  - `operation_type` = its `movement_type`, or `RESERVATION` for `RESERVE`/`RELEASE`/`FULFILL`;
  - `source_type = 'LEGACY'`, `source_id = reference_id::text`;
  - `idempotency_key` = its key, or `'LEGACY-' || id` when it has none.
- Existing `ADJUSTMENT` rows get `reason_code = 'LEGACY'`.
- Afterwards, `posting_id` is set to `NOT NULL`.
- Verification inside the migration: postings with `backfilled = true` = number of movements. Otherwise `RAISE EXCEPTION`.

`stock_movements.idempotency_key` and `reference_id` are **kept** but no longer written. A later migration drops them after one release.

**Down:**
- refuses if any posting with `backfilled = false` exists, because dropping the table would lose idempotency keys and source documents;
- otherwise drops the CHECK, the new columns and the table.

### Inventory `000008_ledger_guarantees`

**Up**, triggers only, no data change:

1. **Append-only movements:**
   - `BEFORE UPDATE OR DELETE ON stock_movements` → `RAISE EXCEPTION`;
   - `BEFORE TRUNCATE` → `RAISE EXCEPTION`.
   - The same for `stock_postings`.
2. **Balance written only by the ledger.** `AFTER INSERT ON stock_movements FOR EACH ROW` applies the deltas with `UPDATE inventories SET quantity_on_hand = quantity_on_hand + NEW.on_hand_delta, …`. The CHECK constraints reject a negative result, which aborts the whole posting, movement included.
3. **No direct balance edits:**
   - `BEFORE UPDATE ON inventories` rejects a change to any quantity column when `pg_trigger_depth() < 2`, that is, when the update does not come from the movement trigger;
   - updates of other columns, such as `updated_at`, stay allowed;
   - `BEFORE INSERT ON inventories` requires all quantities to be zero, because a balance starts empty and is filled by movements.
   - **Do not use a session flag** such as `set_config('stockflow.ledger_write', …)` for this guard: any client can `SET` it and bypass the check (reproduced, see §6).
   - Limit: the table owner can disable triggers. The service should eventually connect as a non-owner role.
4. **Reconciliation view** `v_inventory_reconciliation`: lists every balance row whose quantities differ from the sum of its movement deltas. It must return **zero rows**.

The application inserts the posting and its movements; it never updates `inventories` itself (decision g). The application locks the balance rows first with `SELECT … FOR UPDATE ORDER BY id`.

**Down:** drops the view, triggers and functions. There is no data change, so it never needs to refuse.

Note on the seed rollback: in an `up → down -all → up` round-trip, `000008.down` runs before `000005.down`, so the seed rollback still works.

### Inventory `000009_inspection_stock` (M3b)

**Up:**
- New `inventories` columns `quantity_in_inspection` and `quantity_blocked`: `NUMERIC(18,3) NOT NULL DEFAULT 0`, each `CHECK >= 0`, plus the count-unit CHECK.
- New `stock_movements` columns `inspection_delta` and `blocked_delta`: `NUMERIC(18,3) NOT NULL DEFAULT 0`.
- `chk_movement_type`, `chk_movement_delta` and `chk_movement_consistency` are replaced (drop + add, in this forward migration):

| Type | on_hand | reserved | inspection | blocked |
|---|---|---|---|---|
| `RETURN` | 0 | 0 | > 0 | 0 |
| `INSPECTION_ACCEPT` | = −inspection (> 0) | 0 | < 0 | 0 |
| `INSPECTION_REJECT` | 0 | 0 | < 0 | = −inspection (> 0) |
| `SCRAP` | 0 | 0 | 0 | < 0 |
| existing types | unchanged | unchanged | 0 | 0 |

- The ledger trigger from `000008` is replaced so that it also applies the inspection and blocked deltas.
- The reconciliation view is extended to the new buckets.

**Down:** refuses if any `quantity_in_inspection` or `quantity_blocked` is non-zero, or if any movement of a new type exists. Otherwise it restores the previous constraints, trigger and view, then drops the columns.

## 4. Verification required for each migration (M3 DoD)

| Check | How |
|---|---|
| Clean install | `scripts/migration-roundtrip.sh` (`up → down -all → up`) in CI |
| **Upgrade from v5 with seed data** | New CI step, like the Catalog upgrade step: migrate to 5, snapshot, upgrade, assert balances unchanged and reconciliation empty |
| Guarded rollbacks | One test per refusing `down`: it fails with its message and leaves data and schema unchanged; `migrate force <v>` recovery documented |
| Ledger guarantees | Integration tests:<br>• UPDATE, DELETE and TRUNCATE on movements fail;<br>• direct balance UPDATE fails;<br>• a posting that would go negative rolls back completely |
| Idempotency | Same key + same payload → one posting; same key + different payload → `409` |
| Concurrency | N parallel postings on one balance give the exact expected total; multi-line postings in opposite orders do not deadlock |
| Count units | A fractional quantity on an `H87` balance is rejected by PostgreSQL |
| Existing local databases | ADR-008 read-only inspection before upgrading |

## 5. Risks

| Risk | Mitigation |
|---|---|
| Table rewrite in `000006` locks the tables during the upgrade | Acceptable at current data volume (20 rows); revisit before any shared environment |
| Triggers hide logic from Go code reviewers | ADR-006 documents it; integration tests cover each trigger; the trigger body stays small |
| Legacy movements without keys (only on non-CI databases) | Deterministic `LEGACY-<id>` keys; counted and verified inside the migration |
| Catalog outage blocks all postings | Accepted by the owner (fail-closed); `Retry-After` plus idempotent retry |

## 6. Feasibility checks performed (2026-12-18)

The plan's assumptions were tested on a disposable PostgreSQL 16 database at Inventory version 5 with the seed data, inside transactions that were rolled back. No migration file was written.

| Assumption | Result |
|---|---|
| `ALTER COLUMN … TYPE` fails while the generated `quantity_available` exists | Confirmed: `cannot alter type of a column used by a generated column` |
| Drop the generated column → change the types → re-create it keeps the values | Confirmed: Σ on-hand 1800 before and after, 0 rows with a wrong `quantity_available` |
| The count-unit CHECK rejects a fraction on an `H87` balance | Confirmed: `chk_inventory_count_unit` violation for `100.500` |
| The movement trigger updates the balance; UPDATE and DELETE on movements are rejected | Confirmed: receipt of 5 → 105; both rejected as append-only |
| A posting that would make stock negative rolls back together with its movement | Confirmed: `chk_inventory_available` violation, 0 movement rows, balance unchanged |
| Guard by session flag | **Rejected:** `SET LOCAL stockflow.ledger_write = 'on'` let a client set a balance to 999 directly |
| Guard by `pg_trigger_depth()` | Confirmed: a direct update is rejected even with the flag set; an update through a movement works; non-quantity updates are allowed |
