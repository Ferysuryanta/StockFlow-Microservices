# Repository Implementation Gap — Enterprise Target

> **Historical (2026-12-18):** static review of an earlier baseline. For the current implementation status and gaps, see [Architecture Audit v2](../quality/architecture-audit-v2-2026-12-18.md) Sections 2–3. Kept for traceability; do not update.

**Status:** Static repository review, not runtime verification.

## 1. Current implementation baseline

| Capability | Current evidence | Gap to enterprise target |
|---|---|---|
| Catalog | Go service, category/product/variant CRUD and search, PostgreSQL migrations | Product master completeness, identifiers, UOM, feature typing, lifecycle, audit and compatibility contracts |
| Inventory | Go health endpoint and five migrations | No verified inventory business API; location/lot/serial/condition, counts, receiving/transfer, concurrency and ledger invariants need design |
| Order | Three migration files | No Go application/module evidenced; lifecycle API, pricing snapshots, validation, reservation orchestration and tests required |
| Party / Customer | No dedicated service/schema evidenced | Canonical party, customer/vendor roles, contact, address and identity ownership |
| Procurement | No implementation evidenced | Supplier, sourcing, PO and goods receipt process |
| Fulfillment | Source models only | Picking, packing, shipment, delivery, partial fulfillment, return |
| Pricing | No implementation evidenced | Price lists, effective dates, discounts, taxes, cost and snapshots |
| Billing / Payment | ADR for async payment; no service evidenced | Separate billing/payment lifecycle, allocation, reversal and reconciliation |
| IAM | No implementation evidenced | Authentication, authorization, credentials, sessions and service identity |
| Workflow / Approval | Source concepts only | State machines, policy evaluation, audit and human approvals |
| Reporting | No implementation evidenced | Domain read models, data quality and operational reporting |

## 2. Specific technical risks to resolve before coding

| Finding | Evidence | Required decision |
|---|---|---|
| Service port collision | Catalog default and Inventory HTTP server both use 8081 | Define a single port configuration convention and Compose service ports |
| Environment fallback mismatch | .env.example sets host port 5433; Catalog fallback was observed as 55432 | Align documented default and runtime config |
| Go module naming mismatch | Catalog uses repository-qualified module path; Inventory uses stockflow/services/inventory-service | Standardize module path and internal import strategy |
| Order service is schema-only | Migrations exist; no Order Go module/application found in audited tree | Decide service bootstrap scope after domain model |
| Product update handler error path | Error response is written but handler does not return | Add regression test and return after error |
| Product advanced-search pagination | Review found total-pages calculation uses page rather than limit in a branch/version; re-verify exact current method before changing | Add pagination edge-case tests |
| Product variant JSON naming | Domain field Attributes uses singular JSON tag attribute in reviewed file | Confirm API compatibility and choose a versioned/compatible correction |
| Physical product deletion | Repository deletes product variants and product | Decide archival/soft-delete and historical order retention before changing semantics |
| No visible CI workflow | No workflow file in audited repository tree | Add Go formatting, tests, static checks and migration validation after implementation baseline |
| Inventory migration evolution | Product dimension changes across migrations and seed data | Test clean install and upgrade path; backfill before NOT NULL/constraint changes |

## 3. Implementation order after architecture approval

1. Stabilize repository conventions: env config, ports, module paths, health/readiness and graceful shutdown.
2. Establish shared engineering baseline: lint/format/test/CI and local test database.
3. Complete Catalog correctness and API compatibility.
4. Implement Inventory domain APIs and transaction-safe stock ledger.
5. Implement Order service and its lifecycle.
6. Implement Procurement/Fulfillment modules based on approved capability scope.
7. Introduce outbox/inbox and Kafka only after event contracts are approved.
8. Implement IAM, Party foundation and remaining enterprise contexts in dependency order.

## 4. Verification required

- Go tests, race tests where appropriate, go vet, formatting and static checks.
- Clean Docker Compose startup and health/readiness.
- Clean database install and upgrade from a representative prior schema.
- API contract tests and error-path tests.
- Concurrency/idempotency tests for inventory reservations and movements.
- Integration tests for cross-service flows.
- Security tests for authorization, input validation, secrets and audit.

No gap listed above is marked fixed until code changes and corresponding verification results are recorded.
