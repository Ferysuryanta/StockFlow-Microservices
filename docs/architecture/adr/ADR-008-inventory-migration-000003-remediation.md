# ADR-008: Inventory Migration 000003 Remediation and Migration-Tool CI

- **Status:** Accepted (Option A approved by the project owner, 2026-12-18)
- **Date:** 2026-12-18
- **Related:** `docs/quality/fresh-repository-audit-2026-12-18.md` (findings M1, M2, CI1), ADR-004

## Context

- Commit `d367b1f` created Inventory `000001` **without** `chk_movement_consistency`, `chk_movement_metadata` or the `CANCELLED` reservation status.
- Commit `6e41251` added `000002`–`000005`. In the same commit, `000001` was **edited in place** to include everything `000003` adds, and `000003` was kept unchanged.
- Result: on every clean install, `000003` fails with `constraint "chk_movement_consistency" for relation "stock_movements" already exists`. `golang-migrate` stops with the database **dirty at version 3**.
- CI did not detect this because the migration smoke job applied a hand-written file list that omitted `000003`.
- `000003.down` dropped constraints that `000001` now owns and removed `CANCELLED`. Rolling back to version 2 therefore produced a schema weaker than `000001` declares, and the rollback failed if any reservation was already `CANCELLED`.

Two database histories may exist:

| History | How it got there | State |
|---|---|---|
| (a) Original | `000001` from `d367b1f`, then `000002`–`000005` | Applied cleanly; has the three constraints from `000003` |
| (b) Current | Clean install from current files | Dirty at version 3, or never migrated |

## Options considered

| Option | Summary | Verdict |
|---|---|---|
| A | Make `000003.up` idempotent (`DROP CONSTRAINT IF EXISTS` + `ADD`) with the same definitions as `000001`; make `000003.down` a no-op | **Chosen** |
| B | Leave `000003`; add a new corrective `000006` | Rejected: clean install still fails at version 3 |
| C | Squash all Inventory migrations into a new baseline | Rejected for now: needs every Inventory database to be disposable |

## Decision

1. `000003_complete_inventory_constraints.up.sql` drops each of the three constraints if present and re-creates it with the exact definition from `000001`.
2. `000003_complete_inventory_constraints.down.sql` is an intentional no-op. `000001` owns these constraints, and `000001.down` removes them together with the tables.
3. CI runs every service's migrations with `golang-migrate` (pinned `v4.20.1`). Migrations are discovered from the directory. The test runs `up` → `down -all` → `up`, asserts the final version and checks file structure (unique versions, an up and a down for each). Implemented in `scripts/migration-roundtrip.sh` and `make migration-roundtrip`.

### Why editing a migration file is acceptable here

The project rule is not to modify an already-applied migration. This edit is acceptable because:

- the old `000003.up` **cannot have succeeded** against the current `000001`, so no history (b) database has applied it;
- for history (a) databases, the new file produces **exactly the same constraint definitions**, so the recorded version stays truthful;
- `golang-migrate` stores no checksums, so editing the file does not break any tool state.

## Verification (PostgreSQL 16.15, golang-migrate v4.20.1)

| Scenario | Result |
|---|---|
| Clean install `up`, `down -all`, `up` for Catalog, Inventory, Order | Pass; versions 2 / 5 / 3; no tables left after `down -all` |
| History (b) dirty at v3 → `force 2` → `up` | Reaches v5; constraint definitions identical to clean install |
| History (a) original files, then new `000003` re-applied | Succeeds; constraint definitions identical to clean install |
| `down 3` to v2 with a `CANCELLED` reservation present | Succeeds; all three constraints remain |
| Existing row violating `chk_movement_consistency` | `000003` fails, the whole file rolls back (atomic), DB marked dirty at v3 |
| Round-trip script run against the old `000003` | Script fails (negative control) |
| Missing `.down.sql` file | Script fails with an explicit message |

Not yet verified: PostgreSQL 18 (it will be verified by the CI run once pushed), and your own persistent local database (see the procedure below).

## Procedure for an existing local Inventory database

Run these read-only checks first. Do **not** run `migrate up` until you have inspected the results.

```sql
-- 1. Recorded version and dirty flag
SELECT version, dirty FROM schema_migrations;

-- 2. Constraints owned by 000001/000003
SELECT conname, pg_get_constraintdef(oid)
  FROM pg_constraint
 WHERE conname IN ('chk_reservation_status', 'chk_movement_consistency', 'chk_movement_metadata');

-- 3. Rows that would violate the constraints (must return 0 rows)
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
| `version = 3, dirty = true` | Confirm that check 3 returns no rows, then `migrate ... force 2` and `migrate ... up` |
| `version >= 3, dirty = false` | No action. Running `up` again is unnecessary |
| `version <= 2, dirty = false` | `migrate ... up` |
| Check 3 returns rows | Stop. Correct the data with an explicit, reviewed fix before migrating |
| The schema does not match `000001` (e.g. no `product_variant_id`) | Stop. The database has diverged; it needs an environment-specific forward migration or a rebuild if it is disposable |

## Consequences

- Clean installs work with the real migration tool.
- CI can no longer skip a migration silently.
- Rolling back `000003` is now a schema no-op. This is documented in the file.
- Demo seed data is still shipped as versioned migrations (audit finding M3). That is a separate decision.
