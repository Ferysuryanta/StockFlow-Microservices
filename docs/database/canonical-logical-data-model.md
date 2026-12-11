# Canonical Logical Data Model — Working Proposal

This is a domain-level model, not executable DDL. Names are canonical working names. Source spellings and aliases must remain in the E0 traceability register. PK/FK, cardinality, nullability, SQL types, uniqueness and indexes require explicit evidence or E3/E4 decisions.

## Party Management

- Party
- Person — individual detail linked to Party.
- Organization — legal/business detail linked to Party.
- PartyRole, PartyRoleType, PartyRoleStatusHistory
- PartyRelationship, PartyRelationshipType
- PartyIdentifier, PartyRegistration
- ContactMechanism, PartyContactMechanism
- PostalAddress, PartyAddress / address-purpose association

## Organization & Facility

- OrganizationUnit
- Facility, FacilityType, FacilityStatusHistory
- Facility hierarchy (parent facility reference)
- FacilityPartyAssignment
- StorageZone, StorageLocation (proposal)
- Container, ContainerType

## Product Master

- Product, ProductType
- ProductCategory, ProductCategoryAssignment
- ProductVariant, ProductIdentifier
- FeatureType, ProductFeature
- UnitOfMeasure, UOMConversion
- ProductPackaging, ProductDocument, ProductAssociation

## Inventory

- InventoryBalance — current quantity projection for explicitly defined stock dimensions.
- InventoryMovement, InventoryMovementLine — posted stock history and corrections.
- InventoryReservation, InventoryReservationLine
- InventoryAdjustment
- StockCount, StockCountLine
- InventoryTransfer, InventoryTransferLine
- InventoryItem only when unit-level identity is required.
- InventoryLot, SerialNumber, InventoryValuation are optional capabilities pending policy decisions.

## Procurement

- PurchaseRequisition, PurchaseRequisitionLine
- RequestForQuotation, SupplierQuotation, SupplierQuotationLine
- PurchaseOrder, PurchaseOrderLine
- PurchaseAgreement, PurchaseAgreementLine
- GoodsReceipt, GoodsReceiptLine
- SupplierInvoice reference; Billing owns invoice lifecycle.

## Sales & Order

- CustomerProfile only for attributes not owned by Party Management.
- SalesQuotation, SalesQuotationLine
- Order, OrderItem, OrderRole, OrderStatusHistory
- OrderPriceSnapshot, OrderAddressSnapshot
- ReturnOrder / return workflow subject to process validation.

## Fulfillment & Logistics

- FulfillmentRequest
- WarehouseTask, WarehouseTaskLine
- Shipment, ShipmentItem, ShipmentPackage, PackageContent
- ShipmentStatusHistory
- ShipmentReceipt, ShipmentReceiptLine
- Carrier and delivery confirmation where required.

## Pricing & Finance

- PriceList, PriceListEntry, PriceComponent, PricingRule
- Billing, BillingItem, BillingRole, BillingStatusHistory
- Payment, PaymentMethod, PaymentApplication
- Receipt and Disbursement concepts; exact ownership to be validated.

## Cross-cutting

- ApprovalPolicy, ApprovalRequest, ApprovalStep
- Document, DocumentType, DocumentAssociation
- CommunicationEvent
- AuditEvent

## Modelling rules

- Do not create a universal Status table for unrelated lifecycles.
- Effective dating is used only where historical validity is a business requirement.
- Committed transactions snapshot commercial values, identifiers and addresses required for historical reproduction.
- Business identity is distinct from authentication identity.
- Do not create one table or service for every source entity without validating business meaning and bounded-context ownership.
- Inventory Balance is a projection; posted movement history is the auditable source for reconciliation.
