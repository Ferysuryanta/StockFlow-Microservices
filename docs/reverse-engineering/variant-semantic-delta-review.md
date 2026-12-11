# E0 Variant Comparison — H1, H2, Inventory, Orders, Billing, Payment & Shipment

**Status:** First-pass semantic delta review; variant families remain open until every entity, attribute, explicit key marker and relationship connector is reconciled.  
**Source basis:** The original single-page PDFs in the supplied `pdf.zip` archive. Both pages per family were rendered side-by-side; layout-preserving text extraction was used as a supporting comparison. Text token differences are not treated as proof of semantic changes because diagram layout and line wrapping materially affect extraction.

## 1. Summary

| Family | Base | Variant | First-pass result | Confidence |
|---|---|---|---|---|
| H1 | `h1.pdf` | `h1(1).pdf` | Diagram re-layout and some text extraction/label wrapping differences; no complete semantic delta established | Low |
| H2 | `h2.pdf` | `h2(1).pdf` | Diagram re-layout; extracted text differs minimally (notably Market/Name tokens), insufficient to establish model change | Low |
| Inventory | `inventory.pdf` | `invenotry.pdf` | Material diagram re-layout and a smaller extracted token set in variant; exact entity/attribute removals need box-by-box verification | Medium-low |
| Orders | `orders.pdf` | `orders(1).pdf` | Variant appears to be a reduced/subset view; base contains additional billing/payment/inventory-related concepts in extracted text | Medium |
| Billing | `billing.pdf` | `billing(1).pdf` | Material semantic differences in visible header fields, Billing Payment / Order Billing Item associations and receipt/disbursement roles | Medium-high |
| Payment | `payment.pdf` | `payment(1).pdf` | Payment method representation and billing/receipt/disbursement associations differ; exact preferred model version unresolved | Medium-high |
| Shipment | `shipment.pdf` | `shipment(1).pdf` | Variant omits or relocates several extracted concepts and adds more explicit Order Shipment / Package Receipt fields; needs detailed box-by-box delta | Medium |

## 2. H1 — `h1.pdf` vs `h1(1).pdf`

### Observed
- Both pages are titled `Logical Model View: (H1)`.
- Both diagrams contain the same broad Party/Person/Organization, prospect, requirement, sales, product, communication and agreement concepts.
- The page layout is substantially rearranged, with entity boxes moved and relationship connectors redrawn/repositioned.
- Text extraction from the variant splits some labels (for example words around Service Reminder and Provider) and reorders blocks. A token-level comparison shows mostly layout/OCR artifacts rather than reliable entity-level additions/removals.

### Decision
- **No semantic winner selected.** Do not call the files equivalent solely from title or token similarity.
- **Open:** zoomed entity-by-entity comparison for Prospect Source, Requirement, Sales Broker, Communication Event, Agreement Item, Dealer Claim/Reminder and vehicle-identification relationships.
- Keep both source files as distinct-content variants in the source register.

## 3. H2 — `h2.pdf` vs `h2(1).pdf`

### Observed
- Both pages are titled `Logical Model View: (H2)`.
- Both contain the operational work/booking model, including Requirement, Work Order, Work Effort/Service Requirement, booking slot concepts, mechanic/vehicle references, communication event and customer references.
- The visual layouts differ substantially.
- Extracted token difference is small; the base extraction includes `Market` and `Name` tokens not found in the variant extraction. This may reflect label visibility/wrapping, not necessarily removed attributes.

### Decision
- **No semantic winner selected.**
- **Open:** zoomed comparison of Booking Slot Standard, Booking Slot, Work Order Booking, Mechanic, Vehicle Work Requirement, Estimation and Communication Event Customer fields.

## 4. Inventory — `inventory.pdf` vs `invenotry.pdf`

