# E0 Reverse Engineering Source Register

## Archive inventory

- Uploaded archive: `pdf.zip`
- PDF files: 42
- SHA-256 unique content groups rechecked in current work session: 34
- Exact duplicate groups: 7 (8 duplicate copies beyond the first)
- Distinct-content variant families must remain separate until semantic delta analysis is complete.

## Source families

| Family | Source models | Primary concepts | Evidence status |
|---|---|---|---|
| H1 | H1 variants | Party, prospect, sales, vehicle sales, requirement, communication | Initial concept inventory; visual key/relationship and variant delta review open |
| H2 | H2 variants | Work/service requirement, booking, work order, mechanic, vehicle | Initial concept inventory; visual key/relationship and variant delta review open |
| Enterprise foundation | organization, relationship, contact, position, registration, reqional | Party, organization, roles, contacts, positions, geography | Initial inventory; attribute and relationship validation open |
| Facility | facility variants | Facility, facility type, container, party-facility purpose | Initial inventory; variant validation open |
| Product master | product, category, rule | Product, type, category, feature, UOM, association | Initial inventory; full attribute validation open |
| Customer & sales | customer, quotation, requirement, orders variants | Customer, quotation, requirement, order | Initial inventory; version reconciliation open |
| Inventory & logistics | inventory variants, shipment variants, fixed asset | Inventory item/movement, shipment, receipt, package, asset | Initial inventory; variant reconciliation open |
| Commercial | pricing, agreement | Price components, party/product pricing, agreement | Initial inventory; attribute validation open |
| Finance | billing variants, payment variants | Billing, payment, allocation, receipt/disbursement | Initial inventory; variant reconciliation open |
| Operations | approval, work-effort, communication event, document | Approval, work, communication, document | Initial inventory; relationship validation open |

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
