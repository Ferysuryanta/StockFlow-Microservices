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