### Observed
- Both pages are titled `Logical Model View: (Inventory)`.
- The diagram layouts are materially rearranged.
- The base extraction contains additional visible text tokens/labels including `Document`, `Shipment`, `Shipment Receipt`, `Product`, `Package`, `Receipt`, `Inventory Item` and several generic `Id`/FK labels that are not all recovered from the variant extraction.
- The variant still visibly contains Facility, Good, Feature, Inventory Item, Inventory Movement, Inventory Adjustment, Picking Slip, Moving Slip and package/receipt-related structures.
- The extracted text difference is not a safe deletion list: text wrapping and diagram layout may account for some omissions.

### Decision
- Treat as a **potential scope/schema delta**, not as a cosmetic duplicate.
- **Open:** reconcile the presence, attributes and links of Shipment Package, Shipment Receipt, Shipment Item, Package Receipt, Inventory Item Status, Inventory Adjustment, Inventory Movement, Item Issuance, Picking Slip and Moving Slip.
- Do not use either PDF alone as the authoritative target schema.

## 5. Orders — `orders.pdf` vs `orders(1).pdf`

### Observed
- Both pages are titled `Logical Model View: (Orders)`.
- The base diagram is more expansive in extracted content.
- Base-only extracted terms include Billing Account, Billing, Billing Item, Payment Application, Payment, Shipment, Inventory and Work Effort-related labels.
- The variant clearly retains Order Type, Orders, Order Status, Order Role, Order Payment, Order Item, Order Item Requirement, Order Billing Item, Internal Order, Customer Order, Vendor Order, Good, Customer, Vendor, Internal, Bill To and Ship To.
- The variant appears to be a reduced view or earlier/later scope slice; chronology cannot be established from filename or visual arrangement.

### Decision
- Keep the variant as a separate scope view.
- **Open:** compare Order Item / Order Billing Item references and determine whether Billing/Payment/Shipment are intentionally external associations or simply omitted from this view.
- Do not infer that a missing box means the business concept was deprecated.

## 6. Billing — `billing.pdf` vs `billing(1).pdf`

### Observed differences supported by extracted labels

| Concern | `billing.pdf` | `billing(1).pdf` |
|---|---|---|
| Billing header | Includes `Id Internal (FK)`, `Id Bill To (FK)`, `Id Bill From (FK)`, `Billing Number`, `Date Create`, `Date Due`, `Print Counter` | Includes `Id Billing Type (FK)`, `Billing Number`, `Date Create`, `Print Counter`; no visible Bill To/Bill From/Internal header FKs or Date Due in the extracted Billing box |
| Payment association | No dedicated Billing Payment entity visible in extracted base text | Explicit `Billing Payment` with `Id Billing (FK)`, `Id Payment (FK)` |
| Order billing allocation | Billing Item exists; no explicit Order Billing Item in extracted base text | Explicit `Order Billing Item` with `Id Billing Item (FK)`, `Id Order Item (FK)` |
| Billing Receipt | `Id Billing (FK)`, `Id Billing Account (FK)` | Adds `Id Internal (FK)` and `Id Bill To (FK)` |
| Billing Disbursement | `Id Billing (FK)`, `Id Billing Account (FK)`, `Id Vendor (FK)`, `Vendor Invoice` | Adds `Id Internal (FK)`, `Id Bill From (FK)`, retains Vendor reference and Vendor Invoice |
| Customer Bill To | Not visible as a separate entity in base extraction | Explicit `Customer Bill To` with `Id Bill To (FK)` |

### Decision
- This is a **material semantic difference**, not merely layout.
- Neither version is automatically preferred. The variant makes payment and order-line allocation associations explicit; the base has a more detailed billing header and due-date field.
- **Open:** decide whether Bill To/Bill From are header-owned roles or receipt/disbursement-specific roles; establish whether Date Due is required; reconcile Billing Item to Order Item allocation and payment application cardinalities.

## 7. Payment — `payment.pdf` vs `payment(1).pdf`

### Observed differences supported by extracted labels

