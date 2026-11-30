# StockFlow — Communication Patterns

## 1. Purpose

This document records the intended communication patterns between StockFlow clients and services.

## 2. Synchronous HTTP APIs

REST is the current API style for Catalog Service. HTTP handlers expose versioned routes under `/api/v1`.

Use synchronous APIs when the caller needs an immediate result, such as retrieving product information or requesting an inventory reservation result.

## 3. gRPC

gRPC is a possible internal communication option for strongly defined service-to-service contracts. It is a technology direction, not a confirmed implementation in the current Catalog flow.

Adopt it only when the benefits justify the additional contract and operational complexity.

## 4. Asynchronous Messaging

Apache Kafka is planned for domain-event communication.

Potential event-driven use cases include:
- Order placed.
- Stock reservation requested or completed.
- Stock reservation expired.
- Payment processing completed or failed.
- Order fulfillment progressed.

These are illustrative event concepts; exact event names, schemas, keys, topics, and ownership must be designed before implementation.

## 5. Reliability Requirements for Messaging

When Kafka is introduced, design for:
- At-least-once delivery assumptions.
- Idempotent consumers.
- Retry with bounded policies.
- Dead-letter handling.
- Event schema/version management.
- Observability and correlation identifiers.
- Transactional outbox/inbox where required.

## 6. Command vs Domain Event

A command asks a component to perform an action. A domain event records that something has happened.

Examples:
- Command: `ReserveStock`.
- Event: `StockReserved`.

These names are examples for design discussion, not finalized contracts.

## 7. Cross-Service Workflow

For workflows spanning Order, Inventory, and Payment, avoid relying on a distributed database transaction. Use an explicit Saga workflow with forward actions and compensating actions.

## 8. Current Status

REST is implemented for Catalog Service. Envoy, gRPC, Kafka, and the event reliability patterns above remain planned.
