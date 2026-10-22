# Project Management and Risk Analysis

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics  
**Team:** Murat Tamerlan and Dilnaz Kairkulova  
**Supervisor:** Kamila Tanyrbergenova  
**Responsible for this document:** Murat Tamerlan  
**Prepared for:** First pre-defense, 23 October 2026 (assignment deadline: 24 October 2026)  
**Project repository:** https://github.com/tamerlan31321414/student-e-portfolio-system  
**Task tracking:** https://student-eportfolio-aitu.youtrack.cloud

## 1. Project management approach

The team works task by task. YouTrack is used to assign and prioritise tasks. GitHub stores the project documents, the editable architecture diagrams, the prototype link, the commit history and the pull requests. Each member contributes from their own GitHub account, prepares changes in a separate branch, and has them reviewed by the other member before merging into `main`.

The first pre-defense covers problem analysis, evidence gathering, comparison of alternatives, requirements, architecture, UX design and planning. A working application is not a deliverable of this stage.

### Initial project scope

The planned minimum viable product (MVP) includes student profiles, achievement records, supporting documents or evidence, privacy and visibility controls, and descriptive achievement analytics. GitHub API import and Explore Public Portfolios are possible future enhancements and are not part of the initial implementation commitment.

## 2. Roles and responsibilities

- Murat Tamerlan: project proposal, requirements, existing-system and technology comparisons, architecture diagrams, verification and evaluation plan, project management and risks, repository coordination. Outputs: documents under `docs/`, architecture files under `docs/diagrams/`, reviewed GitHub changes.
- Dilnaz Kairkulova: literature review, UX/UI design, stakeholder interviews and evidence of relevance, usability feedback. Outputs: literature review, Figma prototype, `ux/README.md`, interview evidence once completed.
- Kamila Tanyrbergenova: academic supervision and feedback on major decisions and deliverables. Outputs: supervisor comments and the team's documented responses, once received.

Both students review each other's contributions and prepare the pre-defense demonstration. Being responsible for a task does not mean its acceptance criteria are already met.

## 3. Work packages and progress

| Work package | Owner | Status | Evidence / next action |
|---|---|---|---|
| Project proposal | Murat | Prepared | `docs/01_project_proposal.md` |
| Literature review | Dilnaz | Prepared | `docs/03_literature_review.md` |
| Existing-system comparison | Murat | Prepared | `docs/04_existing_systems_comparison.md`; YouTrack DIP-7; pull request to be linked in the task |
| Technology comparison | Murat | Prepared | `docs/05_technology_comparison.md` |
| Requirements specification | Murat | Initial version prepared | `docs/06_requirements.md`; update as findings emerge |
| Architecture diagrams | Murat | Three draft files prepared | `docs/diagrams/01_system_context.md`, `02_use_case.md`, `03_component_diagram.md`; GitHub PR #9 |
| Figma UX/UI prototype | Dilnaz | Main prototype documented and merged | `ux/README.md`; GitHub PR #8; YouTrack DIP-8 |
| Registration and privacy refinements | Dilnaz | Designed in Figma; repository documentation to be checked | Make sure the latest changes are documented and reviewed |
| Verification and evaluation plan | Murat | Plan prepared; no testing yet | `docs/09_verification_evaluation_plan.md` |
| Evidence of relevance / user interviews | Dilnaz | Outstanding | Hold and document 3–5 real discussions, or follow the alternative approved by the supervisor |
| Project management and risks | Murat | Prepared, awaiting review | Add this file through a reviewed pull request |
| Supervisor feedback | Team | Not yet in the project evidence | Record actual comments, dates, decisions and follow-up changes |

Statuses reflect the evidence available at the time of writing and will be updated if the repository, the interviews or the supervisor's review change them.

## 4. Milestones and dependencies

| Milestone | Timing | Exit condition |
|---|---|---|
| M1: First pre-defense | Target: 23 October 2026 (assignment deadline: 24 October 2026) | Core documents, three editable architecture diagrams, prototype link, verification plan, risk register and traceable Git history available for review |
| M2: Implementation | Proposed: November–December 2026 | Selected technology stack, working authentication, achievement management, storage and access controls |
| M3: Validation and refinement | Proposed: after M2, before the final submission | Functional checks, user task evaluation, recorded findings and improvements |
| M4: Final submission | To be confirmed against the university diploma schedule | Documented and tested deliverables, updated repository and final evidence |

The proposed periods for M2 and M3 are the team's planning estimates and will be confirmed with the supervisor.

Key dependencies:

- Stakeholder discussions may refine requirements and UX priorities.
- Technology decisions affect how the components are implemented.
- Authentication and authorisation come before secure achievement storage and private sharing.
- Working features are needed before implementation-level testing.
- Supervisor feedback is incorporated only after it has actually been received.

## 5. Risk register

