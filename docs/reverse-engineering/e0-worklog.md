# E0 Reverse Engineering Worklog

## Current checkpoint

**Working branch:** `feature/enterprise-audit-continuation`  
**Previous PR:** #2 was merged into `main`; this continuation branch was created from the updated `main`  
**Code/migration changes:** None  
**E0 status:** In progress

## Completed in this checkpoint

- Inspected the supplied archive: 42 PDFs, 34 unique SHA-256 content groups (rechecked 2026-12-11).
- Identified seven exact duplicate groups and seven distinct-content variant families.
- Extracted H1 and H2 initial entity/attribute samples.
- Added a first-pass catalogue of supplementary source diagrams covering party, organization, product, category, customer, sales, order, pricing, agreement, inventory, shipment, billing, payment, fixed asset, work effort, communication event, document, approval, facility, position, registration, relationship and regional concepts.
- Added a text-level variant comparison. Similarity metrics are explicitly treated as extraction diagnostics, not semantic equivalence.
- Reconfirmed that text extraction does not preserve all diagram connector semantics.\n- Rechecked archive SHA-256: 42 PDFs, 34 unique content groups, 7 exact duplicate groups.\n- Performed high-resolution visual review of H1, H2, Inventory and Orders diagrams; recorded source-scoped findings and interpretation limits in `visual-diagram-review-notes.md`.\n- Reviewed the uploaded Enterprise Architecture Implementation v0.2 package and reconciled its stale source-count and Inventory current-state statements.\n- Added working E1 capability/process baseline, bounded-context proposal, canonical logical model, migration-gap strategy, and proposed ADR-005–007. These remain proposals, not approvals.\n- Re-audited current branch source files and added `second-pass-audit.md` with confirmed code/configuration/migration findings.\n- Confirmed a critical Inventory migration-chain incompatibility: migration 000001 already defines variant columns/constraints that migration 000002 attempts to add/drop as if the old schema were present.\n- Confirmed the Order seed migration contains shell/query text inside a numeric value tuple.\n- Updated the repository schema relationship matrix to label Inventory's final schema as unverified until the migration chain is reconciled.\n- Corrected README service-status wording: Inventory has a minimal health runtime and schema migrations; Order has schema migrations but no Go runtime/business API.

## E0 deliverables

| Work item | Status |
|---|---|
| E0-A — Inventory, hashes and duplicate groups | Complete at byte-level |
| E0-B — Entity/attribute catalogue | Partial; requires full visual verification and exhaustive attribute capture |
| E0-C — PK/FK, relationship and cardinality matrix | Not complete |
| E0-D — Canonical cross-model consolidation | Draft |
| E0-E — ADOPT / ADAPT / DEFER / REJECT matrix | Not complete |
| E0-F — Repository-to-source traceability | Initial audit only; second-pass implementation audit added |
| E0-G — Enterprise Architecture Baseline | Working proposal exists; approval remains pending E0 evidence and E1–E6 gates |

## Documents

- [Source inventory](source-model-inventory.md)
- [Initial H1/H2 extract](h1-h2-initial-catalogue.md)
- [Supplementary model catalogue](supplementary-model-catalogue.md)
- [Variant comparison](variant-comparison.md)
- [Repository traceability](repository-traceability.md)
- [Enterprise capability baseline](enterprise-capability-baseline.md)\n- [Second-pass repository audit](second-pass-audit.md)\n- [v0.2 package reconciliation](v0.2-package-reconciliation.md)\n- [E0 Definition of Done](e0-definition-of-done.md)\n- [Source register](source-register.md)\n- [Visual diagram review notes](visual-diagram-review-notes.md)

## Remaining evidence work

- Inspect remaining distinct visual diagrams and all variant families (Facility, Contact, Customer, Product/Category/Rule, Shipment, Billing, Payment, Pricing, Agreement, Approval, Work Effort, Communication Event, Document, Fixed Asset, Position, Registration, Regional).\n- Complete entity/attribute/key/relationship extraction and record exact page references.
- Capture all attributes and explicit key markers for every source entity.
- Capture connector endpoints and cardinalities only where visually legible.
- Resolve source-specific naming inconsistencies and preserve original labels.
- Produce a complete source-to-canonical mapping and decision rationale.
- Validate the inventory and source hashes against the original archive in the current work session.\n- Rebuild `docs/database-schema-audit.txt` from current migration files; the checked-in extract is stale for Inventory schema evolution.\n- Reconcile Inventory migration 000001/000002 before any clean-install run.\n- Inspect all remaining Inventory migration files and down migrations; GitHub search has not yet established their exact paths/content.\n- Confirm all migration filenames and down migrations directly from the repository tree.

## Gate before coding

No enterprise schema redesign or feature implementation should begin until E0 is complete and the relevant E1–E6 gate is approved. Isolated defect fixes must be separated from domain/schema redesign and must have tests.


## Implementation checkpoint

- Fixed confirmed Catalog handler and pagination defects, with pagination helper tests.
- Repaired malformed Order seed SQL tuple.
- Reconciled Inventory migration 000002 against the already variant-based 000001 baseline as a no-op; persistent DBs must be inspected before rollout.
- Aligned Catalog/Inventory ports and Inventory Go module path.
- Added Makefile quality targets and GitHub Actions Go checks.
- Runtime execution and CI verification remain pending; E0 visual source review is not complete.
