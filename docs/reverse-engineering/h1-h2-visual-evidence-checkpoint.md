# E0 Visual Evidence Checkpoint — Enterprise Party & Commercial Engagement / Operational Work & Resource Scheduling

**Date:** 2026-12-11  
**Status:** Partial source extraction; not an E0 sign-off  
**Branch:** `docs/e0-h1-h2-visual-evidence`

## Naming convention

The original source identifiers **H1** and **H2** are retained as immutable source-family IDs for traceability to the supplied PDFs. The following StockFlow-aligned working names are added for project discussion and documentation:

| Source ID | StockFlow-aligned working name | Source scope represented | StockFlow relevance |
|---|---|---|---|
| H1 | **Enterprise Party & Commercial Engagement Model** | Party/person/organization, prospect, sales engagement, requirements, product/vehicle sales references, communication and reminders | Party Management, Sales, Customer Relationship, Product references, and commercial engagement |
| H2 | **Operational Work & Resource Scheduling Model** | Requirements, work/service requirements, bookings, slots/capacity, work orders, roles/statuses, mechanic/vehicle references, reminders | Work Management, Warehouse Operations, task/resource scheduling, operational communication |

These are **working names, not claims that the automotive source models are already generic StockFlow designs**. Source entity names and terminology remain preserved in the evidence catalogue. StockFlow canonical names are recorded separately. Workshop-specific concepts such as Vehicle, Mechanic, Motor and Service Reminder must not be copied into generic inventory without a justified business requirement.

## 1. Source files inspected

| Source family | Inspected file | Page | Review status |
|---|---|---:|---|
| H1 | `h1(1)(1).pdf` | 1 | Visual overview and selected entity labels; complete attribute transcription still open |
| H2 | `h2(1).pdf` | 1 | Diagram rendered at 300 DPI; entity and selected attribute extraction recorded below |

The archive register contains multiple H1/H2 variants. Neither inspected file is declared authoritative. All distinct-content variants must be compared before canonical source selection.

## 2. H2 — Operational Work & Resource Scheduling Model

### 2.1 Requirement family

- `Requirement`: `Id Requirement`; `Id Facility (FK)`; `Id Parent Requirement (FK)`; `Id Requirement Type (FK)`; `Requirement Number`; `Description`; `Date Create`; `Date Required`; `Budget`; `Qty`.
- `Work Requirement`: `Id Requirement (FK)`.
- `Work Product Requirement`: `Id Requirement (FK)`.
- `Work Service Requirement`: `Id Work Requirement (FK)`; `Id Requirement (FK)`.
- `Work Order`: `Id Requirement (FK)`.
- `Estimation`: `Id Requirement (FK)`.

The diagram visually depicts a specialization/relationship structure around Requirement, but exact subtype cardinality and optionality are not approved from this transcription alone.

### 2.2 Booking and capacity

- `Booking Type`: `Id Booking Type`; `Description`.
- `Booking Slot Standard`: `Id Booking Slot Standard`; `Id Booking Type (FK)`; `Id Internal (FK)`; `Description`; `Capacity`; `Start Hour`; `Start Minute`; `End Hour`; `End Minute`.
- `Booking Slot`: `Id Booking Slot`; `Id Calendar (FK)`; `Id Booking Slot Standard (FK)`; `Slot Number`.
- `Work Order Booking`: `Id Booking`; `Id Vehicle (FK)`; `Id Booking Slot (FK)`; `Id Booking Type (FK)`; `Id Booking Status Type (FK)`; `Id Internal (FK)`; `Id Customer (FK)`; `Booking Number`; `Vehicle Number`; `Date Create`.
- `Work Order Booking Role`: `Id Role`; `Id Booking (FK)`; `Id Party (FK)`; `Id Role Type (FK)`; `User Name`; `Date From`; `Date Thru`.
- `Work Order Booking Status`: `Id Status`; `Id Booking (FK)`; `Id Status Type (FK)`; `Id Reason (FK)`; `Reason`; `Date From`; `Date Thru`.

### 2.3 Party, vehicle and mechanic references

- `Customer`: `Id Customer`; `Id Market Category (FK)`; `Id Party (FK)`; `Id Role Type (FK)`; `Customer Segment`.
- `Mechanic`: `Id Party Role (FK)`; `Id Vendor (FK)`; `Id Mechanic`; `external`.
- `Vehicle`: `Id Vehicle`; `Id Product (FK)`; `Id Color (FK)`; `Id Internal (FK)`; `Id Machine`; `Id Frame`; `Year of Assembly`.
- `Vehicle Identification`: `Id Vehicle Identification`; `Id Vehicle (FK)`; `Id Status`; `Id Customer (FK)`; `Vehicle Number`; `Date From`; `Date Thru`.
- `Motor`: visible reference `Id Product (FK)`.
- `Feature`: `Id Feature`; `Id Feature Type (FK)`; `Description`; `Ref Key`.

