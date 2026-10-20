# Existing Systems Comparison

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics  
**Team:** Murat Tamerlan and Dilnaz Kairkulova  
**Responsible team member:** Murat Tamerlan  
**Supervisor:** Kamila Tanyrbergenova  
**YouTrack task:** DIP-7 — Prepare Existing Systems Comparison  
**Last updated:** 21 October 2026  
**Type:** Desk-based comparison of documented product capabilities; no hands-on testing

## 1. Purpose

The proposed system will help university students record academic achievements, projects, certificates, evidence and optional reflections in a personal e-portfolio. It will also summarise the recorded achievements with descriptive analytics. These charts are not meant to prove an improvement in academic performance.

To inform the first prototype, we compare four existing portfolio products: Mahara, PebblePad, Digication (Kora) and Canvas ePortfolios (Legacy). The aim is to identify established features, differences in educational focus and limitations that matter for a small, student-controlled achievement portfolio.

The comparison answers three questions:

1. Which functions are documented across existing e-portfolio products?
2. How do the products support evidence, reflection, organisation, sharing, feedback and progress information?
3. Which requirements and boundaries should guide our first prototype?

## 2. Method and evaluation criteria

The comparison uses product manuals, help-centre articles and official provider announcements available in October 2026. It is not based on product trials, paid subscriptions, usability tests, price quotes, performance measurements or security audits. Available features may vary by institution, configuration and product version.

Ten criteria are applied to every system:

1. Portfolio creation and organisation
2. Uploading files and supporting evidence
3. Reflection and learning notes
4. Tags, skills and competency organisation
5. Privacy and sharing controls
6. Feedback and assessment
7. Student-facing progress and achievement analytics
8. Export and portability
9. Implementation context and product longevity
10. Documented onboarding and user guidance

Each cell of the comparison table uses one of three labels. "Documented" means the cited sources show the relevant functionality. "Partial" means a related capability exists but does not clearly match the proposed student achievement use case. "Not confirmed" means the reviewed sources do not establish the capability; it does not mean the product lacks it. The labels classify evidence and are not scores for performance or usability.

## 3. Systems selected

### 3.1 Mahara

Mahara is an open-source e-portfolio platform. Users organise artefacts, files, media, journal entries and reflections into pages and multi-page collections. The documentation describes tags, reuse of artefacts, feedback and configurable sharing for individuals, groups and public or secret-link viewers [M1–M4]. It is a useful example of flexible evidence organisation and learner-controlled publication. Mahara also documents an experimental SmartEvidence tool for mapping competency evidence [M6], but this is not a dashboard of independently entered certificate totals by category or month.

### 3.2 PebblePad

PebblePad combines learner portfolios and a private Asset Store with templates, reflective workbooks, competency tracking and assessment. Its progress-tracking tools serve guided activities and institutional assessment workflows [P1–P5]. They offer lessons about structured reflection and progress tracking, but workbook completion and educator-oriented reporting are not equivalent to descriptive charts of certificates entered by a student.

### 3.3 Digication (Kora)

Digication's current Kora guidance describes ePortfolio pages and sections with text, images, documents and other media, publication settings, and private, institution-only and public access [D1–D3]. The student and faculty guides describe reflection and an AI reflection assistant where it is enabled [D4]. Student work can receive feedback through course-assessment workflows [D5]. Digication also offers program-level assessment reporting and an AI-assisted report analysis tool for authorised program administrators [D6]. These reports analyse assessment outcomes, not necessarily a student's personal achievement categories or timeline. Module availability may depend on institutional setup. We could not verify a current whole-portfolio export workflow for Kora [D7].

### 3.4 Canvas ePortfolios (Legacy)

The legacy Canvas ePortfolio feature supports sections and pages, attachments or course work, and private or public sharing [C2–C4]. Instructure has announced that the legacy ePortfolio and the related Portfolium offerings will be retired on 30 December 2026 [C1]. The retirement applies to these products, not to the Canvas learning management system as a whole. Instructure also documents downloading an ePortfolio as a ZIP file, although the ZIP does not contain comments [C5].

## 4. Feature comparison

