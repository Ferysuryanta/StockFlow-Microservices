# E0 Reverse Engineering Worklog

## Current checkpoint

**Baseline:** latest `main` after PR #7  
**Working branch:** `docs/e0-enterprise-foundation-visual-review`  
**Code/migration changes in this checkpoint:** None  
**E0 status:** In progress

## Completed evidence and repository work

- Audited the supplied source archive: 42 PDFs, 34 unique SHA-256 content groups and 7 exact duplicate groups (8 duplicate copies beyond the first).
- Identified seven distinct-content variant families requiring semantic visual comparison: H1, H2, Inventory, Orders, Billing, Payment and Shipment.
- Completed first-pass visual review checkpoints for H1, H2, Inventory, Orders, Shipment, Billing and Payment. These are not exhaustive attribute/key/connector transcriptions.
- Added selected H1/H2 entity and attribute extraction and retained source-specific terminology.
- Added supplementary source concept catalogue covering organization, relationship, contact, position, registration, regional, facility, product, category, customer, quotation, requirement, pricing, agreement, inventory, shipment, fixed asset, work effort, approval, communication event and document.
- Added text-level variant diagnostics. Text similarity is not treated as semantic equivalence.
- Reviewed the Enterprise Architecture Implementation v0.2 package and reconciled stale archive-count and Inventory baseline statements.
- Added E1 process baseline, E2 bounded-context proposal, E3 logical model proposal, E4–E6 design gates and proposed ADR-005–007. These remain proposals, not approvals.
- Added repository static audit and implementation gap analysis.
- Reconciled Catalog and Inventory configuration, module path, health endpoint and error-handling issues in PR #3.
- Repaired the Order seed SQL issue and reconciled Inventory migration 000002 as a documented no-op for the current clean-install schema baseline.
- Added Makefile quality targets and GitHub Actions CI. PR #3 CI passed Catalog and Inventory formatting/tests/race/vet and PostgreSQL 18 clean-install migration/seed smoke tests.
- Added H1/H2 visual evidence checkpoint and StockFlow-aligned source naming in PR #5.
- Consolidated duplicate source-family tables in PR #6.
- Fixed root README enterprise section Markdown formatting in PR #7.
- **New in this checkpoint:** visually reviewed and transcribed first-pass source evidence from Organization, Relationship, Contact, Position, Registration and Regional diagrams in `enterprise-foundation-visual-review.md`.
- **Additional review:** visually reviewed Product, Category, Rule, Facility, Customer and Quotation diagrams; recorded source concepts, adaptation boundaries and open questions in `product-facility-commercial-visual-review.md`.
- **Additional review:** visually reviewed Pricing, Agreement, Approval, Requirement, Work Effort, Communication Event, Document and Fixed Asset diagrams in `commercial-operations-visual-review.md`.
- **Variant comparison:** rendered and compared all seven distinct-content families (H1, H2, Inventory, Orders, Billing, Payment, Shipment); documented material Billing/Payment differences and open deltas in `variant-semantic-delta-review.md`.

## E0 deliverables

| Work item | Status |
|---|---|
| E0-A — Inventory, hashes and duplicate groups | Complete at byte-hash level; first-pass visual comparison of all seven variant families recorded, semantic closure open |
| E0-B — Entity/attribute catalogue | Partial; first-pass extraction covers most source families, exhaustive transcription and validation open |
| E0-C — PK/FK, relationship and cardinality matrix | Not complete; explicit FK labels transcribed selectively, PK/cardinality matrix open |
| E0-D — Canonical cross-model consolidation | Draft |
| E0-E — ADOPT / ADAPT / DEFER / REJECT matrix | Preliminary; requires complete source evidence and business validation |
| E0-F — Repository-to-source traceability | Initial static audit; full source-to-runtime mapping open |
| E0-G — Enterprise Architecture Baseline | Working proposal; not approved |

## Documents

- [Source inventory](source-model-inventory.md)
- [Source register](source-register.md)
- [Initial H1/H2 extract](h1-h2-initial-catalogue.md)
- [H1/H2 visual evidence checkpoint](h1-h2-visual-evidence-checkpoint.md)
- [Enterprise foundation visual review](enterprise-foundation-visual-review.md)
- [Product, Facility, Commercial Rules and Customer Quotation visual review](product-facility-commercial-visual-review.md)
- [Commercial and Operations visual review](commercial-operations-visual-review.md)
- [Variant semantic delta review](variant-semantic-delta-review.md)
- [Supplementary model catalogue](supplementary-model-catalogue.md)
- [Variant comparison](variant-comparison.md)
- [Visual diagram review notes](visual-diagram-review-notes.md)
- [Repository traceability](repository-traceability.md)
- [Repository implementation gap](repository-implementation-gap.md)
- [Second-pass repository audit](second-pass-audit.md)
- [v0.2 package reconciliation](v0.2-package-reconciliation.md)
- [E0 Definition of Done](e0-definition-of-done.md)
- [Enterprise capability baseline](enterprise-capability-baseline.md)

