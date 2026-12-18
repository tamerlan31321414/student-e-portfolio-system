# Technology Comparison

**Diploma Project:** Web-Based Student E-Portfolio System with Achievement Analytics

**Team Members:** Murat Tamerlan, Dilnaz Kairkulova

**Supervisor:** Kamila Tanyrbergenova

**Date:** October 20, 2026 (Updated: December 17, 2026)

**Status:** Finalized — Confirmed Technology Stack

## 1. Introduction

The proposed project is a web-based system designed to help university students manage their academic and extracurricular achievements.

Students will be able to create digital portfolios, upload certificates, organize achievements into categories, and view their progress through an analytics dashboard.

Selecting suitable technologies is important for developing the system. The technologies should support the project's functional requirements, provide appropriate security features, and allow future improvements.

This document compares the core technology categories and documents the finalized implementation stack:

1. Frontend development frameworks.
2. Backend development technologies.
3. Database management systems.
4. Supporting infrastructure (caching, object storage, and containerization).

Following technical evaluation and prototyping, the final technology stack has been confirmed as **Go (Gin)**, **React + TypeScript**, **PostgreSQL**, **Redis**, **MinIO (S3)**, and **Docker**.

## 2. Evaluation Criteria

The technologies are compared using five criteria.

| Criterion | Description |
|---|---|
| Functional Suitability | Ability to support the required features of the system |
| Development Complexity | Difficulty of learning, configuring, and implementing the technology |
| Integration | Ability to communicate with other system components |
| Maintainability | Ease of updating and extending the application |
| Security | Support for implementing secure data processing and access control |

The comparison is qualitative and based on the proposed system requirements. No performance benchmarks have been conducted.

## 3. Frontend Technology Comparison

The frontend is responsible for the user interface of the system.

It will allow students to log in, manage their profiles, upload achievements, and view analytics dashboards.

Three frontend technologies are considered: React, Vue.js, and Angular.

### 3.1 React

React is a JavaScript library for building user interfaces using reusable components.

**Advantages:**
- Supports reusable interface components.
- Suitable for interactive dashboards and forms.
- Can be integrated with charting and routing libraries.
- Supports state-based interface updates.

**Limitations:**
- Requires additional libraries for routing and other application features.
- Developers must decide how to organize state management and application structure.

### 3.2 Vue.js

Vue.js is a JavaScript framework for developing interactive web applications.

**Advantages:**
- Supports component-based development.
- Provides a reactive interface system.
- Can be adopted incrementally.
- Supports single-page application development.

**Limitations:**
- Requires decisions about supporting libraries and project structure.
- The team's familiarity with Vue may affect development time.

### 3.3 Angular

Angular is a web application framework maintained by Google.

**Advantages:**
- Provides a structured application architecture.
- Includes dependency injection and routing capabilities.
- Uses TypeScript.
- Supports development of large applications.

**Limitations:**
- Introduces more framework concepts.
- May require additional learning time for a small development team.
- Its broader architecture may be unnecessary for the initial project scope.

### 3.4 Frontend Comparison Table

| Criteria | React | Vue.js | Angular |
|---|---|---|---|
| Type | UI library | Framework | Framework |
| Component-based architecture | Yes | Yes | Yes |
| Learning complexity | Moderate | Moderate | Higher initial complexity |
| Routing | External library | Separate official router | Built-in framework support |
| Dashboard development | Suitable | Suitable | Suitable |
| Additional configuration | Required | Depends on setup | Structured framework setup |

### 3.5 Selected Frontend Technology

**Final choice: React + TypeScript (with Vite, Tailwind CSS, and React Router)**

React with TypeScript is confirmed as the frontend technology for the Student E-Portfolio System.

The interface is divided into reusable, strongly typed components such as Login, Registration, Student Dashboard, Student Profile, Achievement List, Achievement Form, and Analytics Dashboard.

Adding TypeScript ensures compile-time type safety across API contracts and form payloads, Vite provides fast development builds, Tailwind CSS enables consistent responsive styling, and React Router manages client-side routing and protected views.

## 4. Backend Technology Comparison

The backend will process user requests, manage achievements, validate data, control access to records, and provide information for the analytics dashboard.

