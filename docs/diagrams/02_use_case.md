
# Use Case Diagram

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics

## Diagram

```mermaid
flowchart LR
    Student["Student"]
    Supervisor["Academic Supervisor"]
    Admin["Administrator"]

    subgraph System["Student E-Portfolio System"]
        UC1(["Register and Log In"])
        UC2(["Manage Profile"])
        UC3(["Add and Edit Achievements"])
        UC4(["View Portfolio"])
        UC5(["View Achievement Analytics"])
        UC6(["Share Portfolio"])
        UC7(["View Shared Portfolios"])
        UC8(["Manage User Accounts"])
    end

    Student --- UC1
    Student --- UC2
    Student --- UC3
    Student --- UC4
    Student --- UC5
    Student --- UC6

    Supervisor --- UC7

    Admin --- UC8
```

## Description

The Use Case Diagram shows the main actors and planned functions of the Student E-Portfolio System.

### Student

- Registers and logs in.
- Manages personal profile information.
- Adds and edits achievements.
- Views their portfolio.
- Views achievement analytics.
- Shares their portfolio with selected users.

### Academic Supervisor

- Views student portfolios shared with them.

### Administrator

- Manages user accounts and access permissions.

## Achievement Analytics

The analytics functionality provides descriptive statistics based on recorded achievements, including categories and progress over time.

Predictive AI features are not included in the current proposed scope.

## Purpose

This diagram identifies the main user roles and their interactions with the proposed system.

It represents planned functionality rather than a completed implementation.
