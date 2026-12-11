# E0 Visual Review — Product, Facility, Commercial Rules & Customer Quotation Models

**Status:** First-pass visual review and text extraction checkpoint; not an E0 sign-off.  
**Source files:** `product.pdf`, `category.pdf`, `rule.pdf`, `facility.pdf` (with byte-identical copies `facility (1).pdf` and `facility(1).pdf`), `customer.pdf`, `quotation.pdf`.  
**Page:** Each reviewed diagram is a single-page logical model view.  
**Method:** Layout-preserving text extraction checked against rendered page images. Source spellings are retained. Connector semantics remain open unless explicitly verified.

## 1. Product — `product.pdf`

### 1.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Category Type | `Id Category Type`, `Id Parent (FK)`, `Id Rule Type (FK)`, `Description` |
| Category | `Id Category`, `Id Category Type (FK)`, `Description` |
| Category Product | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Product Type | `Id Product Type`, `Description` |
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Feature Type | `Id Feature Type`, `Id Rule Type (FK)`, `Description` |
| Feature | `Id Feature`, `Id Feature Type (FK)`, `Description`, `Ref Key` |
| Product Association | `Id Product Association`, `Id Association Type (FK)`, `Id Product To (FK)`, `Id Product From (FK)`, `Qty`, `Date From`, `Date Thru` |
| Product Category Impl | `Id Category (FK)`, `Id Product (FK)` |
| Product Feature Impl | `Id Feature (FK)`, `Id Product (FK)` |
| Product Document | `Id Document (FK)`, `Id Product (FK)`, `Content Type`, `Content` |
| Uom Type | `Id Uom Type`, `Description` |
| Uom | `Id Uom`, `Id Uom Type (FK)`, `Description` |
| Good | `Id Product (FK)`, `Id Uom (FK)`, `Is Serializable` |
| Good Container | `Id Good Container`, `Id Product (FK)`, `Id Container (FK)`, `Id Party (FK)`, `Date From`, `Date Thru` |
| Facility | `Id Facility`, `Id Facility Type (FK)`, `Id Part Of (FK)`, `Id Fixed Asset (FK)`, `Code`, `Description` |
| Container | `Id Container`, `Id Facility (FK)`, `Id Container Type (FK)`, `Code`, `Description` |
| Facility Status | `idstatus`, `Id Facility (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Id Rule Type (FK)`, `Self Reminder Sender` |
| Service | `Id Product (FK)` |
| Motor | `Id Product (FK)` |
| Rem Part | `Id Product (FK)` |
| Service Per Motor | `Id Product (FK)` |

### 1.2 Source observations

- Product has an explicit Product Type reference.
- Category Type has a parent reference and Rule Type reference.
- Product/category and product/feature associations are represented through implementation/association entities.
- Product Association has directional Product From and Product To references, quantity and effective dates.
- Product Document associates a document and product and includes content-type/content fields.
- Good is a separate concept linked to Product and UOM and includes a serializability attribute.
- The same diagram includes Facility, Container, Facility Status and several automotive-specific Product subtypes/concepts.

### 1.3 StockFlow adaptation candidates

- **ADOPT candidate:** Product, ProductType, Category, Feature, UOM and typed association concepts.
- **ADAPT candidate:** Product Association into explicit association types with directional semantics and effective dating.
- **ADAPT candidate:** Good as a physical/trackable unit only if StockFlow business policy requires unit-level tracking; do not equate Good with ProductVariant or InventoryBalance without validation.
- **ADAPT candidate:** Product Document into document metadata/association rather than storing arbitrary document content in product master by default.
- **DEFER candidate:** Motor, Rem Part and Service Per Motor as automotive-specific product extensions.
- **OPEN:** category hierarchy, feature cardinality, UOM conversion, product bundle/kit semantics, serial tracking rules and product lifecycle.

## 2. Category — `category.pdf`

### 2.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Rule Type | `Id Rule Type`, `Description` |
| Category Type | `Id Category Type`, `Id Parent (FK)`, `Id Rule Type (FK)`, `Description` |
| Category | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Category Product | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Feature Type | `Id Feature Type`, `Id Rule Type (FK)`, `Description` |
| Feature | `Id Feature`, `Id Feature Type (FK)`, `Description`, `Ref Key` |
| Party | `Id Party`, `Type` |
| Category Party | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Party Category Impl | `Id Party (FK)`, `Id Category (FK)` |
| Product Category Impl | `Id Category (FK)`, `Id Product (FK)` |
| Product Feature Impl | `Id Feature (FK)`, `Id Product (FK)` |
| Branch | `Id Internal (FK)`, `Id Branch Category (FK)` |

### 2.2 Source observations and adaptation

The source separates category/feature type definitions from their assignments to Product and Party. It also includes Party and Branch category associations.

