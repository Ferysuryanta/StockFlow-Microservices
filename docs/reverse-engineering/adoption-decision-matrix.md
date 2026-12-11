# Source Concept Adoption Decision Matrix

**Status:** Preliminary. Decisions below are working hypotheses pending complete source visual review and E1 business validation.

## Decision definitions

- **ADOPT:** retain the source concept with little semantic change.
- **ADAPT:** reuse the idea but change boundaries, naming, attributes or lifecycle to fit StockFlow.
- **DEFER:** valid enterprise capability, but not needed in the current implementation horizon.
- **REJECT:** do not carry the concept into StockFlow because it is irrelevant, duplicative or semantically unsafe.

## Preliminary decisions

| Source concept | Decision | StockFlow direction | Rationale / open question |
|---|---|---|---|
| Party / Person / Organization | ADAPT | Enterprise party foundation | Useful to unify external and internal actors; define identity, privacy and ownership carefully. |
| Party Role / Role Type | ADAPT | Business party-role model | Preserve business participation; keep separate from IAM authorization roles. |
| Contact Mechanism / Postal Address | ADAPT | Contact points and addresses | Support multiple contact points, purpose and validity; confirm address hierarchy and source cardinality. |
| Party Relationship | ADAPT | Typed party-to-party relationship | Useful for customer/vendor/parent-company relationships; define effective dates and relationship lifecycle. |
| Product / Product Type | ADOPT | Catalog product master | Strong fit with current Catalog implementation. |
| Category / Category Type | ADOPT | Product taxonomy | Preserve hierarchy and category assignment; assess multi-category product support. |
| Feature / Feature Type | ADAPT | Product attributes/specification model | Need typed, validated attributes; avoid unrestricted JSON as the only master-data model. |
| Product Association | ADAPT | Product relationship/kit/substitute model | Clarify association types and effective dates; avoid conflating variant composition with product relations. |
| UOM / UOM Type | ADAPT | Unit-of-measure master and conversions | Needed for procurement, stock and fulfillment; conversion precision and base units require business rules. |
| Facility / Container | ADAPT | Warehouse, location, bin and container hierarchy | Adapt vehicle/dealer facility concepts to StockFlow physical storage. |
| Inventory Movement | ADOPT | Immutable stock ledger | Strong fit; define movement reason, source document, idempotency and valuation linkage. |
| Shipment / Shipment Item / Package | ADAPT | Fulfillment and logistics model | Preserve package/item/receipt distinctions; define partial shipment and multi-order consolidation. |
| Shipment Receipt / Goods Receipt | ADAPT | Receiving workflow | Link to PO/shipment and inventory posting; do not assume source names map exactly to procurement. |
| Requirement | ADAPT | Domain-specific request aggregates | Source concept appears in multiple contexts; do not create one universal Requirement service/table. |
| Work Effort / Work Order | ADAPT | Warehouse task / operational work | Reuse execution lifecycle selectively; mechanic/service semantics are not identical to warehouse tasks. |
| Booking Slot / Booking Type | DEFER | Optional appointment/scheduling module | Useful for dock/receiving appointments only if business requirements justify it. |
| Customer / Prospect | ADAPT | Customer and lead role/context | Keep customer role distinct from party identity; lead lifecycle needs business validation. |
| Quote / Quote Item | ADAPT | Sales quotation | Useful commercial lifecycle; determine pricing validity, expiry and conversion to order. |
| Sales Order / Purchase Order | ADAPT | Separate sales and procurement aggregates | Similar names do not mean same lifecycle or ownership. |
| Price Type / Price / Pricing Rule | ADAPT | Price lists, effective-dated prices and rule evaluation | Need full pricing source visual review; transaction prices must be snapshotted. |
| Billing / Billing Item | ADAPT | Invoice, credit/debit and account obligations | Separate AR/AP direction, tax, currency and accounting lifecycle. |
| Payment / Payment Application | ADAPT | Payment and allocation | Separate payment status from billing status; model partial allocations and reversals. |
| Agreement / Agreement Item | DEFER | Commercial contract module | Enterprise useful but not required before core stock/order operations. |
| Approval | ADAPT | Configurable approval workflow | Approval policies need explicit state machine and audit trail. |
| Communication Event | ADAPT | Domain notifications and communication history | Avoid generic event table as a substitute for domain events or message broker. |
| Document / Document Type | ADAPT | Document metadata and attachment references | Binary storage strategy and retention/security are not specified by source. |
| Fixed Asset | DEFER | Asset management | Useful for enterprise operations but separate from stockable inventory. |
| Geo Boundary / Regional | ADAPT | Geography master | Normalize country/region/city hierarchy only after source and localization review. |
| Dealer Reminder / Vehicle-specific concepts | REJECT or ADAPT selectively | No direct vehicle-dealer domain | Retain only generic reminder/scheduling patterns that serve StockFlow; reject vehicle-specific attributes. |
| Motor / Vehicle Identification / Mechanic | REJECT or ADAPT selectively | Not StockFlow core domain | Do not import automotive-specific entities unless StockFlow later supports that vertical. |
| Customer Segment / Market Category | DEFER | Segmentation | Add only when pricing, sales or reporting requirements justify it. |

## Decisions requiring evidence before approval

1. Inventory model variants: confirm whether Shipment Package, Good, Shipment Item and Inventory Movement represent the full intended stock model.
2. Order variants: distinguish sales, purchase, return and vehicle-specific order entities.
3. Billing variants: reconcile Billing Type, Billing Account, Billing Receipt/Disbursement and Bill To/Bill From semantics.
4. Payment variants: reconcile Payment Type, Payment Method, Payment Application, Receipt and Disbursement.
5. H1/H2: confirm whether differences are domain additions or diagram-layout/extraction artifacts.
6. PK/FK/cardinality: inspect visual connectors and markers for every relationship.

No final adoption decision is approved until its source document, exact entity/attribute evidence, bounded-context owner and business rationale are recorded.
