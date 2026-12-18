# StockFlow — Database Migration Strategy

## 1. Purpose

This document defines the intended approach for evolving each service database safely.

## 2. Migration Ownership

Each service owns its migration files and applies them only to its own database.

Examples:
- Catalog migrations target `catalog_db`.
- Inventory migrations target `inventory_db`.
- Order migrations target `order_db`.

## 3. Migration Tracking

The Catalog database contains a `schema_migrations` table. Its presence was confirmed by listing tables. Its exact columns and migration-tool semantics should be documented after inspecting the table and migration configuration.

## 4. Migration Practices

1. Keep migration files under the owning service.
2. Use ordered, versioned migration filenames.
3. Prefer forward-only, reviewable schema changes.
4. Add constraints and indexes deliberately.
5. Consider table size and lock impact before applying production migrations.
6. Do not edit an already-applied migration in a shared environment; create a new migration.
7. Validate migrations against a local database before committing.
8. Keep seed/demo data separate from structural migrations where practical.

## 5. Suggested Local Validation

Run the migration command documented by the service, then inspect:
- Applied migration version.
- Table definitions.
- Constraints and indexes.
- Foreign-key relationships.
- Application compatibility with the new schema.

## 6. Rollback and Recovery

A rollback strategy has not yet been confirmed for every StockFlow service. For destructive changes, prefer an expand-and-contract approach and take a database backup before high-risk operations.

## 7. Outstanding Documentation

To complete this document, record:
- The exact migration tool and version.
- Migration filename convention.
- The actual `schema_migrations` columns.
- Commands used to apply and inspect migrations.
- Backup and restore procedure.


## Lessons from Inventory migration 000003 (2026-12-18)

Inventory `000001` was edited in place after `000003` was written, so `000003` became impossible to apply on a clean database, and a hand-written CI file list hid the failure. See [ADR-008](../architecture/adr/ADR-008-inventory-migration-000003-remediation.md). Resulting rules:

1. Never edit a committed migration to absorb a later one. Add a new migration instead.
2. Run migrations only with the migration tool (`golang-migrate`), with files discovered from the directory. `make migration-roundtrip` and CI do `up` → `down -all` → `up`.
3. When a migration must be neutralised, convert it into a documented no-op that keeps its number and file name, and prove schema equivalence with a normalised `pg_dump --schema-only` comparison.
4. Prefer a no-op that verifies its preconditions and fails loudly over one that silently succeeds on a diverged database.
5. Clean-install success is not evidence of upgrade safety. Inspect `schema_migrations` and the actual schema of every persistent database before migrating it.
