# ADR-005: Enterprise Party Identity and Facility Foundation

- Status: Proposed — not approved
- Date: 2026-12-11

## Context

Reference models expose Party, Person, Organization, Party Role, Party Role Status, relationship/contact concepts, and Facility with a parent-facility reference. StockFlow needs consistent identities across customer, supplier, employee, partner and operational facilities.

## Decision proposal

1. Use Party as shared business identity.
2. Model Person and Organization as distinct details linked to Party.
3. Model Customer, Supplier, Employee, Carrier and Partner as business roles or domain profiles rather than duplicated identities.
4. Keep IAM identities and authorization roles separate from Party business roles.
5. Model Facility as a general operational location with type and optional parent hierarchy.
6. Treat Warehouse as a facility type or warehouse capability, subject to detailed context design.

## Consequences

- Cross-domain identity consistency improves.
- Domain services depend on stable Party/Facility identifiers and contracts.
- Party and Facility lifecycle governance becomes foundational.
- Exact subtype and cardinality constraints remain open until diagram and business validation.

## Alternatives rejected for now

- Independent customer and supplier identity tables with duplicated legal/contact details.
- Treating IAM role as equivalent to Customer/Supplier business role.
- Treating every Facility as a Warehouse.