| Criterion | Mahara | PebblePad | Digication (Kora) | Canvas (Legacy) |
|:--|:--|:--|:--|:--|
| 1. Portfolio creation and organisation | Documented [M1] | Documented [P1] | Documented [D1] | Documented [C2] |
| 2. File uploads and evidence | Documented [M1] | Documented [P1] | Documented [D2] | Documented [C3] |
| 3. Reflection and learning notes | Documented [M1] | Documented [P1] | Documented [D4] | Partial [C2] |
| 4. Tags, skills and competencies | Documented [M1, M6] | Documented [P1] | Not confirmed [D1] | Not confirmed [C2] |
| 5. Privacy and sharing | Documented [M4] | Documented [P2] | Documented [D3] | Documented [C4] |
| 6. Feedback and assessment | Documented [M2] | Documented [P2] | Documented [D5] | Partial [C2] |
| 7. Personal achievement analytics | Partial [M6] | Partial [P3] | Partial [D6] | Not confirmed [C2] |
| 8. Export and portability | Documented [M5] | Documented [P5] | Not confirmed [D7] | Documented [C5] |
| 9. Context and longevity | Open-source platform [M3] | Institution-oriented platform [P1] | Institution-deployed; modules depend on setup [D1, D6] | Retiring 30 December 2026 [C1] |
| 10. Onboarding and guidance | Documented [M1] | Documented [P2] | Documented [D8] | Documented [C2] |

The reasons behind the less obvious entries:

- Reflection: Mahara includes journal entries, PebblePad provides structured reflective workbooks, and Digication documents reflection prompts and an optional AI assistant. The Canvas guides establish editable portfolio pages but no equivalent reflection workflow [M1, P1, D4, C2].
- Competencies: Mahara tags and the experimental SmartEvidence competency maps, and PebblePad's frameworks, are documented. Digication's organisation-wide portfolio categories are not the same as students tagging certificate-level skills, and that function was not confirmed [M1, M6, P1, D1].
- Analytics: Mahara SmartEvidence can visualise competency progress where enabled, PebblePad tracks workbooks and readiness, and Digication reports program assessment results to authorised users. None of these establishes the personal count-by-category and timeline dashboard proposed here [M6, P3, D6].
- Export: Mahara describes HTML and Leap2A export, PebblePad describes asset export, and Canvas allows a ZIP download without comments [M5, P5, C5]. The only Digication source on ZIP export is a 2018 note about an older version, which is not enough to assert the same workflow in Kora [D7].

Vendor documentation does not prove usability, cost-effectiveness, accessibility, data security or student outcomes. Those would need separate tests or audits.

## 5. Strengths and limitations

### Mahara

Strengths: reusable evidence, multi-page collections, tags, journals and detailed sharing rules. The open-source model also allows self-managed deployment [M1–M4, M6].

Limitations for this project: the broad portfolio model may offer more options than a small certificate-and-project workflow needs. Category-based totals of student-entered certificates were not established in the selected guides, although SmartEvidence visualises progress against competency frameworks [M6].

### PebblePad

Strengths: reflective learning, structured workbooks, competency frameworks, assessor feedback and documented progress tracking [P1–P4].

Limitations for this project: many of its distinguishing features support institution-led learning activities and assessment, so its indicators are not interchangeable with a personally maintained record of certificates and projects. We did not obtain a licence quote and make no pricing claim.

### Digication (Kora)

Strengths: multimedia portfolio creation, configurable publication permissions, reflection guidance and course-based feedback. Digication's own documentation gives stronger evidence for current Kora functions than older third-party descriptions [D1–D5].

Limitations for this project: the program reports cover assessed outcomes, not a student's own list of achievements [D6]. Individual skill tagging and a current whole-portfolio export were not confirmed. The optional AI reflection assistant is not comparable to the planned descriptive charts.

### Canvas ePortfolios (Legacy)

Strengths: straightforward sections and pages, reuse of course material, attachments, sharing controls and a documented ZIP export [C2–C5].

Limitations for this project: the close dependence on the LMS and the planned retirement on 30 December 2026 make it unsuitable as a long-term platform recommendation [C1]. Its simple workflow is still a useful baseline for comparison.

