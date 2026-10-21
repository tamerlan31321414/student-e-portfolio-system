
# System Context Diagram

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics

## Diagram

```mermaid
flowchart LR
    S["Student"]
    T["Academic Supervisor"]
    A["Administrator"]
    SYS["Student E-Portfolio System"]

    S -->|"Manage achievements and portfolio"| SYS
    SYS -->|"Portfolio and achievement analytics"| S

    T -->|"View shared portfolios"| SYS
    SYS -->|"Shared portfolio information"| T

    A -->|"Manage accounts and permissions"| SYS
    SYS -->|"Account information"| A
```

## Description

The diagram shows the proposed Student E-Portfolio System and its main users.

### Actors

- **Student:** Manages achievements, maintains a portfolio, and views achievement analytics.
- **Academic Supervisor:** Views student portfolios shared with them.
- **Administrator:** Manages user accounts and permissions.

### System Boundary

The Student E-Portfolio System provides portfolio management, achievement analytics, and user access management.

This diagram describes the proposed system, not a completed implementation.
