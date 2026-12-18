# E1 Business Process Validation Register

**Status:** Working baseline; business owner validation required. The processes below are proposed enterprise coverage, not verified policies.

## 1. Process definition standard

Every process must document:
- Business objective and scope.
- Trigger and initiating actor.
- Participating roles and authorization.
- Preconditions and required master data.
- Main happy path.
- State transitions and terminal states.
- Business rules and policy parameters.
- Alternate paths, failures and compensating actions.
- Events and external integrations.
- Audit evidence and reporting outcomes.
- Open questions and approving business owner.

## 2. Enterprise process catalogue

| Process ID | Process | Trigger | Candidate owning contexts | Validation priority |
|---|---|---|---|---|
| BP-001 | Party onboarding and maintenance | New or changed person/organization | Party Management, IAM | P0 |
| BP-002 | Organization/facility onboarding | New operating entity/site | Organization & Facility, Party | P0 |
| BP-003 | Product onboarding and governance | New product/variant | Product Master | P0 |
| BP-004 | Supplier qualification | New supplier or periodic review | Party, Procurement | P0 |
| BP-005 | Procure-to-Stock | Replenishment requirement | Procurement, Workflow, Inventory, Billing | P0 |
| BP-006 | Quote-to-Order | Customer demand | Sales, Pricing, Order | P0 |
| BP-007 | Order-to-Fulfillment | Accepted order | Order, Inventory, Warehouse, Fulfillment | P0 |
| BP-008 | Inventory Transfer | Rebalance between locations/facilities | Inventory, Warehouse | P0 |
| BP-009 | Stock Count-to-Adjustment | Scheduled/ad-hoc count | Warehouse, Inventory, Workflow | P0 |
| BP-010 | Return-to-Disposition | Return authorization/receipt | Sales/Order, Fulfillment, Inventory, Billing | P1 |
| BP-011 | Bill-to-Settle | Invoiceable business event | Billing, Payment | P1 |
| BP-012 | Approval and exception handling | Threshold/policy exception | Workflow, owning domain | P1 |
| BP-013 | Period close and reconciliation | Period-end control | Finance contexts, Inventory, Reporting | P1 |

## 3. Lifecycle discovery worksheets

### BP-005 Procure-to-Stock — proposed lifecycle

Requisition Draft → Submitted → Approved / Rejected → RFQ (optional) → Supplier Quote Evaluated → Purchase Order Approved → Sent → Partially Received / Fully Received → Closed.

Goods receipt must distinguish accepted, rejected, damaged and short quantities. Inventory posting is owned by Inventory after receipt acceptance; Procurement owns the purchase order lifecycle. Supplier invoice and settlement are separate Billing/Payment concerns.

Open questions:
- Is RFQ mandatory or optional by supplier/category/value?
- Are blanket purchase agreements required?
- What approval thresholds and separation-of-duty rules apply?
- Can goods be received against an unapproved or over-received PO?
- How are returns to supplier and debit notes handled?

### BP-007 Order-to-Fulfillment — proposed lifecycle

Order Draft → Submitted → Validated → Confirmed → Allocation/Reservation → Picking → Packing → Shipment Dispatched → Partially Delivered / Delivered → Completed.

Cancellation, amendment, partial allocation, backorder, split shipment, failed delivery and reservation expiry must be explicit paths. Order owns the commercial commitment; Inventory owns reservation and stock posting; Fulfillment owns shipment execution.

Open questions:
- Is stock reserved at confirmation or allocation?
- Can an order be confirmed without full availability?
- Are partial shipments and backorders allowed?
- What is the cancellation cutoff after picking/dispatch?
- Which delivery evidence is required to complete an order?

### BP-008 Inventory Transfer — proposed lifecycle

Draft → Submitted → Approved (policy-dependent) → Source Stock Issued → In Transit → Partially Received / Received → Reconciled / Exception.

The design must model in-transit stock and prevent both source and destination from claiming the same quantity. Loss, damage, short receipt, over-receipt and cancellation need explicit handling.

Open questions:
- Is transfer intra-warehouse, inter-warehouse, inter-facility, or all three?
- Does ownership change at dispatch, receipt or another custody event?
- Are transfer approvals threshold-based?
- Is transit inventory a virtual location or a separate ledger account?

### BP-009 Stock Count-to-Adjustment — proposed lifecycle

Count Planned → Scope Frozen/Snapshot → Count Assigned → Count Captured → Variance Calculated → Review/Approval → Adjustment Posted → Reconciled.

Open questions:
- Is cycle counting supported alongside full stocktake?
- Is blind counting required?
- What variance thresholds require approval?
- Is stock movement blocked, tracked concurrently, or reconciled during counting?
- Who can count, review and approve?

## 4. Cross-process invariants to validate

- A business action that posts stock must be traceable to a source document and an immutable movement record.
- A retry must not create duplicate order, receipt, payment or inventory postings.
- Inventory balance must reconcile to posted movement history under the approved stock dimension.
- A committed order must preserve the commercial values needed to reproduce the agreement.
- A service may not write another context's authoritative database.
- Approval authority and execution authority must be separable where policy requires.
- Cancellation and reversal are explicit business events; historical postings are not silently deleted.
- All time-based rules must define timezone and effective-time semantics.

## 5. Business validation register

| Question ID | Topic | Decision needed | Required owner | Status |
|---|---|---|---|---|
| BQ-001 | Warehouse/facility | Single facility vs multiple sites in first release | Product/business owner | **Decided for Phase 1:** single warehouse ([ADR-001](../architecture/adr/001-single-warehouse.md)); multi-site remains open for later releases |
| BQ-002 | Inventory grain | Warehouse, location, owner, condition, lot, serial dimensions | Inventory owner | **Decided for Phase 1** ([ADR-006](../architecture/adr/ADR-006-inventory-ledger-and-balance.md) decision a): warehouse + variant. Condition is covered by stock-type buckets (unrestricted / inspection / blocked, decision R). Location, owner, lot and serial stay open for later releases |
| BQ-003 | Reservation | Reservation timing, partial allocation, release and re-reservation (default expiry of 15 minutes decided in [ADR-003](../architecture/adr/003-reservation-expiration.md)) | Sales/Inventory owner | Open (expiry duration decided) |
| BQ-004 | Procurement | RFQ and PO approval thresholds | Procurement owner | Open |
| BQ-005 | Receiving | Partial, rejected and over-receipt policies | Procurement/Warehouse owner | Open |
| BQ-006 | Fulfillment | Partial shipment, backorder and cancellation cutoff | Sales/Operations owner | Open |
| BQ-007 | Costing | Valuation method and cost adjustment policy | Finance owner | Open |
| BQ-008 | Billing/payment | Partial settlement, overpayment, reversal and reconciliation | Finance owner | Open |
| BQ-009 | IAM | Organization/facility scope and separation of duties | Security/business owner | Open |
| BQ-010 | Returns | Inspection, disposition, restock and refund rules | Operations/Finance owner | **Partially decided** (ADR-006 decision R): every customer return goes to inspection stock and is not sellable until accepted; rejected stock goes to blocked and is scrapped. **Still open:** refund timing (before or after inspection), who may record an inspection result, inspection SLA |
| BQ-011 | Product lifecycle × inventory | Whether stock adjustments and cycle counts are allowed for DISCONTINUED and INACTIVE variants (product statuses themselves decided in [ADR-009](../architecture/adr/ADR-009-product-lifecycle.md)) | Inventory owner | **Decided** (ADR-006): allowed for ACTIVE, DISCONTINUED and INACTIVE with a mandatory reason code; refused for DRAFT |

No open business question is to be silently converted into an implementation default.
