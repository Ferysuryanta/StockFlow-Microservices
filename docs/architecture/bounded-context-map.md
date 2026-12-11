# Bounded Context Map — Enterprise Inventory Management Platform

**Status:** Working proposal; pending E0 evidence closure and E1/E2 business validation.

| Context | Owns authoritative state | Key external references | Priority |
|---|---|---|---|
| Party Management | Party, Person, Organization, PartyRole, PartyRelationship, identifiers, contacts, addresses | Party IDs | P0 |
| Organization & Facility | OrganizationUnit, Facility, FacilityType, facility hierarchy, facility-party assignments | Party IDs | P0 |
| Identity & Access | User, credentials, IAM roles, permissions, memberships, resource scopes | Optional Party/Person link | P0 |
| Product Master / Catalog | Product, ProductVariant, Category, Feature, UOM, identifiers, packaging | Party/manufacturer IDs if needed | P0 |
| Procurement | Requisition, RFQ, supplier quotation, PurchaseOrder, purchase agreement, goods receipt initiation | Party, Product, Facility IDs | P0 |
| Sales | Customer profile, quotation, sales pricing and sales terms | Party, Product IDs | P0 |
| Order Management | Order, OrderItem, order lifecycle, order snapshots | Party, Product, Reservation IDs | P0 |
| Inventory | InventoryBalance, InventoryMovement, Reservation, Adjustment, Transfer, optional Lot/Serial | Product, Facility, Order IDs | P0 |
| Warehouse Operations | StorageLocation, Container, WarehouseTask, picking, packing, stock count | Facility and Inventory IDs | P1 |
| Fulfillment & Logistics | FulfillmentRequest, Shipment, ShipmentItem, Package, ShipmentReceipt, delivery and returns | Order, Facility, Party IDs | P1 |
| Pricing | PriceList, PriceListEntry, PriceComponent, discount/tax rules, effective periods | Product and Party IDs | P1 |
| Billing | Billing, BillingItem, invoice lifecycle, receivable/payable document lifecycle | Order and Party IDs | P2 |
| Payment | Payment, PaymentMethod, PaymentApplication, Receipt, Disbursement | Billing and Party IDs | P2 |
| Workflow & Approval | ApprovalPolicy, ApprovalRequest, ApprovalStep, work assignment | Domain aggregate IDs | P1 cross-cutting |
| Document & Communication | Document metadata/associations, CommunicationEvent and delivery state | Domain aggregate IDs | P1 cross-cutting |
| Reporting & Analytics | Read models, metrics, aggregates, data quality/reconciliation views | Published events/data extracts | P2 |

## Context ownership rules

- Party Management owns identity; other contexts reference Party IDs and retain local snapshots where historical reproduction is required.
- IAM identity and authorization are not equivalent to business PartyRole.
- Catalog owns product definitions; Inventory owns stock state and stock postings.
- Procurement owns purchase orders; Inventory owns stock receipt posting.
- Sales owns quotation and commercial intent; Order Management owns committed order lifecycle.
- Inventory owns reservation and balance; Fulfillment owns shipment execution.
- Billing owns invoice lifecycle; Payment owns payment and allocation lifecycle.
- Reporting consumes published facts and does not own operational transactions.
- Workflow coordinates approvals but does not own the business aggregate being approved.

## Deployment rule

A bounded context is not automatically a microservice. Start with modular boundaries; split deployables only when autonomy, scale, security, resilience, or release cadence justifies it. Database ownership follows the bounded context and must not be bypassed by cross-service writes.

## Open decisions

- Party/Organization/Facility/IAM deployment boundaries.
- Whether Procurement and Sales begin as separate services or modular contexts.
- Whether Warehouse Operations is initially a module inside Inventory.
- Which contexts require independent databases in the first release.
