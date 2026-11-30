# StockFlow — C4 Level 1: System Context

## 1. Purpose

The C4 Context diagram shows StockFlow as one system and the external actors or systems that may interact with it.

## 2. Context Diagram

```mermaid
flowchart TB
    Owner[Business Owner / Manager]
    Operator[Business Operator]
    Supplier[Supplier]
    Customer[Customer]
    StockFlow[StockFlow Business Management Platform]

    Owner -->|reviews operations and business information| StockFlow
    Operator -->|maintains catalog, stock, purchasing, and orders| StockFlow
    Supplier -.->|supplier and purchasing interactions - future| StockFlow
    Customer -.->|sales/order interactions - future| StockFlow
```

Solid arrows indicate the primary intended user interactions. Dashed arrows represent business interactions that need further product/API specification.

## 3. Actors

| Actor | Role |
|---|---|
| Business Owner / Manager | Oversees business operations and reviews information |
| Business Operator | Performs catalog, inventory, purchasing, or sales operations |
| Supplier | External party in future procurement workflows |
| Customer | External party in future sales/order workflows |

The actor list is an initial business-level model. Authentication roles and detailed permissions are not yet defined.

## 4. Scope

StockFlow is the system under design. PostgreSQL, Kafka, Redis, and Envoy are internal technology components in the target architecture and therefore belong in lower-level C4 diagrams, not as external actors in this context view.

## 5. Status

This is a conceptual context view based on the current product scope. Validate actors and interaction boundaries when user journeys and role requirements are specified.
