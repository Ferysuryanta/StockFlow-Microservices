# E0 Visual Review — Pricing, Agreement, Approval, Requirement, Work Effort, Communication, Document & Fixed Asset

**Status:** First-pass visual review; not an E0 sign-off.  
**Source files:** `pricing.pdf`, `agreement.pdf`, `approval.pdf`, `requirement.pdf`, `work-effort.pdf`, `communication event.pdf`, `document.pdf`, `fixed asset.pdf`.  
**Page:** Each source diagram is a single-page logical model view.  
**Method:** Layout-preserving text extraction and rendered page inspection. Exact visible labels are retained. The transcription is intentionally limited to what the source text/render supports.

## 1. Pricing — `pricing.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Rule Type | `Id Rule Type`, `Description` |
| Price Type | `Id Price Type`, `Id Rule Type (FK)`, `Description` |
| Category Party | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Category Product | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Geo Boundary | `Id Geo Boundary`, `Id Parent Geo Boundary (FK)`, `Id Geo Bou Type (FK)`, `Id Geo Code`, `Description` |
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Party | `Id Party`, `Type` |
| Vendor | `Id Vendor`, `Id Vendor Type (FK)`, `Id Role Type (FK)`, `Id Party (FK)` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Price Component | `Id Price Component`, `Id Party (FK)`, `Id Product (FK)`, `Id Price Type (FK)`, `Id Party Category (FK)`, `Id Product Category (FK)`, `Id Geo Boundary (FK)`, `Id Agreement Item (FK)`, `Price`, `Manufactur Price`, `Percent`, `Date From`, `Date Thru` |

### Source observations and adaptation candidates

- Price Component associates party, product, price type, party/product categories, geography and agreement item.
- Price, Manufactur Price and Percent are separate visible attributes.
- Date From/Date Thru establish an effective-period concept in the source.
- **ADAPT candidate:** separate price list/price rule/price component semantics rather than treating all values as one Product attribute.
- **OPEN:** currency, unit-of-measure basis, tax inclusion, price precedence, overlapping periods, rounding, customer/vendor direction, quantity breaks, approval and historical price snapshots. The diagram does not establish these rules.

## 2. Agreement — `agreement.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Agreement Type | `Id Agreement Type`, `Description` |
| Agreement | `Id Agreement`, `Id Agreement Type (FK)`, `Description`, `Date From`, `Date Thru` |
| Agreement Status | `Id Status`, `Id Agreement (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Agreement Role | `Id Role`, `Id Agreement (FK)`, `Id Role Type (FK)`, `Id Party (FK)`, `User Name`, `Date From`, `Date Thru` |
| Agreement Item | `Id Agreement Item`, `Id Agreement (FK)` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Organization Customer | `Id Customer (FK)` |
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Vehicle | `Id Vehicle`, `Id Product (FK)`, `Id Color (FK)`, `Id Internal (FK)`, `Id Machine`, `Id Frame`, `Year of Assembly` |
| Service Agreement | `Id Agreement (FK)`, `Id Internal (FK)`, `Id Customer (FK)` |
| Sales Agreement | `Id Agreement (FK)`, `Id Internal (FK)`, `Id Customer (FK)` |
| Price Component | `Id Price Component`, `Id Party (FK)`, `Id Product (FK)`, `Id Price Type (FK)`, `Id Party Category (FK)`, `Id Product Category (FK)`, `Id Geo Boundary (FK)`, `Id Agreement Item (FK)`, `Price`, `Manufactur Price`, `Percent`, `Date From`, `Date Thru` |
| Price Agreement Item | `Id Agreement Item (FK)`, `Id Product (FK)` |
| Agreement Motor Item | `Id Agreement Item (FK)`, `Id Vehicle (FK)` |

### Source observations and adaptation candidates

- Agreement has type, description and date interval.
- Agreement Status and Agreement Role are separate entities with effective dates.
- Agreement Item is referenced by Price Component and specialized price/agreement item structures.
- **ADOPT candidate:** Agreement, AgreementType, AgreementRole and AgreementStatus history as generic commercial agreement concepts.
- **ADAPT candidate:** AgreementItem and PriceComponent as typed commercial terms/lines.
- **DEFER candidate:** Service Agreement, Sales Agreement, Vehicle and Agreement Motor Item specialization until StockFlow's contract scope is validated.
- **OPEN:** parties' legal roles, contract versioning, renewal, termination, amendments, approval, document attachments, obligations, penalties, price schedules and status transitions.

## 3. Approval — `approval.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Approval Type | `Id Approval Type`, `Description` |
| Status Type | `Id Status Type`, `Description` |
| Order item | `Id Order Item`, `Id Parent Order Item (FK)`, `Id Order (FK)`, `Id Product (FK)`, `Id Feature (FK)`, `Id Ship To (FK)`, `Item Description`, `Qty`, `Unit Price`, `Discount`, `TaxAmount`, `Total Amount` |
| Requirement | `Id Requirement`, `Id Facility (FK)`, `Id Parent Requirement (FK)`, `Id Requirement Type (FK)`, `Requirement Number`, `Description`, `Date Create`, `Date Required`, `Budget`, `Qty` |
| Approval | `Id Approval`, `Id Approval Type (FK)`, `Id Status Type (FK)`, `Id Requirement (FK)`, `Id Order Item (FK)`, `Date From`, `Date Thru` |

