# Supplementary Logical Model Catalogue

**Status:** First-pass source catalogue based on the supplied PDF text extraction.  
**Evidence scope:** Entity labels and attribute names are transcribed from the named one-page logical model diagrams. The source diagrams must still be visually inspected to validate connector direction, PK/FK markers, and cardinality. This catalogue does not assert that the extracted list is exhaustive.

## Party, organization and enterprise foundation

| Source | Entity concepts visible | Notes |
|---|---|---|
| `contact.pdf` | Facility, Contact Mechanism, Facility Contact Mechanism, Party, Purpose Type | Contact mechanism includes contact/type/description; facility contact association includes purpose and validity date. |
| `organization.pdf` | Party, Party Role Status, Status Type, Category, Customer, Organization Customer, Personal Customer, Branch, Customer Segment, Internal, Mechanic | Contains party role/status and customer/branch associations. Do not collapse party role into IAM role. |
| `relationship.pdf` | Vendor, Internal, Customer, Party Relationship, Vendor Relationship, Customer Relationship | Relationship-specific entities refer to party relationship and internal/vendor/customer. |
| `position.pdf` | Position, Position Status, Position Fulfillment, Authority Name, E-Mail | Position status includes status type, reason and effective dates; fulfillment references position and person. |
| `registration.pdf` | Internal, Sale Type, Sales Unit Requirement, Bill To, Ship To, Vehicle, Vehicle Registration Type, Vendor, Note Partner, Shipment Note | Contains sales/vehicle registration-oriented concepts and commercial references. |
| `reqional.pdf` | Geo Boundary Type, Geo Boundary, Province, City, Village, District | Geo Boundary has parent boundary, type, code and description; administrative levels reference Geo Boundary. |
| `facility.pdf` | Container Type, Facility, Container, Party, Purpose Type | Facility has type, parent facility, fixed asset, code and description. Container has facility/type/code/description. |

## Product and classification

| Source | Entity concepts visible | Notes |
|---|---|---|
| `product.pdf` | Category Type, Category, Category Product, Product Type, Product, Feature Type, Feature, Product Association, Product Category Impl, Product Feature Impl, Product Document, Uom Type, Uom, Facility Type, Facility, Container, Service | Product has type, name, introduction date and description. Product associations include association type, from/to products, quantity and effective dates. Product category/feature implementations are associative concepts. |
| `category.pdf` | Rule Type, Category Type, Feature Type, Category Party, Category, Category Product, Product, Feature, Party Category Impl, Branch, Product Category Impl, Product Feature Impl | Category and category type include parent/type/rule references. Product and feature have their own type references. |
| `rule.pdf` | Rule Type, Role Type, Rules, Authority, Rule Hot Item, Rule Indent, Rule Sales Discount | Rules include type, sequence, description and effective dates. Rule-specific models reference product/internal/authority and domain-specific values. |

## Customer, sales and commercial

| Source | Entity concepts visible | Notes |
|---|---|---|
| `customer.pdf` | Purpose Type, Contact Mechanism, Party, Category, Role Type, Customer, Bill To, Vehicle, Party Relationship, Machine | Shows customer/party/contact relationships and role/purpose concepts. Full attribute mapping requires visual review. |
| `requirement.pdf` | Requirement, Requirement Type, Facility, Parent Requirement, Unit Requirement, Sales Unit Requirement, Product, Customer, Party and sales references | Requirement includes number, create/required dates, budget and quantity in the H1/H2 extracts. Avoid one generic cross-domain Requirement aggregate. |
| `quotation.pdf` | Product, Quote, Quote Item, Quote Role, Quote Status, Customer | Quote item references quote/product and quantity; quote role/status have party/role/status-type references and validity/reason fields. |
| `orders.pdf` | Order, Order Item, Order Status, Order Payment, Customer, Bill To, Vendor, Ship To, Feature, Product, Work Effort Type, Market Category | Sales and purchase order concepts appear in the broader order diagrams. Variant `orders(1).pdf` differs and must be reconciled separately. |
| `pricing.pdf` | Rule Type, Price Type, Category, Product Type, Party, Geo Boundary | This extract primarily exposes price type and category/party/geography classification. The full price entity/attributes need visual confirmation and source-specific review. |
| `agreement.pdf` | Agreement, Agreement Item, Agreement Role, Agreement Status, Organization, Customer, Internal | Agreement roles/statuses reference party/role/status/reason and effective dates. |

