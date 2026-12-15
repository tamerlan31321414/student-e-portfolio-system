# Project Charter

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics  
**Course Learning Outcomes:** CLO1 (Project Planning & Chartering) & CLO3 (Collaboration, Tooling & Execution Governance)  
**Competition Track:** Track B — Engineering Governance & Zero-Defect Challenge  
**Team Members:** Murat Tamerlan (`tamerlan31321414`), Dilnaz Kairkulova (`mavisges1`)  
**Supervisor / Instructor:** Kamila Tanyrbergenova (`kamila.tanyrbergen`)  
**Repository:** [https://github.com/tamerlan31321414/student-e-portfolio-system](https://github.com/tamerlan31321414/student-e-portfolio-system)  
**Task Board:** [https://student-eportfolio-aitu.youtrack.cloud/](https://student-eportfolio-aitu.youtrack.cloud/) (Project Key: `DIP`)  
**Date:** 2026-12-14

---

## Problem Statement

University students store certificates, academic projects, competition results, and extracurricular records across disconnected platforms such as GitHub, Google Drive, and online learning services. This fragmentation makes it difficult to organize supporting evidence, assemble a cohesive portfolio, and track personal progress over time. The Student E-Portfolio System resolves this by providing a centralized, student-controlled web platform with descriptive achievement analytics.

## Stakeholders

| Stakeholder | Role / Interest | Influence | Engagement Strategy |
|---|---|---|---|
| **Supervisor / Instructor** (Kamila Tanyrbergenova) | Evaluates alignment with CLO1/CLO3, academic rigor, MVP quality, and sprint milestones | High | Regular progress reviews, pre-defense demos, and artifact sign-offs (tracked via YouTrack, e.g., `DIP-12`) |
| **Team Members** (Murat Tamerlan, Dilnaz Kairkulova) | Design architecture and UX/UI, manage YouTrack backlog, implement MVP features, and maintain documentation | High | Ongoing syncs; collaborative delivery via GitHub feature branches/PRs and YouTrack tickets |
| **Target End Users** (University Students) | Need a centralized workspace to store achievements, upload evidence, control visibility, and view analytics | Medium | Stakeholder interviews (`DIP-6`), Figma prototype walkthroughs (`DIP-8`), and usability feedback |
| **Secondary Users** (Academic Supervisors & Administrators) | Review verified student portfolios and monitor academic/extracurricular progress | Low–Medium | Periodic feedback on portfolio structure and privacy/visibility controls |

## Objectives

- **Academic Objective:** Demonstrate practical skills in project initiation, MVP scoping, version-controlled workspace setup, and structured team governance aligned with CLO1 and CLO3.
- **Product Objective:** Deliver a working web-based Student E-Portfolio MVP supporting user authentication, personal profiles, achievement CRUD with document uploads, privacy/visibility controls, and a descriptive analytics dashboard grouped by category and time period.

## Scope (In-Scope vs. Out-of-Scope)

- **In-Scope (Included in Project & MVP):** User registration and authentication; personal student profile management; achievement creation, editing, deletion, and categorization; uploading supporting documents and certificates as verifiable evidence; privacy and visibility controls per portfolio/achievement and Privacy Policy view; descriptive achievement analytics dashboard (visualizations by category and time period); repository governance artifacts (`README.md`, `docs/CHARTER.md`, `docs/MVP.md`, `docs/PRIOR_WORK.md`) and configured YouTrack board.
- **Out-of-Scope (Excluded from Current Version / Deferred to v2):** GitHub API integration for automatic repository syncing; public portfolio discovery directory (“Explore Portfolios” — scoped under `DIP-11`); filtering public portfolios by professional field; predictive analytics and extended portfolio visualizations.

## Success Criteria

1. **Charter & MVP Approval:** Project Charter and Agreed MVP are approved by both team members and accepted by supervisor Kamila Tanyrbergenova with no unresolved scope conflicts (baseline direction confirmed in YouTrack ticket `DIP-12`).
2. **Workspace Readiness:** GitHub repository (`student-e-portfolio-system`) and YouTrack board (`DIP`) are configured; both team members have active access, peer-reviewed Pull Requests, and updated tickets.
3. **Functional MVP Flows:** All core MVP user flows (registration/login, profile editing, adding an achievement with evidence upload, configuring visibility, and viewing analytics) operate without blocking defects.
4. **Baseline Traceability:** Prior-Work Snapshot accurately documents all baseline research, design files, completed tickets (`DIP-1`–`DIP-12`), and the starting repository reference (`main`, commit `1d8b4b4`).
5. **Governance Compliance (Track B):** Zero direct pushes to `main` and 100% traceability from Charter to YouTrack Ticket (`DIP-*`) to Pull Request and Commit.
