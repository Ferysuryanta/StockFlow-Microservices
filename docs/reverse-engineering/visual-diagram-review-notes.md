# Visual Diagram Review Notes — E0 Checkpoint

**Review date:** 2026-12-11  
**Method:** Rendered source PDFs at 220 DPI and inspected full-page and zoomed regions.  
**Important:** These notes are a visual checkpoint, not yet an exhaustive attribute/key/connector extraction.

## H1 — Logical Model View (H1)

**Source:** `h1.pdf`, page 1.

Visually confirmed regions include:
- Party foundation: Person and Organization are separate detail entities with visible Party references; Postal Address and Contact Mechanism concepts are present.
- Prospect/sales: Suspect, Prospect, Prospect Source, Prospect Role, Salesman and related sales concepts.
- Commercial/vehicle sales: Requirement, Sales Unit Requirement, Sale Type, Vehicle Sales Order and order subtype concepts.
- Supporting concepts: Party Document, Product, Ship To, Service Reminder, Dealer Claim Type and communication-event concepts.

Explicit FK labels visibly appear on selected attributes (for example Person/Organization Party references and several Prospect/Requirement references). The diagram contains many dashed connectors and association symbols. Their exact endpoints and cardinalities must be transcribed in a dedicated relationship matrix; do not infer them from spatial proximity.

## H2 — Logical Model View (H2)

**Source:** `h2.pdf`, page 1.

Visually confirmed concepts include:
- Requirement and Work Requirement;
- Work Service Requirement and Work Product Requirement;
- Booking Type, Booking Slot Standard, Booking Slot and Work Order Booking;
- Mechanic, Vehicle, Vehicle Identification, Customer;
- Vehicle Work Requirement, Work Order and Estimation;
- reminder and communication-event concepts.

Visible FK labels include Requirement references to Facility/Parent Requirement/Requirement Type, Work Booking references to booking/vehicle/customer-related entities, and Vehicle Work Requirement references to Requirement/Mechanic/Vehicle/Vehicle Identification/Customer. These are source-level labels, not assertions that StockFlow should implement the same schema.

## Inventory model

**Source:** `inventory.pdf`, page 1; distinct-content spelling variant `invenotry.pdf`, page 1.

The diagrams visibly include:
- Shipment Package, Shipment Package Type, Package Status and Package Content;
- Shipment Receipt, Shipment Item, Shipment Receipt Role/Status;
- Inventory Movement and Inventory Movement Status;
- Inventory Item and Inventory Item Status;
- Inventory Adjustment, Picking Slip, Moving Slip;
- Facility, Container, Good, Feature, Party and Ship To.

The inventory model is not just a stock-balance table. It contains receiving, movement, adjustment and warehouse execution concepts. The two source variants must be compared field-by-field and connector-by-connector before canonical adoption.

## Orders model

**Source:** `orders.pdf`, page 1; distinct-content variant `orders(1).pdf`, page 1.

Visually confirmed concepts include:
- Orders, Order Type, Order Role, Order Item, Order Item Billing Item;
- Billing Item, Order Billing Item, Order Item Requirement;
- Customer Order, Vendor Order, Internal Order;
- Purchase Order, Sales Order and specialized vehicle/part/regular sales and purchase order concepts;
- Shipment Item, Order Payment, Order Shipment Item;
- Customer, Vendor, Internal, Bill To, Ship To, Payment and Payment Application.

This source distinguishes commercial order types and roles. The current StockFlow `orders` table is a much narrower subset and should not be assumed to cover procurement and sales lifecycles equally.

## Interpretation limits

- Diagram connector endpoints can be ambiguous where many dashed lines cross.
- Some source PK/FK markers are legible only after zooming; this note does not claim exhaustive key capture.
- Cardinality symbols must be recorded exactly from each endpoint, not inferred from entity semantics.
- PDF text extraction remains useful for attribute indexing, but visual evidence governs connector interpretation.
- Continue visual review across all distinct model families and variants before marking E0 complete.


## Shipment model

**Source:** `shipment.pdf`, page 1.

Visually confirmed concepts include Facility, Postal Address, Shipment Type, Ship To, Shipment, Shipment Item, Shipment Package, Shipment Status, Shipment Receipt, Shipment Billing Item, Shipment Outgoing, Shipment Incoming, Product Shipment Incoming, Package Receipt and Product Package Receipt. Shipment has visible references to shipment type, facility, postal-address roles and ship-to/ship-from concepts. Shipment Item and Shipment Receipt expose product/package/order-item-related references. The diagram supports treating shipment execution, receipt confirmation and package handling as distinct concepts. Exact connector cardinalities still require endpoint-by-endpoint capture.

## Billing model

**Source:** `billing.pdf`, page 1.

Visually confirmed concepts include Billing, Billing Item, Billing Item Type, Billing Status, Billing Role, Billing Account, Vendor, Customer, Sale Type, Billing Receipt and Billing Disbursement. Billing Item visibly references Billing and product/inventory/order-related concepts and contains quantity, base/unit price, discount, tax and total amount attributes. Billing Role associates a party and role type with Billing. Billing Receipt and Billing Disbursement appear as separate financial direction concepts. This supports keeping billing lifecycle distinct from payment execution.

## Payment model

**Source:** `payment.pdf`, page 1.

Visually confirmed concepts include Payment, Payment Type, Payment Method, Payment Method Type, Payment Status, Payment Role, Payment Application, Billing Account, Billing and Bill To. Payment visibly references type, method, internal party and paid-to/paid-from parties, and carries payment number, date, amount and reference number. Payment Application visibly associates Payment, Billing Account and Billing with an applied amount. This supports modelling payment allocation separately from the payment transaction itself.

## Current variant review status

The source variants `billing(1).pdf`, `payment(1).pdf` and `shipment(1).pdf` are distinct-content files. Their visual and field-level semantic deltas are not yet fully captured; this checkpoint does not select one variant as canonical.