## Fulfillment, inventory and finance

| Source | Entity concepts visible | Notes |
|---|---|---|
| `inventory.pdf` | Shipment Package Status, Container, Package, Product, Shipment Receipt, Shipment Item, Inventory Movement, Shipment, Ship From, Unit Price, Shipment Package | The `inventory.pdf` source is shipment/inventory movement oriented in its extracted labels. It must not be assumed to be the same as a physical inventory balance schema. |
| `invenotry.pdf` | Internal, Shipment Package Type, Shipment Package Feature, Good, Shipment Package Status, Shipment Item, Inventory Movement, Party, Feature, Product, Container, Shipment | Spelling retained from source. Different content from `inventory.pdf`; inspect as a separate variant. |
| `shipment.pdf` | Facility, Postal Address, Ship To, Shipment Type, Shipment, Feature, Good, Status Type, Billing Item, Shipment Item, Shipment Status, Shipment Package, Shipment Receipt, Shipment Outgoing, Order Shipment Item, Return Sales Order, Sales Order, Purchase Order, Return Purchase Order, Vehicle Sales Order | Shipment model includes packages, items, receipts, status and multiple commercial order associations. |
| `shipment(1).pdf` | Facility, Postal Address, Ship To, Shipment Type, Shipment, Shipment Package, Good, Shipment Status, Shipment Item, Shipment Receipt, Shipment Outgoing, Order Shipment, Shipment Incoming, Package Receipt | Different shipment layout/content. Differences need a visual entity/attribute delta, not only text matching. |
| `billing.pdf` | Billing, Billing Item, Order Item, Billing Status, Billing Role, Billing Account, Vendor, Customer, Sale Type, Vehicle Sales Billing, Billing Disbursement, Billing Receipt | Billing item includes order/inventory/product/work-effort references and commercial amounts. |
| `billing(1).pdf` | Billing Type, Billing, Billing Item, Billing Receipt, Billing Disbursement, Order Billing Item, Customer, Sale Type, Customer Bill To, Vehicle Sales Billing, Billing Account | Distinct variant with billing-type and billing receipt/disbursement relationships. |
| `payment.pdf` | Payment Method Type, Payment Method, Payment, Billing, Billing Account, Payment Application, Payment Status, Payment Role, Receipt, Disbursement, Internal, Bill To | Payment method includes type and account number; payment application associates payment/billing account/billing and applied amount. |
| `payment(1).pdf` | Payment Type, Payment Method Type, Payment, Billing, Billing Account, Bill To, Payment Role, Payment Status, Payment Application, Receipt, Disbursement, Internal | Variant introduces Payment Type and differs in the visible receipt/disbursement/application references. |
| `fixed asset.pdf` | Uom, Fixed Asset Type, Fixed Asset, Facility, Inventory Item | Fixed asset has type, UOM, name, acquisition date and description; inventory item references owner/product/facility/container/receipt/feature/fixed asset and quantity. |
| `work-effort.pdf` | Product, Work Effort, Work Effort Type, Work Effort Status, Work Effort Role, Work Effort Service Type, Good, Payment Application | Work effort connects product, status, role and payment/requirement references. |

## Cross-cutting models

| Source | Entity concepts visible | Notes |
|---|---|---|
| `communication event.pdf` | Party Relationship, Event Type, Communication Event, Communication Event Role, Sale Type, Salesman, Suspect, Prospect | Communication event is linked to party relationships, event types, roles, purpose, salesman and prospect/suspect context. |
| `document.pdf` | Document Type, Document, Party, Product, Party Document, Product Document | Document type is hierarchical; document has type, note and creation date; party/product document associations include content type/content. |
| `approval.pdf` | Order Item, Requirement, Approval Type, Status Type, Feature, Ship To | Shows approval-oriented associations to order item and requirement; exact approval lifecycle fields require visual review. |

## Domain interpretation — not source fact

The source set suggests several reusable enterprise concepts: Party, Party Role, Contact Mechanism, Geo Boundary, Product, Category, Feature, Facility, Requirement, Order, Shipment, Billing, Payment, Agreement, Work Effort, Communication Event, Document and Approval.

These are candidate canonical concepts, not automatic service boundaries. A canonical model must preserve distinct business meanings (for example, customer order vs purchase order, inventory movement vs balance, shipment receipt vs goods receipt, and Party Role vs IAM Role).
