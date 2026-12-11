# E2 Context Ownership and Integration Design

**Status:** Proposed context map supplement; not approved architecture.

## 1. Context ownership matrix

| Context | Authoritative state owned | Must not own |
|---|---|---|
| Party Management | Party, Person, Organization, PartyRole, PartyRelationship, identifiers, contacts, postal addresses | Credentials, order lifecycle, inventory balance |
| Organization & Facility | OrganizationUnit, Facility, FacilityType, facility hierarchy and facility-party assignment | Party identity, stock ledger |
| Identity & Access | User identity, credentials, sessions, permissions, memberships, policy evaluation | Business customer/supplier roles |
| Product Master | Product, type, category, variant, feature, identifiers, UOM, packaging and product associations | Inventory quantities, order pricing commitments |
| Procurement | Requisition, RFQ, supplier quotation, PO, purchase agreement and procurement lifecycle | Inventory balance and stock movement posting |
| Sales | Prospect/customer engagement, sales quotation and commercial intent | Committed order execution, stock balance |
| Order Management | Order, order item, order lifecycle and order snapshots | Product master, inventory ledger, payment settlement |
| Inventory | Stock balance projection, posted movement ledger, reservation, adjustment, transfer | Shipment execution, purchase order lifecycle |
| Warehouse Operations | Storage location, warehouse task, picking/packing execution, stock count process | Product definition, financial billing |
| Fulfillment & Logistics | Fulfillment request, shipment, package, dispatch, receipt and delivery | Order commercial terms, stock balance |
| Pricing | Price lists, price entries, price components, pricing rules and effective periods | Committed order lifecycle |
| Billing | Billing document and billing-item lifecycle | Payment instrument execution |
| Payment | Payment, payment method reference, payment application, receipt/disbursement lifecycle | Billing document ownership |
| Workflow & Approval | Approval policy, approval request, steps, assignments and decisions | Domain aggregate state being approved |
| Document & Communication | Document metadata/associations and communication delivery records | Business facts contained in domain aggregates |
| Reporting & Analytics | Read models, aggregates, reconciliation/reporting projections | Operational transaction writes |

## 2. Identity distinctions

- **Party** is a business actor: person or organization.
- **PartyRole** is the business capacity in which a Party participates, e.g. customer, supplier or carrier.
- **User/Identity** is an authenticated principal with credentials and sessions.
- **IAM role/permission** is an authorization construct.
- A user may optionally link to a Party/Person, but Party existence does not imply login access.
- Authorization scopes may reference organization/facility identifiers, but IAM does not own those business entities.

## 3. Facility, warehouse and storage hierarchy

Proposed conceptual distinction:
- **Facility:** business/operational site (warehouse, store, distribution center, service location).
- **Warehouse:** inventory operating function or warehouse designation within a facility; whether it is a distinct entity or facility subtype remains an E3 decision.
- **Storage Zone/Location:** physical/logical placement inside a warehouse.
- **Container:** movable/logistic handling unit that can hold stock or packages.
- **Inventory balance dimension:** the approved combination of product/variant, facility/warehouse, storage location, owner, stock condition, lot and/or serial. Not every dimension is mandatory for every business.

Do not create duplicate facility and warehouse masters until the business meaning and lifecycle are validated.

## 4. Product, inventory and order ownership

- Product Master owns product definition and variant identity.
- Inventory owns stock quantity, availability, reservations and posted movements.
- Order Management owns customer commitment and order state.
- Pricing owns price determination rules; Order preserves committed price snapshots.
- Procurement owns purchase order lifecycle; Inventory posts accepted receipt quantities.
- Fulfillment owns shipment and delivery execution; Inventory posts the relevant issue/dispatch movement according to the agreed custody policy.

## 5. Integration rules

1. Synchronous REST is appropriate for immediate validation/query needs where availability coupling is acceptable.
2. Kafka domain events are appropriate for asynchronous facts and workflows requiring independent consumers.
3. Events represent facts that have occurred, not commands disguised as events.
4. Cross-context database writes are prohibited.
5. Event consumers must be idempotent and tolerate duplicates and reordering where applicable.
6. Producers needing atomic DB-write + event publication must use an Outbox or equivalent reliable publication mechanism.
7. Consumers needing atomic state-change + deduplication must use an Inbox/deduplication record in the same transaction.
8. Saga coordination is required only where a business transaction spans independently owned contexts; compensation is a business action, not database rollback.
9. Every message requires event ID, event type, schema version, occurred-at timestamp, producer, correlation ID and causation ID where applicable.
10. PII must not be copied into events unless required; use identifiers and data minimization.

## 6. Candidate integration scenarios

| Scenario | Initiator | Facts/events to consider | Failure/compensation concern |
|---|---|---|---|
| Product activated | Product Master | ProductCreated/ProductUpdated/ProductActivated | Consumer lag; schema compatibility |
| PO receipt accepted | Procurement/Warehouse | GoodsReceiptAccepted | Duplicate receipt posting; rejected/short quantities |
| Order confirmed | Order Management | OrderConfirmed | Inventory unavailable; reservation retry/expiry |
| Inventory reserved | Inventory | InventoryReserved/ReservationRejected | Duplicate reservation; concurrent demand |
| Shipment dispatched | Fulfillment | ShipmentDispatched | Stock issue and dispatch atomicity |
| Delivery confirmed | Fulfillment | DeliveryConfirmed | Duplicate confirmation; failed delivery |
| Billing issued | Billing | BillingIssued | Duplicate invoice creation |
| Payment applied | Payment | PaymentApplied | Partial allocation, reversal and reconciliation |

These event names are examples for contract discovery, not approved topic names or implemented events.

## 7. Deployment guidance

A bounded context is a logical ownership boundary, not automatically a microservice. Start with clear modules and separate persistence ownership. Extract deployables when independent scaling, security isolation, team autonomy, resilience or release cadence justifies it. The first release may group some contexts into a deployable while preserving domain ownership and no cross-module persistence shortcuts.
