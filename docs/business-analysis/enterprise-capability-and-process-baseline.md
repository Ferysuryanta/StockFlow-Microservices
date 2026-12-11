# Enterprise Business Capability and Process Baseline (E1)

**Status:** Working baseline derived from uploaded logical-model families and the v0.2 proposal. This is not a validated business requirements specification. Business owners must confirm policy, actors, exceptions and priorities.

## 1. Capability hierarchy

### A. Enterprise foundation
- Party identity and legal/business profiles.
- Party roles and relationships.
- Organization and organization-unit hierarchy.
- Facility, facility type, facility hierarchy and geography.
- Contact mechanisms, postal addresses, registration and document associations.
- Identity, authentication, authorization and scoped membership.

### B. Master data
- Product, product type and product category.
- Product variant, feature/specification and identifiers.
- Unit of measure and conversion.
- Product association, packaging, container and product documents.
- Status and classification governance.

### C. Supply and procurement
- Supplier qualification/profile.
- Purchase requisition and approval.
- Request for quotation and supplier quotation.
- Purchase order and purchase agreement.
- Goods receipt, accepted/rejected quantity and inventory posting.

### D. Sales and order
- Customer qualification/profile.
- Sales quotation and commercial terms.
- Sales order and order item.
- Order approval and lifecycle.
- Order cancellation, amendment and return initiation.

### E. Inventory and warehouse operations
- Warehouse/facility and storage location.
- Inventory balance by approved stock dimensions.
- Receipt, issue, reservation, release, fulfillment, adjustment and transfer movements.
- Stock count and variance posting.
- Picking, packing, container handling and warehouse work.
- Lot/serial traceability where policy requires it.

### F. Fulfillment and logistics
- Fulfillment request and allocation.
- Shipment and shipment item.
- Package/container and package content.
- Shipment dispatch and receipt confirmation.
- Delivery, return and exception handling.

### G. Pricing and finance operations
- Price lists and price components.
- Discount/tax rules and effective periods.
- Billing and billing items.
- Payment methods, payment, receipt/disbursement and payment application.
- AP/AR integration readiness and reconciliation.

### H. Cross-cutting governance and intelligence
- Approval policy and workflow execution.
- Work assignment and operational communication.
- Documents and document associations.
- Audit trail, operational reporting and data quality/reconciliation.

## 2. Core end-to-end business processes

| Process | Trigger | Main lifecycle | Primary owning contexts | Key control points |
|---|---|---|---|---|
| Party onboarding | New person/organization | Draft → verified → active/suspended | Party, IAM | Identity uniqueness, evidence, authorization |
| Product onboarding | New sellable/stockable product | Draft → reviewed → active/inactive | Catalog | SKU/identifier governance, UOM, variant completeness |
| Procure-to-stock | Replenishment need | Requisition → approval → RFQ/quote → PO → receipt → stock posting → supplier invoice | Procurement, Workflow, Inventory, Billing | Approval limits, partial receipt, rejected goods, duplicate posting |
| Quote-to-order | Customer demand | Quote → pricing → acceptance → order creation | Sales, Pricing, Order | Price validity, customer terms, snapshot accuracy |
| Order-to-fulfillment | Accepted order | Validate → reserve → allocate → pick/pack → ship → deliver/close | Order, Inventory, Warehouse, Fulfillment | Availability, idempotency, partial fulfillment, cancellation race |
| Inventory transfer | Rebalance stock | Request → approve → issue from source → in-transit → receive at destination | Inventory, Warehouse | In-transit ownership, loss/damage, partial receipt |
| Stock count-to-adjustment | Scheduled/ad-hoc count | Freeze/snapshot → count → reconcile → approve → adjustment posting | Warehouse, Inventory, Workflow | Separation of duties, variance threshold, ledger consistency |
| Return-to-restock | Return authorization | Request → receive → inspect → disposition → restock/scrap/refund | Sales/Order, Fulfillment, Inventory, Billing/Payment | Condition, traceability, refund and inventory reconciliation |
| Bill-to-settle | Invoiceable event | Bill → issue → payment → application → reconcile | Billing, Payment | Partial payment, overpayment, reversal, currency |
| Close and report | Period close | Extract → reconcile → certify → report | Reporting, domain owners | Completeness, cut-off, lineage and auditability |

## 3. Domain invariants to validate

- A business Party identity is not the same thing as an IAM credential or login.
- Product master identity is distinct from a product variant and from a physical stock unit.
- Inventory available quantity must reconcile with on-hand less reservations under a defined reservation policy.
- Posted stock movements must not be silently overwritten; corrections are represented by traceable reversals/adjustments.
- A purchase order and a sales order have different counterparties, intent, lifecycle and commercial rules.
- Shipment execution and proof of receipt are not the same event as order completion unless business policy explicitly defines them.
- Billing and payment are separate lifecycles; a payment can be partially allocated, reversed or unapplied.
- Historical transactions must retain the commercial facts needed to reproduce the accepted terms.

## 4. Business questions blocking approval

1. Which legal entities, branches and facilities must be supported in the first enterprise release?
2. Can a Party simultaneously be customer, supplier, carrier and employee?
3. Is one order allowed to be fulfilled from multiple warehouses or locations?
4. Are partial reservations, backorders, substitutions and split shipments required?
5. Which products require lot, expiry date, serial or quality status?
6. How are UOM conversions and fractional quantities handled?
7. What are the approval thresholds for purchase, adjustment, discount and write-off?
8. Which costing policy is required (e.g. moving average, FIFO, standard) and who owns valuation?
9. Are multi-currency, tax jurisdictions and credit terms in initial scope?
10. What return dispositions and refund timing are required?

## 5. E1 exit criteria

- Actors and capabilities validated.
- Core processes have normal, alternate and failure paths.
- Lifecycle states and transition guards are defined per aggregate.
- Business invariants and approval policies are explicit.
- Open questions have owners and priority.
- Initial release scope and deferred capabilities are agreed.

Until these criteria are met, this document remains a working baseline and must not be translated directly into physical DDL.