- **ADOPT candidate:** typed categories and features.
- **ADAPT candidate:** ProductCategoryAssignment and ProductFeatureAssignment as explicit association concepts.
- **OPEN:** whether Category Product and Category Party are entities, labels or association structures in the canonical target; exact key/cardinality semantics require endpoint review.
- **DEFER candidate:** Party and Branch classification rules until business scope is validated.

## 3. Rule — `rule.pdf`

### 3.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Rule Type | `Id Rule Type`, `Description` |
| Role Type | `Id Role Type`, `Description` |
| Rules | `Id Rule`, `Id Rule Type (FK)`, `Sequence Number`, `Description`, `Date From`, `Date Thru` |
| Authority | `Authority Name` |
| Rule Hot Item | `Id Rule (FK)`, `Id Product (FK)`, `mindownpayment` |
| Rule Indent | `Id Rule (FK)`, `Id Product (FK)`, `Id Internal (FK)` |
| Rule Sales Discount | `Id Rule (FK)`, `Authority Name (FK)`, `Max Amount` |

### 3.2 Source observations and adaptation

The diagram represents typed, sequenced, effective-dated rules with rule-specific associations for hot items, indent and sales discount. The exact meaning and evaluation semantics are not established by entity names alone.

- **ADAPT candidate:** policy/rule metadata with type, sequence and effective period.
- **DEFER candidate:** source-specific hot-item, indent and sales-discount behavior until pricing and procurement policies are validated.
- **OPEN:** rule precedence, conflict resolution, authority scope, evaluation order, overlap rules and whether rule configuration is executable or descriptive.

Do not create a generic rules engine solely because this source model contains a Rules entity.

## 4. Facility — `facility.pdf`

The source register identifies `facility.pdf`, `facility (1).pdf` and `facility(1).pdf` as a byte-identical duplicate group. One semantic transcription is sufficient; retain all filenames in the archive register.

### 4.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Facility | `Id Facility`, `Id Facility Type (FK)`, `Id Part Of (FK)`, `Id Fixed Asset (FK)`, `Code`, `Description` |
| Container Type | `Id Container Type`, `Description` |
| Container | `Id Container`, `Id Facility (FK)`, `Id Container Type (FK)`, `Code`, `Description` |
| Party | `Id Party`, `Type` |
| Purpose Type | `Id Purpose Type`, `Description` |
| Party Facility Purpose | `Id Party Fac Purp`, `Id Party (FK)`, `Id Purpose Type (FK)`, `Id Facility (FK)`, `Date From`, `Date Thru` |

### 4.2 Source observations and adaptation

- Facility has explicit Facility Type, parent Facility and Fixed Asset references.
- Container belongs to Facility and has Container Type.
- Party Facility Purpose links Party and Facility through a purpose type and effective dates.

- **ADOPT candidate:** Facility, FacilityType, Container, ContainerType and FacilityPartyPurpose.
- **ADAPT candidate:** facility hierarchy and purpose assignments with effective dates.
- **OPEN:** whether warehouse is a Facility subtype or a distinct operational aggregate; container vs storage location; movable vs fixed containers; parent hierarchy constraints; multi-purpose party-facility assignments.

## 5. Customer — `customer.pdf`

### 5.1 Visible entities and attribute groups

The diagram visibly combines Party/Contact foundations with customer profile, sales prospect/requirement, communication and automotive vehicle/work concepts.

