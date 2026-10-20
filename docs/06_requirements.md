
# Requirements Specification

## Project Title
Web-Based Student E-Portfolio System with Achievement Analytics

## 1. Introduction
The proposed system will allow university students to create digital portfolios, manage academic and extracurricular achievements, and view achievement statistics.

This document describes the initial functional and non-functional requirements.

Status: Draft — pending supervisor and user validation.

## 2. Functional Requirements

### FR-01: User Authentication
Priority: High

Users should be able to register and log in.

Acceptance Criteria:
- Users can create an account with valid information.
- Registered users can log in.
- Invalid login credentials are rejected.

### FR-02: Student Profile Management
Priority: High

Students should be able to manage their personal profiles.

Acceptance Criteria:
- Students can view their profiles.
- Students can update permitted profile information.
- Changes are saved and displayed correctly.

### FR-03: Achievement Management
Priority: High

Students should be able to add, edit, and delete achievements.

Acceptance Criteria:
- Students can create an achievement record.
- Each achievement has a title and category.
- Students can edit or delete their own records.

### FR-04: Document Upload
Priority: High

Students should be able to attach supporting documents to achievements.

Acceptance Criteria:
- Users can upload supported document formats.
- Uploaded files are linked to achievement records.
- Invalid file formats are rejected.

### FR-05: Achievement Analytics
Priority: High

The system should provide an analytics dashboard.

Acceptance Criteria:
- The dashboard displays the total number of achievements.
- Achievements can be grouped by category.
- Charts reflect stored achievement records.

### FR-06: Achievement Filtering
Priority: Medium

Students should be able to filter their achievements.

Acceptance Criteria:
- Achievements can be filtered by category.
- Filter results match the selected criteria.

## 3. Non-Functional Requirements

### NFR-01: Security
Priority: High

- Passwords must not be stored in plain text.
- Users must not access private records belonging to other students without authorization.

### NFR-02: Usability
Priority: High

- Main features should be accessible through clear navigation.
- User tasks should be evaluated through usability testing.

### NFR-03: Compatibility
Priority: Medium

- The application should work in current desktop versions of Chrome and Edge.

## 4. Requirement Validation

The requirements will be reviewed with potential users and the diploma supervisor.

Feedback will be used to confirm priorities, refine acceptance criteria, and update the project scope.

## 5. Current Status

Initial requirements have been proposed.

User validation, technical design, implementation, and testing are not yet completed.
