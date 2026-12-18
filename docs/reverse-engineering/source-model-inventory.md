# Source Model Inventory

**Status:** Initial manifest with selected visual review checkpoints; detailed entity/attribute extraction remains in progress.

## Source set

The supplied archive contains 42 PDF files. Content hashing identifies 34 unique PDF content groups. Identical copies are grouped below; files with different content remain separate variants and must be compared rather than silently merged.

| Source group | Files | Treatment / current evidence |
|---|---|---|
| Agreement | `agreement.pdf` | First-pass visual review/transcription completed |
| Approval | `approval.pdf` | First-pass visual review/transcription completed |
| Billing — variant A | `billing.pdf` | First-pass visual review; material semantic delta review recorded |
| Billing — variant B | `billing(1).pdf` | First-pass visual review; material semantic delta review recorded |
| Category | `category.pdf` | First-pass visual review/transcription completed |
| Communication Event | `communication event.pdf` | First-pass visual review/transcription completed |
| Contact | `contact.pdf`, `contact(1).pdf` | Exact duplicate group; first-pass visual review/transcription completed |
| Customer | `customer.pdf` | First-pass visual review; exhaustive attribute transcription open |
| Document | `document.pdf` | First-pass visual review/transcription completed |
| Facility | `facility.pdf`, `facility (1).pdf`, `facility(1).pdf` | Exact duplicate group; first-pass visual review/transcription completed |
| Fixed Asset | `fixed asset.pdf` | First-pass visual review/transcription completed |
| H1 — base | `h1.pdf`, `h1 (1).pdf` | Exact duplicate group; first-pass visual review; semantic delta open |
| H1 — variant | `h1(1).pdf` | First-pass comparison; zoomed semantic delta open |
| H2 — base | `h2.pdf`, `h2 (1).pdf` | Exact duplicate group; first-pass visual review; semantic delta open |
| H2 — variant | `h2(1).pdf` | First-pass comparison; zoomed semantic delta open |
| Inventory — variant A | `inventory.pdf` | First-pass visual review; potential scope delta recorded |
| Inventory — variant B | `invenotry.pdf` | First-pass comparison; potential scope delta recorded; filename spelling retained |
| Orders — base | `orders.pdf`, `orders (1).pdf` | Exact duplicate group; first-pass visual review; scope delta recorded |
| Orders — variant | `orders(1).pdf` | First-pass comparison; scope delta recorded |
| Organization | `organization.pdf` | First-pass visual review/transcription completed |
| Payment — base | `payment.pdf`, `payment (1).pdf` | First-pass visual review; material semantic delta review recorded |
| Payment — variant | `payment(1).pdf` | First-pass visual review; material semantic delta review recorded |
| Position | `position.pdf` | First-pass visual review/transcription completed |
| Pricing | `pricing.pdf` | First-pass visual review/transcription completed |
| Product | `product.pdf` | First-pass visual review/transcription completed |
| Quotation | `quotation.pdf` | First-pass visual review/transcription completed |
| Registration | `registration.pdf` | First-pass visual review/transcription completed |
| Relationship | `relationship.pdf` | First-pass visual review/transcription completed |
| Regional | `reqional.pdf` | First-pass visual review/transcription completed; filename spelling retained |
| Requirement | `requirement.pdf` | First-pass visual review/transcription completed |
| Rule | `rule.pdf` | First-pass visual review/transcription completed |
| Shipment — base | `shipment.pdf`, `shipment (1).pdf` | First-pass visual review; potential scope delta recorded |
| Shipment — variant | `shipment(1).pdf` | First-pass comparison; potential scope delta recorded |
| Work Effort | `work-effort.pdf` | First-pass visual review/transcription completed |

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
- [Commercial and Operations visual review](commercial-operations-visual-review.md)
- [Variant semantic delta review](variant-semantic-delta-review.md)
- [Supplementary visual review notes](visual-diagram-review-notes.md)

These are first-pass checkpoints, not exhaustive key/relationship transcriptions or source-family sign-offs.

## Known initial observations

The source set contains recurring concepts including Party/Person/Organization, Product, Facility, Requirement, Customer, Communication Event, Order, Shipment, Pricing, Billing, Payment, Work Effort, Approval and Agreement.

These are discovery leads, not a completed canonical entity inventory. Exact attributes and relationships must be verified against each original PDF before they are marked source-explicit.

## Open evidence questions (2026-12-18)

| ID | Question | Evidence | Resolution needed |
|---|---|---|---|
| EQ-001 | Which registered files correspond to `h1(1)(1).pdf` and `h2(1)(1).pdf`? These names are cited as the inspected sources in `h1-h2-initial-catalogue.md` and `h1-h2-visual-evidence-checkpoint.md`, but they are **not** among the 42 filenames in the source set above (`h1.pdf`, `h1 (1).pdf`, `h1(1).pdf`, `h2.pdf`, `h2 (1).pdf`, `h2(1).pdf`). They were most likely renamed on download. | Architecture Audit v2, SE-3 | Hash both files and match them to a registered content group. Until then, H1/H2 observations from those reviews carry no confirmed source ID or variant. |
| EQ-002 | Where is the authoritative copy of the 42-PDF archive kept? | No PDF in the repository or the current environment (SE-1) | Store the archive in an agreed location and commit a filename → SHA-256 register (SE-2). |
