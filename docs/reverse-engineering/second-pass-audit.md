# Second-Pass Repository Audit

> **Historical (2026-12-18):** all findings AUD-01…AUD-08 are resolved on `main`, verified against the current code, CI and README in [Architecture Audit v2](../quality/architecture-audit-v2-2026-12-18.md): Catalog fixes, service ports, module path, Order seed repair, tests and CI, and README service status. See also [Repository Traceability Revalidation](../quality/repository-traceability-revalidation.md). Kept for traceability; do not update.

**Branch:** `feature/enterprise-reverse-engineering`  
**Review type:** Static source and migration inspection  
**Execution status:** No Go build, test, Docker Compose startup, or SQL migration was executed in this pass.

## 1. Scope and evidence

The audit re-fetched the current branch versions of the README, Catalog handler and service, Catalog configuration, Inventory runtime and module file, Docker Compose configuration, environment example, Order schema migration, and Order seed migration. Findings below are based on those exact file contents.

## 2. Confirmed findings

| ID | Area | Finding | Severity | Required action |
|---|---|---|---|---|
| AUD-01 | Catalog HTTP handler | `ProductHandler.UpdateProduct` writes an error response but does not return; it continues converting a possibly nil product and attempts a second response. | High | Return immediately after `writeProductError`; add handler tests for error paths. |
| AUD-02 | Catalog pagination | `AdvancedSearchProducts` calculates total pages using `request.Page` in the numerator instead of `filter.Limit`. Page number must not affect total-page calculation. | High | Use `(totalData + limit - 1) / limit`; cover boundary cases in service tests. |
| AUD-03 | Runtime ports | Inventory binds hard-coded `:8081`, while Catalog defaults to port `8081`. Running both locally can cause an address-in-use failure. | High | Give each service an explicit environment-driven port and document local defaults. |
| AUD-04 | Database port configuration | Catalog configuration falls back to PostgreSQL host port `55432`, while `.env.example` declares `5433`. | Medium | Align fallback and sample environment; prefer explicit required configuration or one documented default. |
| AUD-05 | Go module identity | Catalog module uses `github.com/Ferysuryanta/StockFlow-Microservices/services/catalog-service`; Inventory uses `stockflow/services/inventory-service`. | Medium | Standardize module path convention before introducing cross-service shared Go modules. |
| AUD-06 | Order seed migration | `000003_seed_order_data.up.sql` contains a `docker exec` shell command and an unrelated SQL query inside the numeric values for the A5 Notebook order item. The file is not valid seed SQL as written. | Critical | Repair the seed data without rewriting an already-applied migration blindly; first establish migration-history/environment policy, then test clean install and upgrade paths. |
| AUD-07 | Quality automation | Repository code search found no `_test.go` files and no `.github/workflows` matches. This is a search result, not proof that every possible workflow/test path is absent; verify repository tree before finalizing. | High | Add unit/integration tests and CI quality gates after architecture decisions are stable. |
| AUD-08 | Service status documentation | Inventory has a minimal health endpoint and migrations; Order has migrations but no Go runtime/API. The README previously described both simply as planned. | Medium | README status was corrected to distinguish schema foundation, runtime, and business API. |

## 3. Additional schema observations

- The Order schema's initial unique constraint treats NULL variant IDs using PostgreSQL's default NULL-distinct behavior. Migration 000002 replaces it with a unique index using `NULLS NOT DISTINCT`, so duplicate order lines with the same product and a NULL variant are prevented after that migration.
- Order items retain SKU and product-name snapshots, but the current schema does not yet show unit-of-measure, price-list/version, discount, tax, or richer commercial snapshot semantics. These belong in E1-E4 domain and data-model decisions, not ad-hoc columns.
- Catalog, Inventory, and Order identifiers are intentionally not connected by cross-database foreign keys in the inspected design. This is consistent with database-per-service ownership, but requires explicit contract validation and reconciliation.
- The Inventory migration baseline found in `docs/database-schema-audit.txt` is stale relative to the current migration directory: the audit extract describes an earlier `inventories` key using `warehouse_id + product_id`, while the current repository schema matrix records a later variant-oriented design. Rebuild the schema audit directly from each current migration file before treating the old audit text as authoritative.
- The source PDF models contain broader enterprise concepts than the current physical schemas. The present Catalog/Inventory/Order schema should be treated as an early implementation subset, not an enterprise-complete logical model.

