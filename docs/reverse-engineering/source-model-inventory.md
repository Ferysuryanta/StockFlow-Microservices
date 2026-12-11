# Source Model Inventory

**Status:** Initial manifest; detailed entity/attribute extraction remains in progress.

## Source set

The supplied archive contains 42 PDF files. Content hashing identifies 34 unique PDF content groups. Identical copies are grouped below; files with different content remain separate variants and must be compared rather than silently merged.

| Source group | Files | Treatment |
|---|---|---|
| Agreement | `agreement.pdf` | Review |
| Approval | `approval.pdf` | Review |
| Billing — variant A | `billing.pdf` | Compare with variant B |
| Billing — variant B | `billing(1).pdf` | Compare with variant A |
| Category | `category.pdf` | Review |
| Communication Event | `communication event.pdf` | Review |
| Contact | `contact.pdf`, `contact(1).pdf` | Exact duplicate group |
| Customer | `customer.pdf` | Review |
| Document | `document.pdf` | Review |
| Facility | `facility.pdf`, `facility (1).pdf`, `facility(1).pdf` | Exact duplicate group |
| Fixed Asset | `fixed asset.pdf` | Review |
| H1 — base | `h1.pdf`, `h1 (1).pdf` | Exact duplicate group |
| H1 — variant | `h1(1).pdf` | Compare with base |
| H2 — base | `h2.pdf`, `h2 (1).pdf` | Exact duplicate group |
| H2 — variant | `h2(1).pdf` | Compare with base |
| Inventory — variant A | `inventory.pdf` | Compare with variant B |
| Inventory — variant B | `invenotry.pdf` | Filename spelling retained; compare content |
| Orders — base | `orders.pdf`, `orders (1).pdf` | Exact duplicate group |
| Orders — variant | `orders(1).pdf` | Compare with base |
| Organization | `organization.pdf` | Review |
| Payment — base | `payment.pdf`, `payment (1).pdf` | Exact duplicate group |
| Payment — variant | `payment(1).pdf` | Compare with base |
| Position | `position.pdf` | Review |
| Pricing | `pricing.pdf` | Review |
| Product | `product.pdf` | Review |
| Quotation | `quotation.pdf` | Review |
| Registration | `registration.pdf` | Review |
| Relationship | `relationship.pdf` | Review |
| Regional | `reqional.pdf` | Filename spelling retained; review |
| Requirement | `requirement.pdf` | Review |
| Rule | `rule.pdf` | Review |
| Shipment — base | `shipment.pdf`, `shipment (1).pdf` | Exact duplicate group |
| Shipment — variant | `shipment(1).pdf` | Compare with base |
| Work Effort | `work-effort.pdf` | Review |

> The filename `reqional.pdf` and `invenotry.pdf` is intentionally preserved as supplied. Do not rename source files in the evidence record.

## Extraction and comparison rules

For each unique source document, record:
- document filename, source family, version/variant and content hash;
- every entity name exactly as shown;
- every attribute exactly as shown;
- explicit PK/FK markers;
- relationship connectors, direction and cardinality only when visually supported;
- ambiguous, clipped, unreadable, or missing information;
- page number and a stable source locator.

For variants, produce a delta table of added, removed, renamed, or changed entities/attributes/relationships.

## Known initial observations

The initial H1/H2 review suggests recurring concepts including Party/Person/Organization, Product, Facility, Requirement, Customer, Communication Event, Order, Shipment, Pricing, Billing, Payment, Work Effort, Approval and Agreement.

These are discovery leads, not a completed canonical entity inventory. Exact attributes and relationships must be verified against each original PDF before they are marked source-explicit.