## Remaining evidence work

1. Inspect every remaining distinct source diagram and variant family: Facility, Product, Category, Rule, Customer, Quotation, Requirement, Pricing, Agreement, Approval, Work Effort, Communication Event, Document and Fixed Asset.
2. Complete H1/H2/Inventory/Orders/Shipment/Billing/Payment variant delta tables using exact source pages and visual evidence.
3. Capture all entity attributes and explicit key markers for every source entity.
4. Capture connector endpoints and cardinalities only where visually legible.
5. Complete source-to-canonical mapping and ADOPT/ADAPT/DEFER/REJECT rationale.
6. Complete repository-to-source traceability against current `main`, not the historical pre-hardening audit snapshot.
7. Inspect all current migrations and down migrations; do not infer persistent database state from clean-install CI.
8. Resolve open E0 evidence questions before downstream architecture sign-off.

## Gate before coding

No enterprise schema redesign or domain feature implementation should begin until E0 is complete and the relevant E1–E6 gate is approved. Isolated defect fixes may proceed separately when they do not pre-empt domain/schema decisions and include tests.

## Implementation and CI checkpoint

PR #3 merged repository hardening and CI. CI verified Catalog and Inventory Go formatting, race-enabled tests and vet, plus PostgreSQL 18 clean-install migrations and seed assertions for Catalog, Inventory and Order. This does not verify upgrade safety for persistent databases or imply that Inventory/Order business APIs are implemented.


## Single-PR enterprise enhancement checkpoint — 2026-12-12

- Working branch: `feature/stockflow-enterprise-single-pr`, created from current `main`.
- Added `docs/quality/engineering-quality-gate.md` with current-state evidence, CI run references, reconciliation of historical audit findings, P0/P1/P2 gates, and explicit verification limitations.
- Linked the quality gate from the root README.
- Current CI baseline inspected at commit `05e7a7daf62dc953e32f23121a947598d833ac85`: Catalog Go checks, Inventory Go checks, and PostgreSQL 18 migration smoke all passed in the latest two inspected push runs.
- Rechecked current Catalog `UpdateProduct` handler: error path now returns correctly; historical AUD-01 must not be treated as an active defect.
- Rechecked Inventory migration 000002: current file is an explicit no-op to preserve migration numbering after the variant-based schema baseline. Clean-install CI does not repair or prove safety for previously diverged persistent databases.
- Rechecked Order seed migration 000003: current file contains valid-looking SQL tuples; CI applies it successfully on a clean PostgreSQL database.
- E0 remains incomplete: exhaustive source attribute/key/relationship evidence and full traceability are still open.
- No domain runtime, schema redesign, Kafka integration, security feature or production readiness is claimed by this documentation checkpoint.
- Next: continue E0 evidence and repository-to-source traceability, then implement the next approved vertical slice with tests and migration verification. Keep all changes on this branch for the single final PR.


## Single-PR continuation — repository traceability revalidation — 2026-12-12

- Revalidated the historical repository audit against the current baseline and active branch.
- Added `docs/quality/repository-traceability-revalidation.md` to distinguish current implementation evidence from stale audit observations.
- Recorded current bounded-context status: Catalog implemented foundation; Inventory partial runtime/schema; Order schema-only; Party, Procurement, Fulfillment, Pricing/Billing/Payment and IAM/integration capabilities remain proposed or unimplemented as stated.
- Reconciled historical findings: CI and automated tests now exist; Catalog UpdateProduct error return and advanced-search total-page calculation are corrected in the current baseline; Inventory 000002 is a documented no-op; Order seed is applied successfully by clean-install CI.
- CI run `48835552142` on branch commit `cb4c60eb2f47755b65b039ad0f1ca0533b3b92bb` completed successfully across Catalog Go checks, Inventory Go checks, and PostgreSQL 18 migration smoke.
- Added the revalidation document to the root README.
- Evidence boundary: the complete original 42-PDF source archive is not mounted in the current execution environment. Two H1/H2 PDFs and the existing adoption traceability CSV are present locally, but they are insufficient to claim a new exhaustive E0 matrix. No source attributes, keys or cardinalities were invented in this checkpoint.
- E0 remains open. Next meaningful work requires restoring/accessing the complete source archive or choosing an independently approved implementation slice with business invariants.


## Fresh repository audit checkpoint — 2026-12-18

