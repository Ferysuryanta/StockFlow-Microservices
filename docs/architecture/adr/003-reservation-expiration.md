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
