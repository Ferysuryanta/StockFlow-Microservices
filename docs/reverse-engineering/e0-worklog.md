# E0 Reverse Engineering Worklog

## Current checkpoint

**Working branch:** `feature/enterprise-reverse-engineering`  
**Pull request:** #1 (closed pending reopening after complete work package)  
**Code/migration changes:** None  
**E0 status:** In progress

## Completed in this checkpoint

- Inspected the supplied archive: 42 PDFs, 34 unique byte-level content groups.
- Identified seven exact duplicate groups and seven distinct-content variant families.
- Extracted H1 and H2 initial entity/attribute samples.
- Added a first-pass catalogue of supplementary source diagrams covering party, organization, product, category, customer, sales, order, pricing, agreement, inventory, shipment, billing, payment, fixed asset, work effort, communication event, document, approval, facility, position, registration, relationship and regional concepts.
- Added a text-level variant comparison. Similarity metrics are explicitly treated as extraction diagnostics, not semantic equivalence.
- Reconfirmed that text extraction does not preserve all diagram connector semantics.

## E0 deliverables

| Work item | Status |
|---|---|
| E0-A — Inventory, hashes and duplicate groups | Complete at byte-level |
| E0-B — Entity/attribute catalogue | Partial; requires full visual verification and exhaustive attribute capture |
| E0-C — PK/FK, relationship and cardinality matrix | Not complete |
| E0-D — Canonical cross-model consolidation | Draft |
| E0-E — ADOPT / ADAPT / DEFER / REJECT matrix | Not complete |
| E0-F — Repository-to-source traceability | Initial audit only |
| E0-G — Enterprise Architecture Baseline | Pending E0-B through E0-F |

## Documents

- [Source inventory](source-model-inventory.md)
- [Initial H1/H2 extract](h1-h2-initial-catalogue.md)
- [Supplementary model catalogue](supplementary-model-catalogue.md)
- [Variant comparison](variant-comparison.md)
- [Repository traceability](repository-traceability.md)
- [Enterprise capability baseline](enterprise-capability-baseline.md)

## Remaining evidence work

- Inspect the complete visual diagrams, especially H1/H2 and all distinct variants.
- Capture all attributes and explicit key markers for every source entity.
- Capture connector endpoints and cardinalities only where visually legible.
- Resolve source-specific naming inconsistencies and preserve original labels.
- Produce a complete source-to-canonical mapping and decision rationale.
- Validate the inventory and source hashes against the original archive in the current work session.

## Gate before coding

No production source code or database migration changes are authorized by this E0 worklog. Complete and review the evidence catalogue and architecture baseline before changing application code or database schema.
