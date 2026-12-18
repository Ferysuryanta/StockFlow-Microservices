# Repository-to-Model Traceability

> **Historical (2026-12-18):** this is the initial pre-hardening audit. For the current repository state, see [Architecture Audit v2](../quality/architecture-audit-v2-2026-12-18.md) and [Repository Traceability Revalidation](../quality/repository-traceability-revalidation.md). Kept for traceability; do not update.

**Status:** Initial repository audit; not a final mapping.

## Repository baseline

- Repository: `Ferysuryanta/StockFlow-Microservices`
- Audited branch: `main`
- Audited commit: `8f46dbbe697d8be952d39bd97cb8c100dae44d14`
- Repository visibility: private
- Working branch for this documentation effort: `feature/enterprise-reverse-engineering`

## Implementation inventory

| Area | Evidence in repository | Audit classification |
|---|---|---|
| Catalog | Go layered service, migrations, API docs | Implemented foundation |
| Inventory | Go health endpoint and migrations 000001–000005 | Schema foundation; business API not evidenced |
| Order | Migrations 000001–000003 | Schema foundation; service implementation not evidenced |
| User / IAM | No service source found in audited tree | Planned |
| Kafka | No active configuration/source found | Planned |
| Redis | No active configuration/source found | Planned |
| Envoy gateway | No configuration found | Planned |
| CI workflows | No workflow files found in audited tree | Not present in audited tree |
| Automated tests | No test files found in audited tree | Not evidenced |

## Current database concepts

### Catalog

Source: `services/catalog-service/migrations/000001_create_catalog_schema.up.sql`

- `categories`: UUID identifier, name, slug, status, timestamps.
- `products`: UUID identifier, category reference, name, description, status, timestamps.
- `product_variants`: UUID identifier, product reference, SKU, barcode, JSONB attributes, status, timestamps.

Explicit relationships:
- [S] Product references Category.
- [S] Product Variant references Product.

### Inventory

Sources: `services/inventory-service/migrations/000001_create_inventory_schema.up.sql` through `000005_seed_inventory_data.up.sql`.

Core concepts include:
- `warehouses`
- `inventories`
- `reservations`
- `reservation_items`
- `stock_movements`

The migration history evolves the inventory product dimension toward `product_variant_id`. The current schema and seed scripts must be treated as a migration sequence, not read from migration 000001 alone.

Important limitations:
- Inventory uniqueness is currently warehouse + product variant; bin/location, lot/batch, serial and stock-condition dimensions are not represented in that uniqueness grain.
- `product_id` remains present in the inspected schema/seed history alongside `product_variant_id`; its intended long-term role needs a deliberate decision.
- Reservation and movement idempotency foundations exist, but event publication/outbox and distributed consumer reliability were not evidenced.

### Order

Sources: `services/order-service/migrations/000001_create_order_schema.up.sql` and subsequent migrations.

Core concepts:
- `orders`
- `order_items`

Order items preserve SKU and product-name snapshots. The schema includes a customer identifier but does not establish a cross-database foreign key to a Customer/Party owner.

## Cross-service observations

1. Catalog and Inventory have different Go module paths. Catalog uses a repository-qualified module path; Inventory uses `stockflow/services/inventory-service`.
2. Catalog defaults to port 8081; Inventory entrypoint also listens on 8081. Running both concurrently requires explicit port configuration.
3. `.env.example` uses PostgreSQL host port 5433, while Catalog configuration fallback is 55432. Compose reads the environment variable, so actual behavior depends on the local `.env`.
4. Order has migrations but no Go module or application source in the audited tree.
5. README implementation status is behind the presence of Inventory and Order schema foundations.
6. No active Kafka, Redis, Envoy or CI workflow configuration was found in the audited tree.

## Code review issues to validate/fix in a dedicated code-quality change

| Priority | Location | Finding |
|---|---|---|
| P1 | Catalog product handler | Update error path appears to continue after writing the error response; verify and add return |
| P1 | Catalog product service | Advanced-search total-pages numerator appears to use page number rather than page size |
| P2 | Catalog domain | ProductVariant JSON tag uses singular `attribute` while field is plural `Attributes` |
| P2 | Catalog category service | Repository dependency is concrete despite an interface being declared |
| P2 | Catalog product repository | Physical deletion policy should be reviewed against transaction-history retention |

These findings are static-review observations. Build, tests, database migration execution, and runtime behavior have not been verified in this audit.

## Required next traceability step

Map each source entity to:
1. canonical enterprise concept;
2. owning bounded context;
3. current repository artifact (if any);
4. source-vs-proposed classification;
5. adoption decision and rationale;
6. required migration or implementation action.

Do not treat missing cross-database foreign keys as an error by default: database-per-service ownership usually requires API/event references rather than physical cross-database constraints.