Four alternatives are considered: Go with Gin, Node.js with Express, Django, and Spring Boot.

### 4.1 Go with Gin

Go is a statically typed, compiled programming language designed for simplicity, performance, and concurrency. Gin is a lightweight, high-performance HTTP web framework for Go.

**Advantages:**
- High performance and low memory footprint as a compiled binary.
- Strong static typing reduces runtime errors in API handlers and models.
- Clean middleware pipeline for JWT authentication, CORS, logging, and recovery.
- Built-in testing framework (`go test`) and standard cryptography ecosystem (`bcrypt`, JWT).
- Straightforward deployment inside Docker containers.

**Limitations:**
- Authentication, authorization, and database migrations are explicitly wired rather than bundled like in full-stack frameworks.
- Uses a separate programming language from the TypeScript frontend.

### 4.2 Node.js with Express

Node.js is a JavaScript runtime environment. Express is a framework for creating web applications and HTTP APIs.

**Advantages:**
- Supports REST API development.
- Uses JavaScript, which can also be used in the frontend.
- Provides routing and middleware mechanisms.
- Can communicate with relational and non-relational databases.
- Supports modular backend development.

**Limitations:**
- Authentication and authorization require additional implementation.
- Input validation and secure file uploads must be configured.
- Developers must establish a suitable project structure.

### 4.3 Django

Django is a Python web framework for developing database-driven applications.

**Advantages:**
- Includes an ORM for database operations.
- Provides built-in authentication functionality.
- Includes administrative interface capabilities.
- Supports structured application development.

**Limitations:**
- Requires Python knowledge.
- A separate frontend requires API integration.
- Some framework functionality may be unnecessary for the first version.

### 4.4 Spring Boot

Spring Boot is a Java framework used to develop standalone applications and web services.

**Advantages:**
- Supports REST API development.
- Integrates with Spring Security.
- Provides dependency management and application configuration.
- Supports modular backend development.

**Limitations:**
- Requires knowledge of Java and the Spring ecosystem.
- May introduce additional configuration and learning requirements.
- Can increase initial development effort for an inexperienced team.

### 4.5 Backend Comparison Table

| Criteria | Go + Gin | Node.js + Express | Django | Spring Boot |
|---|---|---|---|---|
| Programming language | Go | JavaScript / TypeScript | Python | Java |
| REST API development | Supported (high performance) | Supported | Supported | Supported |
| Type safety | Compile-time static typing | Optional (via TypeScript) | Dynamic (optional type hints) | Compile-time static typing |
| Built-in authentication | Middleware + JWT/bcrypt | Additional implementation | Available | Through Spring Security |
| Database integration | Supported (`pgx` / `database/sql`) | Supported | ORM available | Supported |
| Built-in testing | Standard `go test` | External runner required | Built-in test runner | JUnit / Spring Test |
| Architecture | Lightweight & modular | Flexible | Structured | Structured |
| Initial setup | Lightweight single binary | Relatively lightweight | Framework setup | Framework setup |

### 4.6 Selected Backend Technology

**Final choice: Go with Gin**

After further technical evaluation, **Go with Gin** was selected as the final backend technology over the initial Node.js + Express draft recommendation.

The system requires reliable, secure REST API endpoints for authentication, user profiles, achievements, document metadata, and analytics. Go + Gin provides compile-time type safety, predictable performance, simple explicit middleware for JWT authentication and CORS, and built-in unit testing (`go test`) without heavy framework overhead.

Password hashing (`bcrypt`), JWT token generation/validation, strict request validation, and parameterized SQL queries with PostgreSQL are implemented directly in modular Go packages.

## 5. Database Technology Comparison

The database will store student profiles, achievement records, categories, certificate metadata, and information required for analytics.

Three database management systems are considered: PostgreSQL, MySQL, and MongoDB.

### 5.1 PostgreSQL

PostgreSQL is an open-source relational database management system.

**Advantages:**
- Supports relational data structures.
- Provides transactions and integrity constraints.
- Supports SQL queries and aggregate operations.
- Suitable for data with defined relationships.
- Supports structured storage and reporting.

**Limitations:**
- Requires database schema design.
- Schema changes may require migrations.
- Developers need SQL knowledge.

