# StockFlow Documentation Index

**Purpose:** Name the single authoritative document for each topic, so that new information is written in one place and stale copies stop accumulating. (Architecture Audit v2, TD-10.)

**Rules**

1. Update the **authoritative** document for a topic. Do not create a parallel one.
2. A document that is replaced is **marked Historical** with a link to its successor. It is not deleted, because E0 traceability depends on it.
3. Status claims ("implemented", "verified") must cite code, a migration, a test or a CI run.
4. Dated audit and review documents are snapshots. Their findings are carried forward into the authoritative documents below.

## Authoritative documents

| Topic | Authoritative document | Notes |
|---|---|---|
| Current state, priorities and milestone plan | [quality/architecture-audit-v2-2026-12-18.md](quality/architecture-audit-v2-2026-12-18.md) | Accepted 2026-12-18. Milestones M0–M5 plus the E0 track |
| Quality gate and CI evidence | [quality/engineering-quality-gate.md](quality/engineering-quality-gate.md) | |
| Architecture decisions | [architecture/adr/README.md](architecture/adr/README.md) | ADR-001…009 |
| Bounded contexts and ownership | [architecture/bounded-context-map.md](architecture/bounded-context-map.md) | Working proposal |
| Context integration rules | [enterprise/e2-context-ownership-and-integration.md](enterprise/e2-context-ownership-and-integration.md) | |
| Business capabilities and processes (E1) | [business-analysis/enterprise-capability-and-process-baseline.md](business-analysis/enterprise-capability-and-process-baseline.md) | |
| Business decisions still open (BQ-xxx) and invariants | [enterprise/e1-process-validation-register.md](enterprise/e1-process-validation-register.md) | |
| Original product requirements (BR/NFR) | [business-analysis/business-requirements.md](business-analysis/business-requirements.md) | |
| Canonical logical data model (E3) | [database/canonical-logical-data-model.md](database/canonical-logical-data-model.md) | Divergences from the physical schema: Audit v2 §3.3 |
| Physical schema and migration state | [database/current-state-gap-and-migration.md](database/current-state-gap-and-migration.md) | |
| Migration rules | [database/migration-strategy.md](database/migration-strategy.md) | Plus ADR-008 |
| Inventory ledger design and M3 migrations | [architecture/adr/ADR-006-inventory-ledger-and-balance.md](architecture/adr/ADR-006-inventory-ledger-and-balance.md), [database/inventory-m3-migration-plan.md](database/inventory-m3-migration-plan.md) | Plan is a draft; no migration written yet |
| E3–E6 design gates | [enterprise/e3-e6-design-gate-checklist.md](enterprise/e3-e6-design-gate-checklist.md) | |
| Event specifications (E5) | [enterprise/e5-catalog-events.md](enterprise/e5-catalog-events.md) | Specified, not implemented |
| Product lifecycle | [architecture/adr/ADR-009-product-lifecycle.md](architecture/adr/ADR-009-product-lifecycle.md) | |
| Enhancement backlog | [enterprise/enhancement-backlog.md](enterprise/enhancement-backlog.md) | Sequenced by the Audit v2 milestones |
| Catalog API | [api/api-overview.md](api/api-overview.md), [api/catalog-api.md](api/catalog-api.md), [api/product-search-api.md](api/product-search-api.md) | No OpenAPI yet (TD-8) |
| Inventory API (draft) | [api/inventory-api-draft.yaml](api/inventory-api-draft.yaml) | OpenAPI 3.1 draft; not implemented |
| E0 source inventory and open evidence questions | [reverse-engineering/source-model-inventory.md](reverse-engineering/source-model-inventory.md) | |
| E0 source families and aliases | [reverse-engineering/source-register.md](reverse-engineering/source-register.md) | |
| E0 transcription standard | [enterprise/e0-evidence-matrix.md](enterprise/e0-evidence-matrix.md) | |
| E0 completion criteria | [reverse-engineering/e0-definition-of-done.md](reverse-engineering/e0-definition-of-done.md) | |
| E0 adoption decisions | [reverse-engineering/adoption-decision-matrix.md](reverse-engineering/adoption-decision-matrix.md) | |
| Running log of checkpoints | [reverse-engineering/e0-worklog.md](reverse-engineering/e0-worklog.md) | Append-only |

## Dated snapshots (read-only)

| Document | Snapshot of |
|---|---|
| [quality/fresh-repository-audit-2026-12-18.md](quality/fresh-repository-audit-2026-12-18.md) | `main` at `2f8d875`, before PR #11 |
| [quality/repository-traceability-revalidation.md](quality/repository-traceability-revalidation.md) | 2026-12-12 baseline |
| [quality/branch-hygiene-report-2026-12-18.md](quality/branch-hygiene-report-2026-12-18.md) | Remote branches on 2026-12-18 |
| `reverse-engineering/*-visual-review.md`, `h1-h2-*.md`, `variant-*.md`, `visual-diagram-review-notes.md`, `v0.2-package-reconciliation.md`, `supplementary-model-catalogue.md`, `repository-schema-relationship-matrix.md` | E0 first-pass reviews (2026-12-11/12) |

## Historical (superseded)

| Document | Superseded by |
|---|---|
| [reverse-engineering/enterprise-capability-baseline.md](reverse-engineering/enterprise-capability-baseline.md) | Business capability baseline + E1 register |
| [reverse-engineering/repository-traceability.md](reverse-engineering/repository-traceability.md) | Audit v2 + traceability revalidation |
| [reverse-engineering/repository-implementation-gap.md](reverse-engineering/repository-implementation-gap.md) | Audit v2 §2–3 |
| [reverse-engineering/second-pass-audit.md](reverse-engineering/second-pass-audit.md) | Audit v2 (all findings resolved) |
| `catalog-schema.txt`, `database-schema-audit.txt` | Raw schema dumps from 2026-11-20. `database-schema-audit.txt` shows the **original** Inventory `000001` (`uq_inventory_warehouse_product`), not the current schema. Use the migrations in `services/*/migrations` |

## Not yet classified

Early architecture and business documents written before the enterprise programme (`architecture/system-overview.md`, `c4-*.md`, `communication-patterns.md`, `service-boundaries.md`, `payment-flow.md`, `database-per-service.md`, `architecture-principles.md`, `enterprise-architecture-baseline.md`, `business-analysis/business-overview.md`, `product-scope.md`, `database/database-overview.md`, `database-architecture.md`, `catalog-database.md`, `catalog-erd.md`). Their status labels were checked in Audit v2 and corrected where they contradicted the code. Merging them into the authoritative set is proposed as follow-up work, not done in M0.
