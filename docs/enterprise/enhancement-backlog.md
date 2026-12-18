# Enterprise Enhancement Backlog

**Status:** Prioritized working backlog; items are not considered complete until their evidence and acceptance criteria are met.

## Priority definitions

- **P0 — Architecture blocker:** must be resolved before the affected domain is implemented.
- **P1 — Enterprise capability:** required for a credible enterprise workflow, but may be delivered in a later release.
- **P2 — Advanced capability:** introduce only when business policy, scale or compliance requires it.

## P0 — Close architecture and source evidence

| ID | Enhancement | Acceptance evidence | Work package |
|---|---|---|---|
| ENH-001 | Compare every distinct-content PDF variant visually | Per-family entity/attribute/relationship delta with source page references | E0 |
| ENH-002 | Extract entity/attribute catalogue | Exact source spelling, file/page, evidence class and confidence | E0 |
| ENH-003 | Verify PK/FK and relationship cardinality | Marker/connector evidence; unresolved cases explicitly listed | E0 |
| ENH-004 | Build source-to-canonical traceability | Every adopted/adapted concept linked to source and target context | E0/E3 |
| ENH-005 | Validate end-to-end business process lifecycles | Trigger, actor, precondition, steps, state transitions, exceptions and outcomes | E1 |
| ENH-006 | Approve bounded-context ownership | Context purpose, owned state, aggregate roots, invariants and integration policy | E2 |
| ENH-007 | Finalize logical data model | Entity definitions, ownership, relationships and historical snapshot requirements | E3 |
| ENH-008 | Design physical schema per context | DDL review, keys, constraints, indexes, transaction boundaries and retention | E4 |
| ENH-009 | Publish API/event contracts | OpenAPI/proto/schema, versioning, idempotency and failure semantics | E5 |
| ENH-010 | Approve migration/rollout plan | Existing version audit, mapping, backfill, reconciliation, rollback and compatibility | E6 |

## P0 — Existing repository correctness and safety

| ID | Enhancement | Required action |
|---|---|---|
| ENH-011 | Migration-history safety | Inspect local and persistent DB migration versions before applying migration remediation. Never assume clean-install CI proves upgrade safety. |
| ENH-012 | Inventory stock invariants | Define stock dimensions, ledger posting, balance projection, reservation races and idempotency. |
| ENH-013 | Order lifecycle and snapshots | Define state machine, price/address snapshots, cancellation/partial fulfillment and duplicate submission behavior. |
| ENH-014 | Catalog compatibility | Review ProductVariant JSON naming, delete/archive semantics and API compatibility before changing behavior. |
| ENH-015 | Runtime readiness | Standardize health/readiness, graceful shutdown, config and service ports across deployables. **Partly delivered in M1 (2026-12-18):** Catalog and Inventory have server timeouts, graceful shutdown and JSON logs; Catalog has request logging, panic recovery and a 1 MiB body limit. Still open: separate readiness vs liveness endpoints and a shared config/port convention. |

## P1 — Enterprise business capability

| ID | Enhancement | Required capability |
|---|---|---|
| ENH-101 | Party and relationship governance | Person/Organization, PartyRole, PartyRelationship, identifiers, addresses, contacts and lifecycle |
| ENH-102 | Organization and facility hierarchy | Organization units, facilities, facility types, facility-party assignments and storage hierarchy |
| ENH-103 | Product master governance | Product types, categories, variants, identifiers, feature/specification, UOM/conversion, packaging and document association |
| ENH-104 | Supplier lifecycle | Supplier qualification, commercial terms, sourcing and supplier status |
| ENH-105 | Procurement lifecycle | Requisition, approval, RFQ, quotation, PO, agreement, partial receipt and rejection |
| ENH-106 | Sales lifecycle | Customer engagement, quotation, price validity, acceptance and order creation |
| ENH-107 | Warehouse operations | Storage location, put-away, picking, packing, stock count, task assignment and exception handling |
| ENH-108 | Inventory traceability | Transfer, lot/batch, serial, stock condition and valuation only where policy requires |
| ENH-109 | Fulfillment and logistics | Allocation, shipment, package, dispatch, receipt, delivery, partial shipment and returns |
| ENH-110 | Pricing and costing | Price lists, components, effective periods, discount/tax policy and committed price snapshots |
| ENH-111 | Billing and payment | Billing lifecycle, payment, applications, partial settlement, reversal and reconciliation |
| ENH-112 | Approval and workflow | Policy-driven approvals, separation of duties, escalation and audit |
| ENH-113 | Documents and communications | Document metadata/associations, communication events and delivery outcomes |
| ENH-114 | Reporting and reconciliation | Operational read models, data quality, inventory ledger/balance reconciliation and finance reconciliation |

## P1 — Platform quality

- Automated unit, integration, contract and migration tests.
- Race/concurrency tests for stock posting, reservations and order transitions.
- Transactional Outbox and consumer Inbox where events cross service boundaries.
- Retry with bounded backoff, dead-letter handling, replay and poison-message policy.
- Authentication, authorization, tenant/organization/facility scope and service identity.
- Secrets management and security scanning in local/CI workflows.
- Structured logs, metrics, distributed traces, correlation IDs and actionable alerts.
- Performance baselines and query-plan review using representative data.
- Backup/restore and disaster-recovery exercises for local persistent environments.

## P2 — Conditional advanced capabilities

- Demand forecasting and replenishment optimization.
- Multi-tenant SaaS isolation and tenant-level configuration.
- Advanced costing/valuation methods.
- Advanced warehouse slotting and labor optimization.
- Workflow rules engine and configurable approval designer.
- Analytics warehouse and predictive insights.

These must not be implemented merely because they appear in a reference model. Each requires an explicit product/business justification.

## Delivery rule

Each backlog item must have: owner context, business rationale, source evidence or proposal label, dependencies, acceptance criteria, tests, migration impact, security impact and Definition of Done. No item is marked complete from documentation alone when runtime behavior is required.
