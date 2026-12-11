# Source Variant Comparison

**Status:** Text-level comparison completed; semantic diagram comparison remains open.

## Identical-content groups

SHA-256 comparison of the 42 supplied PDFs identifies 34 unique content groups. These files are byte-identical and can be represented once in the source catalogue:

| Content group | Identical files |
|---|---|
| Facility | `facility.pdf`, `facility (1).pdf`, `facility(1).pdf` |
| Contact | `contact.pdf`, `contact(1).pdf` |
| Orders base | `orders.pdf`, `orders (1).pdf` |
| H1 base | `h1.pdf`, `h1 (1).pdf` |
| H2 base | `h2.pdf`, `h2 (1).pdf` |
| Payment base | `payment.pdf`, `payment (1).pdf` |
| Shipment base | `shipment.pdf`, `shipment (1).pdf` |

## Different-content variants

The following pairs have different PDF hashes and different extracted text. Similarity values below are line-sequence similarity scores from layout-preserving text extraction; they are not semantic similarity scores and must not be used as a proxy for diagram equivalence.

| Source family | Files compared | Extracted line counts | Text sequence similarity | Review required |
|---|---|---:|---:|---|
| Billing | `billing.pdf` vs `billing(1).pdf` | 86 vs 92 | 25.8% | Yes |
| H1 | `h1.pdf` vs `h1(1).pdf` | 261 vs 270 | 3.0% | Yes — layout/diagram placement may distort text order |
| H2 | `h2.pdf` vs `h2(1).pdf` | 130 vs 133 | 24.3% | Yes |
| Inventory | `inventory.pdf` vs `invenotry.pdf` | 127 vs 128 | 21.2% | Yes |
| Orders | `orders.pdf` vs `orders(1).pdf` | 149 vs 129 | 23.7% | Yes |
| Payment | `payment.pdf` vs `payment(1).pdf` | 68 vs 58 | 30.2% | Yes |
| Shipment | `shipment.pdf` vs `shipment(1).pdf` | 104 vs 92 | 19.4% | Yes |

## Confirmed text-level deltas to investigate visually

- **Billing:** one extract shows Billing Disbursement and Billing Receipt as standalone entities; another includes Billing Type, Order Billing Item, and distinct Bill To/Bill From references. Verify whether these are genuinely added/removed entities or layout-extraction differences.
- **Payment:** one extract explicitly includes Payment Type and Receipt/Disbursement associations; the other includes Payment Method and Payment Application with Billing Account and Billing references. Reconcile the full diagrams before selecting a target.
- **Shipment:** the variants differ in the visible Shipment Receipt, Shipment Outgoing, Order Shipment, Shipment Incoming and Package Receipt associations. Confirm the exact source entity names and references visually.
- **Orders:** the variants differ in the extracted Order Payment, Order Item, Bill To, Ship To and customer/vendor references. Confirm order type distinctions and all relationship endpoints.
- **Inventory:** the two diagrams expose different Shipment Package, Shipment Item, Good and Inventory Movement labels. Confirm which model is authoritative for the target scope.
- **H1/H2:** extracted line order differs substantially. This may be caused by spatial placement and extraction ordering; do not infer a large semantic redesign without visual review.

## Rules for closing variant analysis

For each pair, produce a visual side-by-side delta containing:
1. added/removed/renamed entities;
2. added/removed/renamed attributes;
3. PK/FK marker changes;
4. relationship connector/cardinality changes;
5. source filename, page and evidence image;
6. unresolved ambiguity.

No variant is selected as authoritative until that review is complete.