Probability and impact are qualitative planning estimates, not measured probabilities.

| ID | Risk | Probability | Impact | Mitigation / response | Owner | Status |
|---|---|---|---|---|---|---|
| R1 | User interviews are not completed before the first pre-defense | High | High | Prioritise 3–5 real discussions, record dates and anonymised findings, and state clearly which evidence is missing | Dilnaz | Open |
| R2 | Scope grows beyond the MVP (for example full GitHub integration or public rankings) | Medium | High | Keep optional features in a backlog of future enhancements and protect the core portfolio and analytics scope | Both | Monitoring |
| R3 | Personal data or uploaded evidence is exposed | Medium | High | Plan private-by-default visibility, authorisation checks and secure upload handling; keep secrets out of Git | Murat | Monitoring |
| R4 | Descriptive analytics are mistaken for grades, ability or employability | Medium | Medium | Label charts as summaries of recorded achievements only and check with users how they interpret them | Both | Monitoring |
| R5 | Limited time delays delivery or review | High | High | Prioritise the required first-stage documents; keep tasks small, visible in YouTrack and linked to GitHub evidence | Murat | Open |
| R6 | Documentation, Figma and requirements become inconsistent | Medium | Medium | Review changes against the requirements and update related files whenever a UX decision changes | Both | Monitoring |
| R7 | Private repository or prototype permissions prevent the committee from reviewing the work | Medium | High | Check access to GitHub, Figma and YouTrack before presenting, and give the supervisor and committee the approved access | Murat | Open |
| R8 | Diagram preview or tooling fails during the demonstration | Medium | Medium | Keep the editable diagram sources, plus readable exports or offline copies for the presentation | Murat | Monitoring |
| R9 | Supervisor feedback arrives late and forces changes close to a deadline | Medium | Medium | Ask for feedback on major deliverables early, record it in the repository and plan time for revisions | Both | Monitoring |

## 6. Tracking, review and change control

1. Create a YouTrack issue for each meaningful task, with the responsible student, expected outcome, acceptance criteria and deadline.
2. Develop changes on a separate Git branch and include the issue ID in the branch name and the commit or pull request description.
3. Open a pull request that explains the changes, references the issue and says how the work was checked.
4. The other team member reviews the pull request before it is merged into `main`.
5. Link the merged pull request in the YouTrack issue and mark the issue Done only when its acceptance criteria are met.
6. Record important supervisor feedback and the resulting changes without inventing approvals or review results.

Traceability examples:

- DIP-8, Design UX/UI Prototype in Figma: Dilnaz contributed the documentation, and [PR #8](https://github.com/tamerlan31321414/student-e-portfolio-system/pull/8) was reviewed and merged.
- Architecture diagrams: three editable Markdown/Mermaid files are under `docs/diagrams/`, and [PR #9](https://github.com/tamerlan31321414/student-e-portfolio-system/pull/9) was merged.
- DIP-7, Existing Systems Comparison: the document is `docs/04_existing_systems_comparison.md`, and its pull request is to be linked in the YouTrack task.

A Git tag named `pre-defense-1` will mark the exact repository revision submitted for the first pre-defense, after the intended materials have been merged and checked.

## 7. Immediate actions

| Action | Owner | When |
|---|---|---|
| Set the responsible student on every YouTrack task, including DIP-7, and link each merged pull request in its task | Murat, Dilnaz | Before the pre-defense |
| Hold and document the outstanding stakeholder interviews, or report accurately that they are not done | Dilnaz | Before the pre-defense |
| Confirm that the latest registration and Privacy Policy refinements appear in the repository documentation | Dilnaz | Before the pre-defense |
| Update the root `README.md` with the Figma and YouTrack links, the status of the technologies and the current project stage | Murat | Before the pre-defense |
| Check that the supervisor and committee can open the private repository, the Figma prototype and YouTrack | Murat | Before the pre-defense |
| Merge this document through a reviewed pull request and create the `pre-defense-1` tag for the submitted revision | Murat, reviewed by Dilnaz | Before the pre-defense |
| Obtain real supervisor feedback and record it in the repository | Team | As soon as it is received |

## 8. Submission summary for pre-defense-1

- Repository: https://github.com/tamerlan31321414/student-e-portfolio-system
- Tag: `pre-defense-1` (to be created on the submitted revision)
- Completed: project proposal, literature review, existing-system and technology comparisons, initial requirements, three architecture diagrams, Figma prototype documentation, verification and evaluation plan, this document.
- Outstanding: stakeholder interviews, supervisor feedback record, final check of repository access, `README.md` update.

## 9. Current limitations

The Figma prototype shows the intended user flows but does not implement authentication, persistent achievement storage, file uploads or live analytics. The verification plan looks ahead: no test results exist yet and none will be reported before the tests are run. Public portfolio discovery, external integrations and automated verification of evidence are possible future features, not current deliverables.