## 6. Implications for the proposed system

The comparison supports the candidate requirements below. They still need to be reconciled with the formal requirements specification (`docs/06_requirements.md`), real user interviews and supervisor feedback, and they are not implemented functionality.

- Structured achievement records: create, view, edit and delete a project, certificate or other achievement with a title, date and category. Early check: complete these tasks with sample data.
- Supporting evidence: attach a permitted file or a link with a short description. Early check: save and reopen an entry without losing its attachment.
- Organisation: filter records by category and, if the scope allows, by skill tags. Early check: find a specific certificate in a sample portfolio.
- Controlled sharing: new records are private by default, with explicit visibility settings. Early check: confirm who can see a new and a shared item. The Literature Review identifies privacy as a concern [S1, S11].
- Optional reflection: a short note on what the student learned from a project. Early check: save, edit and display the note. Reflection and goal-setting are discussed in [S4].
- Descriptive analytics: counts by achievement category and a timeline, derived only from stored records. Early check: reconcile chart totals with test data and ask a participant what the chart means.
- Clear metric boundaries: explain that an upload count does not measure skill, grade improvement or employability. Learning-analytics research cautions against overinterpreting activity indicators [S5, S8].
- Small first release: prioritise recording, searching, reviewing and sharing achievements over complex institutional assessment.

### Intended differentiation

The project does not claim to invent the e-portfolio or to be the only platform with analytics. Its proposed distinction is a narrow, student-managed workflow that combines evidence of achievements with easy-to-read descriptions of the records students choose to enter. Whether students prefer this approach to the alternatives is an empirical question for the stakeholder research.

### Literature Review cross-references

The labels [S1], [S4], [S5], [S8] and [S11] refer to the team's Literature Review (`docs/03_literature_review.md`), not to the vendor sources [M], [P], [D] and [C] in this document. The studies cited are:

- [S1] Zhang, P., & Tur, G. (2024). A systematic review of e-portfolio use during the pandemic: Inspiration for post-COVID-19 practices. *Open Praxis*. https://doi.org/10.55982/openpraxis.16.3.656
- [S4] Beckers, J., Dolmans, D., & Van Merriënboer, J. (2016). e-Portfolios enhancing students' self-directed learning: A systematic review of influencing factors. *Australasian Journal of Educational Technology*. https://doi.org/10.14742/ajet.2528
- [S5] Kaliisa, R., Jivet, I., & Prinsloo, P. (2023). A checklist to guide the planning, designing, implementation, and evaluation of learning analytics dashboards. *International Journal of Educational Technology in Higher Education*. https://doi.org/10.1186/s41239-023-00394-6
- [S8] Alhazbi, S., et al. (2024). Using learning analytics to measure self-regulated learning: A systematic review of empirical studies in higher education. *Journal of Computer Assisted Learning*. https://doi.org/10.1111/jcal.12982
- [S11] Hooshyar, D., et al. (2023). Learning analytics in supporting student agency: A systematic review. *Sustainability*. https://doi.org/10.3390/su151813662

## 7. Limitations of the comparison

- The findings rely on vendor guides and official announcements, not on independent hands-on benchmarking. A documented feature does not establish usability or effectiveness.
- Subscriptions, versions and administrator settings can change which modules are available. Digication's optional AI and program-assessment functions in particular are not necessarily available to every student.
- No speed, cost, accessibility, security, user-satisfaction or learning-outcome comparison was carried out.
- "Not confirmed" is not a confirmed lack of functionality.
- The Canvas retirement date reflects published plans as of October 2026 and the vendor may revise it.

Before finalising the design, the team should compare the proposed workflow with feedback from real students and, if possible, observe equivalent tasks in at least one existing platform.

## 8. Conclusion

Mahara illustrates flexible artefact management and sharing. PebblePad adds structured reflection and assessment. Digication Kora combines multimedia portfolios with reflection, feedback and program-level reports. Canvas ePortfolios (Legacy) is a basic LMS-linked example with a documented ZIP export but an announced retirement date. The first diploma prototype should focus on student control of achievement evidence, understandable organisation and simple descriptive analytics, not on an institutional assessment platform. The comparison informs the scope; it does not show that the proposed system is more usable or improves academic outcomes.