- Audited `main` at `2f8d875` on branch `claude/gracious-feynman-76eist`; report: `docs/quality/fresh-repository-audit-2026-12-18.md`.
- Ordered migration execution (disposable PostgreSQL 16.15; no Docker daemon available for PG18): Catalog and Order pass up → down → up. **Inventory `000003` fails on clean install** (`chk_movement_consistency` already exists) because `000001` was edited in place in `6e41251`; CI does not detect this because it skips `000003`.
- Catalog API defects reproduced live: lost variant attributes in list/search, HTTP 500 for duplicate SKU, unknown category, malformed UUID and invalid category update; advanced-search echoes request limit.
- Source archive still unavailable; no E0 source evidence added. E0 remains open.
- No source code, migration or CI file changed in this checkpoint.


## Migration chain remediation checkpoint — 2026-12-18

- Project owner approved Option A for Inventory 000003 (ADR-008).
- `000003` up is idempotent (drop-if-exists + re-add with the `000001` definitions); `000003` down is a documented no-op.
- CI migration job now uses golang-migrate v4.20.1 with directory discovery, `up` → `down -all` → `up`, version and file-structure assertions, seed counts, and Inventory constraint assertions.
- Verified locally on PostgreSQL 16.15: all three services round-trip; dirty-v3 recovery and original-history re-apply give constraint definitions identical to a clean install; a failing 000003 rolls back atomically; the old 000003 makes the round-trip script fail.
- E0-E evidence: "Current migrations inspected in full, including ordered up/down behavior" is now supported by executable evidence for clean install. The persistent-database item remains open.


## Catalog defect remediation checkpoint — 2026-12-18

- Fixed audit findings C1–C6 in the Catalog Service. No schema or domain-model decision was involved:
  - C1: `domain.ProductVariant.Attributes` JSON tag `attribute` → `attributes`; list/search now return variant attributes.
  - C2: product and category IDs (path and body) are validated as UUIDs in the service layer → 400.
  - C3: `ErrProductSKUAlreadyExists` → 409; `ErrProductInUse` → 409 (the error-mapping part of C7).
  - C4: FK constraint name corrected to `products_category_id_fkey` → unknown category is 400.
  - C5: advanced search reports the normalised limit.
  - C6: category validation errors wrap `ErrInvalidCategoryInput`; all category errors go through `writeCategoryError` (JSON, 400/404/409/500).
- `CategoryService` now depends on a `CategoryRepository` interface (previously declared but unused) so it can be tested.
- Tests added: handler tests with in-memory repositories (24 test cases), a domain JSONB decoding test, and PostgreSQL repository integration tests (run in the CI migration job). The integration and domain tests fail when the old constraint name or JSON tag is restored.
- Live HTTP probes against a seeded database confirm every audit reproduction now returns the expected status.
- Still open: product-lifecycle decision (A4/C7); Catalog server hardening (timeouts, graceful shutdown).


## Inventory 000003 refinement checkpoint — 2026-12-18

- At the owner's request, the idempotent `000003` (`1ae9dab`) was replaced with a **documented no-op**: `up` executes no DDL and only verifies the three baseline constraints, and `down` is empty. `000001`/`000002` unchanged; no migration deleted; numbering preserved.
- Evidence: a normalised `pg_dump --schema-only` comparison shows that the current `000001` produces the same schema as the current `000001` without the three constraints plus the original `000003`.
- No CI revision ever applied `000003`. Databases created at `d367b1f` and migrated with the `6e41251` files did apply it. Developer databases are unknown and must be inspected with the ADR-008 procedure.
- Verified scenarios S1–S6, a negative control, the ADR-008 diagnostic query, the CI assertions and the Catalog integration tests. All were run on a disposable PostgreSQL 16.15 cluster; PostgreSQL 18 is pending CI.
- E0-E item "Current migrations inspected in full, including ordered up/down behavior" is now evidenced for Inventory `000001`–`000003`. "Local database migration history and actual schema state inspected" remains open.


## Architecture audit v2 checkpoint — 2026-12-18