### 2.4 Communication and reminders

- `Communication Event`: `Id Communication Event`; `Id Party Relationship (FK)`; `Id Event Type (FK)`; `Note`; `Date From`; `Date Thru`.
- `Communication Event Prospect`: `Id Communication Event (FK)`; `Id Prospect (FK)`; `Id Sale Type (FK)`; `Id Product (FK)`; `Id Color (FK)`; `Interest`; `Others`; `City`; `Purchase Plan`; `Connect`.
- `Communication Event CBD`: `Id Communication Event (FK)`; `Id Customer (FK)`; visible customer/contact/profile fields include hobby, home, employment status, home address, job, education, mobile phone ownership, social channels and email. Exact field spelling and completeness require a zoomed transcription pass.
- `Service Reminder Event`: `Id Communication Event (FK)`; `Id Reminder (FK)`; `Description`.
- `Motor Due Reminder`: `Id Reminder`; `Id Motor (FK)`; service slots 1–5; `Kms`; `Days`.
- `Service Reminder`: `Id Reminder`; `Id Claim Type (FK)`; `Id Reminder Type (FK)`; `Id Vehicle Identification (FK)`; `Days`.
- `Reminder Sent Status`: `Id Sent Status`; `Id Reminder (FK)`; `Cell Phone`; `Current State`; `Date From`.
- `Dealer Claim Type`: `Id Claim Type`; `Description`.
- `Dealer Reminder Type`: `Id Reminder Type`; `Description`; `Messages`.

### 2.5 Interpretation boundaries and StockFlow adaptation

- **SOURCE:** the labels and explicit `(FK)` markers listed above are visible in the inspected H2 rendering.
- **INTERPRETATION:** Requirement appears to be a parent concept for work/service/product requirements and work-order/estimation records.
- **INTERPRETATION:** Booking separates booking type, slot standard, concrete slot, booking, role and status.
- **ADAPT candidate:** capacity, slotting, work assignment and operational status-history patterns may inform warehouse task/resource scheduling.
- **DO NOT COPY AS GENERIC INVENTORY:** workshop-specific Vehicle, Mechanic, Motor, dealer claims and service reminder semantics unless StockFlow's validated business scope requires them.
- **OPEN:** connector cardinalities/optionality; precise subtype semantics; lifecycle transition rules; calendar/time-zone behavior; booking conflict policy; exact ownership of customer/vendor profiles; complete Communication Event CBD field transcription.

## 3. H1 — Enterprise Party & Commercial Engagement Model

The inspected H1 page is a dense logical model with visible clusters for Party/Person/Organization, prospect and sales requirements, product/vehicle-related sales concepts, communication and reminder concepts. It also contains numerous long relationship connectors. The current image review confirms that H1 is materially broader than a simple sales-order model, but is not sufficient to publish a complete entity/attribute/key matrix.

Selected H1 concepts already present in the working source catalogue include Party, Party Role, Person, Organization, Prospect, Prospect Source, Prospect Role, Salesman, Requirement, Sales Unit Requirement, Sale Type, Vehicle Sales Order, Party Document, Product, Ship To, Service Reminder, Dealer Claim Type and communication events. These remain a partial catalogue pending a full high-resolution, entity-by-entity transcription and comparison of every distinct H1 variant.

### 3.1 StockFlow adaptation candidates

- Party, Person, Organization, Party Role and Party Relationship → Party Management.
- Prospect, Prospect Source, Prospect Role and sales engagement → Sales / Customer Engagement, subject to E1 process validation.
- Product and product-related references → Product Master; source-specific vehicle/product distinctions must remain explicit.
- Requirements and sales order references → Sales and Order Management only after lifecycle/ownership validation.
- Communication and reminder patterns → cross-cutting Communication/Workflow capabilities; do not assume they belong to Party Management.

## 4. Key and relationship evidence policy

- An attribute visibly marked `(FK)` is recorded as an explicit source reference.
- A primary-key icon/marker must be visually verified per entity; an `Id` prefix alone is not sufficient evidence.
- Relationship connector lines are not translated into cardinality statements unless endpoint symbols are legible and recorded.
- No SQL datatype, nullability, uniqueness, index, cascade behavior or transaction boundary is inferred from these logical diagrams.

## 5. Remaining work before these source families can be marked complete

1. Transcribe every H1 entity and attribute from all distinct-content H1 files.
2. Transcribe every H2 entity and attribute from all distinct-content H2 files.
3. Compare entity/attribute additions, removals, renames, FK markers and connector changes across variants.
4. Record exact PK markers, connector endpoints and cardinalities only where visible.
5. Build source-to-canonical alias mappings and ADOPT/ADAPT/DEFER/REJECT decisions with rationale and bounded-context ownership.
6. Carry unresolved business semantics into E1 rather than silently resolving them in E0.

**Gate:** H1 and H2 source reviews are not complete; E0 remains in progress.
