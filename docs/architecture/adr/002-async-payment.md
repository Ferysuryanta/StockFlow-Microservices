# ADR-002: Asynchronous Payment Processing

- **Status:** Accepted initial direction
- **Decision:** Payment processing is asynchronous.

## Context

Order processing should not be tightly coupled to a long-running external payment operation.

## Decision

The initial architecture direction is to process payment asynchronously and communicate outcomes back to the order workflow.

## Consequences

- Order/payment states must represent pending and terminal outcomes.
- The system must handle delayed, duplicated, and failed outcomes.
- Idempotency, retries, and reconciliation need explicit design.
- Exact provider integration and event contracts remain open.

## Revisit When

Payment requirements, provider capabilities, or business constraints require a different workflow.
