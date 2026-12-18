# StockFlow — Architecture Decision Records

This folder stores decisions that materially affect the architecture. Each ADR should include context, decision, consequences, and status.

| ADR | Decision | Status |
|---|---|---|
| [ADR-001](001-single-warehouse.md) | Start with a single warehouse (Phase 1 operating assumption; clarified 2026-12-18) | Accepted initial direction |
| [ADR-002](002-async-payment.md) | Process payment asynchronously | Accepted initial direction |
| [ADR-003](003-reservation-expiration.md) | Reservation expiration is 15 minutes (policy parameter; clarified 2026-12-18) | Accepted initial direction |
| [ADR-004](004-database-per-service.md) | Use database per service ("User" = Identity & Access only; clarified 2026-12-18) | Architecture principle |
| [ADR-005](ADR-005-enterprise-party-and-facility.md) | Enterprise party and facility | Proposed |
| [ADR-006](ADR-006-inventory-ledger-and-balance.md) | Inventory movement ledger and balance projection; M2 decisions (grain, NUMERIC quantities in base UOM, posting header, DB-enforced ledger, idempotency, fail-closed Catalog validation, row locks, inspection stock) | Accepted (M2, 2026-12-18) |
| [ADR-007](ADR-007-domain-ownership-and-integration.md) | Domain ownership and integration | Proposed |
| [ADR-008](ADR-008-inventory-migration-000003-remediation.md) | Inventory migration 000003 remediation and migration-tool CI | Accepted |
| [ADR-009](ADR-009-product-lifecycle.md) | Product and variant lifecycle: DRAFT/ACTIVE/DISCONTINUED/INACTIVE, hard delete only in DRAFT, no SKU reuse | Accepted |

Update an ADR rather than silently changing a decision. If a decision is superseded, record the replacement and link both records.
