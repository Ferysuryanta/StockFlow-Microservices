# E0 Definition of Done

E0 is complete only when source evidence and current repository facts are reproducible. E0 completion does not automatically approve target architecture or schema implementation.

## E0-A — Source extraction
- [ ] All 42 PDFs indexed with stable source identifiers.
- [ ] SHA-256 recheck identifies 34 unique content groups and 7 exact duplicate groups (8 duplicate copies beyond first).
  - *Unticked on 2026-12-18 (Architecture Audit v2, SE-2): the grouping result is recorded, but no SHA-256 digest is stored anywhere in the repository, so it cannot be independently reproduced. Re-tick once a per-file hash register (filename → SHA-256) is committed.*
- [ ] Every distinct-content variant compared semantically; no version selected by filename alone.
- [ ] Every entity and attribute recorded with source file/page.
- [ ] Source spelling retained; canonical alias stored separately.

## E0-B — Keys and relationships
- [ ] Explicit PK/FK markings extracted.
- [ ] Connector-only relationships marked inferred until visually verified.
- [ ] Cardinality and optionality recorded only when diagram evidence supports it.
- [ ] Ambiguous and conflicting relationships placed in open-question register.

## E0-C — Consolidation
- [ ] Duplicate concepts reconciled without losing source aliases.
- [ ] Canonical entity catalogue has definition, owner, source evidence and confidence.
- [ ] Cross-model shared concepts and domain-specific concepts distinguished.

## E0-D — Adoption
- [ ] Every relevant source concept receives ADOPT, ADAPT, DEFER or REJECT.
- [ ] Every decision has rationale, target bounded context and open questions.
- [ ] Automotive-specific concepts generalized only where a transferable pattern exists.

## E0-E — StockFlow repository audit
- [ ] Current migrations inspected in full, including ordered up/down behavior.
- [ ] Current handlers, services, repositories and API contracts inspected.
- [ ] Existing architecture/business/database docs reconciled.
- [ ] Existing ADRs 001–004 reviewed for continued validity or supersession.
- [ ] Implemented, partial, planned and unverified capabilities distinguished.
- [ ] Local database migration history and actual schema state inspected before migration remediation.

## E0-F — Evidence and review
- [ ] Source-to-canonical traceability matrix reviewed.
- [ ] Repository-to-source traceability reviewed.
- [ ] Critical migration/code defects have reproducible evidence and severity.
- [ ] Open questions and evidence gaps are explicit.

## Downstream design gates (not E0 completion criteria)

- E1: business capabilities, actors, lifecycle, policies and exceptions validated.
- E2: bounded contexts, aggregate ownership and context relationships validated.
- E3: canonical logical model reviewed.
- E4: physical schema and data constraints approved.
- E5: API/event contracts, idempotency, outbox/inbox, saga and failure semantics approved.
- E6: migration and rollout plan approved.

No enterprise schema rewrite or feature implementation should begin until E0 is complete and the relevant downstream design gate is approved. Existing isolated bug fixes may be handled separately only when they do not pre-empt domain/schema decisions.
