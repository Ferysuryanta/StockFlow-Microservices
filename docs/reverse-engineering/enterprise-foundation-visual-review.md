# E0 Visual Review — Enterprise Organization, Relationship & Contact Foundations

**Status:** First-pass visual review and text extraction checkpoint; not an E0 sign-off.  
**Source archive:** `pdf.zip` (42 PDFs; 34 unique content groups in the checksum audit).  
**Reviewed source files:** `organization.pdf`, `relationship.pdf`, `contact.pdf`, `contact(1).pdf`, `position.pdf`, `registration.pdf`, `reqional.pdf`.  
**Page:** All listed source diagrams are single-page logical model views.  
**Method:** Layout-preserving text extraction plus rendered page inspection. Exact spelling/capitalization is retained where legible. A line or proximity is not promoted to a confirmed relationship unless the diagram labels it.

## 1. Source family naming

These source diagrams belong to the working family **Enterprise Organization, Party Relationship & Contact Foundation**. This is a StockFlow navigation alias only; original source filenames and diagram titles remain immutable. The family is broader than Party Management alone: it includes organization structure, human-resource positions, regional geography, contact mechanisms and an automotive registration workflow.

## 2. Organization — `organization.pdf`

### 2.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Party | `Id Party`, `Type` |
| Role Type | `Id Role Type`, `Description` |
| Party Role | `Id Party Role`, `Id Role Type (FK)`, `Id Party (FK)`, `Date Register`, `Date From`, `Date Thru` |
| Party Role Type | `Id Party (FK)`, `Id Role Type (FK)` |
| Status Type | `Id Status Type`, `Description` |
| Party Role Status | `Id Status`, `Id Party Role (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Person | `Id Party (FK)`, `First Name`, `last Name`, `Place Of Birth`, `Date Of Birth`, `Blood Type`, `Gender`, `Personal Id Number`, `Family Id Number`, `Tax ID Number`, `Id Religion Type`, `Id Work Type`, `Cell Phone 1`, `Cell Phone 2`, `Private Mail`, `Phone`, `User Name` |
| Organization | `Id Party (FK)`, `Id PIC (FK)`, `Id Postal Address TDP (FK)`, `Name`, `Number TDP`, `Date Established`, `Phone Number`, `Fax Number`, `Tax Id Number`, `Email Address` |
| Ship To | `Id Ship To`, `Id Party (FK)`, `Id Role Type (FK)` |
| Bill To | `Id Bill To`, `Id Party (FK)`, `Id Role Type (FK)` |
| Salesman | `Id Party Role (FK)`, `Id Coordinator (FK)`, `Id Salesman`, `Is Coordinator`, `Id Team Leader`, `teamleader` |
| Employee | `Id Employee`, `Id Party (FK)`, `Id Party Role (FK)` |
| Leasing Company | `Id Party Role (FK)`, `id Leasing Company` |
| Vendor | `Id Vendor`, `Id Vendor Type (FK)`, `Id Role Type (FK)`, `Id Party (FK)` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Customer | `Id Customer`, `Id Market Category (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `Customer Segment` |
| Vendor Relationship | `Id Party Relationship (FK)`, `Id Vendor (FK)`, `Id Internal (FK)` |
| Customer Relationship | `Id Party Relationship (FK)`, `Id Internal (FK)`, `Id Customer (FK)` |
| Category Party | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Mechanic | `Id Party Role (FK)`, `Id Vendor (FK)`, `Id Mechanic`, `external` |
| Branch | `Id Internal (FK)`, `Id Branch Category (FK)` |
| Sales Point | `Id Internal (FK)` |
| Parent Organization | Entity label visible; attributes are not legible in this extraction |

The diagram also shows role-specific association entities/labels for Customer Ship To, Vendor Ship To, Internal Ship To, Customer Bill To, Vendor Bill To and Internal Bill To. Their visible references are to the corresponding Ship To or Bill To identifier. Exact attribute spellings and connector endpoints should be checked against a zoomed crop before final transcription.

### 2.2 Source observations

- Person and Organization both reference Party through an explicit `Id Party (FK)` label.
- Party Role carries explicit references to Role Type and Party and has date-range attributes.
- Customer, Vendor and Internal each carry Party and Role Type references in this source model.
- Party Role Status has explicit references to Party Role, Status Type and Reason.
- The source contains business-role specializations such as Salesman, Employee, Leasing Company and Mechanic.

### 2.3 StockFlow adaptation candidates

- **ADOPT candidate:** Party, Person, Organization, PartyRole, RoleType, PartyRoleStatus history, PartyRelationship.
- **ADAPT candidate:** Customer and Vendor as party roles plus optional domain-specific profiles. Validate whether profile-specific fields belong in Party Management or Sales/Procurement.
- **ADAPT candidate:** Ship To/Bill To as address-purpose or transaction-party concepts. Preserve distinct order/billing snapshots where commercial documents require historical values.
- **DEFER candidate:** Salesman, Employee, Mechanic, Leasing Company, Branch and Sales Point until the StockFlow organization/workforce scope is validated.
- **OPEN:** source includes potentially sensitive personal fields (e.g. personal/family/tax identifiers and blood type). StockFlow must not collect these by default; any inclusion requires a clear legal/business purpose, data minimization, access controls and retention policy.

## 3. Relationship — `relationship.pdf`

### 3.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Party Role | `Id Party Role`, `Id Role Type (FK)`, `Id Party (FK)`, `Date Register`, `Date From`, `Date Thru` |
| Relation Type | `Id Relation Type`, `Description` |
| Status Type | `Id Status Type`, `Description` |
| Party Relationship | `Id Party Relationship`, `Id Status Type (FK)`, `Id Relation Type (FK)`, `Id Party Role From (FK)`, `Id Party Role To (FK)`, `Date From`, `Date Thru` |
| Vendor | `Id Vendor`, `Id Vendor Type (FK)`, `Id Role Type (FK)`, `Id Party (FK)` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Customer | `Id Customer`, `Id Market Category (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `Customer Segment` |
| Vendor Relationship | `Id Party Relationship (FK)`, `Id Vendor (FK)`, `Id Internal (FK)` |
| Customer Relationship | `Id Party Relationship (FK)`, `Id Internal (FK)`, `Id Customer (FK)` |

### 3.2 Source observations

- Party Relationship has explicit FK labels for Status Type, Relation Type, Party Role From and Party Role To.
- Vendor Relationship and Customer Relationship associate the generic Party Relationship with role-specific entities.
- Date From and Date Thru are visible on Party Role and Party Relationship.

### 3.3 StockFlow adaptation candidates

- **ADOPT candidate:** directional PartyRelationship between two PartyRole endpoints, with relationship type, status and effective dates.
- **ADAPT candidate:** vendor/customer relationship profiles only if they express business semantics not represented by generic PartyRole/PartyRelationship.
- **OPEN:** whether the relationship is directional for all relation types, whether self-relationships are allowed, temporal overlap rules, and whether status is current-state or history.

## 4. Contact — `contact.pdf` and `contact(1).pdf`

The source register identifies these two files as byte-identical copies; one semantic transcription is sufficient while retaining both filenames in the inventory.

### 4.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Facility | `Id Facility`, `Id Facility Type (FK)`, `Id Part Of (FK)`, `Id Fixed Asset (FK)`, `Code`, `Description` |
| Purpose Type | `Id Purpose Type`, `Description` |
| Party | `Id Party`, `Type` |
| Contact Mechanism | `Id Contact`, `Id Contact Type`, `Description` |
| Facility Contact Mechanism | `Id Contact Mech Purpose`, `Id Facility (FK)`, `Id Contact (FK)`, `Id Purpose Type (FK)`, `Date From`, `Date Thru` |
| Party Contact Mechanism | `Id Party Contact`, `Id Party (FK)`, `Id Contact (FK)`, `Id Purpose Type (FK)`, `Date From`, `Date Thru` |
| Postal Address | `Id Contact (FK)`, `Address1`, `Address2`, `District`, `Village`, `City`, `Province` |
| Telecomunication Number | `Id Contact (FK)`, `Number` |
| Electronic Address | `Id Contact (FK)`, `Address` |

### 4.2 Source observations

- Contact Mechanism is a general contact record with a contact type and description.
- Party Contact Mechanism and Facility Contact Mechanism associate a contact with a party/facility and purpose type, with effective dates.
- Postal Address, Telecomunication Number and Electronic Address appear as specialized contact details.
- Facility includes an explicit parent reference `Id Part Of (FK)` and a fixed asset reference.

### 4.3 StockFlow adaptation candidates

- **ADOPT candidate:** ContactMechanism with typed details and party/facility associations.
- **ADAPT candidate:** normalize Postal Address, Telecomunication Number and Electronic Address into typed contact-point models while preserving source aliases.
- **OPEN:** contact verification, preferred-contact selection, purpose cardinality, effective-date overlap, multiple addresses and address normalization/geocoding policy.

## 5. Regional — `reqional.pdf`

### 5.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Geo Boundary Type | `Id Geo Bou Type`, `Description` |
| Geo Boundary | `Id Geo Boundary`, `Id Parent Geo Boundary (FK)`, `Id Geo Bou Type (FK)`, `Id Geo Code`, `Description` |
| Province | `Id Geo Boundary (FK)` |
| City | `Id Geo Boundary (FK)` |
| Village | `Id Geo Boundary (FK)` |
| District | `Id Geo Boundary (FK)` |

### 5.2 Source observations

- Geo Boundary has explicit parent-boundary and boundary-type references.
- Province, City, Village and District are shown as specialized boundary entities linked to Geo Boundary.
- The connector layout indicates a hierarchy candidate; exact cardinalities and permitted depth must be confirmed from endpoint notation.

### 5.3 StockFlow adaptation candidates

- **ADOPT candidate:** GeoBoundary and GeoBoundaryType as a reusable geography reference model.
- **ADAPT candidate:** local administrative levels as configurable boundary types rather than hard-coded globally universal levels.
- **OPEN:** country scope, code system, parent-child depth, historical boundary changes, postal-code support and source-of-truth for geographic data.

## 6. Position — `position.pdf`

### 6.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Party | `Id Party`, `Type` |
| Person | `Id Party (FK)`, `First Name`, `last Name`, `Place Of Birth`, `Date Of Birth`, `Blood Type`, `Gender`, `Personal Id Number`, `Family Id Number`, `Tax ID Number`, `Id Religion Type`, `Id Work Type`, `Cell Phone 1`, `Cell Phone 2`, `Private Mail` |
| Organization | `Id Party (FK)`, `Id PIC (FK)`, `Id Postal Address TDP (FK)`, `Name`, `Number TDP`, `Date Established`, `Phone Number`, `Fax Number`, `Tax Id Number`, `Email Address` |
| Role Type | `Id Role Type`, `Description` |
| User | `Id`, `Login`, `Password Hash`, `first_name`, `last_name`, `email`, `image_url`, `activated`, `lang_key`, `activation_key`, `reset_key`, `created_by`, `created_date`, `reset_date`, `last_modified_by`, `last_modified_date` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Authority | `Authority Name` |
| Position Type | `Id Position Type`, `Description`, `Title` |
| Position Authority | `Authority Name (FK)`, `Id Position Type (FK)` |
| Reason Type | `Id Reason`, `Description` |
| Status Type | `Id Status Type`, `Description` |
| Position | `Id Position`, `Id Position Type (FK)`, `Id Organization (FK)`, `Id User Mediator (FK)`, `Id Internal (FK)`, `Sequence Number`, `User Name`, `Description` |
| Position Status | `Id Status`, `Id Position (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| User Mediator | `Id User Mediator`, `Id (FK)`, `Id Person (FK)`, `E-Mail`, `User Name`, `First Name`, `Last Name`, `Id Internal (FK)` |
| User Mediator Role | `Id Role`, `Id User Mediator (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `User Name`, `Date From`, `Date Thru` |
| User Mediator Status | `Id Status`, `Id User Mediator (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Position Reporting Structure | `Id Position Reporting`, `Id Position From (FK)`, `Id Position To (FK)`, `Date From`, `Date Thru` |
| Position Fullfillment | `Id Position Fullfillment`, `Id Position (FK)`, `Id Person (FK)`, `User Name`, `Date From`, `Date Thru` |

### 6.2 Source observations and boundaries

- The source combines organization position structure, authority, position status, reporting structure and position fulfillment.
- It also contains User and User Mediator concepts with authentication/account attributes. This is source evidence, not a recommendation to merge IAM credentials into Party Management.
- **ADAPT candidate:** Position, PositionType, PositionReportingStructure and PositionFulfillment may inform an Organization/Workforce capability if StockFlow needs internal organization hierarchy and assignments.
- **DEFER candidate:** HR/workforce administration and position authority are not assumed core inventory capabilities.
- **SECURITY WARNING:** Password Hash, activation/reset keys and personal identifiers are sensitive source attributes. They must not be copied into a new service schema without a security design and clear business need. StockFlow IAM should own credentials and sessions separately from Party and organization data.

## 7. Registration — `registration.pdf`

### 7.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Sale Type | `Id Sale Type`, `Id Parent (FK)`, `Description` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Bill To | `Id Bill To`, `Id Party (FK)`, `Id Role Type (FK)` |
| Ship To | `Id Ship To`, `Id Party (FK)`, `Id Role Type (FK)` |
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Sales Unit Requirement | `Id Requirement (FK)`, `Id Prospect (FK)`, `Id Sale Type (FK)`, `Id Salesman (FK)`, `Id Product (FK)`, `Id Color (FK)`, `Id Sales Broker (FK)`, `Id Party Owner (FK)`, `Id Leasing Provide (FK)`, `Id Internal (FK)`, `Id Bill To (FK)`, `Id Customer (FK)`, `Down Payment` |
| Vehicle | `Id Vehicle`, `Id Product (FK)`, `Id Color (FK)`, `Id Internal (FK)`, `Id Machine`, `Id Frame`, `Year of Assembly` |
| Order item | `Id Order Item`, `Id Parent Order Item (FK)`, `Id Order (FK)`, `Id Product (FK)`, `Id Feature (FK)`, `Id Ship To (FK)`, `Item Description`, `Qty`, `Unit Price`, `Discount`, `TaxAmount`, `Total Amount` |
| Vehicle Registration Type | `Id Vehicle Reg Type`, `Description` |
| Vendor | `Id Vendor`, `Id Vendor Type (FK)`, `Id Role Type (FK)`, `Id Party (FK)` |
| Person | Party-linked person attributes are shown; see Organization source transcription for the full visible Person attribute set. |
| Vehicle Document Requirement | `Id Requirement (FK)`, `Id Sales Requirement (FK)`, `Id Order Item (FK)`, `Id Person Owner (FK)`, `Id Vehicle Reg Type (FK)`, `Id Sale Type (FK)`, `Id Vehicle (FK)`, `Id Vendor (FK)`, `Id Internal (FK)`, `Id Bill To (FK)`, `Id Ship To (FK)`, `ATPM Faktur`, `Note`, `BBN`, `OtherCost`, `Request Police Number`, `Date ATPM Faktur`, `Submision No`, `Date Submission`, `Cross Area` |
| Deliverable Type | `Id Deliverable Type`, `Description` |
| Unit Deliverable | `Id Deliverable`, `Id Requirement (FK)`, `Id Deliverable Type (FK)`, `Id Vendor Status (FK)`, `Id Customer Status (FK)`, `Description`, `Date Receipt`, `Date Delivery`, `BAST Number`, `Name`, `Identity Number`, `Cell Phone`, `Ref Number`, `Date Reff`, `receiptqty`, `Receipt Nominal` |

### 7.2 Source observations and adaptation boundary

This is an automotive sales/vehicle-registration and document-deliverable workflow, not a generic enterprise registration model.

- **ADAPT candidate:** document requirement, deliverable type, deliverable status and receipt/delivery tracking may inform a generic Document Fulfillment capability.
- **DEFER candidate:** vehicle registration, police-number, ATPM invoice, BBN and vehicle-specific attributes unless StockFlow explicitly expands into automotive dealer operations.
- **OPEN:** the diagram's order/requirement/vehicle registration process, exact deliverable state machine, and relationship cardinalities require business-specific review.

## 8. Cross-source canonical candidates

| Source concept | Candidate StockFlow context | Decision | Evidence / open point |
|---|---|---|---|
| Party / Person / Organization | Party Management | ADOPT candidate | Explicit source labels and Party references; subtype/cardinality validation open |
| PartyRole / RoleType / PartyRoleStatus | Party Management | ADOPT candidate | Explicit FK labels; temporal/status rules open |
| PartyRelationship | Party Management | ADOPT candidate | Explicit role-from/role-to references; direction and overlap rules open |
| ContactMechanism / PostalAddress / Telecomunication Number / Electronic Address | Party Management | ADAPT candidate | Typed contact details and purpose associations; verification/preferences open |
| Facility | Organization & Facility | ADOPT candidate | Facility source is separately reviewed; hierarchy/warehouse distinction open |
| GeoBoundary / GeoBoundaryType | Shared reference data / Party or Organization context | ADAPT candidate | Country-specific administrative levels and historical boundaries open |
| Position / reporting / fulfillment | Organization & Workforce | DEFER candidate | Not core until workforce/authorization requirements validated |
| User / Password Hash / Authority | Identity & Access Management | ADAPT candidate | Keep credentials and authorization separate from Party |
| Vehicle Registration / Unit Deliverable | Automotive-specific workflow | DEFER candidate | Only generic document fulfillment pattern may transfer |

## 9. Relationship and cardinality evidence still open

This checkpoint extracts explicit `(FK)` labels but does not claim exhaustive PK or cardinality proof. The following must be transcribed from zoomed connector endpoints before E0 closure:

1. Party to Person and Organization specialization constraints.
2. PartyRole to Party and RoleType cardinalities and effective-date overlap.
3. PartyRelationship to PartyRole From/To and relation type/status.
4. Party/Facility to ContactMechanism and PurposeType multiplicity.
5. GeoBoundary parent-child cardinality and permitted hierarchy depth.
6. Organization to Position and PositionReportingStructure temporal rules.
7. PositionFulfillment to Person and Position assignment multiplicity.
8. Registration workflow links among SalesUnitRequirement, OrderItem, VehicleDocumentRequirement and UnitDeliverable.

## 10. E0 status update

This review advances visual/source extraction for the Enterprise Organization, Relationship & Contact Foundation family. It does **not** complete:
- all 42-PDF inventory and variant evidence requirements;
- full PK markers and connector/cardinality matrix;
- semantic comparison of all distinct-content variants;
- complete adoption decision matrix;
- repository-to-source traceability sign-off.

**E0 remains In Progress.** Source-specific concepts and sensitive attributes are not implementation requirements by default.
