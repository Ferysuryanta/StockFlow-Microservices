# Current-State Gap and Incremental Migration Strategy

**Status:** Working proposal. Static migration inspection only; no SQL migration has been executed in this review.

## Current repository facts

### Catalog

- `categories`: UUID identity, name, unique slug, status and timestamps.
- `products`: category reference, name, description, status and timestamps.
- `product_variants`: product reference, unique SKU/barcode, JSONB attributes, status and timestamps.
- Catalog is the only service with a documented business API implementation in the current repository.

### Inventory

Current migration 000001 declares `warehouses`, variant-oriented `inventories`, `reservations`, `reservation_items`, and `stock_movements`. It already declares `product_variant_id`, unique (warehouse, variant), and inventory/variant composite uniqueness.

Migration 000002_refine_inventory_schema.up.sql is written against an older schema: it attempts to add the already-present `product_variant_id`, drop legacy constraints/columns absent from 000001, and add a second variant key. The chain is not clean-install safe as checked in.

Migration 000004 seeds a warehouse; 000005 seeds 20 inventory balances and 20 receipt movements. There is no 000003 migration file found in the current migration directory search. Confirm exact directory contents before asserting numbering completeness.

Inventory has a minimal Go health endpoint; business inventory APIs are not implemented.

### Order

- `orders` and `order_items` are migration-defined.
- Orders contain customer reference, status, currency, subtotal/total and idempotency key.
- Order items retain product/variant IDs and SKU/product-name/quantity/unit-price snapshots.
- Migration 000002 changes NULL uniqueness semantics using `NULLS NOT DISTINCT`.
- Migration 000003 seed SQL is corrupted: a shell command and unrelated Inventory query appear inside the A5 Notebook numeric values.
- No Order Go runtime or business API is present in the audited tree.

## Gap summary

| Capability | Current evidence | Target gap |
|---|---|---|
| Party | No canonical Party service/schema confirmed | Party, Person, Organization, roles, contacts, relationships |
| Facility | Warehouse-centric foundation | Facility hierarchy/types, party assignment, storage locations |
| Product | Category/Product/Variant | Product type, feature, UOM, identifiers, packaging, documents |
| Inventory | Variant balance, reservation, movement tables declared | Locations, ownership, status, count/adjustment/transfer, lot/serial and valuation policies |
| Procurement | Not confirmed implemented | Requisition, RFQ, supplier quotation, PO, receipt, agreement |
| Sales/Order | Basic Order/OrderItem schema | Sales quotation, order lifecycle/history, richer snapshots, returns |
| Fulfillment | Not confirmed implemented | Shipment, package, receipt, delivery and returns |
| Finance | Not confirmed implemented | Billing, payment, payment application, AP/AR readiness |
| IAM | No enterprise IAM context confirmed | Organization/facility scoped authorization |
| Platform | Compose only starts PostgreSQL; no visible CI workflow in initial search | Service runtime, messaging, gateway, test and observability automation |

## Safe migration approach

1. Establish whether local/shared databases have applied each migration; inspect migration version tables and actual schemas before changing migration history.
2. Never rewrite a historical migration that may have been applied in a persistent environment.
3. For disposable local databases only, choose a single canonical baseline and rebuild all up/down migrations coherently; validate from an empty database.
4. For persistent environments, preserve applied history and use forward-only corrective migrations with explicit data-preservation/backfill steps.
5. Use expand-and-contract for breaking changes: add, backfill, dual-validate, switch consumers, then retire old structures only after evidence.
6. Preserve Catalog API compatibility or introduce explicit versioning.
7. Do not add cross-service foreign keys; validate external IDs through contracts/events and reconciliation.
8. Add reconciliation reports for migrated counts, references, stock totals and ledger/balance agreement.
9. Keep Docker Compose as the local integration environment.

No DDL in this document is executable or approved. Physical schema design belongs to E4 after business rules and cardinalities are validated.


## Remediation checkpoint (2026-12-11)

The continuation branch contains these targeted corrections:
- Order seed 000003: restored the A5 Notebook numeric tuple (quantity 2, unit price 100000, subtotal 200000).
- Inventory migration 000002: converted the conflicting duplicate variant transition to a documented no-op because migration 000001 already creates the variant-oriented schema in the current repository baseline.
- This no-op is a clean-install sequence reconciliation only. It does not repair a database whose migration history/schema has diverged. Before applying on any persistent database, inspect the migration version table and actual DDL; use a forward-only environment-specific correction where required.
- Catalog pagination: centralized total-page calculation using the page size.
- Catalog update handler: returns immediately after writing an error response.
- Catalog PostgreSQL default port: aligned to Compose/.env.example (5433).
- Inventory health server: configurable port default 8082, avoiding Catalog's 8081 default.
- Inventory Go module path: aligned with the repository import namespace.

## Verification status

- Unit test added for pagination page-count boundaries.
- CI workflow added for gofmt, `go test -race`, and `go vet` in Catalog and Inventory.
- The changes have not yet been executed in a local runtime or verified by a completed GitHub Actions run at the time of this update.
