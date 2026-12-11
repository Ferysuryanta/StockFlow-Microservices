# E3–E6 Design Gate Checklist

**Status:** Review checklist; no physical schema or API contract is approved by this document.

## E3 — Canonical Logical Data Model

Required for every entity:
- Canonical name and business definition.
- Source aliases and source evidence references.
- Owning bounded context.
- Lifecycle and status semantics.
- Aggregate membership and invariants.
- Identifier semantics and business keys.
- Relationship endpoints and cardinality evidence/decision.
- Historical snapshot and effective-date requirements.
- PII/classification and retention considerations.
- Adoption decision and rationale.

Acceptance:
- No duplicate concepts without documented reason.
- No entity exists only because it appears in a source diagram.
- Cross-context references have explicit ownership and lifecycle semantics.
- Business owners validate ambiguous process semantics.
- Model is reviewed against E0 traceability and E1 process catalogue.

## E4 — Physical Database Architecture

For each bounded context:
- Database/schema ownership and service access boundary.
- Table/column definitions, SQL types and nullability.
- PK, FK, unique, CHECK and exclusion constraints as appropriate.
- Indexes justified by query patterns and selectivity.
- Transaction boundaries and isolation requirements.
- Concurrency control/locking strategy.
- Audit/history, effective dating and retention.
- PII protection and access control.
- Partitioning/archival only when measured or required.
- Migration up/down or forward-only correction policy.
- Backup, restore and reconciliation.

Inventory-specific requirements:
- Define exact stock grain before unique constraints.
- Decide whether balance is a projection, ledger-derived, or maintained with both.
- Define posting invariants and allowed negative stock policy.
- Define reservation atomicity, expiry, release and race handling.
- Define in-transit ownership for transfers.
- Define lot/serial/condition requirements from business policy.

Acceptance:
- Reviewed ERD and DDL per context.
- Query patterns and indexes documented.
- Concurrent posting tests designed.
- Clean install and upgrade tests specified.
- Persistent database migration history inspected before rollout.

## E5 — API and Event Architecture

REST API:
- Resource naming and versioning.
- Request/response schemas and examples.
- Validation and stable error model.
- Authentication/authorization and scope checks.
- Pagination, filtering, sorting and rate limits.
- Idempotency keys for retryable commands.
- Optimistic concurrency/ETag where needed.
- Deprecation and compatibility policy.

Events:
- Event name, business meaning and ownership.
- Producer and eligible consumers.
- Envelope, payload schema and version.
- Partition key and ordering assumptions.
- Outbox publication semantics.
- Inbox/deduplication semantics.
- Retry, DLQ, replay and poison-message handling.
- PII minimization and schema compatibility.
- Correlation/causation and trace propagation.

Distributed workflows:
- Saga owner and state machine.
- Timeout, retry and compensation behavior.
- Human intervention and reconciliation path.
- Exactly-once claims avoided; design for at-least-once delivery and idempotent effects.

Acceptance:
- OpenAPI/proto/AsyncAPI or equivalent contract artefacts.
- Contract tests and compatibility checks.
- Failure-mode tests for duplicate, delayed, reordered and missing messages.

## E6 — Migration and Transition Strategy

Required:
1. Inventory all current schema versions and real database states.
2. Map source columns/entities to target concepts.
3. Classify data: migrate, transform, derive, archive, reject or manually resolve.
4. Define stable ID mapping and reference resolution.
5. Define backfill ordering and batch/restart behavior.
6. Define reconciliation counts, totals and referential checks.
7. Use expand-and-contract for breaking changes.
8. Plan dual-read/write only where justified and time-bounded.
9. Define cutover, rollback and recovery.
10. Preserve audit and transaction history.
11. Test with representative data volume and failure injection.
12. Document environment-specific migration history differences.

Critical safety rules:
- Never rewrite a migration that may already have been applied to a persistent database.
- A clean-install migration test does not prove upgrade safety.
- Never drop or rename data-bearing columns before verified backfill and consumer cutover.
- Do not use destructive database reset commands against persistent environments.
- A rollback must account for writes made after cutover; schema rollback alone is not sufficient.

Acceptance:
- Approved source-target mapping.
- Reproducible clean-install and upgrade test.
- Reconciliation report with agreed tolerances.
- Rollback/recovery rehearsal.
- Explicit approval for production-like rollout.

## Domain implementation gate

A domain may begin implementation only when E1–E6 artefacts relevant to that domain are approved. Implementation Definition of Done must include:
- Code review and tests.
- Migration and compatibility review.
- Security authorization tests.
- Observability and operational runbook.
- Failure/retry/idempotency tests for distributed flows.
- CI evidence and documentation aligned with actual runtime behavior.
