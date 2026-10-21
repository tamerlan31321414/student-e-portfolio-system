
# Component Diagram

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics

## Diagram

```mermaid
flowchart LR
    Users["Student / Academic Supervisor / Administrator"]

    subgraph Frontend["Web Frontend"]
        UI["User Interface"]
    end

    subgraph Backend["Backend API"]
        API["API Controllers"]
        Auth["Authentication and Access Control"]
        Portfolio["Portfolio and Achievement Management"]
        Evidence["Evidence File Management"]
        Analytics["Descriptive Achievement Analytics"]
        Sharing["Privacy and Portfolio Sharing"]
    end

    DB[("Application Database")]
    Storage[("Evidence File Storage")]

    Users --> UI
    UI -->|"HTTPS requests"| API

    API --> Auth
    API --> Portfolio
    API --> Analytics
    API --> Sharing

    Portfolio --> Evidence
    Auth --> DB
    Portfolio --> DB
    Analytics --> DB
    Sharing --> DB
    Evidence --> Storage

    Sharing --> Auth
```

## Description

The Component Diagram illustrates the proposed architecture of the Student E-Portfolio System.

### 1. Web Frontend

Provides the user interface for registration, login, dashboard, portfolio management, achievement submission, and analytics.

### 2. Backend API

Handles requests from the frontend and coordinates the main application services.

### 3. Authentication and Access Control

Manages user authentication and permissions for students, academic supervisors, and administrators.

### 4. Portfolio and Achievement Management

Allows students to create, edit, organize, and view achievements.

### 5. Evidence File Management

Handles supporting files such as certificates and project evidence.

### 6. Descriptive Achievement Analytics

Generates summaries of recorded achievements by category and over time.

### 7. Privacy and Portfolio Sharing

Controls portfolio visibility and access to shared information.

### 8. Data Storage

The application database stores users, portfolios, achievements, and related metadata. Evidence file storage holds uploaded supporting documents.

## Architecture Notes

This is a proposed component architecture, not an implemented system.

The current scope focuses on descriptive achievement analytics. Predictive AI and automated certificate verification are not included in this diagram because they have not been confirmed as current requirements.