## 4. Architecture and implementation decisions still required

1. Complete E0 visual verification of every distinct source-model diagram and record explicit PK/FK/cardinality only when visible.
2. Finish E1 business capability, actor, lifecycle, policy, and exception analysis.
3. Finish E2 bounded-context ownership, aggregate boundaries, and cross-context contracts.
4. Finish E3 canonical logical model, including party/customer/supplier, product and variant, warehouse/location, inventory identity, procurement, sales, fulfillment, pricing, costing, billing, payment, and operational records.
5. Finish E4 physical schema decisions, including inventory dimensions (location/bin, lot/serial, owner, condition), reservation lifecycle, order snapshots, status history, and data retention.
6. Finish E5 ADRs, API/event contracts, idempotency, outbox/inbox, saga, and failure/reconciliation semantics.
7. Finish E6 safe migration and data-transition strategy before production schema changes.

## 5. Verification gate

This pass is static inspection only. None of the following is claimed as verified: Go compilation, automated tests, SQL syntax against PostgreSQL, clean migration execution, rollback behavior, Docker Compose startup, API behavior, concurrency safety, or event-driven integration.

The next implementation checkpoint must run those checks in a reproducible local environment and record exact commands and outcomes.


## 6. Critical Inventory migration-sequence incompatibility

The current files `000001_create_inventory_schema.up.sql` and `000002_refine_inventory_schema.up.sql` are not mutually compatible as a clean-install sequence:

- Migration 000001 already declares `inventories.product_variant_id UUID NOT NULL`.
- Migration 000001 already declares `uq_inventory_warehouse_variant` and `uq_inventory_id_variant`.
- Migration 000001 already declares `reservation_items` with `inventory_id` and the `fk_reservation_inventory` relationship; it does not declare the legacy `fk_reservation_inventory_product`, `uq_reservation_product`, or `reservation_items.product_id` that migration 000002 expects.
- Migration 000002 attempts to add `inventories.product_variant_id` again, drop `uq_inventory_warehouse_product`, drop `fk_reservation_inventory_product`, drop `uq_reservation_product`, and add `reservation_items.product_variant_id` again.
- These operations target a legacy schema state, not the schema actually produced by the current 000001 file. On a clean database, the duplicate-column operation alone is sufficient to fail the sequence.

**Disposition:** Critical migration-chain defect. Do not run the current Inventory migration sequence on a clean database until the intended canonical baseline and migration history are reconciled. Determine whether 000001 was edited after 000002 was authored, inspect every migration and down migration, then choose one of two safe paths:
1. If the project is still disposable/local and no shared database has applied the migrations, rebuild a coherent migration baseline and validate from an empty database; or
2. If any persistent environment has applied them, preserve applied migration history and add forward-only corrective migrations with an explicit data-preservation plan.

The repository's `docs/database-schema-audit.txt` is not an authoritative current-schema source: it describes an older Inventory baseline. The migration files themselves are the current evidence, and they must be audited as an ordered sequence.

## 7. Verification status update

The static review now confirms two independent critical migration defects: the Inventory migration chain is internally inconsistent, and the Order seed migration contains non-SQL shell/query text in a values list. Neither has been executed against PostgreSQL in this pass.


## Remediation status (continuation branch)

- [x] Catalog UpdateProduct handler now returns after writing an error response.
- [x] Advanced pagination total-pages calculation now uses the page size; helper tests added for boundary cases.
- [x] Catalog database port fallback aligned with Compose default.
- [x] Inventory health server uses configurable port (default 8082).
- [x] Inventory Go module path aligned to repository namespace.
- [x] Order seed migration malformed tuple repaired.
- [x] Inventory 000002 migration reconciled as no-op against current 000001 baseline; existing databases require migration-state inspection.
- [x] Makefile quality targets and GitHub Actions Go CI added.
- [ ] Run CI and resolve any failures.
- [ ] Validate clean database migrations and seeds against PostgreSQL 18.
- [ ] Run Catalog API integration and regression tests.
- [ ] Validate inventory schema/ledger invariants and reservation concurrency.
- [ ] Implement Order runtime/API only after domain contracts and business lifecycle are approved.
