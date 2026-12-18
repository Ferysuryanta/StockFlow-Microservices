# StockFlow — Architecture Audit v2 and Execution Plan

- **Baseline:** `main` at `867dd033511f4d569dd7f2e83100b783b9076a92` (merge of PR #11). CI on this commit: **success**.
- **Supersedes:** the "Recommended next steps", "Prioritised backlog" and "Recommended next engineering task" sections of [`fresh-repository-audit-2026-12-18.md`](fresh-repository-audit-2026-12-18.md). Its findings remain valid as history.
- **Status:** **Accepted** by the project owner on 2026-12-18 (plan and milestone order M0 → M1 → M2 → M3). M0 delivered. M1 delivered (four lifecycle rules approved 2026-12-18; [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)). M2 decisions approved 2026-12-18 ([ADR-006](../architecture/adr/ADR-006-inventory-ledger-and-balance.md) Accepted; [migration plan](../database/inventory-m3-migration-plan.md); [API draft](../api/inventory-api-draft.yaml)). M3 is split into **M3a** (core ledger, quantity type, Catalog variant endpoint) and **M3b** (returns, inspection, scrap). See the E0 worklog.
- **Nature:** Assessment and plan only. No source code, migration or Git history was changed to produce it.
- **Evidence labels:** **[V]** verified by execution in this audit; **[R]** verified by reading code or docs; **[D]** stated only in documentation, not verified; **[U]** unknown.

## 0. Method and limits

| Activity | Evidence |
|---|---|
| Code, migrations, CI, Makefile, Compose read in full | [R] |
| `make check`, migration round-trip, Catalog integration tests | [V] CI run on `867dd03` and local runs |
| Ledger/balance invariant probed on a migrated, disposable Inventory DB | [V] PostgreSQL 16.15, Section 3.2 |
| ADR-001…008, bounded-context map, canonical logical model, E1 register, enhancement backlog, business requirements, source inventory/register, E0 DoD/evidence matrix, C4/communication/payment docs compared with code | [R] |
| Source PDF archive | **Not available** in this environment ([U]) |
| Developer / Compose databases | **Not accessible** ([U]) |

---

## 1. Completed work that must be preserved

These items are verified and form the project baseline. Change them only with a demonstrated, material reason recorded in an ADR.

| # | Asset | Why it must be preserved | Evidence |
|---|---|---|---|
| P1 | **Database-per-service with no cross-database FKs** (ADR-004) | Core ownership principle; every schema follows it | [R] migrations; cross-service IDs are plain UUIDs |
| P2 | **Catalog layered structure** (`handler → service → repository`, DTOs separated from domain) | Clean, testable; the template for the other Go services | [R] |
| P3 | **Catalog transactional product + variant creation** | Correct atomicity for the aggregate | [R] `ProductRepository.Create` |
| P4 | **Catalog error contract** (JSON `{"error"}`, 400/404/409/500, UUID validation) | Fixed and tested in PR #11 | [V] 24 handler cases, 4 PostgreSQL integration tests |
| P5 | **Migration chain integrity**: ADR-008, Inventory `000003` verification-only no-op, `scripts/migration-roundtrip.sh`, golang-migrate in CI | Prevents the class of defect that hid M1 | [V] |
| P6 | **CI quality gate**: gofmt, `go test -race`, `go vet`, PG18 round-trip, seed and constraint assertions | Only automated safety net | [V] |
| P7 | **Inventory schema invariants already in the DB**: non-negative quantities, `reserved ≤ on_hand`, generated `quantity_available`, movement-type/delta consistency, idempotency-key uniqueness | Correct foundations for a ledger | [R] `000001` |
| P8 | **Order snapshots**: SKU, product name and unit price copied into `order_items`; `NUMERIC(19,2)` money with currency | Matches the "committed transactions snapshot commercial values" rule | [R] |
| P9 | **Local-first Compose**: PostgreSQL bound to `127.0.0.1`, per-service DB roles, no secrets committed | Satisfies NFR-001/002 | [R] |
| P10 | **Governance artefacts**: bounded-context map ownership rules, E1 cross-process invariants, evidence labels [S]/[I]/[P]/[U], ADOPT/ADAPT/DEFER/REJECT method, E0 DoD, enhancement-backlog delivery rule | Sound and consistent with the master strategy | [R] |
| P11 | **Accepted ADRs 001–004 and 008** | Approved decisions; clarifications for DI-1…DI-3 added in M0 without changing any decision | [R] |

---

## 2. Incomplete work to continue

| Workstream | Current state | What remains | Blocked by |
|---|---|---|---|
| **E0 source evidence** | 34 content groups / 42 files listed; 17 groups "first-pass completed", others first-pass with deltas open | Exhaustive transcription, PK/FK, cardinality, variant deltas, source→canonical mapping, ADOPT… decisions with rationale | **Source archive** (Section 5) |
| **E0-E repository audit** | Migrations up/down evidenced (ADR-008); code inspected; capabilities classified | Revalidate ADRs 001–004 (done here, Section 3.1, pending your acceptance); inspect developer DB state | Your local DB |
| **E1 business validation** | 13 processes catalogued; 4 lifecycle worksheets; BQ-001…010 all **Open** | Decisions from a business owner, starting with BQ-001/002/003 and product lifecycle | **Your decisions** |
| **E2 domain architecture** | Context map and ADR-005/006/007 **Proposed** | Approve ADR-006 (inventory ledger) and ADR-007 (integration) at least for the Inventory–Catalog–Order slice | E1 decisions |
| **E3/E4 data model** | Canonical logical model drafted; physical schemas pre-date it | Reconcile Section 3.3 divergences for the next slice | E2 |
| **E5 contracts** | None (no OpenAPI, no event catalogue) | Catalog OpenAPI; Inventory contract for the next slice | E2/E4 for Inventory |
| **Catalog** | Implemented; lifecycle undecided; runtime not hardened | Product lifecycle (A4/C7); ENH-015 runtime readiness | Lifecycle decision |
| **Inventory runtime** | `/health` only; no DB connection | Everything | E1/E2/E4 gate (milestone M2) |
| **Order runtime** | Schema only | Everything | Reservation and order-lifecycle decisions |
| **User/Identity (Python)** | Not started | Scope (IAM only), stack, auth model | BQ-009, M5 |

---

## 3. Technical debt and architectural inconsistencies

### 3.1 Decision inconsistencies (documents disagree with each other)

| ID | Inconsistency | Evidence | Recommended resolution (no decision changed) |
|---|---|---|---|
| DI-1 | **ADR-001 "single warehouse" is Accepted**, but **BQ-001 "single facility vs multiple sites"** is still **Open**. ADR-005 (Proposed) models Warehouse as a facility type, while the schema has a standalone `warehouses` table. | [R] | Keep ADR-001 as the *Phase 1 operating assumption*; record that the schema is already warehouse-keyed and therefore multi-warehouse-capable. Close BQ-001 by referencing ADR-001. Keep Facility modelling (ADR-005) deferred. |
| DI-2 | **ADR-003 "15-minute expiry" is Accepted**, but **BQ-003 reservation timing/expiry** is **Open**. The schema only checks `expires_at > created_at`; a 30-day expiry is accepted. | [V] | Keep 15 minutes as an application policy parameter (not a DB constraint). Narrow BQ-003 to the open parts: timing (confirmation vs allocation), partial allocation, re-reservation. |
| DI-3 | **ADR-004** names a "User" service owning persistence, while ADR-005 and the handover separate **IAM** from **Party**. "User Service" risks becoming the oversized user/customer entity the handover forbids. | [R] | Clarify in ADR-004 that the Python service is **Identity & Access only** (credentials, IAM roles, memberships). Customer/supplier/employee identity belongs to Party (ADR-005). |
| DI-4 | **ADR-006 (ledger + balance) is "Proposed — not approved"**, yet the Inventory schema already implements a ledger + balance model. | [R] | Approve ADR-006, with amendments from Section 3.2, before the first Inventory API (M2). |
| DI-5 | **`reservations.order_id UNIQUE`** permits one reservation per order **for all time**. Recorded as open in ADR-006 and audit A5. | [V] | Decide in M2/M4 (re-reservation after expiry or cancellation). |

### 3.2 Data-integrity gaps verified on the actual schema

Tested on a disposable PostgreSQL 16.15 database migrated to v5 [V]:

| Probe | Result | Risk |
|---|---|---|
| Seed balances vs Σ movement deltas | **Reconcile** (0 mismatches) | — |
| Change `quantity_on_hand` with no movement | **Accepted** | Balance can drift from the ledger |
| Insert a movement without changing the balance | **Accepted** | Ledger can drift from the balance |
| `UPDATE` / `DELETE` a posted movement | **Accepted** | Violates the E1 invariant "historical postings are not silently deleted" |
| Triggers in the database | **None** | All ledger rules depend on application code that does not exist yet |

This is not a defect today, because nothing writes stock. It is the **most important design decision before any Inventory write API**: which ledger guarantees the database enforces (for example append-only movements and balance updated in the same transaction), and which the application enforces.

### 3.3 Logical model vs physical schema

| Area | Canonical logical model | Actual schema | Assessment |
|---|---|---|---|
| **Quantity / UOM** | `UnitOfMeasure`, `UOMConversion` | All quantities are `BIGINT` with no unit (`inventories`, `stock_movements`, `order_items`) | **High.** The target business includes grocery and wholesale, which sell by weight or volume and by pack/case. Integer, unit-less quantities cannot represent 1.25 kg or a carton of 12. This must be decided before the Inventory API. |
| Category | `ProductCategoryAssignment` (many) | `products.category_id` single FK | Acceptable for Phase 1; record it as a simplification. |
| Product features | `FeatureType`, `ProductFeature` | `product_variants.attributes JSONB` | Acceptable for Phase 1; unvalidated free-form JSON. |
| Identifiers | `ProductIdentifier` | `sku`, `barcode` columns | Acceptable for Phase 1. |
| Movement | `InventoryMovement` + `InventoryMovementLine` | Single-row `stock_movements` | Needs a decision: a multi-line receipt/adjustment document vs one row per line. Affects idempotency and audit. |
| Movement source | "traceable to a source document" (E1) | `reference_id UUID` without type | Add a source-document type before posting starts. |
| Facility | `Facility` hierarchy, `StorageLocation` | `warehouses` | Consistent with ADR-001 (DI-1). |
| Order | `OrderStatusHistory`, `OrderAddressSnapshot`, `OrderRole` | Absent | Expected; Order has no runtime yet. |
| Customer | Party (ADR-005) | `orders.customer_id` UUID with no owner | Party/IAM not built; acceptable while Order is schema-only. |

### 3.4 Code and platform debt

| ID | Debt | Location | Priority |
|---|---|---|---|
| TD-1 | Product hard delete of referenced master data (A4/C7) | `product_repository.go:628` | P1 (decision pending) |
| TD-2 | No graceful shutdown or write/idle timeouts | `catalog-service/cmd/api/main.go:86,92`; Inventory `main.go:34,40` | P2 (ENH-015) |
| TD-3 | `.env` loaded relative to the working directory; DB port read from `POSTGRES_HOST_PORT` | `config.go:17,20` | P2 |
| TD-4 | Unstructured `log.Printf`; no request/correlation IDs | All services | P2 |
| TD-5 | No authentication on any endpoint | Catalog | P1 before any non-local exposure |
| TD-6 | Demo seed data shipped as versioned migrations (M3) | 8 seed `INSERT`s across 4 seed migrations | P2 |
| TD-7 | Runtime DB roles vs migration owner not verified (M5) | `infrastructure/postgres/init` | P2 |
| TD-8 | No OpenAPI contract | `docs/api/*` are prose | P2 |
| TD-9 | Services are not containerised; Compose runs PostgreSQL only | `docker-compose.yml` | P3 |
| TD-10 | **Documentation sprawl:** 65 Markdown files / ~6,300 lines vs ~2,800 lines of Go. Overlapping documents (for example `reverse-engineering/enterprise-capability-baseline.md` and `business-analysis/enterprise-capability-and-process-baseline.md`; `repository-traceability.md` and `repository-traceability-revalidation.md`). Several stale statements had to be corrected in PR #11. | `docs/` | P1. Drift is the most frequent defect class found so far. |
| TD-11 | Nine stale remote branches; `feature/enterprise-reverse-engineering` would reintroduce the broken migrations if merged | GitHub | P2 (needs approval to delete) |
| TD-12 | C4 container diagram marks Gateway/Kafka/Redis as *planned* but not User/Order, which are also not implemented | `c4-container.md` | P3 |

---

## 4. Critical issues requiring immediate attention

No P0 **defect** remains on `main`. The following are critical because they **block correct progress** or **risk data**:

| # | Issue | Why critical | Action needed |
|---|---|---|---|
| CR-1 | **Developer database state unknown** (Compose volume `stockflow-postgres-data`) | Migrations are verified only on disposable databases. A diverged local database could be migrated wrongly. | You run the read-only ADR-008 procedure once and share the output. |
| CR-2 | **Inventory decision gate not passed** (DI-4, Section 3.2, UOM, DI-5) | Building any Inventory write API before these decisions would encode unapproved business rules into data. | Milestone M2 |
| CR-3 | **Source evidence is not reproducible** (Section 5) | E0 cannot be completed or independently reviewed. | Restore the archive and record hashes. |
| CR-4 | **Product lifecycle undecided** (TD-1) | The first cross-service integrity risk; four recommendations are awaiting your approval. | Your decision → milestone M1 |

---

## 5. Missing source evidence

| ID | Gap | Evidence | Blocks (E0 DoD item) |
|---|---|---|---|
| SE-1 | **The 42-PDF archive is not in any accessible location** (repository, this environment) | No `*.pdf` on the filesystem; `variant-semantic-delta-review.md` cites an earlier `pdf.zip` | E0-A, E0-B, E0-C, E0-D, E0-F (all source items) |
| SE-2 | **No SHA-256 values are recorded anywhere in the repository** (0 occurrences of a 64-hex digest), although E0-A ticks "SHA-256 recheck identifies 34 unique content groups" | `grep` over `docs/reverse-engineering` | E0-A "stable source identifiers"; independent reproduction. The ticked item is not reproducible. |
| SE-3 | **Filename mismatch:** `h1-h2-initial-catalogue.md` and `h1-h2-visual-evidence-checkpoint.md` cite `h1(1)(1).pdf` and `h2(1)(1).pdf`, which are **not** among the 42 registered filenames (`h1.pdf`, `h1 (1).pdf`, `h1(1).pdf`, …) | [R] | Traceability of every H1/H2 observation |
| SE-4 | No entity/attribute transcription table in the matrix format (file, page, marker, evidence, confidence) for any source family; reviews are prose "first-pass" | [R] | E0-A "every entity and attribute recorded with source file/page" |
| SE-5 | PK/FK markers and connector cardinalities not tabulated | [R] | E0-B |
| SE-6 | Adoption decisions exist for ~32 rows but without per-concept source page references | [R] `adoption-decision-matrix.md` | E0-D "every decision has rationale, target context" with evidence |
| SE-7 | 17 of 34 groups are still "first-pass with deltas open" (H1, H2, Inventory, Orders, Shipment, Billing, Payment, Customer, …) | [R] `source-model-inventory.md` | E0-A variant comparison |

**What can be done without the archive:** correct the E0-A tick (SE-2) to "not reproducible until hashes are recorded", and register SE-3 as an open question. **What I need from you:** upload the archive (for example to a private, non-public location in the repository such as `source-archive/`, or attach it to a session), or confirm that E0 should close with a documented evidence limitation.

---

## 6. The most valuable next engineering milestone

**Recommendation: the "Inventory Stock Ledger" slice (milestone M3), preceded by its decision gate (M2).**

Rationale:

- StockFlow is an *inventory* platform, but it records no stock change through any API today. Catalog is the only working service, and it is not the core of the product.
- The ledger is the foundation that Procurement (goods receipt), Order (reservation), Fulfillment (dispatch), Costing (valuation) and Reporting (stock turnover) all depend on.
- Its correctness risks (Section 3.2, UOM, idempotency, concurrency) are well understood. A narrow slice (receipt + adjustment + balance/movement queries) can be built **without** Kafka, Order or Party. This respects "no decorative technology".
- Reservation is deliberately **excluded** from M3. It depends on the order lifecycle and DI-5, and putting it into M3 would pull Order, expiry workers and Saga decisions forward.

Product lifecycle (M1) is smaller and should go first, because Inventory must know which variants may receive stock.

---

## 7. Prioritised execution plan

Approval points are marked **⛔ approval**. Nothing past an approval point starts without your explicit go-ahead.

```mermaid
flowchart LR
  M0[M0 Baseline governance] --> M1[M1 Catalog product lifecycle]
  M0 --> M2[M2 Inventory decision gate]
  M1 --> M3[M3 Inventory stock ledger slice]
  M2 --> M3
  M3 --> M4[M4 Reservation and order lifecycle design]
  M4 --> M5[M5 Order runtime and IAM foundation]
  E0[E0 source evidence track] -.parallel.-> M2
```

### M0 — Baseline governance (documentation only, low risk)

| | |
|---|---|
| **Deliverables** | (1) This Audit v2 accepted. (2) Decision-consistency fixes DI-1…DI-3: ADR clarifications plus BQ-001/003 updates, no decision changed. (3) E0 DoD correction for SE-2 and open question for SE-3. (4) Documentation consolidation plan for TD-10: index of authoritative docs; superseded docs marked, not deleted. (5) Stale-branch report with a deletion proposal. |
| **Dependencies** | None |
| **⛔ approval** | Branch deletion (destructive Git). Any ADR wording change that alters a decision. |
| **Acceptance criteria** | No document states a decision as both Accepted and Open. Every superseded document links its successor. E0 DoD ticks are reproducible from repository content. |
| **DoD** | Docs merged via PR; CI green; README links updated; no code or migration change. |

### M1 — Catalog product lifecycle (code + forward migration)

| | |
|---|---|
| **Deliverables** | ADR-009 product lifecycle. Catalog forward migration `000003`, which widens the status CHECKs and sets DRAFT as the default for new products only; existing rows stay ACTIVE. Status-transition endpoints for product and variant. DELETE allowed only for DRAFT, otherwise 409. Tests. API docs. Event `ProductVariantStatusChanged` *specified* (E5 document), not implemented. Plus ENH-015 runtime hardening: timeouts, graceful shutdown, structured logging. |
| **Dependencies** | **⛔ approval** of the four lifecycle recommendations (hard delete only in DRAFT; DRAFT/ACTIVE/DISCONTINUED/INACTIVE; sales rules for remaining stock; no SKU reuse) |
| **Acceptance criteria** | Invalid transitions rejected with 409/400. Hard delete of a non-DRAFT product is impossible through the API. Migration round-trip passes. Existing seed data unchanged (10/20 ACTIVE). Upgrade from v2 verified. |
| **DoD** | Handler + integration tests in CI; migration verified clean-install **and** upgrade; ADR-009 accepted; docs updated; PR reviewed by you. |

### M2 — Inventory decision gate (E1/E2/E4 for the ledger slice; documentation)

| | |
|---|---|
| **Deliverables** | Decision record covering: (a) stock grain for Phase 1 (proposal: warehouse + variant, with an extension path to location/lot); (b) **quantity and UOM model** (proposal: base-unit decimal `NUMERIC(18,4)` vs integer smallest unit; your choice); (c) movement document model (header/line vs single row); (d) **ledger guarantees** (append-only movements, balance updated in the same transaction, corrections as reversal movements); (e) idempotency key scope; (f) how Inventory validates a variant against Catalog (sync call vs local projection; no Kafka yet); (g) concurrency strategy (row lock vs optimistic version). Outputs: ADR-006 approved and amended; physical design for forward migrations; OpenAPI draft for receipt/adjustment/balance/movements. |
| **Dependencies** | M0 recommended; **⛔ approval** of each decision (a)–(g); BQ-002 closed for Phase 1 |
| **Acceptance criteria** | Every rule the M3 code will enforce is written down with an owner and a source label ([P] or validated). No open question is silently turned into a default (E1 rule). |
| **DoD** | ADR(s) accepted; OpenAPI draft reviewed; migration plan (forward-only, with backfill rules if any column changes) reviewed. |

### M3 — Inventory stock ledger vertical slice (code + forward migrations)

| | |
|---|---|
| **Deliverables** | Inventory service DB connection and layered structure (reusing the Catalog pattern, P2). `POST` stock receipt and stock adjustment (idempotent). `GET` balance by warehouse/variant. `GET` movement history. Forward migrations implementing M2 (for example append-only guard, source-document type, UOM change if approved). Concurrency tests (parallel postings to one balance), idempotency tests (replayed key), reconciliation query (balance = Σ movements). CI integration. |
| **Dependencies** | M1 (variant status rule), M2 approved |
| **⛔ approval** | Implementation plan (files, migrations, API) before coding; any migration altering existing columns |
| **Acceptance criteria** | No API path can change a balance without a movement. Replaying a request with the same idempotency key creates no second posting. N concurrent postings produce the exact expected balance. Negative stock impossible. Posted movements cannot be updated or deleted (DB-verified). Reconciliation returns zero drift on all seeded and test data. |
| **DoD** | Unit + integration + concurrency tests green in CI; migration clean-install **and** upgrade from v5 verified; OpenAPI matches the implementation; docs and ADRs updated; known limitations listed. |

### M4 — Reservation and order lifecycle design (E1/E5; documentation)

Deliverables: order state machine (BP-007), reservation timing and cardinality (DI-5, BQ-003), expiry mechanism (ADR-003), and a decision on whether cross-service consistency needs Outbox/Kafka now. Kafka is introduced only if an asynchronous requirement is demonstrated. **⛔ approval** of each decision. DoD: ADRs accepted; event and API contracts drafted.

### M5 — Order runtime and Identity & Access foundation (later)

Built from M4. The Python service is scoped to IAM (DI-3). Planned in detail only after M4.

### Parallel track — E0 source evidence

| Step | Needs | Output |
|---|---|---|
| E0-1 | You restore the archive | SHA-256 register committed (SE-2); filename reconciliation (SE-3) |
| E0-2 | E0-1 | Matrix-format transcription per family, starting with Inventory, Orders and Product (they feed M2/M4) |
| E0-3 | E0-2 | PK/FK and cardinality tables; variant deltas; source→canonical mapping; adoption decisions with page references |
| E0-4 | — | E0 DoD review; close E0 or document an accepted evidence limitation |

---

## 8. Decisions requested from you

| # | Decision | Needed for |
|---|---|---|
| 1 | Accept this Audit v2 and the milestone order M0 → M1 → M2 → M3 | Everything |
| 2 | Approve the four product-lifecycle recommendations (or amend them) | M1 |
| 3 | Run the read-only ADR-008 procedure on your local Inventory database and share the output | CR-1 |
| 4 | Provide the source archive, or accept closing E0 with a documented limitation | E0 |
| 5 | Allow a stale-branch deletion proposal (deletion itself requires separate approval) | M0 |