## References — product documentation and official support

### Mahara

- [M1] Mahara 25.04 Manual. *Portfolios*: https://manual.mahara.org/en/25.04/portfolio/pages.html
- [M2] Mahara. *About ePortfolios*: https://mahara.org/view/view.php?id=3
- [M3] Mahara. *About / open-source platform*: https://mahara.org/about.php
- [M4] Mahara 25.04 Manual. *Sharing portfolios*: https://manual.mahara.org/en/25.04/portfolio/share.html
- [M5] Mahara 25.04 Manual. *Glossary (Leap2A export)*: https://manual.mahara.org/en/25.04/misc/glossary.html
- [M6] Mahara 25.04 Manual. *SmartEvidence (experimental competency mapping)*: https://manual.mahara.org/en/25.04/portfolio/smartevidence.html

### PebblePad

- [P1] PebblePad. *Platform overview*: https://pebblepad.com/platform/
- [P2] PebblePad Help Hub. *PebblePad for learners*: https://helphub.pebblepad.com/support/solutions/articles/101000539578
- [P3] PebblePad. *Progress Tracking & Insight Dashboards*: https://pebblepad.com/platform/progress-tracking/
- [P4] PebblePad Help Hub. *Mark & track progress*: https://helphub.pebblepad.com/support/solutions/articles/101000539749
- [P5] PebblePad Help Hub. *Export an Asset*: https://helphub.pebblepad.com/support/solutions/articles/101000539698

### Digication (official documentation for current Kora unless stated)

- [D1] Digication Help Desk. *Student overview of Digication Kora*: https://support.digication.com/hc/en-us/articles/11507196143003-Student-overview-of-Digication-Kora
- [D2] Digication Help Desk. *Upload files to your Work*: https://support.digication.com/hc/en-us/articles/11154151098139-Upload-files-to-your-Work
- [D3] Digication Help Desk. *Share and publish your Work*: https://support.digication.com/hc/en-us/articles/11155625634971-Share-and-publish-your-Work
- [D4] Digication Help Desk. *Why use Digication: Students*: https://support.digication.com/hc/en-us/articles/51550008677019-Why-use-Digication-Students
- [D5] Digication Help Desk. *Assess and provide feedback on peer submissions*: https://support.digication.com/hc/en-us/articles/11156443502619-Assess-and-provide-feedback-on-peer-submissions
- [D6] Digication Help Desk. *View and manage Program Reports*: https://support.digication.com/hc/en-us/articles/42351906636827-View-and-manage-Program-Reports
- [D7] Digication Help Desk. *System-wide Upgrade Reminder and New Digication Development Update* (2018; historical ZIP export, not confirmation of current Kora exports): https://support.digication.com/hc/en-us/articles/360014642132-System-wide-Upgrade-Reminder-and-New-Digication-Development-Update-8-24-18
- [D8] Digication Help Desk. *Student Guide*: https://support.digication.com/hc/en-us/categories/9858828640667-Student-Guide

### Canvas ePortfolios (Legacy) — Instructure

- [C1] Instructure Community. *An updated timeline for Portfolium and ePortfolio: retirement extended to December 30, 2026*: https://community.instructure.com/en/discussion/666184/an-updated-timeline-for-portfolium-and-eportfolio-retirement-extended-to-december-30-2026
- [C2] Instructure Community. *How do I use the ePortfolio Getting Started Wizard?*: https://community.instructure.com/en/kb/articles/662824-how-do-i-use-the-eportfolio-getting-started-wizard
- [C3] Instructure Community. *How do I upload a file or image to my ePortfolio page?*: https://community.instructure.com/en/kb/articles/662834-how-do-i-upload-a-file-or-image-to-my-eportfolio-page
- [C4] Instructure Community. *How can I share a private ePortfolio?*: https://community.instructure.com/en/kb/articles/662837-how-can-i-share-a-private-eportfolio
- [C5] Instructure Community. *How do I download the contents of my ePortfolio?*: https://community.instructure.com/en/kb/articles/662836-how-do-i-download-the-contents-of-my-eportfolio
