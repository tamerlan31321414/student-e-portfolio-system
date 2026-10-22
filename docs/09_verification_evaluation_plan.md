# Verification and Evaluation Plan

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics

**Prepared by:** Murat Tamerlan

## 1. Purpose

The purpose of this plan is to describe how the Student E-Portfolio System will be tested and evaluated.

The evaluation will focus on system functionality, usability, privacy, and the accuracy of achievement analytics.

## 2. Verification Methods

The following testing methods are planned:

- **Functional Testing:** Check whether the main features work according to the requirements.
- **Integration Testing:** Verify communication between the frontend, backend, and database.
- **Usability Testing:** Evaluate how easily students can complete common tasks.
- **Security Testing:** Check authentication, access permissions, and portfolio privacy.
- **Data Validation:** Verify that achievement records and analytics are accurate.

## 3. Functional Test Cases

| ID | Feature | Test Scenario | Expected Result |
|---|---|---|---|
| TC-01 | Registration | Register with valid information | Account is created |
| TC-02 | Login | Sign in with valid credentials | User accesses the dashboard |
| TC-03 | Achievement Management | Add a new achievement | Achievement appears in the portfolio |
| TC-04 | File Upload | Upload valid supporting evidence | File is associated with the achievement |
| TC-05 | Analytics | Add achievements in different categories | Dashboard displays correct totals |
| TC-06 | Privacy | Attempt to access a private portfolio without permission | Access is denied |
| TC-07 | Profile Management | Update profile information | Changes are saved correctly |
| TC-08 | Validation | Submit incomplete achievement information | An appropriate validation message appears |

These test cases describe expected functionality. They have not yet been executed against a completed application.

## 4. Usability Evaluation

The usability evaluation will involve approximately five student participants.

Participants will be asked to complete these tasks:

1. Find the registration page.
2. Navigate from the dashboard to My Portfolio.
3. Open the Add Achievement form.
4. Find achievement analytics.
5. Locate privacy-related information.

The following metrics will be recorded:

- Task completion rate
- Time required to complete each task
- Number of navigation errors
- Participant feedback about interface clarity

## 5. Evaluation Criteria

The proposed usability target is at least 80% successful task completion.

The evaluation will also identify confusing interface elements and opportunities for improvement.

Results will be compared with the planned targets. The final report will distinguish between prototype usability testing and functional testing of the implemented system.

## 6. Baseline Comparison

The proposed baseline is the student's existing method of storing achievements across folders, documents, and separate online platforms.

Where practical, participants will complete comparable organization and retrieval tasks using both approaches.

Task completion time, success rate, and perceived ease of use will be compared.

## 7. Tools

- Figma — Interactive prototype evaluation
- GitHub — Version control and issue tracking evidence
- YouTrack — Task management
- Browser Developer Tools — Web application inspection during implementation
- Manual Test Checklist — Functional verification

## 8. Expected Outcome

The evaluation is intended to identify usability problems, verify core functionality, and assess whether the system helps students organize and review their achievements.

Any identified problems will be documented and prioritized for future improvements.

## 9. Current Status

The project is in the design and planning stage. A Figma prototype is available, but the complete application has not yet been implemented.

Therefore, this document presents planned verification activities and evaluation criteria, not completed test results.
