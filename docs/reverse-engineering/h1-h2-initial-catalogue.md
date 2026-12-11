# H1 / H2 Initial Entity and Attribute Catalogue

**Status:** Partial source extraction; not the complete E0-B catalogue.  
**Sources inspected:** `h1(1)(1).pdf`, `h2(1)(1).pdf`, each titled `mpm-model-tuning.DM1 - Logical Model View`, page 1.  
**Evidence rule:** Names and attributes below preserve source spelling/casing as extracted. The PDF diagrams are one-page logical models. A field marked `(FK)` is recorded as explicitly marked in the source; no additional PK, FK, cardinality, or data type is inferred.

## 1. H1 — visible entity and attribute extract

| Entity | Attributes / references visible in source |
|---|---|
| Contact Mechanism | Id Contact; Id Contact Type; Description |
| Postal Address | Id Contact (FK); Address1; Address2; District; Village; City; Province |
| Person | Id Party (FK); First Name; last Name; Place Of Birth; Date Of Birth; Blood Type; Gender; Personal Id Number; Family Id Number; Tax ID Number; Id Religion Type; Id Work Type; Cell Phone 1; Cell Phone 2; Private Mail; Phone; User Name |
| Organization | Id Party (FK); Id PIC (FK); Id Postal Address TDP (FK); Name; Number TDP; Date Established; Phone Number; Fax Number; Tax Id Number; Email Address |
| Internal | Id Internal; Id Role Type (FK); Id Party (FK); Self Reminder Sender |
| Salesman | Id Party Role (FK); Id Coordinator (FK); Id Salesman; Is Coordinator; Id Team Leader; teamleader |
| Suspect | Id Suspect; suspect Number; Id Party (FK); Id Sales Coordinator (FK) |
| Product | Id Product; Id Product Type (FK); Name; Date Introduction; description |
| Ship To | Id Ship To; Id Party (FK); Id Role Type (FK) |
| Party Document | Id Document (FK); Id Party (FK); Content Type; Content |
| Agreement Item | Id Agreement Item; Id Agreement (FK) |
| Dealer Claim Type | Id Claim Type; Description |
| Dealer Reminder Type | Id Reminder Type; Description |
| Service Reminder | Id Reminder; Id Claim Type (FK); Id Reminder Type (FK); Id Vehicle Identification (FK); Days |
| Work Requirement Service | Id We (FK); Id Requirement (FK) |
| Work Order Booking | Id Booking; Id Vehicle (FK); Id Booking Slot (FK); Id Booking Type (FK); Id Event Type (FK); Id Internal (FK); Id Customer (FK); Booking Number; Vehicle Number; Date Create |
| Work Order Booking Role | Id Role; Id Booking (FK); Id Party (FK); Id Role Type (FK); User Name; Date From; Date Thru |
| Work Order Booking Status | Id Status; Id Booking (FK); Id Status Type (FK); Id Reason (FK); Reason; Date From; Date Thru |
| Vehicle Work Requirement | Id Requirement (FK); Id Mechanic (FK); Id Vehicle (FK); Id Vehicle Identification (FK); Id Customer (FK); Vehicle Number |
| Reminder Sent Status | Id Sent Status; Id Reminder (FK); Cell Phone; Current State; Date From |
| Estimation | Id Requirement (FK) |

> The H1 diagram contains additional entities and attributes not included in this partial extract. This table is not a claim that the listed set is exhaustive.

## 2. H2 — visible entity and attribute extract

