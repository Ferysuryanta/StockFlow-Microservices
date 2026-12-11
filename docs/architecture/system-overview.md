# StockFlow — System Overview

## 1. Purpose and target

StockFlow is evolving toward an **Enterprise Inventory Management Platform**. The target covers product master data, inventory and warehouse operations, procurement, sales, fulfillment, pricing, finance, enterprise parties, workflows and reporting.

The architecture strategy is **Architecture-led Redesign with Incremental Implementation**. Existing implementation is preserved where sound; redesign is applied where the business model or data ownership materially requires it.

This document describes target direction. It is not a claim that all depicted components are implemented.

## 2. Enterprise capability map

The platform capability domains are:
1. Enterprise Foundation & Party Management
2. Identity & Access Management
3. Product & Master Data Management
4. Inventory & Warehouse Management
5. Procurement & Supplier Management
6. Sales & Order Management
7. Fulfillment & Logistics
8. Pricing & Costing
9. Finance & Operational Management
10. Enterprise Intelligence & Reporting
11. Cross-Domain Integration & Workflow

These domains do not imply eleven microservices. Service boundaries are decided by business invariants, lifecycle ownership, data ownership, integration needs and operational cost.

## 3. Current implementation vs target

| Capability | Current repository evidence | Target direction |
|---|---|---|
| Catalog | Go service and PostgreSQL schema for category, product and variants | Expand product master data based on approved domain model |
| Inventory | Go health endpoint and PostgreSQL migration foundation | Implement warehouse/location stock, ledger, reservation, count and receiving |
| Order | PostgreSQL migration foundation; no application service evidenced | Implement separate sales order lifecycle and orchestration |
| Party / Customer | Source diagrams only; no dedicated implementation evidenced | Define party, customer, supplier and business-role ownership |
| Procurement | Not implemented | Add supplier and purchasing lifecycle in the approved boundary |
| Fulfillment | Source diagrams only | Add picking, packing, shipment, delivery and returns |
| Pricing / Costing | Source diagrams only | Define price lists, effective dating, tax and cost snapshots |
| Billing / Payment | Async payment ADR exists; no service implementation evidenced | Keep billing obligations distinct from payment settlement |
| IAM | Not implemented in audited tree | Define authentication, authorization and service identity |
| Workflow / Reporting | Not implemented in audited tree | Add only when business processes and read-model needs are approved |

## 4. Architecture style

- Domain-oriented bounded contexts.
- Service-owned data and database-per-service.
- Layered Go services: transport/handler, application/service, domain, repository.
- REST for external HTTP contracts; gRPC only where justified for internal synchronous communication.
- Kafka for asynchronous domain events after contracts and reliability patterns are ready.
- Transactional Outbox and idempotent Inbox/consumer processing for reliable event integration.
- Saga/process manager for cross-context workflows only where necessary.
- Docker Compose as the reproducible local development baseline.
- Local Kubernetes (kind/minikube) only after local service and integration workflows are stable.

## 5. Initial architecture decisions

| Topic | Existing ADR / decision | Review status |
|---|---|---|
| Warehouse | Single warehouse initially | Reassess against enterprise facility/location model |
| Payment | Asynchronous processing | Preserve as direction; define billing/payment boundaries |
| Reservation expiry | 15 minutes | Revalidate business policy and expiry/release process |
| Data ownership | Database per service | Preserve |
| Development | Local-first, no required paid cloud accounts | Preserve |

Changes to accepted decisions require ADR updates.

## 6. Quality attributes

The architecture must define measurable requirements for:
- data integrity and stock correctness;
- idempotency and concurrency;
- availability and recoverability;
- security and auditability;
- performance and operational visibility;
- schema evolution and backward compatibility;
- reproducible local development.

SLOs, throughput, retention and RPO/RTO remain to be specified.

## 7. Related documents

- [Enterprise Architecture Baseline](enterprise-architecture-baseline.md)
- [Architecture principles](architecture-principles.md)
- [Service boundaries](service-boundaries.md)
- [C4 context](c4-context.md)
- [C4 container](c4-container.md)
- [C4 component](c4-component.md)
- [Database per service](database-per-service.md)
- [Communication patterns](communication-patterns.md)
- [Payment flow](payment-flow.md)
- [Architecture decisions](adr/README.md)
