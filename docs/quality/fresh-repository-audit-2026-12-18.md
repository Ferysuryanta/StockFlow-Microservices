# StockFlow — Fresh Repository and Architecture Audit (2026-12-18)

- **Baseline audited:** `main` at `2f8d875fbdeb79194175ca069fea889415cd2376` (merge of PR #10).
- **Audit branch:** `claude/gracious-feynman-76eist` (identical to `main` at audit start).
- **Scope:** Read-only audit. No source code, migration or CI file was changed by the audit itself.
- **Follow-up (same day):** Findings M1, M2, CI1 and D1–D3 were remediated with Option A, which the owner later refined to a documented no-op with baseline verification. See [ADR-008](../architecture/adr/ADR-008-inventory-migration-000003-remediation.md). Catalog findings C1–C6 were fixed on the same day with handler tests and PostgreSQL integration tests (see the E0 worklog). For C7, only the HTTP error mapping (`409` for a product in use) was fixed; the product-lifecycle decision (deactivate or delete) remains open (A4).
- **Evidence method:** Git/GitHub API inspection, full reading of service code and migrations, `make check`, ordered migration execution against a disposable PostgreSQL instance, and live HTTP probing of the Catalog Service against seeded data.

## Evidence limitations

| Limitation | Effect |
|---|---|
| No Docker daemon in the audit environment | Migrations were executed on a disposable **PostgreSQL 16.15** cluster, not PostgreSQL 18. No PG18-only feature is used by the migrations, so results are expected to transfer, but PG18 was not re-verified. |
| Original 42-PDF source archive not present (no `*.pdf` found anywhere on the filesystem) | No new E0 source evidence can be produced. No source attribute, key or cardinality has been added or inferred here. |
| No persistent developer database available | Upgrade safety of any existing local database cannot be assessed; only clean-install and ordered down/up behaviour were tested. |

---

## 1. Executive summary

StockFlow is a well-documented architecture programme with a **small implemented core**: one working Go service (Catalog), one Go health-endpoint skeleton (Inventory), schema-only Order, and no User/Identity, gateway, Kafka or Redis implementation. CI is green, but **CI is green partly because it does not run the migration chain the way a migration tool would**.

The three most important findings:

1. **P0 — Inventory migration chain is broken on clean install.** `000003_complete_inventory_constraints.up.sql` fails with `constraint "chk_movement_consistency" ... already exists`. Root cause: commit `6e41251` edited the already-committed `000001` in place to absorb `000003`'s changes, but kept `000003`. CI hides the defect because it applies `000001, 000002, 000004, 000005` and **skips `000003`**. Any real migration tool (`golang-migrate`, which the docs reference via `schema_migrations`) stops at version 3 in a dirty state.
2. **P1 — Catalog API returns HTTP 500 for ordinary client errors** (duplicate SKU, unknown category, malformed UUID, invalid category update) and **drops variant `attributes` in list/search responses**. All reproduced live (Section 3.2).
3. **P1 — Documentation drift.** Several documents state facts that are no longer (or never were) true of the code, e.g. "There is no 000003 migration file" for Inventory, "Order seed 000003 is corrupted", README roadmap rows "Automated testing" and "CI/CD" as *Planned*.

E0 remains **incomplete** and cannot materially progress without the source archive. The repository-audit portion (E0-E) can progress now, and this audit supplies evidence for several of its items.

**Recommended next engineering task:** *Migration-chain integrity remediation* — fix Inventory `000003` with a forward-safe approach (requires your decision, Section 12) and make CI execute every migration in order with `golang-migrate`, including an up → down → up round-trip. Bundle second: Catalog error-mapping/attribute defect fixes with handler tests.

---

## 2. Current repository state

### 2.1 Branches (remote, compared with `main`)

| Branch | Behind / Ahead of `main` | Assessment |
|---|---|---|
| `main` | — | Baseline. Last CI run `48843579593` on `2f8d875`: **success**. |
| `claude/gracious-feynman-76eist` | 0 / 0 | Current working branch. |
| `feature/stockflow-enterprise-single-pr` | 1 / 0 | Fully merged (PR #10). Safe to delete. |
| `docs/e0-commercial-variant-review` | 9 / 0 | Fully merged (PR #9). Safe to delete. |
| `docs/e0-h1-h2-visual-evidence` | 29 / 0 | Fully merged (PR #5). Safe to delete. |
| `docs/e0-source-register-deduplication` | 27 / 0 | Fully merged (PR #6). Safe to delete. |
| `docs/fix-readme-enterprise-section` | 25 / 0 | Fully merged (PR #7). Safe to delete. |
| `feature/enterprise-enhancement-continuation` | 34 / 0 | Fully merged (PR #4). Safe to delete. |
| `docs/e0-enterprise-foundation-visual-review` | 15 / 5 | Diverged, but `git cherry` shows **0** unmerged patches; its 5 commits landed via PR #9. Tree diff vs `main` is only deletions of later work. Safe to delete after confirmation. |
| `feature/enterprise-audit-continuation` | 44 / 40 | PR #3 was **squash-merged** as `cac9032`; the 40 commits are represented in `main`. Tree diff vs `main` is only deletions of later docs. Do not merge; safe to delete after confirmation. |
| `feature/enterprise-reverse-engineering` | 46 / 6 | **Stale and dangerous.** 6 unmerged commits (`4511673`…`e854692`) that document the *old* Inventory 000002 conflict and revert later fixes (its tree re-introduces the old failing `000002` and the old Order seed). Never merge. Keep only as historical reference or delete after confirmation. |

No open pull requests. PRs #1–#10 are all merged (PR #1 and #2 share the same head branch).

### 2.2 Directory structure (actual)

```
.github/workflows/ci.yml           Go checks (catalog, inventory) + migration smoke
Makefile                           fmt / test / vet / check
docker-compose.yml                 PostgreSQL 18 only
infrastructure/postgres/init/      per-service DB + role creation
services/catalog-service/          Go: cmd, internal/{config,domain,handler,repository,service}, migrations
services/inventory-service/        Go: cmd/api/main.go (health only), migrations
services/order-service/            migrations only (no go.mod, no code)
docs/                              ~5,800 lines across 70+ Markdown files
```

Absent: `services/user-service`, any Python code, Envoy configuration, Kafka/Redis in Compose, Dockerfiles for services, Kubernetes manifests, OpenAPI specifications.

### 2.3 CI

All ten most recent workflow runs are `success`. The workflow verifies exactly: gofmt, `go test -race`, `go vet` for Catalog and Inventory; and a hand-picked list of migration files on PostgreSQL 18 with six row-count assertions. See Section 6 for gaps.

---

## 3. Implementation status

### 3.1 Capability classification

| Capability | Status | Evidence |
|---|---|---|
| Catalog — Category CRUD | IMPLEMENTED (with defects) | Handlers, service, repository; live-probed. |
| Catalog — Product + variant create (transactional) | IMPLEMENTED (with defects) | `ProductRepository.Create` uses one transaction. |
| Catalog — Product get/update/delete | IMPLEMENTED (with defects) | Update covers product header only. |
| Catalog — Variant management (add/update/deactivate variant) | NOT STARTED | No endpoint; variants only created with product. |
| Catalog — List + basic search + advanced search | IMPLEMENTED (with defects) | Attributes lost in list/search (3.2). |
| Catalog — Health with DB ping | IMPLEMENTED | `GET /health`. |
| Inventory — Runtime | PARTIALLY IMPLEMENTED | `chi` router with `/health` only; no DB connection. |
| Inventory — Schema (warehouse, balance, reservation, movement) | PARTIALLY IMPLEMENTED | Migrations exist; chain broken at 000003. |
| Inventory — Stock receipt / adjustment / reservation / release / fulfil APIs | NOT STARTED | No code. |
| Inventory — Reservation expiry worker | DOCUMENTED ONLY | ADR-003. |
| Order — Schema + seed | PARTIALLY IMPLEMENTED | Migrations apply and round-trip cleanly. |
| Order — Runtime / API / lifecycle | NOT STARTED | No Go module. |
| User / Identity (Python) | NOT STARTED | No directory or code. README says *Planned*. |
| API Gateway (Envoy) | PROPOSED | No configuration. |
| Kafka, Outbox/Inbox, Saga | PROPOSED | Documented only. |
| Redis | PROPOSED | Not in Compose. |
| AuthN/AuthZ | NOT STARTED | Catalog endpoints are unauthenticated. |
| Observability (structured logs, metrics, tracing) | NOT STARTED | `log.Printf` only. |
| Local orchestration | PARTIALLY IMPLEMENTED | Compose runs PostgreSQL only; services run from host. |
| CI | IMPLEMENTED (incomplete coverage) | Section 6. |
| Party, Procurement, Sales, Fulfillment, Pricing, Billing, Payment, Reporting | PROPOSED | Bounded-context map / ADR-005, -007 only. |

### 3.2 Catalog defects reproduced live

Catalog binary built from `main`, run against the seeded `catalog_db`:

| # | Request | Observed | Expected | Root cause |
|---|---|---|---|---|
| C1 | `GET /api/v1/products?limit=1` | variant `"attributes": null` | seeded attributes | `domain.ProductVariant.Attributes` has JSON tag `attribute`; list/search queries build JSONB key `attributes`, so `json.Unmarshal` silently ignores it (`internal/domain/product.go:20`). `GET /products/{id}` is unaffected (scans directly). |
| C2 | `GET /api/v1/products/not-a-uuid` | 500 | 400 | No UUID validation on path IDs; PostgreSQL `22P02` falls through to default 500. Same for PUT/DELETE. |
| C3 | `POST /products` with existing SKU | 500 | 409 | `ErrProductSKUAlreadyExists` is mapped in the repository but **missing from `writeProductError`** (`internal/handler/product_handler.go`). |
| C4 | `POST /products` with unknown `category_id` | 500 | 400/422 | Repository checks constraint name `product_category_id_fkey`; PostgreSQL's generated name is `products_category_id_fkey`. |
| C5 | `POST /products/search` with `{}` | `pagination.limit = 0` | `10` | Handler echoes `request.Limit` instead of the normalised `result.Limit`. |
| C6 | `PUT /categories/{id}` with empty name | 500 | 400 | `ValidateCategoryInput` returns plain errors not wrapped with `ErrInvalidCategoryInput`. `POST /categories` returns 400 for **every** error, including DB failures and duplicate slug (should be 409). |
| C7 | `DELETE /products/{id}` (product with stocked variants) | 204; variants hard-deleted | Business decision | Inventory still holds balances for those variant IDs (seed: 55 and 50 units). No cross-service guard exists. Also `ErrProductInUse` is not mapped in `writeProductError` (would be 500). See Finding A4. |

Additional code observations (not live-reproduced): no graceful shutdown or write/idle timeouts in `main.go`; `config.Load` reads `../../.env` relative to the working directory and reuses `POSTGRES_HOST_PORT` as the DB port; `CategoryRepository` interface in the service package is declared but unused (service depends on the concrete type, blocking unit tests); advanced-search 400 response echoes decoder error detail.

---

## 4. Architecture assessment

| ID | Finding | Severity |
|---|---|---|
| A1 | Documentation describes a 16-context enterprise map (`bounded-context-map.md`) while code implements ~1.5 contexts. This is acceptable **only** if every document labels status; most E-series docs do, README roadmap does not (A5). | Info |
| A2 | ADR-001 (single warehouse) vs schema: schema is already warehouse-keyed (`uq_inventory_warehouse_variant`). Consistent with ADR's "do not block multi-warehouse" consequence. ADR-006 (ledger + balance projection) is *Proposed*, yet the migration already encodes a ledger-plus-balance model. The ADR should be decided, not left implicit. | Medium |
| A3 | `inventories.product_id` duplicates the Catalog variant→product relationship with no consistency mechanism. Acceptable as a denormalised read hint only if documented as such. | Low |
| A4 | Catalog product deletion is a hard delete of master data that other contexts reference by ID (Inventory balances, Order item snapshots). Under database-per-service there is no FK to stop it. Master data should normally be **deactivated**, not deleted, once referenced. This is an E1/E2 business-rule decision (product lifecycle). | High (data integrity) |
| A5 | `reservations.order_id UNIQUE` permits exactly one reservation per order for all time; after `EXPIRED`/`CANCELLED` an order can never re-reserve. ADR-006 lists this as open. Must be decided before any Inventory API is built. | Medium |
| A6 | No service is containerised; Compose has only PostgreSQL. Local-first is satisfied for the database only. | Low (for now) |
| A7 | No API contract artefacts (OpenAPI). `docs/api/*.md` are prose. Contract drift (C1, C5) went undetected. | Medium |

The bounded-context map, ownership rules and "a context is not automatically a microservice" deployment rule are sound and consistent with the master strategy. No change to the approved architecture direction is recommended.

---

## 5. Database and migration assessment

### 5.1 Ordered execution results (PostgreSQL 16.15, each file in its own transaction, `ON_ERROR_STOP`)

| Service | Up (all files in order) | Down (reverse order) | Up again |
|---|---|---|---|
| Catalog (000001–000002) | OK | OK — no tables left | OK |
| Inventory (000001–000005) | **FAIL at 000003**: `constraint "chk_movement_consistency" for relation "stock_movements" already exists` | Ran OK, but from an unrealistic state (a tool would be dirty at v3) | **FAIL at 000003** |
| Order (000001–000003) | OK | OK — no tables left | OK |

### 5.2 Root cause of the Inventory failure

- `d367b1f` (initial commit): `000001` had neither `chk_movement_consistency` nor `CANCELLED`.
- `6e41251`: `000001` was **edited in place** to include both, while `000003` (which adds them) was retained.
- Later, `000002` was converted to a no-op for the same class of reason.
- Therefore two incompatible histories may exist: (a) databases created from the original `000001` that applied `000003` successfully; (b) clean installs from current files, which cannot pass `000003`.

### 5.3 Other migration observations

| ID | Observation | Severity |
|---|---|---|
| M2 | `000003.down` drops `chk_movement_consistency`/`chk_movement_metadata` and removes `CANCELLED` — constraints that current `000001` owns. Rolling back to v2 produces a schema **weaker** than `000001` declares. | High (paired with M1) |
| M3 | Seeds are versioned migrations (catalog 000002, inventory 000004–5, order 000003). Seed data will be applied to every environment that runs migrations, including any future production-like one. Separate reference data from demo data. | Medium |
| M4 | Seed semantics are internally inconsistent across services: orders in `CONFIRMED`/`PROCESSING`/`COMPLETED` have no reservations, no reserved quantity and no `FULFILL` movements. Fine for demo data; must not be used as evidence of business behaviour. | Low |
| M5 | `docker-compose` init creates per-service owner roles, but CI and the docs apply migrations as the superuser. Ownership of tables created by migrations has not been verified against runtime roles. | Medium |
| M6 | Order totals and item subtotals are not constrained (`subtotal_amount = quantity * unit_price`, header = Σ items). Correct to enforce in the domain layer; currently there is no domain layer. | Info |
| M7 | Catalog `000001` uses `gen_random_uuid()` without `pgcrypto` (fine on PG13+); Order `000001` creates `pgcrypto` unnecessarily. Harmless inconsistency. | Info |

---

## 6. CI/CD and testing assessment

| Item | State |
|---|---|
| Go format / vet / race tests | Present and passing locally (`make check`: all OK on Go 1.27.3). |
| Unit test depth | **One** test function in the whole repository (`TestCalculateTotalPages`). No handler, service-validation or repository tests. Inventory has no tests. |
| Integration / API tests | None. Every defect in 3.2 would have been caught by a basic handler test against PostgreSQL. |
| Migration smoke | Applies a **hand-picked list** of files with `psql`; skips Inventory `000003`; no down-migration test; no use of the actual migration tool; no `schema_migrations` version assertion. |
| Coverage reporting | None. |
| Python / Order | Not in CI (nothing to build). |
| Dependency / security scanning | None (e.g. `govulncheck`). |

**The CI design flaw is more important than any individual defect:** a migration smoke test that enumerates files manually can silently skip a broken file. CI must discover migrations from the directory and run them with the same tool used locally.

---

## 7. E0–E9 progress

| Phase | Status | Notes |
|---|---|---|
| E0 Source intelligence | **IN PROGRESS** | E0-A: only the SHA-256 grouping item is ticked. E0-B/C/D blocked on the source archive. E0-E (repository audit) can now be largely evidenced by this report (migrations up/down inspected; handlers/services/repositories inspected; capabilities classified). E0-F partially: critical migration/code defects now have reproducible evidence. Persistent-DB state remains unverified. |
| E1 Business process | DOCUMENTED (first pass) | `e1-process-validation-register.md`; invariants not validated with a business owner. |
| E2 Domain architecture | DOCUMENTED (working proposal) | Context map + ADR-005/006/007 Proposed. |
| E3 Canonical logical model | DOCUMENTED (draft) | `canonical-logical-data-model.md`. |
| E4 Physical DB architecture | PARTIAL (as-built only) | Existing schemas pre-date E3. |
| E5 API/event architecture | NOT STARTED | No OpenAPI, no event catalogue. |
| E6 Migration & rollout | PARTIAL | Strategy doc exists; chain defect open. |
| E7 Core implementation | PARTIAL | Catalog only. |
| E8 Distributed reliability | NOT STARTED | — |
| E9 Production readiness | NOT STARTED | CI baseline only. |

### E0 — what can be completed without new business input or the archive

1. E0-E: tick "migrations inspected in full, including ordered up/down behaviour" after the Inventory chain decision is recorded.
2. E0-E: "Implemented, partial, planned and unverified capabilities distinguished" — Section 3.1 provides it.
3. E0-E: ADR 001–004 revalidation (read and mark Valid / Superseded / Needs decision).
4. E0-F: record defects C1–C7 and M1–M3 with severity in the evidence matrix.
5. Correct stale documents (Section 8, D-items).

### E0 — what is blocked

- All of E0-A (except hashing), E0-B, E0-C, E0-D: require the 42-PDF archive. **Action for you:** make the archive available (for example, commit it to a private `source-archive` location or attach it to a session).
- "Local database migration history and actual schema state inspected": requires access to your persistent local database (`schema_migrations` and `\d` output).

---

## 8. Critical findings (consolidated)

| ID | Finding | Severity | Type |
|---|---|---|---|
| M1 | Inventory `000003` fails on clean install; `000001` was edited in place | **P0** | Defect |
| CI1 | Migration smoke test skips `000003`; does not use the migration tool; no down test | **P0** | Process |
| M2 | Inventory `000003.down` weakens the `000001` schema | P1 | Defect |
| C1 | Variant attributes lost in list/search | P1 | Defect |
| C3, C4 | Duplicate SKU / unknown category → 500 | P1 | Defect |
| C2, C6 | Malformed UUID / invalid category update → 500; create-category maps all errors to 400 | P1 | Defect |
| A4/C7 | Hard delete of referenced product master data | P1 | Design decision |
| T1 | Almost no automated tests | P1 | Quality |
| D1 | `current-state-gap-and-migration.md`: says Inventory has no `000003`, says Inventory `000002` is not clean-install safe, says Order seed is corrupted — all stale/incorrect | P1 | Docs |
| D2 | README roadmap lists "Automated testing" and "CI/CD" as *Planned*; Inventory as *Planned* (it is partial) | P2 | Docs |
| D3 | `engineering-quality-gate.md` and E0 worklog record migration smoke as passing for "Inventory migrations" without noting `000003` is excluded | P2 | Docs |
| C5 | Advanced search echoes request limit | P2 | Defect |
| A5 | One reservation per order forever | P2 (blocks Inventory API) | Design decision |
| M3 | Demo seeds shipped as versioned migrations | P2 | Design |

---

## 9. Risk assessment

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| A developer runs `migrate up` for Inventory and gets a dirty DB at v3 | High (any first real use) | Medium | Fix M1 + CI1 first. |
| A persistent local DB already diverged from current files | Unknown | High | Inspect `schema_migrations` and schema before any remediation migration; do not assume. |
| Building Inventory APIs on an unapproved model (reservation per order, stock grain) | Medium | High (rework, data migration) | Close A5 and ADR-006 decisions before coding Inventory. |
| Product hard delete orphans stock and order references | Medium once multiple services run | High | Decide product lifecycle (deactivate vs delete). |
| Documentation volume outpacing code; docs asserting stale facts | High (already observed) | Medium | Docs changes must cite a verifiable artefact; add a doc-drift checklist to PR template. |
| E0 indefinitely blocked on missing archive | High | Medium | Restore archive, or explicitly scope E0 closure to available evidence with recorded limitation. |

---

## 10. Recommended next steps (in order)

> Superseded after PR #11: see [Architecture Audit v2 and Execution Plan](architecture-audit-v2-2026-12-18.md) for the current plan. Sections 10–12 are kept as history.

1. **Decide the Inventory 000003 remediation approach** (Section 12) — your decision required.
2. Implement migration-chain integrity: fix `000003` (+ `.down`), and replace the CI file list with `golang-migrate` running every migration, asserting the final version, and performing up → down → up.
3. Fix Catalog defects C1–C6 with handler-level tests (no domain decisions involved). Treat C7/A4 separately as a business decision.
4. Correct stale documentation D1–D3 against this audit.
5. Restore the source archive to unblock E0-A…D; in parallel, close E0-E items that are evidence-complete.
6. Take the Inventory domain decisions (stock grain, reservation-per-order, ADR-006 approval) through E1/E2 gates before writing Inventory business APIs.

## 11. Prioritised backlog

| Priority | Item | Depends on | Pre-empts domain decisions? |
|---|---|---|---|
| P0 | Inventory 000003 remediation (M1, M2) | Decision in §12 | No |
| P0 | CI: run migrations with `golang-migrate`, directory-discovered, up/down/up, version assertion (CI1) | — | No |
| P1 | Catalog error mapping + UUID validation + attributes tag + search limit (C1–C6) + tests | — | No |
| P1 | Catalog handler/service test harness (interfaces for repositories, PostgreSQL-backed integration test in CI) | — | No |
| P1 | Docs drift corrections (D1–D3) | — | No |
| P1 | Product lifecycle decision: deactivate vs delete referenced master data (A4) | Business input | **Yes** — E1 |
| P1 | Restore E0 source archive | You | — |
| P2 | Inventory decisions: reservation cardinality (A5), stock grain, ADR-006 approval | E1/E2 | **Yes** |
| P2 | Separate demo seeds from schema migrations (M3) | — | No |
| P2 | Verify runtime DB roles vs table ownership (M5) | — | No |
| P2 | Catalog server hardening: graceful shutdown, timeouts, structured logging | — | No |
| P2 | OpenAPI contract for Catalog (A7) | — | No |
| P3 | Delete fully-merged remote branches (§2.1) | Your confirmation | No |

## 12. Recommended next engineering task

**Task: Migration-chain integrity remediation (Inventory) and migration-tool-based CI.**

Why first: it is the only P0 defect, it blocks every future Inventory slice, it does not pre-empt any domain decision, and it fixes the CI blind spot that allowed it.

Decision required before implementation — options for Inventory `000003`:

| Option | Description | Clean install | DB at v3 via original history | DB stuck dirty at v3 | Trade-off |
|---|---|---|---|---|---|
| **A (recommended)** | Rewrite `000003.up` to be idempotent (`DROP CONSTRAINT IF EXISTS` then `ADD`), and rewrite `000003.down` as a no-op (because `000001` owns these constraints now) | Passes | No change in end state | `migrate force 2` then `up` succeeds | Edits a migration file — justified because the current file **cannot have succeeded** against the current `000001`; end state is identical for both historical paths. Documented in an ADR/changelog. |
| B | Leave `000003` untouched; add `000006` | Still fails at v3 | — | — | Does not fix clean install. Rejected. |
| C | Squash Inventory migrations into a new baseline | Passes | Requires manual re-baselining | Requires manual work | Only valid if every Inventory database is disposable. Needs your confirmation. |

Definition of Done for the task:
- `migrate up`, `migrate down -all`, `migrate up` succeed for Catalog, Inventory and Order on PostgreSQL 18 in CI, with migrations discovered from the directory.
- `schema_migrations` version asserted per service; seed row counts still asserted.
- Inventory final schema verified to contain `chk_movement_consistency`, `chk_movement_metadata`, and `CANCELLED` in `chk_reservation_status`.
- A documented procedure for an existing local database: inspect `schema_migrations` (version, dirty flag) and constraints before running anything.
- `current-state-gap-and-migration.md`, quality gate and E0 worklog updated with the verified result.
