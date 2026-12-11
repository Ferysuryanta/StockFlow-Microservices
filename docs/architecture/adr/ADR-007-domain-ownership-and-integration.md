# ADR-007: Domain Ownership and Cross-domain Integration

- Status: Proposed — not approved
- Date: 2026-12-11

## Decision proposal

1. Each bounded context owns its aggregates, state transitions and authoritative writes.
2. No service writes directly to another service's database.
3. REST/gRPC are used for synchronous contracts when immediate validation/response is required.
4. Kafka is used for asynchronous domain events and decoupled workflows.
5. Use Transactional Outbox for reliable event publication and idempotent consumers/inbox deduplication for processing.
6. Use Saga only for business transactions spanning multiple service-owned transactions and requiring explicit compensation/recovery.
7. Reporting consumes events/read models and does not own operational transaction state.

## Consequences

- Services remain independently authoritative.
- Event schema governance, versioning, retries, DLQ, observability and reconciliation become mandatory platform capabilities.
- Eventual consistency must be visible in business UX and process design.

## Open decisions

- Event envelope and schema evolution policy.
- Partition keys and ordering requirements per aggregate.
- Retry budget, poison-message handling and DLQ replay authorization.
- Which workflows truly require Saga versus choreography or a modular transaction.
