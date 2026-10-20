# Technology Comparison

**Diploma Project:** Web-Based Student E-Portfolio System with Achievement Analytics

**Team Members:** Murat Tamerlan, Dilnaz Kairkulova

**Supervisor:** Kamila Tanyrbergenova

**Date:** October 20, 2026

**Status:** Draft — Technology Selection

## 1. Introduction

The proposed project is a web-based system designed to help university students manage their academic and extracurricular achievements.

Students will be able to create digital portfolios, upload certificates, organize achievements into categories, and view their progress through an analytics dashboard.

Selecting suitable technologies is important for developing the system. The technologies should support the project's functional requirements, provide appropriate security features, and allow future improvements.

This document compares three main technology categories:

1. Frontend development frameworks.
2. Backend development technologies.
3. Database management systems.

Three alternatives are considered for each category.

The selected technologies are preliminary recommendations and may be revised after further technical evaluation.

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

**Proposed choice: React**

React is recommended for the initial development of the Student E-Portfolio System.

The interface can be divided into reusable components such as Student Profile, Achievement List, Achievement Form, and Analytics Dashboard.

React also allows the application to communicate with a backend API and display information retrieved from the database.

The final decision should consider the team's experience with React and alternative frameworks.

## 4. Backend Technology Comparison

The backend will process user requests, manage achievements, validate data, control access to records, and provide information for the analytics dashboard.

Three alternatives are considered: Node.js with Express, Django, and Spring Boot.

### 4.1 Node.js with Express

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

### 4.2 Django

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

### 4.3 Spring Boot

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

### 4.4 Backend Comparison Table

| Criteria | Node.js + Express | Django | Spring Boot |
|---|---|---|---|
| Programming language | JavaScript | Python | Java |
| REST API development | Supported | Supported | Supported |
| Built-in authentication | Additional implementation | Available | Through Spring Security |
| Database integration | Supported | ORM available | Supported |
| Architecture | Flexible | Structured | Structured |
| Initial setup | Relatively lightweight | Framework setup | Framework setup |

### 4.5 Selected Backend Technology

**Proposed choice: Node.js with Express**

Node.js with Express is recommended for the initial backend implementation.

The system requires API endpoints for user profiles, achievements, document metadata, and analytics.

Express allows the backend to implement these endpoints and communicate with the selected database.

Using JavaScript for both frontend and backend can reduce the number of programming languages used in the project.

Security measures, including password hashing, input validation, authorization, and secure file processing, must be implemented and tested separately.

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

**Proposed choice: PostgreSQL**

PostgreSQL is recommended because the planned application contains related entities.

For example, one student can have multiple achievements. Each achievement may belong to a category and contain supporting document information.

A relational database allows these relationships to be represented using primary keys and foreign keys.

PostgreSQL also supports aggregate queries for calculating the total number of achievements, grouping them by category, and analyzing changes over time.

MySQL is a reasonable alternative. MongoDB may also be considered if the project later requires more flexible document structures.

## 6. Proposed Technology Stack

Based on the comparison, the following technology stack is proposed.

| Component | Proposed Technology | Purpose |
|---|---|---|
| Frontend | React | User interface and dashboards |
| Backend | Node.js + Express | API and application logic |
| Database | PostgreSQL | Storage of student and achievement records |
| API Communication | REST with JSON | Communication between frontend and backend |
| Version Control | Git and GitHub | Collaboration and source code management |
| Project Management | YouTrack | Task tracking and project planning |
| UI Prototyping | Figma | Interface mockups and user flows |

These technologies represent the proposed architecture. Implementation and testing have not yet been completed.

## 7. Relationship Between Technologies and Requirements

The proposed technologies should support the functional requirements identified in the Requirements Specification.

| Requirement | Proposed Technology | Implementation Approach |
|---|---|---|
| FR-01: Authentication | React, Express, PostgreSQL | Login interface, backend authentication, user records |
| FR-02: Student Profile | React, Express, PostgreSQL | Profile forms, API endpoints, profile database tables |
| FR-03: Achievement Management | React, Express, PostgreSQL | Achievement forms and CRUD operations |
| FR-04: Document Upload | React, Express | File upload interface and secure backend processing |
| FR-05: Achievement Analytics | React, Express, PostgreSQL | Aggregation queries, API responses, charts |
| FR-06: Achievement Filtering | React, Express, PostgreSQL | Filtering interface and database queries |
| NFR-01: Security | Express, PostgreSQL | Authentication, authorization, input validation |
| NFR-02: Usability | React | Clear interface structure and usability testing |
| NFR-03: Compatibility | React | Browser compatibility testing |

Document file storage has not yet been selected. The application may use local storage during development or an external object-storage service, depending on deployment and security requirements.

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

The comparison examined three frontend technologies, three backend alternatives, and three database systems.

React, Node.js with Express, and PostgreSQL are proposed for the initial implementation of the Student E-Portfolio System.

React supports the planned component-based user interface. Express can provide the API needed for achievement management and analytics. PostgreSQL provides relational data storage and aggregate queries suitable for the proposed data model.

These selections are based on the current project requirements. They should be confirmed after technical evaluation and discussion with the diploma supervisor.

## 11. References

The following sources provide technical documentation for the evaluated technologies.

1. React Documentation. https://react.dev/
2. Vue.js Documentation. https://vuejs.org/guide/introduction.html
3. Angular Documentation. https://angular.dev/
4. Express Documentation. https://expressjs.com/
5. Django Documentation. https://docs.djangoproject.com/
6. Django Authentication Documentation. https://docs.djangoproject.com/en/stable/topics/auth/
7. Spring Boot Documentation. https://docs.spring.io/spring-boot/
8. PostgreSQL Documentation. https://www.postgresql.org/docs/
9. MySQL Documentation. https://dev.mysql.com/doc/
10. MongoDB Documentation. https://www.mongodb.com/docs/
11. Node.js Documentation. https://nodejs.org/en/learn