### Source observations and adaptation candidates

- Approval is associated with Approval Type, Status Type, Requirement and Order Item.
- **ADAPT candidate:** ApprovalRequest linked to the business object under approval, with approval type and status.
- **OPEN:** approver/authority, sequential vs parallel approval, decision/comment history, delegation, quorum, threshold rules, rejection/rework and audit evidence are not represented in the visible attribute list. Do not infer a complete workflow engine from this diagram.

## 4. Requirement — `requirement.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Requirement Type | `Id Requirement Type`, `Description` |
| Requirement | `Id Requirement`, `Id Facility (FK)`, `Id Parent Requirement (FK)`, `Id Requirement Type (FK)`, `Requirement Number`, `Description`, `Date Create`, `Date Required`, `Budget`, `Qty` |
| Requirement Role | `Id Role`, `Id Requirement (FK)`, `Id Role Type (FK)`, `Id Party (FK)`, `User Name`, `Date From`, `Date Thru` |
| Requirement Payment | `payments_id (FK)`, `requirements_id (FK)` |
| Work Product Requirement | `Id Requirement (FK)` |
| Work Requirement | `Id Requirement (FK)` |
| Unit Requirement | `Id Requirement (FK)`, `Id Product (FK)`, `Id Branch (FK)` |
| Sales Unit Requirement | `Id Requirement (FK)`, `Id Prospect (FK)`, `Id Sale Type (FK)`, `Id Salesman (FK)`, `Id Product (FK)`, `Id Color (FK)`, `Id Sales Broker (FK)`, `Id Party Owner (FK)`, `Id Leasing Provide (FK)`, `Id Internal (FK)`, `Id Bill To (FK)`, `Id Customer (FK)`, `Down Payment`, `Id Frame`, `Id Machine`, `Subsidi Fin Comp`, `Subsidi MD`, `Subsidi Dealer`, `Subsidi AHM`, `BBN`, `HET Price`, `Note`, `Unit Price`, `Note Partner`, `Shipment Note`, `Request Police Id`, `Po Leasing`, `Date PO Leasing`, `Broker Fee`, `idprosou`, `prodyear` |
| Purchase Request | `Id Requirement (FK)`, `Id Product (FK)`, `Id Internal (FK)` |
| Vehicle Document Requirement | `Id Requirement (FK)`, `Id Sales Requirement (FK)`, `Id Order Item (FK)`, `Id Person Owner (FK)`, `Id Vehicle Reg Type (FK)`, `Id Sale Type (FK)`, `Id Vehicle (FK)`, `Id Vendor (FK)`, `Id Internal (FK)`, `Id Bill To (FK)`, `Id Ship To (FK)`, `ATPM Faktur`, `Note`, `BBN`, `OtherCost`, `Request Police Number`, `Date ATPM Faktur`, `Submision No`, `Date Submission`, `Cross Area` |
| Unit Deliverable | `Id Deliverable`, `Id Requirement (FK)`, `Id Deliverable Type (FK)`, `Id Vendor Status (FK)`, `Id Customer Status (FK)`, `Description`, `Date Receipt`, `Date Delivery`, `BAST Number`, `Name`, `Identity Number`, `Cell Phone`, `Ref Number`, `Date Reff`, `receiptqty`, `Receipt Nominal` |
| Requirement Status | `Id Status`, `Id Requirement (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Order Item | `Id Order Item`, `Id Parent Order Item (FK)`, `Id Order (FK)`, `Id Product (FK)`, `Id Feature (FK)`, `Id Ship To (FK)`, `Item Description`, `Qty`, `Unit Price`, `Discount`, `TaxAmount`, `Total Amount` |
| Order Item Requirement | `Id Requirement (FK)`, `Id Order Item (FK)` |

### Source observations and adaptation candidates

- Requirement is hierarchical through Parent Requirement and typed through Requirement Type.
- Requirement Role, Requirement Status and Requirement Payment are separate associations.
- The diagram contains generic Work/Unit/Purchase Request structures alongside automotive Sales Unit and Vehicle Document Requirement specializations.
- **ADOPT candidate:** Requirement, RequirementType, RequirementRole and RequirementStatus as generic demand/work intake concepts if StockFlow business processes require them.
- **ADAPT candidate:** Purchase Request into Procurement Requisition; Work Requirement into Warehouse/Operations Task only after E2 ownership mapping.
- **DEFER candidate:** automotive sales subsidies, BBN, police-number and vehicle-registration fields.
- **OPEN:** requirement lifecycle, fulfillment, cancellation, partial fulfillment, budget control, conversion to order/task and whether a requirement can be linked to multiple order lines.

## 5. Work Effort — `work-effort.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Work Effort Type | `Id We Type`, `Description` |
| Work Effort | `Id We`, `Id Facility (FK)`, `Id We Type (FK)`, `Name`, `Description` |
| Service | `Id Product (FK)`, `Id Uom (FK)` |
| Work Effort Type Good Standard | `Id We Good`, `Id We Type (FK)`, `Id Product (FK)`, `Qty` |
| Work Effort Status | `Id Status`, `Id We (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Work Effort Role | `Id Role`, `Id We (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `User Name`, `Date From`, `Date Thru` |
| Work Effort Service Type | `Id We Type (FK)`, `Id Product (FK)`, `Flat Rate Time` |
| Work Requirement | `Id Requirement (FK)` |
| Work Product Requirement | `Id Requirement (FK)` |
| Work Service Requirement | `Id We (FK)` |
| Work Requirement Service | `Id We (FK)`, `Id Requirement (FK)` |
| Work Order | `Id Requirement (FK)` |
| Estimation | `Id Requirement (FK)` |
| Work Effort Payment | `Id Payment Application (FK)`, `id We (FK)` |
| Requirement Payment | `payments_id (FK)`, `requirements_id (FK)` |

### Source observations and adaptation candidates

- Work Effort is typed and associated with Facility.
- Work Effort Status and Work Effort Role are separate, effective-dated structures.
- Work Effort Type Good Standard links a work type to a product and quantity.
- Work Order and Estimation are shown as Requirement specializations/associations.
- **ADAPT candidate:** WorkOrder/OperationalTask with required materials/services, facility, assigned roles, status history and estimate.
- **OPEN:** labor/resource scheduling, work routing, actual vs estimated consumption, completion evidence, costing and inventory issue/return behavior.
- Do not make this a separate service until bounded-context ownership and workflow volume justify it.

## 6. Communication Event — `communication event.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Party Relationship | `Id Party Relationship`, `Id Status Type (FK)`, `Id Relation Type (FK)`, `Id Party Role From (FK)`, `Id Party Role To (FK)`, `Date From`, `Date Thru` |
| Event Type | `Id Event Type`, `Id Parent (FK)`, `Description` |
| Purpose Type | `Id Purpose Type`, `Description` |
| Communication Event | `Id Communication Event`, `Id Party Relationship (FK)`, `Id Event Type (FK)`, `Note`, `Date From`, `Date Thru` |
| Communication Event Role | `Id Role`, `Id Communication Event (FK)`, `Id Role Type (FK)`, `Id Party (FK)`, `User Name`, `Date From`, `Date Thru` |
| Communication Event Status | `Id Status`, `Id Communication Event (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Communication Event Purpose | `Id Communication Event (FK)`, `Id Purpose Type (FK)` |
| Customer | `Id Customer`, `Id Market Category (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `Customer Segment` |
| Prospect | `Id Prospect`, `Id Sales Broker (FK)`, `Id Prospect Source (FK)`, `Id Event Type (FK)`, `Id Facility (FK)`, `Id Salesman (FK)`, `Id Suspect (FK)`, `Id Sales Coordinator (FK)`, `Id Internal (FK)`, `Prospect Number`, `Prospect Count`, `Event Location`, `Date Follow Up` |
| Communication Event CDB | `Id Communication Event (FK)`, `Id Customer (FK)`, `hobby`, `home_status`, `exponemonth`, `Job`, `Education`, `Mobile Phone Owner Ship`, `Info About Honda`, `Own Vehicle Brand`, `Own Vehicle Type`, `Buy For`, `Vehicle User`, `facebook`, `instagram`, `twitter`, `youtube`, `email` |
| Communication Event Delivery | `idcomevt`, `Id Internal (FK)`, `Id Customer (FK)`, `bussinesscode`, `b1`, `b2`, `b3`, `b4`, `c11rate`, `c11reason`, `c11hope`, `c12rate`, `c12reason`, `c13hope`, `c14rate`, `c14reason`, `c14hope`, `c15rate`, `c15reason`, `c15hope`, `c16rate`, `c16reason`, `c16hope`, `c17rate`, `c17reason`, `c17hope`, `c18rate`, `c18reason`, `c18hope`, `c19rate`, `c19reason`, `c19hope`, `c110rate`, `c110reason`, `c110hope`, `c2rate`, `c3option`, `d1name`, `d2gender`, `d3age`, `d4phone`, `d5vehicle`, `d6education`, `dealername`, `dealeraddress`, `c13rate`, `c13reason`, `c12hope` |
| Communication Event Prospect | `Id Communication Event (FK)`, `Id Prospect (FK)`, `Id Sale Type (FK)`, `Id Product (FK)`, `Id Color (FK)`, `Interest`, `Qty`, `Purchase Plan`, `Connect` |
| Order item | `Id Order Item`, `Id Parent Order Item (FK)`, `Id Order (FK)`, `Id Product (FK)`, `Id Feature (FK)`, `Id Ship To (FK)`, `Item Description`, `Qty`, `Unit Price`, `Discount`, `TaxAmount`, `Total Amount` |
| Feature | `Id Feature`, `Id Feature Type (FK)`, `Id Parent (FK)`, `Description`, `Ref Key` |
| Sale Type | `Id Sale Type`, `Id Parent (FK)`, `Description` |
| Motor | `Id Product (FK)` |

### Source observations and adaptation candidates

- Communication Event is tied to Party Relationship and Event Type.
- Roles, purposes and status are separate, effective-dated associations.
- The model also contains prospect, customer, sales and automotive questionnaire/survey structures.
- **ADOPT candidate:** generic communication/event record with typed event, participants, purposes and status history.
- **ADAPT candidate:** prospect engagement as a Sales/CRM bounded context, not part of generic Party master.
- **DEFER candidate:** CDB lifestyle and automotive questionnaire attributes. They are source-specific and include personal data.
- **OPEN:** event channel, direction, delivery status, message content, consent, retention, attachments and event correlation.

## 7. Document — `document.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Document Type | `Id Document Type`, `Id Parent Type (FK)`, `Description` |
| Document | `Id Document`, `Id Document Type (FK)`, `Note`, `Date Create` |
| Party | `Id Party`, `Type` |
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Party Document | `Id Document (FK)`, `Id Party (FK)`, `Content Type`, `Content` |
| Product Document | `Id Document (FK)`, `Id Product (FK)`, `Content Type`, `Content` |

### Source observations and adaptation candidates

- Document Type supports a parent-type reference.
- Document has type, note and creation date.
- Party Document and Product Document associate documents to different business entities and include Content Type/Content.
- **ADAPT candidate:** generic Document metadata and typed entity-document associations.
- **OPEN:** storage location, content hash, versioning, malware scanning, access policy, retention, legal hold and whether binary content is external to the relational database. The diagram does not specify these concerns.

## 8. Fixed Asset — `fixed asset.pdf`

### Visible entities and attributes

| Entity | Visible attributes / references |
|---|---|
| Uom | `Id Uom`, `Id Uom Type (FK)`, `Description` |
| Fixed Asset Type | `Id Fixed Asset Type`, `Id Parent (FK)`, `Description` |
| Fixed Asset | `Id Fixed Asset`, `Id Fixed Asset Type (FK)`, `Id Uom (FK)`, `Name`, `Date Acquired`, `Description` |
| Facility | `Id Facility`, `Id Facility Type (FK)`, `Id Part Of (FK)`, `Id Fixed Asset (FK)`, `Code`, `Description` |
| Inventory Item | `Id Inventory Item`, `Id Owner (FK)`, `Id Product (FK)`, `Id Facility (FK)`, `Id Container (FK)`, `Id Receipt (FK)`, `Id Feature (FK)`, `Id Fixed Asset (FK)`, `Date Created`, `Qty`, `Qty Booking`, `Frame Id`, `Machine Id`, `Year Assembly` |

### Source observations and adaptation candidates

- Fixed Asset is typed, has a UOM reference and acquisition date.
- Facility references Fixed Asset; Inventory Item also references Fixed Asset.
- **ADAPT candidate:** model fixed assets separately from saleable inventory stock; association to facility and inventory item must be explicitly constrained.
- **OPEN:** capitalization, depreciation, impairment, maintenance, custody, asset transfer/disposal and accounting ownership are absent from this diagram.
- **OPEN:** whether Inventory Item and Fixed Asset association is optional, one-to-one or one-to-many cannot be concluded from the text extract alone.

## 9. Cross-model design implications

1. Pricing and Agreement are related but distinct: a commercial agreement may contain negotiated price components; price validity and contract validity should not be conflated.
2. Approval is a cross-domain workflow capability; the approved object remains owned by its source domain.
3. Requirement is a potential demand/work-intake concept, not automatically a single microservice.
4. Work Effort may inform warehouse tasks and operational execution, but its ownership must be decided in E2.
5. Communication Event is not the same as an immutable audit log; event retention and privacy need separate policies.
6. Document metadata/associations do not prescribe binary storage design.
7. Fixed Asset must not be collapsed into Product or InventoryBalance.
8. Automotive prospect, survey, registration and vehicle fields remain DEFER candidates until scope validation.

## 10. Relationship/key evidence still open

- Agreement to AgreementItem, AgreementRole, AgreementStatus and PriceComponent.
- PriceComponent references to party/product/category/geography/agreement item and its cardinality.
- Approval to Requirement and Order Item cardinality, plus approver/decision history not visible.
- Requirement hierarchy and requirement-to-order-line/payment associations.
- WorkEffort to Facility, Role, Status, Requirement and material/service requirements.
- CommunicationEvent to PartyRelationship, Role, Purpose, Status, Prospect and Customer.
- Document parent type hierarchy and Party/Product document associations.
- FixedAsset to Facility and InventoryItem cardinality.

**E0 remains In Progress.** This is a first-pass source extraction and adaptation analysis. It does not constitute a complete key/cardinality matrix, approved domain model or implementation specification.