- Baseline `main` at `867dd03` (PR #11 merged, CI green). Report: `docs/quality/architecture-audit-v2-2026-12-18.md`.
- New evidence findings: no SHA-256 digest is recorded in the repository although E0-A ticks the hash recheck (SE-2); `h1(1)(1).pdf`/`h2(1)(1).pdf` cited in H1/H2 reviews are not among the 42 registered filenames (SE-3). Source archive still unavailable (SE-1).
- Verified on a disposable migrated Inventory DB: seed balances reconcile to movements, but the schema does not prevent balance changes without movements or updates/deletes of posted movements (no triggers). Recorded as the key M2 decision.
- No E0 DoD box changed in this checkpoint; correcting the E0-A tick is proposed in milestone M0 pending approval.


## Milestone M0 (baseline governance) checkpoint — 2026-12-18

- Architecture Audit v2 accepted by the project owner; milestone order M0 → M1 → M2 → M3.
- DI-1…DI-3: clarification sections added to ADR-001, ADR-003 and ADR-004; **no decision changed**. BQ-001 marked decided for Phase 1 by ADR-001; BQ-003 narrowed (expiry duration decided by ADR-003; timing, partial allocation and re-reservation stay open).
- SE-2: E0-A "SHA-256 recheck" **unticked**, because no digest is stored in the repository. SE-3 and the archive location are recorded as EQ-001/EQ-002 in `source-model-inventory.md`.
- TD-10: `docs/README.md` names the authoritative document per topic. Four superseded documents carry Historical banners (none deleted). Stale "Planned" statuses corrected in `database-overview.md`, `database-architecture.md` and the C4 container diagram.
- TD-11: `docs/quality/branch-hygiene-report-2026-12-18.md` proposes deleting nine merged or stale remote branches, with an archive tag for `feature/enterprise-reverse-engineering`. **No branch deleted**; awaiting approval.
- Documentation only; no code, migration or Git history changed.

## Milestone M1 (Catalog product lifecycle) checkpoint — 2026-12-18

- The project owner approved the four lifecycle rules, recorded as [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md) (Accepted). Transition graph, product/variant rules and the consumer table are in the ADR. Adjustments for DISCONTINUED/INACTIVE stock stay open as BQ-011 (M2).
- Catalog migration `000003_product_lifecycle_status`:
  - Widens both status CHECKs and sets the default to `DRAFT`.
  - Existing rows are unchanged. Verified: a byte-identical product snapshot across the upgrade from version 2; the seed stays 10/20 `ACTIVE`.
  - The rollback refuses to run while DRAFT/DISCONTINUED rows exist, and never rewrites data. Refusal and recovery (`force 3`) were verified on a disposable database.
- API:
  - `PATCH /products/{id}/status` and `PATCH /products/{id}/variants/{variantId}/status`.
  - `DELETE` returns 409 unless the product is DRAFT. `PUT` no longer changes status.
  - Changes run under row locks; a concurrent activate/delete test passes.
- Bug found while testing: variants created in one transaction share `created_at`, so their order was not deterministic. Fixed with an `sku` tie-breaker.
- ENH-015 (partial):
  - Timeouts, graceful shutdown and JSON `slog` logs for Catalog and Inventory.
  - Request logging, panic recovery and a 1 MiB body limit for Catalog.
  - Verified that a request still in flight at SIGTERM completed with 200 before a clean exit.
- `ProductVariantStatusChanged` is specified in [e5-catalog-events.md](../enterprise/e5-catalog-events.md), not implemented (no broker).
- CI: a Catalog upgrade-from-v2 step and ACTIVE seed assertions were added.

## Milestone M2 (Inventory decision gate) checkpoint — 2026-12-18

- Owner decisions:
  - quantities follow the common ERP pattern ("global standard"): `NUMERIC(18,3)` in base UOM, UN/ECE Rec 20 codes;
  - customer returns require inspection before they become sellable;
  - BQ-011 is decided "yes", with a mandatory reason code;
  - Catalog outages make postings fail-closed (`503`).
  - Recommendations for grain, posting header, DB-enforced ledger, idempotency scope and row locks were approved.
- [ADR-006](../architecture/adr/ADR-006-inventory-ledger-and-balance.md) is **Accepted**, with a decision table, an operation-by-status table and updated open decisions.
- BQ-002 decided for Phase 1. BQ-010 partially decided (refund timing, inspection authority and SLA stay open). BQ-011 decided.
- Deliverables:
  - [migration plan](../database/inventory-m3-migration-plan.md): Catalog `000004`, Inventory `000006`–`000009`, guarded rollbacks, backfill rules for the 20 seed movements, verification list;
  - [OpenAPI 3.1 draft](../api/inventory-api-draft.yaml): linted with Redocly, 0 errors; unauthenticated until M5, stated explicitly.
- Findings raised during the analysis:
  - Catalog has no variant lookup endpoint;
  - there is no movement type for returns;
  - per-row idempotency keys cannot represent multi-line postings;
  - `inventories.product_id` must come from Catalog.
  - All four are addressed by the plan.
- M3 is split: **M3a** (core ledger, quantity type, Catalog variant endpoint, receipts/adjustments) and **M3b** (returns, inspection, scrap).
- Documentation only. No code, migration or Git history changed. Committed as `f53af08` and pushed to the working branch at the owner's request, without a PR.
- Re-check the same day:
  - fixed four OpenAPI/worklog inconsistencies;
  - tested the migration plan's assumptions on a disposable PostgreSQL 16 database;
  - replaced the session-flag balance guard with `pg_trigger_depth()`, because any client could set the flag and edit balances directly ([plan §6](../database/inventory-m3-migration-plan.md#6-feasibility-checks-performed-2026-12-18)).
