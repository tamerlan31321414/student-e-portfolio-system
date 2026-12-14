# Web-Based Student E-Portfolio System with Achievement Analytics

## Project Overview

This project aims to develop a web-based platform where university students can manage their academic and extracurricular achievements, organize supporting evidence, and track their progress through descriptive analytics.

The system is designed to provide a centralized, student-controlled portfolio.

## Problem Statement

Students often store certificates, academic projects, competition results, and other achievements across different platforms, such as GitHub, Google Drive, and online learning services.

This makes it difficult to organize achievements, prepare a portfolio, and review personal progress.

Our proposed system addresses this problem by bringing achievement records and supporting materials together in one place.

## Project Objectives

- Develop student profiles and account management.
- Implement achievement creation, editing, and organization.
- Support certificate and document uploads.
- Provide privacy and visibility controls.
- Develop descriptive achievement analytics.
- Visualize achievements by category and time period.

## Team Members

| Name | Responsibilities |
|---|---|
| Murat Tamerlan | Project proposal, requirements, technology comparison, existing systems comparison, architecture diagrams, verification plan, project management and risks |
| Dilnaz Kairkulova | Literature review, UX/UI design, Figma prototype, stakeholder research and usability feedback |

## Supervisor

Kamila Tanyrbergenova

## Target Users

- University students
- Academic supervisors
- University administrators

## Project Scope

The initial Minimum Viable Product (MVP) includes:

1. User registration and authentication.
2. Personal student profiles.
3. Achievement management.
4. Supporting documents and evidence.
5. Privacy and visibility settings.
6. Achievement analytics dashboard.

### Possible Future Enhancements

- GitHub API integration for project repositories.
- Public portfolio discovery (Explore Portfolios).
- Filtering public portfolios by professional field.
- Additional statistics and portfolio visualization.

These features are not required for the initial MVP.

## Technologies

Technology alternatives have been studied in the Technology Comparison document.

Final implementation technologies will be confirmed before development. The planned architecture separates the frontend, backend, and data storage components.

## System Architecture

The proposed architecture is documented using three diagrams:

- System Context Diagram — external users and system interactions.
- Use Case Diagram — main user roles and functional scenarios.
- Component Diagram — proposed software components and their relationships.

[View Architecture Diagrams](docs/diagrams)

## UX/UI Prototype

An interactive Figma prototype has been created to demonstrate the planned user interface.

Main screens:

1. Login
2. Registration
3. Dashboard
4. My Portfolio
5. Add Achievement
6. Achievement Analytics

The design has also been extended with a Privacy Policy information screen.

**Figma:** [View UX/UI Prototype](https://www.figma.com/design/ACS47cky6CwC8UEyQiQGZJ/Student-E-Portfolio-%E2%80%94-UX-UI-Prototype)

**Documentation:** [UX/UI README](ux/README.md)

The prototype is a design demonstration. Authentication, persistent storage, file uploads, and live analytics calculations are not yet implemented.

## Project Documentation

### Governance & Project Initiation

- [Project Charter](docs/CHARTER.md)
- [Agreed MVP](docs/MVP.md)
- [Prior-Work Snapshot](docs/PRIOR_WORK.md)

### Analysis & Design

- [Project Proposal](docs/01_project_proposal.md)
- [Literature Review](docs/03_literature_review.md)
- [Existing Systems Comparison](docs/04_existing_systems_comparison%20%283%29.md)
- [Technology Comparison](docs/05_technology_comparison.md)
- [Requirements Specification](docs/06_requirements.md)
- [System Architecture Diagrams](docs/diagrams)
- [Verification and Evaluation Plan](docs/09_verification_evaluation_plan.md)

Project management and risk analysis is also documented in the project and will be included in the main documentation index after its Pull Request is merged.

## Project Management

We use GitHub for version control and document management, and YouTrack for task allocation and progress tracking.

**YouTrack:** [Student E-Portfolio Project (DIP)](https://student-eportfolio-aitu.youtrack.cloud/)

**GitHub:** [Project Repository](https://github.com/tamerlan31321414/student-e-portfolio-system)

Team members use separate branches and Pull Requests to submit and review project changes.

## Current Project Status

**Stage:** First pre-defense — Analysis and Design.

Work prepared for this stage includes:

- Project proposal and scope definition.
- Literature review.
- Comparison of existing systems and technologies.
- Initial requirements specification.
- Three architectural diagrams.
- Interactive UX/UI prototype.
- Verification and evaluation plan.
- Project management and risk analysis.

Outstanding work includes completing and documenting stakeholder interviews, recording actual supervisor feedback, and finalizing submission checks.

## Next Development Stages

1. Finalize the technology stack.
2. Implement user registration and authentication.
3. Develop achievement management functionality.
4. Connect the application to persistent data storage.
5. Implement the analytics dashboard.
6. Perform functional and usability testing.
7. Refine the system based on evaluation results.

## Setup and Testing

An executable application is not yet available.

Installation, configuration, execution, and automated testing instructions will be added during implementation.

## Current Limitations

The current Figma prototype uses illustrative data.

The system has not yet implemented real authentication, data persistence, document uploads, or analytics calculations.

Any claims about usability improvements or educational impact will require actual evaluation results.
