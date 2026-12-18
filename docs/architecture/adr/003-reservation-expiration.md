# ADR-003: Stock Reservation Expiration

- **Status:** Accepted initial direction
- **Decision:** Initial stock reservation expiration is 15 minutes.

## Context

A reservation should not hold stock indefinitely while an order/payment workflow is pending.

## Decision

Use a 15-minute reservation expiration as the initial business rule.

## Consequences

- Reservation creation time and expiry time must be tracked.
- Expiration processing must be reliable and idempotent.
- Late payment outcomes require reconciliation rules.
- Exact timer implementation and state transitions remain to be designed.

## Revisit When

Business testing or operational requirements indicate a different reservation window.

## Clarification (2026-12-18, Architecture Audit v2 DI-2)

The decision is unchanged. This note removes an apparent conflict with E1 question BQ-003.

- 15 minutes is an **application policy parameter**. It is deliberately not a database constraint: the Inventory schema only enforces `expires_at > created_at`. The service that creates reservations sets and enforces the window.
- This ADR settles only the **default expiry duration**. Still open in BQ-003 and tracked for milestone M4: reservation timing (order confirmation vs allocation), partial allocation, release rules, and whether an order may be re-reserved after expiry or cancellation (the schema's `reservations.order_id UNIQUE` currently permits one reservation per order).
