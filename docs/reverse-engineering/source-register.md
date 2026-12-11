# E0 Reverse Engineering Source Register

## Archive inventory

- Uploaded archive: `pdf.zip`
- PDF files: 42
- SHA-256 unique content groups rechecked in the audit: 34
- Exact duplicate groups: 7 (8 duplicate copies beyond the first)
- Distinct-content variant families remain separate until semantic delta analysis is complete.
- Exact duplicate files may be represented once during semantic extraction, but every original filename remains traceable in the source inventory.

## Source-family register

Original source identifiers (H1, H2, etc.) and source filenames are immutable. StockFlow-aligned names are descriptive aliases for navigation and analysis; they do not imply one-to-one bounded-context ownership.

| Source ID/family | StockFlow-aligned working name | Main source scope | Candidate StockFlow contexts | Evidence status |
|---|---|---|---|---|
| H1 | Enterprise Party & Commercial Engagement Model | Party/person/organization, prospect, sales engagement, requirements, product/vehicle sales references, communication and reminders | Party Management, Sales, Customer Engagement, Product Master references | Partial visual review; full attribute, key, relationship and variant comparison open |
| H2 | Operational Work & Resource Scheduling Model | Requirements, work/service requirements, booking/slots/capacity, work orders, roles/statuses, mechanic/vehicle references and reminders | Work Management, Warehouse Operations, task/resource scheduling | Partial visual review and selected attribute extraction; full attribute, key, relationship and variant comparison open |
| Enterprise foundation | Enterprise Organization, Party Relationship & Contact Foundation Model | Organization, relationship, contact, position, registration and geography | Party Management, Organization & Facility | Initial inventory; attribute and relationship validation open |
| Facility | Facility & Storage Structure Model | Facility, facility type, container and party-facility purpose | Organization & Facility, Warehouse Operations | Initial inventory; variant validation open |
| Product master | Product & Item Master Model | Product, type, category, feature, UOM and association | Product Master / Catalog | Initial inventory; full attribute validation open |
| Customer & sales | Customer & Sales Lifecycle Model | Customer, quotation, requirement and order | Party Management, Sales, Order Management | Initial inventory; version reconciliation open |
| Inventory & logistics | Inventory & Logistics Execution Model | Inventory item/movement, shipment, receipt, package and asset | Inventory, Warehouse Operations, Fulfillment & Logistics | Initial inventory; variant reconciliation open |
| Commercial | Pricing & Commercial Agreement Model | Price components, party/product pricing and agreement | Pricing, Procurement, Sales | Initial inventory; attribute validation open |
| Finance | Billing & Payment Model | Billing, payment, allocation, receipt/disbursement | Billing, Payment | Initial inventory; variant reconciliation open |
| Operations | Operational Governance & Collaboration Model | Approval, work effort, communication event and document | Workflow & Approval, Document & Communication | Initial inventory; relationship validation open |

### Mapping rules

1. The source ID and original filename remain the stable references; working names may evolve as StockFlow terminology matures.
2. Candidate contexts are hypotheses for E1/E2 review, not approved ownership decisions.
3. A source model may contribute concepts to multiple StockFlow contexts, and a StockFlow context may consolidate concepts from multiple source models.
4. Evidence status describes the maturity of reverse engineering, not implementation readiness.
5. Source-specific concepts must not be generalized into StockFlow without business-scope justification.

## Variant handling

Do not select a model version by filename, modification time, or visual neatness. Compare every distinct-content variant for:

1. Entity additions/removals.
2. Attribute additions/removals/renames.
3. PK/FK markers and reference changes.
4. Relationship connector changes and endpoint notation.
5. Cardinality and optionality changes, only where visually legible.
6. Status/lifecycle changes.
7. Business scope changes.

Record each variant's exact filename and page in the evidence matrix. Do not collapse distinct-content variants into one source record before documenting their semantic differences.

## Evidence rules

1. Record exact source filename and page for every extracted entity and attribute.
2. Preserve source spelling as an alias; normalize only in canonical StockFlow target names.
3. Mark a foreign key as explicit only when the source marks it (FK) or its legend establishes equivalent notation.
4. Verify primary-key markers visually; an `Id` prefix alone is insufficient evidence.
5. Treat connector-only relationships as inferred until endpoint symbols and cardinality are visually verified.
6. Do not infer SQL data types, nullability, unique constraints, indexes, cascade behavior, or transaction boundaries from logical diagrams.
7. Distinguish **SOURCE**, **INTERPRETATION**, **PROPOSED**, and **UNKNOWN** statements.
8. Store unresolved semantics in an open-question register and carry business questions into E1 rather than silently resolving them in E0.

## Completion criteria

A source family is not complete until:
- all distinct-content variants are identified and compared;
- entity and attribute transcription is complete and traceable to source page;
- PK/FK and relationship evidence is recorded with confidence/unknown markers;
- variant deltas are documented;
- source concepts have ADOPT/ADAPT/DEFER/REJECT recommendations with rationale;
- candidate StockFlow context ownership is reviewed in E1/E2.

**Overall E0 status:** in progress. The inventory's byte-hash grouping is complete for the audited archive, but visual source extraction, variant reconciliation, and relationship verification remain open.