| Source entity | Extracted visible attributes / references |
|---|---|
| Purpose Type | `Id Purpose Type`, `Description` |
| Contact Mechanism | `Id Contact`, `Id Contact Type`, `Description` |
| Party | `Id Party`, `Type` |
| Contact Purpose | `Id Contact (FK)`, `Id Purpose Type (FK)` |
| Party Contact Mechanism | `Id Party Contact`, `Id Party (FK)`, `Id Contact (FK)`, `Id Purpose Type (FK)`, `Date From`, `Date Thru` |
| Party Contact | `Id Party (FK)`, `Id Contact (FK)` |
| Category Type | `Id Category Type`, `Id Parent (FK)`, `Id Rule Type (FK)`, `Description` |
| Category Party | `Id Category`, `Id Category Type (FK)`, `Description`, `Ref Key` |
| Role Type | `Id Role Type`, `Description` |
| Customer | `Id Customer`, `Id Market Category (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `Customer Segment` |
| Sales Unit Requirement | References to Requirement, Prospect, Sale Type, Salesman, Product, Color, Sales Broker, Party Owner, Leasing Provider, Internal, Bill To and Customer; also `Down Payment` |
| Communication Event CDB | `Id Communication Event (FK)`, `Id Customer (FK)`, profile/contact attributes including hobby, home status, employment-related and social-contact fields |
| Vehicle | `Id Vehicle`, Product/Color/Internal references, machine/frame identifiers and year of assembly |
| Vehicle Work Requirement | Requirement, Mechanic, Vehicle, Vehicle Identification and Customer references; `Vehicle Number` |
| Organization Customer / Personal Customer | `Id Customer (FK)` |

The Customer diagram also displays Postal Address, Telecomunication Number, Electronic Address, Person, Organization, Vendor, Internal, Sales Unit Leasing and other automotive sales attributes. Some long attribute lists are spatially dense; exhaustive transcription and field-level review remain open.

### 5.2 Source observations and adaptation

- Customer is linked to Party and Role Type and includes Market Category and Customer Segment.
- Contact details are reused from Party/Contact structures.
- Sales Unit Requirement and Communication Event CDB show automotive prospect/customer engagement data.
- Vehicle and Vehicle Work Requirement are domain-specific automotive concepts.

- **ADOPT candidate:** Customer as a business role/profile linked to Party.
- **ADAPT candidate:** customer segment and market category if StockFlow requires customer segmentation.
- **DEFER candidate:** hobby, lifestyle, vehicle ownership and social-profile fields; collect personal data only with a justified business purpose and privacy controls.
- **DEFER candidate:** Vehicle Work Requirement and vehicle sales/after-sales semantics unless StockFlow explicitly targets automotive dealer operations.
- **OPEN:** customer profile vs PartyRole split, contact purpose, consent/preferences, customer status and sales engagement lifecycle.

## 6. Quotation — `quotation.pdf`

### 6.1 Visible entities and attributes

| Source entity | Extracted visible attributes / references |
|---|---|
| Product | `Id Product`, `Id Product Type (FK)`, `Name`, `Date Introduction`, `description` |
| Quote | `Id Quote`, `Date Issued`, `Date From`, `Date Thru`, `Description` |
| Quote Item | `Id Quote Item`, `Id Quote (FK)`, `Id Product (FK)`, `Unit Price`, `Qty` |
| Quote Role | `Id Role`, `Id Quote (FK)`, `Id Role Type (FK)`, `Id Party (FK)`, `User Name`, `Date From`, `Date Thru` |
| Quote Status | `Id Status`, `Id Quote (FK)`, `Id Status Type (FK)`, `Id Reason (FK)`, `Reason`, `Date From`, `Date Thru` |
| Internal | `Id Internal`, `Id Role Type (FK)`, `Id Party (FK)`, `Self Reminder Sender` |
| Customer | `Id Customer`, `Id Market Category (FK)`, `Id Party (FK)`, `Id Role Type (FK)`, `Customer Segment` |
| Customer Quotation | `Id Quote (FK)`, `Id Internal (FK)`, `Id Customer (FK)` |

### 6.2 Source observations and adaptation

- Quote has issue date and validity interval fields.
- Quote Item references Product and carries Unit Price and Qty.
- Quote Role links a Party and Role Type to Quote with an effective period.
- Quote Status includes status type, reason and date range.
- Customer Quotation associates Quote, Internal and Customer.

- **ADOPT candidate:** quotation header, quotation lines, role participants and status history.
- **ADAPT candidate:** separate customer sales quotation from supplier quotation; they may share concepts but have distinct lifecycle and ownership.
- **OPEN:** price/tax/discount snapshots, currency, revision/version, acceptance/expiry, quote-to-order conversion, partial acceptance and approval thresholds.

## 7. Cross-model design implications

1. Product, Good, Inventory Item and Inventory Balance must remain distinct until business semantics and stock-tracking grain are approved.
2. Category and Feature require explicit assignment semantics; do not flatten them into untyped JSON attributes without a deliberate product-master decision.
3. Facility and Container are not interchangeable with Warehouse and Storage Location. The hierarchy and operational meaning must be finalized in E2/E3.
4. Customer identity should link to Party; customer segmentation/profile belongs only where justified.
5. Quote, Sales Order and Purchase Order have related commercial patterns but must not be collapsed into one lifecycle aggregate.
6. Rule metadata does not by itself justify a configurable rules engine.
7. Automotive-only entities are not enterprise requirements simply because they appear in the source diagrams.

## 8. Relationship/cardinality questions still open

- Product to ProductType, Product to ProductFeature, Product to ProductDocument.
- Product Association direction and multiplicity (Product From / Product To).
- Category parent hierarchy and category/product assignment.
- Party/Facility/Container ownership and containment.
- Customer and Party role specialization.
- Quote to QuoteItem, QuoteRole, QuoteStatus and CustomerQuotation cardinalities.
- Effective-date overlap and status-history behavior for quotes, product associations and facility-party purposes.

**E0 remains In Progress.** This checkpoint is first-pass evidence extraction and adaptation analysis, not a complete PK/FK/cardinality matrix or approved StockFlow design.