| Concern | `payment.pdf` | `payment(1).pdf` |
|---|---|---|
| Payment method | Separate `Payment Method` entity with `Id Payment Method`, `Id Payment Method Type (FK)`, `Description`, `Account No` | Payment directly carries `Id Payment Method Type (FK)`; no separate Payment Method entity visible |
| Payment header | `Id Payment Type (FK)`, `Id Payment Method (FK)`, `Id Internal (FK)`, `Id Paid To (FK)`, `Id Paid From (FK)`, `Payment Number`, `Date Create`, `Amount`, `Reffence Number` | `Id Payment Type (FK)`, `Id Payment Method Type (FK)`, `Payment Number`, `Date Create`, `Amount`, `refno` |
| Billing link | Payment Application contains `Id Payment (FK)`, `Id Billing Account (FK)`, `Id Billing (FK)`, `Amount Applied` | Explicit `Billing Payment` with Billing and Payment FKs; Payment Application remains visible |
| Receipt | `Id Payment (FK)`, `Id Requirement (FK)` | Adds `Id Internal (FK)` |
| Disbursement | `Id Payment (FK)` | Adds `Id Internal (FK)`, `Id Paid To (FK)`, `Id Paid From (FK)` |
| Billing header in view | Includes Billing `Id Billing Type (FK)`, `Id Internal (FK)`, `Id Bill To (FK)`, `Id Bill From (FK)`, `Date Due` | Billing box visibly contains `Id Billing Type (FK)`, `Billing Number`, `Date Create`, `Print Counter` |

### Decision
- This is a **material payment model delta**.
- The base models Payment Method as a separate entity and stores payment party references on Payment.
- The variant simplifies Payment Method to a type reference but adds Billing Payment and expands Receipt/Disbursement party associations.
- **Open:** method/account tokenization, multiple payment instruments, payer/payee ownership, billing allocation, refund/reversal, settlement and status history. Do not adopt the variant's `refno` spelling as a target API/database name without a naming decision.

## 8. Shipment — `shipment.pdf` vs `shipment(1).pdf`

### Observed
- Both pages are titled `Logical Model View: (Shipment)`.
- The base extraction includes Shipment Billing Item and billing-item references, Inventory Item references and a more explicit set of shipment billing/financial attributes.
- The variant extraction more clearly shows `Order Shipment` with `Id Order Item (FK)` and `Id Shipment Item (FK)`, and `Package Receipt` with `Id Package (FK)`, `Id Ship From (FK)` and `Document Number`.
- The variant visibly includes shipment receipt fields such as Qty Accept, Qty Reject, Date Receipt, Frame Id, Machine Id, Year Assembly and accessory fields.
- Several terms from the base extraction are not recovered in the variant extraction, including Billing Item, Inventory Item and financial amount labels. This may be scope removal or layout/text extraction differences.

### Decision
- Treat as a **potential material scope delta**.
- **Open:** reconcile Shipment Billing Item, Inventory Item, Order Shipment, Package Receipt, Product Shipment Incoming, Shipment Receipt and shipment direction/party endpoints.
- Do not infer a financial or inventory association has been removed until the entity box and connector are checked at zoom.

## 9. Variant control and canonicalization rules

1. Preserve every original filename and source hash.
2. Never choose a winner by filename, visual neatness or apparent diagram recency.
3. Mark differences as confirmed only when the entity/attribute label and connector are legible on the rendered source.
4. Separate layout-only changes, text extraction artifacts, entity/attribute deltas and relationship/cardinality deltas.
5. Keep unknowns open; do not synthesize a merged canonical model before E0 evidence closure.
6. Any StockFlow target decision must cite the source variant(s), business rationale and ADOPT/ADAPT/DEFER/REJECT outcome.

## 10. E0 status

Variant analysis has advanced for all seven identified distinct-content families, with clear material differences identified in Billing and Payment and probable scope deltas in Inventory, Orders and Shipment. H1/H2 require more detailed zoomed reconciliation. The variant families are **not closed** and E0 remains **In Progress**.
