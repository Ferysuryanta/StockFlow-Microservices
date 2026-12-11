# Candidate Canonical Enterprise Domain Map

**Status:** Draft for E1; not approved service decomposition.  
**Basis:** Supplied H1/H2 and supplementary logical diagrams, plus current repository inventory.

## 1. Candidate bounded-context map

| Candidate context | Source concepts to reconcile | Current StockFlow evidence | Ownership direction |
|---|---|---|---|
| Party & Enterprise Foundation | Party, Person, Organization, Party Role, Party Relationship, Contact Mechanism, Postal Address, Registration, Geo Boundary | No dedicated service/schema identified | Shared enterprise foundation; avoid a generic shared database for all domains |
| Identity & Access Management | User, authentication, authorization, access roles | No service implementation identified | Separate security principal and permissions from business Party Role |
| Product Master Data | Product, Product Type, Product Variant, Category, Feature, Product Document, UOM | Catalog service and database | Catalog owns product identity, taxonomy and variants |
| Facility & Warehouse | Facility, Facility Type, Container, Container Type, Location candidates | Inventory warehouses only | Inventory/Warehouse owns operational storage hierarchy; Facility master may be separate depending on enterprise usage |
| Inventory Control | Inventory balance, Inventory Movement, reservation, stock count, lot/serial candidates | Inventory migrations 000001–000005 | Inventory owns balances, reservations and immutable stock ledger |
| Procurement | Vendor/Supplier, Requirement, Quotation, Purchase Order, Receipt | No procurement service; some order/requirement diagrams | Procurement owns supplier purchasing lifecycle; don't mix with customer sales orders |
| Customer & Sales | Customer, Prospect, Quote, Sales Order, Sales Unit Requirement | Order schema has customer ID and order items | Sales/Order owns customer-facing commercial order lifecycle |
| Pricing & Costing | Price Type, Price, Rule, Price Component, cost snapshots | No pricing service/schema identified | Pricing owns price rules and effective-dated price lists; transactions preserve applied snapshots |
| Fulfillment & Logistics | Shipment, Shipment Item, Shipment Package, Shipment Receipt, Return | No service implementation identified | Fulfillment owns picking/packing/shipping/delivery/returns |
| Billing & Receivables/Payables | Billing, Billing Item, Billing Account, Billing Receipt/Disbursement | No billing service/schema identified | Billing owns invoice/credit/debit documents; distinguish AR/AP direction |
| Payment & Settlement | Payment, Payment Method, Payment Application, Payment Status, Receipt/Disbursement | Async payment ADR exists; no payment service | Payment owns payment lifecycle; Billing owns invoice/accounting obligations |
| Work Management | Work Effort, Work Order, Work Requirement, Booking Slot, Mechanic | H2 operational/service workflow concepts | Work management owns tasks and execution; adapt to warehouse work only where semantics fit |
| Agreement & Approval | Agreement, Agreement Item, Agreement Role/Status, Approval Type | No service/schema identified | Commercial agreements and approval workflow with explicit ownership |
| Communication & Documents | Communication Event, Communication Event Role, Document, Document Type | No service/schema identified | Cross-cutting capability; define ownership per business process and avoid central catch-all |
| Enterprise Reporting | Derived projections across domains | No reporting service | Read models and analytics, not transactional ownership |

## 2. Important semantic boundaries

### Party vs Customer vs User
- Party is a candidate enterprise identity root for a person or organization in the source models.
- Customer is a business role/relationship in a sales context; it is not necessarily a separate human identity.
- User is an authenticated principal. It may be linked to a Party, but must not be equated with Party or Customer.

### Party Role vs IAM Role
- Party Role classifies a party's business participation (for example customer, vendor, internal, mechanic).
- IAM Role grants application permissions.
- They must be separate models and linked only through an explicit identity-to-party association if required.

### Product vs Product Variant vs Inventory Item
- Product is the catalog concept.
- Product Variant represents a sellable/stockable configuration (StockFlow already has this).
- Inventory Item/stock balance is an operational quantity/identity at a location and may carry lot, serial, owner, status or condition.
- A stock movement is a ledger event, not a product attribute.

### Order vs Requirement vs Work Effort
- Sales Order represents a customer commitment.
- Purchase Order represents procurement commitment.
- Requirement is a source-model concept with several possible process meanings; separate domain-specific requirement types/aggregates instead of one universal aggregate.
- Work Effort/Work Order represents execution of work, not the commercial order itself.

### Shipment vs Receipt vs Inventory Movement
- Shipment represents logistics execution and its packages/items.
- Receipt records goods physically received.
- Inventory Movement records the stock ledger effect.
- A single business process may create linked records in multiple contexts; they should not be collapsed into one table/aggregate.

### Billing vs Payment
- Billing represents an amount due/credit/debit obligation and its line items.
- Payment represents settlement and payment application.
- A payment can be allocated to one or more billing documents; exact cardinality must be decided from the source and business requirements.

## 3. Candidate business processes

| Process | Candidate lifecycle | Contexts involved |
|---|---|---|
| Procure to Stock | Supplier → Purchase Request/Requirement → Purchase Order → Shipment/Receipt → Inventory Movement | Party, Procurement, Fulfillment, Inventory |
| Order to Fulfillment | Customer → Quote → Sales Order → Reservation → Pick/Pack → Shipment → Delivery | Party, Pricing, Sales, Inventory, Fulfillment |
| Inventory Transfer | Source location → Transfer request → Dispatch → In-transit → Receipt → destination balance | Inventory, Fulfillment |
| Stock Adjustment / Count | Count session → Variance approval → adjustment movement → reconciliation | Inventory, Approval |
| Return to Stock | Return authorization → receipt/inspection → disposition → stock movement/refund | Sales, Fulfillment, Inventory, Payment |
| Bill and Settle | Billing document → payment → application/allocation → reconciliation | Billing, Payment, Finance |

These process flows are candidate business analysis models, not proven sequences from the logical diagrams. Validate with requirements and process owners.

## 4. Service decomposition gate

Do not create a microservice for every row above. E1/E2 must assess:
- business capability cohesion;
- independent lifecycle and invariants;
- data ownership and consistency boundary;
- deployment and operational cost;
- integration frequency and latency;
- security and compliance needs;
- local-first implementation feasibility.

The first implementation horizon may keep some capabilities as modules inside an existing service until there is a clear reason to split.
