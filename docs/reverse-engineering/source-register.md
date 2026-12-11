# E0 Reverse Engineering Source Register

## Archive inventory

- Uploaded archive: `pdf.zip`
- PDF files: 42
- SHA-256 unique content groups rechecked in current work session: 34
- Exact duplicate groups: 7 (8 duplicate copies beyond the first)
- Distinct-content variant families must remain separate until semantic delta analysis is complete.

## Source-family naming and StockFlow mapping

Original source IDs (H1, H2, etc.) and filenames remain immutable. Project-aligned names below are aliases for navigation and do not imply one-to-one bounded-context ownership.

| Source ID/family | StockFlow-aligned working name | Main source scope | Candidate contexts |
|---|---|---|---|
| H1 | Enterprise Party & Commercial Engagement Model | Party/person/organization, prospect, sales engagement, requirements, product/vehicle sales references, communication and reminders | Party Management, Sales, Customer Engagement, Product Master references |
| H2 | Operational Work & Resource Scheduling Model | Requirements, work/service requirements, booking/slots/capacity, work orders, roles/statuses, mechanic/vehicle references and reminders | Work Management, Warehouse Operations, task/resource scheduling |
| Enterprise foundation | Enterprise Organization & Relationship Model | Organization, relationship, contact, position, registration and geography | Party Management, Organization & Facility |
| Facility | Facility & Storage Structure Model | Facility, facility type, container and party-facility purpose | Organization & Facility, Warehouse Operations |
| Product master | Product & Item Master Model | Product, type, category, feature, UOM and association | Product Master / Catalog |
| Customer & sales | Customer & Sales Lifecycle Model | Customer, quotation, requirement and order | Party Management, Sales, Order Management |
| Inventory & logistics | Inventory & Logistics Execution Model | Inventory item/movement, shipment, receipt, package and asset | Inventory, Warehouse Operations, Fulfillment & Logistics |
| Commercial | Pricing & Commercial Agreement Model | Price components, party/product pricing and agreement | Pricing, Procurement, Sales |
| Finance | Billing & Payment Model | Billing, payment, allocation, receipt/disbursement | Billing, Payment |
| Operations | Operational Governance & Collaboration Model | Approval, work effort, communication event and document | Workflow & Approval, Document & Communication |

## Source families

Original source identifiers (H1, H2, etc.) are retained permanently as source IDs. Project-aligned names are descriptive aliases only; they do not replace the original source labels or filenames.

| Source ID | StockFlow-aligned working name | Main source scope | Candidate StockFlow contexts |
|---|---|---|---|
| H1 | Enterprise Party & Commercial Engagement Model | Party/person/organization, prospect, sales engagement, requirements, product/vehicle sales references, communication and reminders | Party Management, Sales, Customer Engagement, Product Master references |
| H2 | Operational Work & Resource Scheduling Model | Requirements, work/service requirements, booking/slots/capacity, work orders, roles/statuses, mechanic/vehicle references, reminders | Work Management, Warehouse Operations, task/resource scheduling |
| Enterprise foundation | Enterprise Organization & Relationship Model | Organization, relationship, contact, position, registration, geography | Party Management, Organization & Facility |
| Facility | Facility & Storage Structure Model | Facility, facility type, container, party-facility purpose | Organization & Facility, Warehouse Operations |
| Product master | Product & Item Master Model | Product, type, category, feature, UOM, association | Product Master / Catalog |
| Customer & sales | Customer & Sales Lifecycle Model | Customer, quotation, requirement, order | Party Management, Sales, Order Management |
| Inventory & logistics | Inventory & Logistics Execution Model | Inventory item/movement, shipment, receipt, package, asset | Inventory, Warehouse Operations, Fulfillment & Logistics |
| Commercial | Pricing & Commercial Agreement Model | Price components, party/product pricing, agreement | Pricing, Procurement, Sales |
| Finance | Billing & Payment Model | Billing, payment, allocation, receipt/disbursement | Billing, Payment |
| Operations | Operational Governance & Collaboration Model | Approval, work effort, communication event, document | Workflow & Approval, Document & Communication |

The project-aligned names are working labels for navigation and discussion. They do not assert that a source model maps one-to-one to a StockFlow bounded context. Context ownership and adoption decisions remain subject to E1/E2 validation.

## Variant handling

Do not select a model version by filename, modification time, or visual neatness. Compare:
1. Entity additions/removals.
2. Attribute additions/removals/renames.
3. FK/reference changes.
4. Relationship connector changes.
5. Status/lifecycle changes.
6. Business scope changes.

Exact duplicate files may be represented once for semantic extraction but must remain individually recorded in the source inventory. Distinct-content variants must remain separately traceable.

## Evidence rules

1. Record exact source filename and page for every extracted entity/attribute.
2. Preserve source spelling as an alias; normalize only in canonical target names.
3. Mark FK explicit only when source marks it (FK) or legend establishes equivalent notation.
4. Treat connector-only relationships as inferred until visually verified.
5. Do not infer SQL types, nullability, unique constraints, indexes or cardinality from names alone.
6. Store uncertain interpretations in an open-question register.
