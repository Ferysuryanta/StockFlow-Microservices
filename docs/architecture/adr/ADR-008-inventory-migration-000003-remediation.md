# ADR-008: Inventory Migration 000003 Remediation and Migration-Tool CI

- **Status:** Accepted. The project owner approved Option A on 2026-12-18 and then refined it to a documented no-op with additional validation.
- **Date:** 2026-12-18
- **Related:** `docs/quality/fresh-repository-audit-2026-12-18.md` (findings M1, M2, CI1), ADR-004

## Context

| Commit | Inventory migration change |
|---|---|
| `d367b1f` (initial) | `000001` created **without** `chk_movement_consistency`, `chk_movement_metadata` or the `CANCELLED` reservation status. Only `000001` existed. |
| `6e41251` | Added `000002`–`000005`. In the same commit, `000001` was **edited in place**: it now declares all three constraints, switches the stock grain from product to variant, and removes `reservations.warehouse_id` and `reservation_items.product_id`. `000003` (which adds the three constraints) was kept unchanged. |
| `cac9032` (PR #3) | `000002` turned into a documented no-op, because it re-applied the variant transition that `000001` already contained. |
| `1ae9dab` | First remediation of `000003`: idempotent `DROP CONSTRAINT IF EXISTS` + `ADD`. Superseded by this ADR's final decision. |

Consequences before remediation:

- On every clean install, the original `000003` failed with `constraint "chk_movement_consistency" for relation "stock_movements" already exists`, and `golang-migrate` stopped with the database **dirty at version 3**.
- CI did not detect this: the migration job applied a hand-written file list that left out `000003`. No CI version ever applied `000003` (checked for every revision of `.github/workflows/ci.yml`).
- The original `000003.down` dropped constraints that `000001` now owns and removed `CANCELLED`. Rollback to version 2 produced a schema weaker than `000001`, and it failed if any reservation was `CANCELLED`.

## Inspection performed (2026-12-18)

1. **All Inventory up/down files** for `000001`–`000003` were read at every historical revision (`d367b1f`, `6e41251`, `cac9032`, `1ae9dab`).
2. **Intent of the original `000003`:** exactly three changes: replace `chk_reservation_status` to add `CANCELLED`, add `chk_movement_consistency`, and add `chk_movement_metadata`.
3. **Schema equivalence:** two disposable databases were compared with `pg_dump --schema-only` (normalised, unsorted):
   - A = current `000001`;
   - B = current `000001` with the three constraints removed, then the **original** `000003` applied verbatim.

   Result: **identical** (112 lines). Every intended effect of `000003` is already in the `000001` baseline.
4. **Environments that may have applied the original `000003`:**

| Environment | Can it have applied the original `000003`? | Evidence |
|---|---|---|
| Clean install from current files | No. It always fails at `000003`. | Reproduced |
| GitHub Actions | No. No workflow revision listed `000003`; databases are ephemeral. | `git log -- .github/workflows/ci.yml` |
| Database created at `d367b1f` and then migrated with the files from `6e41251` | **Yes.** Original `000001` + `000002` + `000003` apply cleanly in that order. | Reproduced |
| Database that ran the pushed `1ae9dab` version | Yes, at version 5 with the baseline constraints. | Reproduced |
| Developer databases, including the Compose volume `stockflow-postgres-data` | **Unknown.** Not accessible from the audit environment. No document prescribes a migration command. | Must be inspected locally (procedure below) |

The original-history database (row 3) has also diverged structurally from today's baseline because of the in-place edit of `000001`: for example, it has `reservations.warehouse_id` and `reservation_items.product_variant_id`. This was already true before this ADR, and it is why the `000002` note requires an environment-specific forward migration for such databases.

## Options considered

| Option | Summary | Verdict |
|---|---|---|
| A1 | Idempotent `000003`: drop and re-add the constraints | Superseded. It runs `DROP` on every install and needlessly takes `ACCESS EXCLUSIVE` locks for a schema that is already correct. |
| **A2** | Documented no-op `000003`: no schema change; `up` only verifies the baseline; `down` is a pure no-op | **Chosen** |
| A3 | Pure no-op `up` (comments only) | Rejected. A legacy database at version 2 without the constraints would silently advance to version 5 without integrity checks. |
| B | Keep `000003`; add a corrective `000006` | Rejected. Clean install still fails at version 3. |
| C | Squash Inventory migrations into a new baseline | Rejected for now. Needs every Inventory database to be disposable. |

## Decision

1. `000003_complete_inventory_constraints.up.sql` is a **documented no-op**. It executes no DDL and no `DROP`. A read-only `DO` block checks `pg_constraint` and raises an exception if any of the three baseline constraints is missing, or if `chk_reservation_status` lacks `CANCELLED`. On a failure, the transaction rolls back and the database is marked dirty at version 3. Nothing is changed.
2. `000003_complete_inventory_constraints.down.sql` is a **pure documented no-op**. `000001` owns these constraints; `000001.down` removes them together with the tables.
3. `000001` and `000002` are **not modified**. No migration file is deleted, and the numbering is preserved.
4. CI runs every service's migrations with `golang-migrate` (pinned `v4.20.1`). Migrations are discovered from the directory. Each run does `up` → `down -all` → `up`, asserts the final version and checks file structure. It also runs seed-count assertions, Inventory constraint assertions and Catalog repository integration tests. Implemented in `scripts/migration-roundtrip.sh` and `make migration-roundtrip`.

### Why changing a migration file is acceptable here

- The original `000003.up` **cannot have succeeded** against the current `000001`, so no database built from the current baseline ever recorded it as applied.
- For databases that did apply it (original history, or `1ae9dab`), the new file does nothing and the recorded version stays truthful. Their constraints are equal to the baseline (verified).
- `golang-migrate` stores no file checksums, so changing the file content does not invalidate any recorded state.

## Verification (PostgreSQL 16.15, golang-migrate v4.20.1, disposable cluster only)

"Schema == baseline" means the `pg_dump --schema-only` output (excluding `schema_migrations`) is identical to that of the current `000001` alone.

| Scenario | Start state | Result |
|---|---|---|
| S1 Clean install | empty | v5, not dirty, schema == baseline, 20 balances / 20 movements |
| Round trip (all services) | empty | Catalog v2, Inventory v5, Order v3; `down -all` leaves no tables; second `up` succeeds |
| S2 Recovery | dirty at v3 (original `000003` failed) | `force 2` → `up` → v5, not dirty, schema == baseline |
| S3 Already migrated | v5 via `1ae9dab` (idempotent version) | `up` → "no change", schema == baseline |
| S4 Partial | v2 on current baseline | `up` → v5, schema == baseline |
| S5 Legacy diverged | v2 via original `000001` + original `000002` (constraints absent) | `000003` **fails with an explicit message** listing the missing constraints; marked dirty at v3; schema byte-identical to before (no DDL executed) |
| S5b Partially diverged | v2, only `chk_movement_metadata` missing | Fails, naming only that constraint |
| S6 Rollback | v5 with a `CANCELLED` reservation | `down 3` → v2, schema == baseline; `up` → v5; row preserved |
| Negative control | Round-trip script against the original `000003` | Script exits 1 |
| Catalog integration tests | migrated `catalog_db` | Pass |

A defect in the first draft of the verification block (`text[] || 'literal'` parsed as an array literal) was found by S5 and fixed before commit. In that state the migration still failed safely, but with a misleading message.

Not verified here:

- PostgreSQL 18. It will be verified by CI on the pull request.
- Any developer's persistent database. Use the procedure below.

Clean-install CI alone is not evidence of upgrade safety.

## Procedure for an existing local Inventory database

All three checks are read-only. Do **not** run `migrate up` or `migrate force` until you have inspected the results.

```sql
-- 1. Recorded version and dirty flag
SELECT version, dirty FROM schema_migrations;

-- 2. Constraints owned by 000001 (checked by 000003)
SELECT conname, pg_get_constraintdef(oid)
  FROM pg_constraint
 WHERE conname IN ('chk_reservation_status', 'chk_movement_consistency', 'chk_movement_metadata');

-- 3. Rows that would violate those constraints (must return 0 rows)
SELECT id, movement_type, on_hand_delta, reserved_delta FROM stock_movements
 WHERE NOT (CASE movement_type
              WHEN 'RECEIPT'    THEN on_hand_delta > 0 AND reserved_delta = 0
              WHEN 'RESERVE'    THEN on_hand_delta = 0 AND reserved_delta > 0
              WHEN 'RELEASE'    THEN on_hand_delta = 0 AND reserved_delta < 0
              WHEN 'FULFILL'    THEN on_hand_delta < 0 AND reserved_delta < 0 AND on_hand_delta = reserved_delta
              WHEN 'ADJUSTMENT' THEN on_hand_delta <> 0 AND reserved_delta = 0
              ELSE FALSE END)
    OR jsonb_typeof(metadata) <> 'object';
```

| Finding | Action |
|---|---|
| `version = 3, dirty = true`, and check 2 shows all three constraints (with `CANCELLED`) | `migrate ... force 2`, then `migrate ... up` |
| `version >= 3, dirty = false` | No action |
| `version <= 2, dirty = false`, and check 2 shows all three constraints | `migrate ... up` |
| Check 2 is missing any constraint, or `000003` reports "schema does not match the 000001 baseline" | **Stop.** The database has a diverged history. Rebuild it if it is disposable; otherwise write a reviewed, environment-specific forward migration |
| Check 3 returns rows | **Stop.** Correct the data with a reviewed fix first |

## Consequences

- Clean installs work with the real migration tool, and `000003` adds no locks or DDL.
- CI can no longer skip a migration silently.
- A diverged legacy database is stopped at version 3 with an actionable message, instead of silently proceeding without its integrity constraints.
- Rolling back `000003` is a schema no-op.
- Demo seed data is still shipped as versioned migrations (audit finding M3). That is a separate decision.
