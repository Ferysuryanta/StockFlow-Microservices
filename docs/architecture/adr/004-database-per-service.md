# ADR-004: Database per Service

- **Status:** Accepted architecture direction
- **Decision:** Each service owns its database.

## Context

StockFlow is designed with domain-oriented service boundaries. Shared database writes would couple services and weaken ownership.

## Decision

Catalog, Inventory, Order, and User services each own their persistence boundary.

## Consequences

- Services do not directly access another service's database.
- Cross-service data is exchanged through APIs or events.
- Workflows spanning services require explicit consistency patterns.
- Each service manages its own migrations and schema evolution.

## Revisit When

A concrete operational or product constraint justifies changing the data ownership model.

## Clarification (2026-12-18, Architecture Audit v2 DI-3)

The decision is unchanged. This note aligns its wording with ADR-005 and the project's identity rules.

- "User service" means the **Identity & Access** service (Python). It owns authentication identities, credentials, IAM roles, permissions and memberships only.
- Business identities (person, organization, customer, supplier, employee profiles) are **not** owned by the Identity & Access service. They belong to Party Management (ADR-005, Proposed). An IAM identity may reference a Party ID.
- This prevents a single oversized "user" entity that mixes login credentials with business-party data.