### 5.2 MySQL

MySQL is a relational database management system commonly used in web applications.

**Advantages:**
- Supports SQL and relational data structures.
- Provides transaction support through appropriate storage engines.
- Supports indexing and aggregate queries.
- Integrates with common backend frameworks.

**Limitations:**
- Requires schema design and database administration.
- Some advanced functionality differs from PostgreSQL.
- Schema changes must be managed during development.

### 5.3 MongoDB

MongoDB is a document-oriented NoSQL database.

**Advantages:**
- Stores data as flexible documents.
- Supports nested data structures.
- Can accommodate changing document formats.
- Provides aggregation functionality.

**Limitations:**
- Relationships and data consistency require careful modeling.
- Repeated data may require additional synchronization.
- Some relational queries may need aggregation pipelines or multiple operations.

### 5.4 Database Comparison Table

| Criteria | PostgreSQL | MySQL | MongoDB |
|---|---|---|---|
| Database model | Relational | Relational | Document-oriented |
| Query language | SQL | SQL | MongoDB Query Language |
| Relationships | Foreign keys | Foreign keys | References or embedded documents |
| Schema flexibility | Structured | Structured | Flexible |
| Aggregate queries | Supported | Supported | Supported |
| Transactions | Supported | Supported | Supported |
| Suitability for structured achievements | High | High | Suitable with careful modeling |

### 5.5 Selected Database Technology

**Final choice: PostgreSQL**

PostgreSQL is confirmed as the primary relational database because the application manages strongly related entities.

For example, one student can have multiple achievements. Each achievement may belong to a category and contain supporting document metadata stored in MinIO.

A relational database allows these relationships to be represented cleanly using primary keys, unique constraints, and foreign keys.

PostgreSQL also supports aggregate SQL queries for calculating the total number of achievements, grouping them by category, and analyzing progress over time.

## 6. Supporting Infrastructure & Finalized Technology Stack

In addition to the frontend, backend, and primary relational database, the project confirms three infrastructure technologies required for production-ready caching, file storage, and reproducible environments:

- **Redis:** An in-memory data store used for caching frequent analytics queries, rate limiting authentication endpoints, and managing ephemeral session/token revocation state.
- **MinIO (S3-Compatible Object Storage):** Self-hosted S3-compatible storage dedicated to storing uploaded student certificates, PDFs, and supporting achievement evidence securely outside the relational database.
- **Docker & Docker Compose:** Containerization for running PostgreSQL, Redis, and MinIO consistently across all team members' machines and deployment environments.

Based on the comparison and technical evaluation, the following **final technology stack** is locked in for implementation:

| Component | Finalized Technology | Purpose |
|---|---|---|
| Frontend | React + TypeScript (Vite, Tailwind CSS, React Router) | User interface, auth flows, portfolio management, and analytics dashboards |
| Backend | Go (Gin) | REST API, JWT authentication, bcrypt hashing, business logic, and CORS |
| Primary Database | PostgreSQL | Relational storage of users, profiles, achievements, categories, and metadata |
| Cache / In-Memory Store | Redis | Analytics caching, rate limiting, and ephemeral session state |
| Object Storage | MinIO (S3-compatible) | Storage of uploaded certificates, PDFs, and supporting documents |
| Containerization | Docker & Docker Compose | Reproducible local development and service orchestration |
| API Communication | REST with JSON | Standardized HTTP communication between frontend and backend |
| Version Control | Git and GitHub | Collaboration, branching, and Pull Request reviews |
| Project Management | YouTrack | Task tracking and sprint planning |
| UI Prototyping | Figma | Interface mockups and user flows |

## 7. Relationship Between Technologies and Requirements

The finalized technologies directly support the functional and non-functional requirements identified in the Requirements Specification.

