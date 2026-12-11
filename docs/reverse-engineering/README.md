# Enterprise Reverse Engineering — StockFlow

**Status:** E0 in progress  
**Baseline branch:** `main`  
**Working branch:** `feature/enterprise-reverse-engineering`

## Purpose

This work establishes an evidence-traceable enterprise business and data model for StockFlow. H1, H2, and supplementary logical data model diagrams are source material. Existing StockFlow code and migrations are implementation evidence, not automatically the target model.

The target is an **Enterprise Inventory Management Platform** with enterprise-wide business capability coverage. The design approach is **Architecture-led Redesign with Incremental Implementation**: redesign where it materially improves the domain model, preserve sound implementation, and evolve schemas through explicit migrations.

## Source-of-truth rules

1. Preserve original source entity and attribute names in the source catalogue.
2. Distinguish source-derived facts from interpretation and proposed StockFlow extensions.
3. Never infer a PK, FK, data type, nullability, or cardinality when the source diagram does not establish it.
4. Record the source document and version for every entity and relationship.
5. Classify each source concept as **ADOPT**, **ADAPT**, **DEFER**, or **REJECT**, with rationale.
6. Do not treat a logical diagram as a complete physical schema.
7. Do not modify existing migrations in place. Schema changes must be additive and have a migration/backfill/rollback plan.
8. Do not split every entity or business capability into a microservice. Bounded contexts and data ownership drive service boundaries.

## E0 deliverables

| ID | Deliverable | Status |
|---|---|---|
| E0-A | Source document inventory and version/duplicate analysis | Complete at byte-hash level; visual variant comparison open |
| E0-B | Entity and attribute catalogue per source | Partial; visual verification required |
| E0-C | PK/FK, relationship and cardinality matrix | Not complete |
| E0-D | Cross-model entity consolidation | Draft |
| E0-E | ADOPT / ADAPT / DEFER / REJECT traceability | Preliminary decisions only |
| E0-F | Repository-to-model traceability and gap analysis | Initial audit recorded |
| E0-G | Enterprise Architecture Baseline | Draft; pending E0-B through E0-F |

## Evidence labels

- **[S] Source-explicit:** directly visible in a source diagram or repository artifact.
- **[I] Interpretation:** a reasoned reading of a diagram or relationship.
- **[P] Proposed:** a StockFlow design addition not established by the source.
- **[U] Unknown:** source evidence is insufficient.

## Documents

- [Source model inventory](source-model-inventory.md)
- [Initial H1/H2 catalogue](h1-h2-initial-catalogue.md)
- [H1/H2 visual evidence checkpoint](h1-h2-visual-evidence-checkpoint.md)
- [Enterprise foundation visual review](enterprise-foundation-visual-review.md)
- [Product, Facility, Commercial Rules and Customer Quotation visual review](product-facility-commercial-visual-review.md)
- [Commercial and Operations visual review](commercial-operations-visual-review.md)
- [Variant semantic delta review](variant-semantic-delta-review.md)
- [Supplementary model catalogue](supplementary-model-catalogue.md)
- [Variant comparison](variant-comparison.md)
- [Canonical domain map](canonical-domain-map.md)
- [Adoption decision matrix](adoption-decision-matrix.md)
- [Repository traceability](repository-traceability.md)
- [Repository implementation gap](repository-implementation-gap.md)
- [Enterprise capability baseline](enterprise-capability-baseline.md)
- [E0 worklog](e0-worklog.md)

## Change control

This phase is documentation and analysis first. No production service code, database migrations, or destructive schema changes should be made until the Enterprise Architecture Baseline and migration strategy are reviewed.


## Enterprise continuation documents

- [E0 Definition of Done](e0-definition-of-done.md)
- [Source register](source-register.md)
- [Visual diagram review notes](visual-diagram-review-notes.md)
- [Second-pass repository audit](second-pass-audit.md)
- [v0.2 package reconciliation](v0.2-package-reconciliation.md)
- [E1 capability and process baseline](../business-analysis/enterprise-capability-and-process-baseline.md)
- [Bounded context map](../architecture/bounded-context-map.md)
- [Canonical logical data model](../database/canonical-logical-data-model.md)
- [Current-state gap and migration strategy](../database/current-state-gap-and-migration.md)
- [Proposed ADR-005 to ADR-007](../architecture/adr/ADR-005-enterprise-party-and-facility.md)


## Enterprise enhancement workstream

See [Enterprise Enhancement](../enterprise/README.md) for the consolidated E0–E9 work programme, prioritized backlog, source evidence matrix, business-process validation register, bounded-context ownership rules, and E3–E6 design gates.
