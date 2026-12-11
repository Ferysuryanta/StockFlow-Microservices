# Enterprise Enhancement Workstream

**Target product:** Enterprise Inventory Management Platform  
**Approach:** Architecture-led redesign with incremental implementation  
**Status:** Working programme; design approvals and source verification remain open.

## Objectives

1. Reconcile source models with StockFlow business capabilities without copying automotive-specific semantics blindly.
2. Establish business process ownership before defining service boundaries.
3. Define canonical logical concepts before physical schemas.
4. Define API/event contracts and failure semantics before distributed implementation.
5. Migrate incrementally without rewriting applied migration history or losing operational data.
6. Distinguish documented proposals, verified repository facts, and implemented runtime behavior.

## Work packages

| Work package | Primary output | Current status |
|---|---|---|
| E0 — Source intelligence | Source register, visual transcription, variant delta, PK/FK/cardinality evidence, traceability | In progress; not signed off |
| E1 — Business process | Capability map, process catalogue, lifecycle, policies, exception and validation registers | Working baseline; business validation open |
| E2 — Domain architecture | Bounded context ownership, aggregate boundaries, context map, integration styles | Proposal; approval open |
| E3 — Logical data | Canonical entity catalogue, relationship model, source aliases, domain ownership | Working proposal |
| E4 — Physical data | Per-context schema, constraints, indexes, transaction and retention design | Not final |
| E5 — API/event | REST/gRPC contracts, event catalogue, schema evolution, idempotency and failure semantics | Not final |
| E6 — Migration | Current-state inventory, source-target mapping, expand/contract, backfill, reconciliation and rollback | Not final |
| E7–E9 — Delivery | Runtime implementation, automated quality, security, resilience and observability | Partial foundation only |

## Source and evidence policy

- Keep original source IDs (H1, H2, etc.) and filenames immutable.
- Project-aligned names are aliases for navigation; they do not replace source identifiers.
- Every extracted fact must identify its exact source file and page.
- Mark evidence as Source-explicit, Interpretation, Proposed, or Unknown.
- Do not infer PK, FK, cardinality, optionality, SQL type, nullability or uniqueness from an entity name.
- Do not treat a logical model as executable physical DDL.
- Automotive-only concepts remain source-specific unless a StockFlow business case justifies adaptation.
- An architectural proposal is not an approved ADR until explicitly reviewed and accepted.

## Dependency and approval rule

E0 evidence closure precedes final E1–E3 approval. E4–E6 depend on approved business and logical models. Implementation is allowed incrementally only after the relevant domain's E1–E6 design gate is approved. This does not block isolated, low-risk fixes that do not pre-empt domain or schema decisions.

## Status vocabulary

- **Not started:** no substantive work recorded.
- **In progress:** work has started; acceptance criteria remain open.
- **Working baseline:** useful draft exists; validation or reconciliation remains.
- **Proposed:** design recommendation exists; not approved.
- **Validated:** evidence and required stakeholder review completed.
- **Approved:** authorized decision recorded.
- **Implemented:** code/configuration exists in the target branch.
- **Verified:** automated or manual evidence demonstrates the stated behavior.
- **Deferred / Rejected:** explicit decision and rationale recorded.

## Related documents

- `../reverse-engineering/README.md`
- `../reverse-engineering/e0-definition-of-done.md`
- `../business-analysis/enterprise-capability-and-process-baseline.md`
- `../architecture/bounded-context-map.md`
- `../database/canonical-logical-data-model.md`
- `../database/current-state-gap-and-migration.md`
- [E0 evidence matrix](e0-evidence-matrix.md)
- [E1 process validation register](e1-process-validation-register.md)
- [E2 context ownership and integration contracts](e2-context-ownership-and-integration.md)
- [E3–E6 design gate checklist](e3-e6-design-gate-checklist.md)
- [Enhancement backlog](enhancement-backlog.md)