| Requirement | Finalized Technology | Implementation Approach |
|---|---|---|
| FR-01: Authentication | React + TypeScript, Go (Gin), PostgreSQL | Registration/Login UI, JWT middleware, bcrypt password hashing, `users` table |
| FR-02: Student Profile | React + TypeScript, Go (Gin), PostgreSQL | Profile forms, protected API endpoints, relational profile tables |
| FR-03: Achievement Management | React + TypeScript, Go (Gin), PostgreSQL | Achievement CRUD forms, validated REST endpoints, relational storage |
| FR-04: Document Upload | React + TypeScript, Go (Gin), MinIO (S3), PostgreSQL | Multipart upload flow, file validation, object storage in MinIO, metadata in PostgreSQL |
| FR-05: Achievement Analytics | React + TypeScript, Go (Gin), PostgreSQL, Redis | SQL aggregation queries, cached analytics summaries in Redis, interactive charts |
| FR-06: Achievement Filtering | React + TypeScript, Go (Gin), PostgreSQL | Filter UI and indexed parameterized SQL queries |
| NFR-01: Security | Go (Gin), PostgreSQL, Redis | JWT auth middleware, bcrypt hashing, CORS policy, input validation, rate limiting |
| NFR-02: Usability | React + TypeScript, Tailwind CSS | Responsive, accessible UI components and usability testing |
| NFR-03: Compatibility & Portability | React + TypeScript, Docker | Cross-browser frontend support and containerized infrastructure via Docker Compose |

## 8. Technology Selection Risks

The proposed technology stack also introduces technical risks.

| Risk | Possible Impact | Mitigation |
|---|---|---|
| Limited experience with selected technologies | Development delays | Review documentation and build small prototypes |
| Authentication vulnerabilities | Unauthorized access | Implement secure password handling and authorization tests |
| Incorrect database design | Data inconsistencies | Create and review an ER diagram |
| Unsafe file uploads | Security and storage problems | Validate file types, sizes, and access permissions |
| Inaccurate analytics | Incorrect progress reports | Compare calculated results with known test data |
| Integration difficulties | Frontend and backend communication errors | Define API contracts and test endpoints |

These risks will be reviewed during architecture design and implementation.

## 9. Technology Evaluation Plan

Before confirming the technology choices, the development team should perform basic technical evaluations.

### Frontend Evaluation

Create a small interface with a student profile form and achievement list.

Check whether the framework supports the required interactions and whether the team can maintain the component structure.

### Backend Evaluation

Implement sample API endpoints for creating and retrieving achievements.

Verify input validation, error handling, and communication with the frontend.

### Database Evaluation

Create a small dataset containing students, achievement categories, and achievement records.

Test basic queries for adding achievements, filtering by category, and calculating totals.

The results of these evaluations will be used to confirm or revise the proposed technology stack.

## 10. Conclusion

The comparison examined frontend frameworks, backend platforms, relational and non-relational databases, and supporting infrastructure services.

The finalized technology stack for the Student E-Portfolio System is:

- **Backend:** Go (Gin) with JWT authentication and bcrypt password hashing
- **Frontend:** React + TypeScript (Vite, Tailwind CSS, React Router)
- **Database:** PostgreSQL
- **Cache:** Redis
- **Object Storage:** MinIO (S3-compatible)
- **Containerization:** Docker & Docker Compose

This stack satisfies all MVP functional and non-functional requirements, establishes clean separation between API, UI, structured data, caching, and binary file storage, and has been validated with the initial authentication module (`DIP-14`).

## 11. References

The following sources provide technical documentation for the evaluated and finalized technologies.

1. Go Programming Language Documentation. https://go.dev/doc/
2. Gin Web Framework Documentation. https://gin-gonic.com/docs/
3. React Documentation. https://react.dev/
4. TypeScript Documentation. https://www.typescriptlang.org/docs/
5. Vite Documentation. https://vite.dev/
6. Tailwind CSS Documentation. https://tailwindcss.com/docs
7. Vue.js Documentation. https://vuejs.org/guide/introduction.html
8. Angular Documentation. https://angular.dev/
9. Express Documentation. https://expressjs.com/
10. Django Documentation. https://docs.djangoproject.com/
11. Spring Boot Documentation. https://docs.spring.io/spring-boot/
12. PostgreSQL Documentation. https://www.postgresql.org/docs/
13. MySQL Documentation. https://dev.mysql.com/doc/
14. MongoDB Documentation. https://www.mongodb.com/docs/
15. Redis Documentation. https://redis.io/docs/
16. MinIO Documentation. https://min.io/docs/minio/linux/index.html
17. Docker Documentation. https://docs.docker.com/