| Entity | Attributes / references visible in source |
|---|---|
| Requirement | Id Requirement; Id Facility (FK); Id Parent Requirement (FK); Id Requirement Type (FK); Requirement Number; Description; Date Create; Date Required; Budget; Qty |
| Communication Event | Id Communication Event; Id Party Relationship (FK); Id Event Type (FK); Note; Date From; Date Thru |
| Booking Type | Id Booking Type; Description |
| Booking Slot Standard | Id Booking Slot Standard; Id Booking Type (FK); Id Internal (FK); Description; Capacity; Start Hour; Start Minute; End Hour; End Minute |
| Motor | Id Product (FK) |
| Feature | Id Feature; Id Feature Type (FK); Description; Ref Key |
| Motor Due Reminder | Id Reminder; (other attributes not fully resolved in text extraction) |
| Work Requirement | Id Requirement (FK); Id Motor (FK) |
| Work Service Requirement | Id We (FK); Id Requirement (FK) |
| Work Product Requirement | Id Requirement (FK) |
| Booking Slot | Id Booking Slot; Id Calendar (FK); Id Booking Slot Standard (FK); Slot Number |
| Vehicle | Id Vehicle; Id Sale Type (FK); Id Product (FK); Id Color (FK); Id Internal (FK); Interest; Qty; Purchase Plan; Connect |
| Customer | Id Customer; Id Prospect (FK) |
| Communication Event Prospect | Id Communication Event (FK); Id Vehicle; Id Customer |
| Service Reminder Event | Id Communication Event (FK); Id Party (FK); Id Role Type (FK); Id Reminder (FK); Description |
| Communication Event CDB | Id Communication Event (FK); Id Customer (FK) |
| Work Order Booking | Id Booking; Id Vehicle (FK); Id Booking Slot (FK); Id Booking Type (FK); Id Event Type (FK); Id Internal (FK); Id Customer (FK); Booking Number; Vehicle Number; Date Create |
| Mechanic | Id Party Role (FK); Id Vehicle (FK); Id Vendor (FK); Id Mechanic; external; Date From; Date Thru |
| Vehicle Identification | Id Vehicle Identification; Id Vehicle (FK); Id Customer (FK); Vehicle Number; Date From; Date Thru |
| Work Order Booking Role | Id Role; Id Booking (FK); Id Party (FK); Id Role Type (FK); User Name; Date From; Date Thru |
| Work Order Booking Status | Id Status; Id Booking (FK); Id Status Type (FK); Id Reason (FK); Reason; Date From; Date Thru |
| Vehicle Work Requirement | Id Requirement (FK); Id Mechanic (FK); Id Vehicle (FK); Id Vehicle Identification (FK); Id Customer (FK); Vehicle Number |
| Service Reminder | Id Reminder; Id Claim Type (FK); Id Reminder Type (FK); Id Vehicle Identification (FK); Days |

## 3. Cross-model observations — interpretation, not source fact

1. **[S]** Both diagrams contain the entity `Requirement`; H2 explicitly displays a self-reference `Id Parent Requirement (FK)`.
2. **[S]** Both diagrams show `Work Order Booking`, `Work Order Booking Role`, `Work Order Booking Status`, and `Vehicle Work Requirement` in the extracted diagram text.
3. **[S]** H2 adds explicit scheduling concepts in the visible extract: `Booking Type`, `Booking Slot Standard`, and `Booking Slot`.
4. **[I]** H2 appears to elaborate an operational/service-workflow capability around booking, mechanic assignment, vehicle identification, and work requirements. This interpretation must be checked against the complete visual connectors and the remaining H2 entities.
5. **[U]** Cardinality and optionality are not asserted here. The text extraction alone does not reliably encode all diagram connectors.

## 4. Known extraction caveats

- Diagram labels preserve source inconsistencies such as `last Name`, `description`, `teamleader`, and `external`.
- The source text extraction may omit or interleave columns because entities are arranged spatially on a single large page.
- PK markers were not consistently distinguishable in the extracted text; entity identifiers are not automatically declared as verified PKs.
- The H1 and H2 files have not yet been proven to be the only variants in the supplied archive. Variant comparison remains open.

## 5. Next extraction work

- Inspect all remaining source PDFs by domain, including Product, Inventory, Shipment, Pricing, Orders, Billing, Payment, Facility, Organization, Contact, Agreement, Approval, Fixed Asset, and Work Effort.
- Inspect visual diagram connectors for relationship direction and cardinality.
- Compare H1/H2 and all variant PDFs using content hashes and visual/text deltas.
- Expand this catalogue into a complete source-by-source entity/attribute matrix with page-level evidence.
