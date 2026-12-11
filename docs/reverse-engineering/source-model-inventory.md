# Source Model Inventory

**Status:** Initial manifest with selected visual review checkpoints; detailed entity/attribute extraction remains in progress.

## Source set

The supplied archive contains 42 PDF files. Content hashing identifies 34 unique PDF content groups. Identical copies are grouped below; files with different content remain separate variants and must be compared rather than silently merged.

| Source group | Files | Treatment / current evidence |
|---|---|---|
| Agreement | `agreement.pdf` | Not yet visually reviewed |
| Approval | `approval.pdf` | Not yet visually reviewed |
| Billing — variant A | `billing.pdf` | Visual checkpoint exists; exhaustive delta open |
| Billing — variant B | `billing(1).pdf` | Distinct-content visual comparison open |
| Category | `category.pdf` | First-pass visual review/transcription completed |
| Communication Event | `communication event.pdf` | Not yet visually reviewed |
| Contact | `contact.pdf`, `contact(1).pdf` | Exact duplicate group; first-pass visual review/transcription completed |
| Customer | `customer.pdf` | First-pass visual review; exhaustive attribute transcription open |
| Document | `document.pdf` | Not yet visually reviewed |
| Facility | `facility.pdf`, `facility (1).pdf`, `facility(1).pdf` | Exact duplicate group; first-pass visual review/transcription completed |
| Fixed Asset | `fixed asset.pdf` | Not yet visually reviewed |
| H1 — base | `h1.pdf`, `h1 (1).pdf` | Exact duplicate group; first-pass visual review and partial attribute extraction |
| H1 — variant | `h1(1).pdf` | Distinct-content visual delta open |
| H2 — base | `h2.pdf`, `h2 (1).pdf` | Exact duplicate group; first-pass visual review and selected attribute extraction |
| H2 — variant | `h2(1).pdf` | Distinct-content visual delta open |
| Inventory — variant A | `inventory.pdf` | Visual checkpoint exists; exhaustive delta open |
| Inventory — variant B | `invenotry.pdf` | Distinct-content visual delta open; filename spelling retained |
| Orders — base | `orders.pdf`, `orders (1).pdf` | Exact duplicate group; visual checkpoint exists |
| Orders — variant | `orders(1).pdf` | Distinct-content visual delta open |
| Organization | `organization.pdf` | First-pass visual review/transcription completed |
| Payment — base | `payment.pdf`, `payment (1).pdf` | Visual checkpoint exists; exhaustive delta open |
| Payment — variant | `payment(1).pdf` | Distinct-content visual delta open |
| Position | `position.pdf` | First-pass visual review/transcription completed |
| Pricing | `pricing.pdf` | Not yet visually reviewed |
| Product | `product.pdf` | First-pass visual review/transcription completed |
| Quotation | `quotation.pdf` | First-pass visual review/transcription completed |
| Registration | `registration.pdf` | First-pass visual review/transcription completed |
| Relationship | `relationship.pdf` | First-pass visual review/transcription completed |
| Regional | `reqional.pdf` | First-pass visual review/transcription completed; filename spelling retained |
| Requirement | `requirement.pdf` | Not yet visually reviewed |
| Rule | `rule.pdf` | First-pass visual review/transcription completed |
| Shipment — base | `shipment.pdf`, `shipment (1).pdf` | Visual checkpoint exists; exhaustive delta open |
| Shipment — variant | `shipment(1).pdf` | Distinct-content visual delta open |
| Work Effort | `work-effort.pdf` | Not yet visually reviewed |

> The filenames `reqional.pdf` and `invenotry.pdf` are intentionally preserved as supplied. Do not rename source files in the evidence record.

## Extraction and comparison rules

For each unique source document, record:
- document filename, source family, variant and content hash;
- every entity name exactly as shown;
- every attribute exactly as shown;
- explicit PK/FK markers;
- relationship connectors, direction and cardinality only when visually supported;
- ambiguous, clipped, unreadable or missing information;
- page number and a stable source locator.

For variants, produce a delta table of added, removed, renamed or changed entities/attributes/relationships.

## Current review checkpoints

- [H1/H2 visual evidence](h1-h2-visual-evidence-checkpoint.md)
- [Enterprise Organization, Relationship and Contact Foundation visual review](enterprise-foundation-visual-review.md)
- [Product, Facility, Commercial Rules and Customer Quotation visual review](product-facility-commercial-visual-review.md)
- [Supplementary visual review notes](visual-diagram-review-notes.md)

These are first-pass checkpoints, not exhaustive key/relationship transcriptions or source-family sign-offs.

## Known initial observations

The source set contains recurring concepts including Party/Person/Organization, Product, Facility, Requirement, Customer, Communication Event, Order, Shipment, Pricing, Billing, Payment, Work Effort, Approval and Agreement.

These are discovery leads, not a completed canonical entity inventory. Exact attributes and relationships must be verified against each original PDF before they are marked source-explicit.
