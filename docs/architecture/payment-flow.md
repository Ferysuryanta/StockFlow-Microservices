# StockFlow — Payment and Order Flow

## 1. Purpose

This document captures the initial payment-related architecture decision and a conceptual order/payment workflow. It is not a finalized payment-provider integration specification.

## 2. Recorded Decisions

- Payment processing is asynchronous.
- Stock reservation expiration is initially 15 minutes.
- The initial warehouse model is single warehouse.

## 3. Conceptual Flow

```mermaid
sequenceDiagram
    participant Client
    participant Order as Order Service
    participant Inventory as Inventory Service
    participant Payment as Payment Processing
    participant Kafka

    Client->>Order: Submit order
    Order->>Inventory: Request stock reservation
    Inventory-->>Order: Reservation result
    alt Reservation accepted
        Order->>Kafka: Publish payment request / order event
        Kafka->>Payment: Deliver asynchronous work
        Payment-->>Kafka: Payment result event
        Kafka-->>Order: Payment result
        Order->>Order: Update order state
    else Reservation rejected
        Order->>Order: Reject or hold order
    end
```

This is a conceptual sequence. Exact APIs, event contracts, payment provider, and state transitions remain to be specified.

## 4. Reservation Expiration

The initial reservation lifetime is 15 minutes. The detailed behavior still needs definition:

- When the 15-minute timer starts.
- How expiration is scheduled and detected.
- What happens if payment is pending at expiry.
- How duplicate expiration events are handled.
- How inventory is released exactly once.
- How late payment success is reconciled.

## 5. Failure Scenarios to Design

- Inventory reservation rejected.
- Payment request cannot be published.
- Payment provider timeout.
- Payment fails.
- Payment succeeds after order/reservation timeout.
- Duplicate payment result event.
- Consumer restarts during processing.
- Order state update fails after payment result is received.

## 6. Saga Direction

A future Saga should define forward actions and compensations. For example, a reserved stock allocation may need to be released if the order cannot proceed. Exact compensation rules depend on the final order and payment state machine.

## 7. Security and Compliance

Payment provider selection, handling of sensitive payment data, authentication, authorization, and applicable compliance requirements have not been specified here. Avoid storing raw payment credentials in StockFlow unless a properly reviewed design explicitly requires and protects them.
