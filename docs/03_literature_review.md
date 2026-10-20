# Literature Review

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics  
**Team:** Murat Tamerlan and Dilnaz Kairkulova  
**Responsible team member:** Dilnaz Kairkulova  
**Supervisor:** Kamila Tanyrbergenova  
**Date:** 20 October 2026

## 1. Purpose and research questions

A student e-portfolio stores structured evidence of learning and achievement: projects, certificates, skills and reflections. Our system adds an achievement analytics view on top of it. These are two different things. Showing a student's stored records in charts is not the same as showing that their academic performance has improved, so the review treats them separately.

The review answers three questions:

- RQ1. Which functions of electronic portfolios help university students record, reflect on and present their achievements?
- RQ2. What makes a student-facing analytics dashboard useful and easy to interpret rather than merely decorative?
- RQ3. Which usability, privacy, evidence and implementation limitations should shape an initial prototype?

The aim is to derive design implications for the diploma project. The review does not claim that the system has been built or evaluated.

## 2. Search and selection approach

This is a targeted narrative review, not a PRISMA-style systematic review. Sources were selected from journal and publisher pages and DOI records, covering e-portfolios in higher education, self-directed learning, learning analytics dashboards, student agency, adoption and privacy. Only peer-reviewed journal articles were kept, and each had to be relevant to at least one of the research questions.

The final set contains 12 journal articles: ten systematic or scoping reviews, one empirical study of student perceptions, and one review-based checklist for dashboard design. They were published between 2016 and 2024, and nine of the twelve are from 2021 or later. The three older works (S4, S7, S12) are kept because they set out design principles that later papers still build on. Source descriptions rest on publisher abstracts and, where accessible, the full text. The set is not exhaustive.

The sources fall into two streams: (i) e-portfolios and evidence of achievement, and (ii) learning analytics, interpretation and trustworthy dashboards.

## 3. Critical comparison of the selected literature

| ID | Authors / year | Focus and method | Main findings | Limitations | Implication for this project |
| --- | --- | --- | --- | --- | --- |
| S1 | Zhang & Tur (2024) | Systematic review of 12 empirical papers on e-portfolios during the pandemic | E-portfolios supported evidence collection and reflection; they also raised issues of guidance, privacy and plagiarism | Pandemic-era practice may not carry over to routine campus use | Provide clear instructions, owner-controlled visibility and careful handling of evidence |
| S2 | Gutiérrez-Santiuste et al. (2022) | Quantitative pre/post study of students' perceptions of professional e-portfolios | Students saw the portfolio as more useful for professional planning after building one | Perceptions from one context do not show real employment outcomes | Support showcasing of projects and certificates; measure perceived usefulness separately from real outcomes |
| S3 | Hamilton et al. (2023) | Scoping review of e-portfolios in health and social care education (9 studies in the final synthesis) | E-portfolios can bring together evidence of competence and encourage deeper, self-directed learning | Findings are specific to health professions; small final set | Let students link achievements to demonstrated skills; do not assume an effect on employability |
| S4 | Beckers, Dolmans & Van Merriënboer (2016) | Systematic review of 17 studies on self-directed learning with e-portfolios | Coaching, integration into routines, scaffolding, goal-setting and self-evaluation support effective use | Results depend on educational context and support, not on the software alone | Offer optional goals, reflection prompts and a simple routine for updating the portfolio |
| S5 | Kaliisa, Jivet & Prinsloo (2023) | Review-based checklist for planning, designing, implementing and evaluating learning analytics dashboards | Many dashboards raise awareness but give little actionable insight; privacy and rigorous evaluation are often neglected | Mostly teacher-facing dashboards, so not every conclusion transfers to students | Attach a clear interpretation to every student chart; consider privacy from the start |
| S6 | Paulsen & Lindsay (2024) | Systematic review of 39 studies of student-facing dashboards | Dashboards increasingly use pedagogical frameworks and several data sources | Many prototypes and very varied designs, so claims about effectiveness are limited | Use understandable trends and meaningful categories instead of unsupported predictive scores |
| S7 | Matcha et al. (2020) | Systematic review of dashboard studies from a self-regulated learning perspective | Dashboards often lacked a link to learning theory and gave little useful feedback for self-regulation | Includes older studies and diverse designs | Add explanations, reflection and next-step prompts, not charts alone |
| S8 | Alhazbi et al. (2024) | Systematic review of 25 studies that measure self-regulated learning through trace data | Most indicators concern time management and participation, and their interpretation is not always theoretically validated | Online trace metrics are not direct measures of competence | Do not treat the number of uploaded certificates or logins as achievement quality |
| S9 | Márquez et al. (2024) | Systematic review of learning analytics adoption in higher education | Adoption depends on stakeholder, organisational, technical, pedagogical and ethical factors | Institutional deployment is very different from a two-person prototype | Keep the scope small; record access, ownership and possible institutional integration as future work |
| S10 | Drugova et al. (2024) | Systematic review of 49 empirical papers on analytics-driven changes in learning design | Evidence of measured improvement is limited; many systems stay at pilot or prototype stage | Concerns teaching design, not e-portfolio achievements | Evaluate the prototype on defined tasks; make no claims of improved achievement without measurement |
| S11 | Hooshyar et al. (2023) | Systematic review of 15 papers on learning analytics and student agency | Customisation, decision support, transparency, privacy and co-design come up repeatedly | Small and conceptually specific set of studies | Give students control over what they show; collect real user feedback on the dashboard |
| S12 | Ifenthaler & Yau (2020) | Systematic review of 46 key empirical papers on analytics and study success | Analytics can support students, but rigorous large-scale evidence of effectiveness is still limited | Mostly institutional learning traces and retention | Treat project analytics as descriptive; validate with usability tests, not assumed outcome gains |

## 4. Synthesis and critical discussion

### 4.1 Portfolios as evidence and reflection

The e-portfolio literature suggests that a file upload feature on its own is an incomplete design. Beckers et al. [S4] stress goal-setting, ongoing guidance and self-evaluation. Zhang and Tur [S1] point to reflection and feedback alongside evidence collection. Hamilton et al. [S3] show why students may need to link artefacts to competencies, and Gutiérrez-Santiuste et al. [S2] look at the professional planning benefits students perceive.

For our system this means an achievement record needs more than a title. The draft schema contains the achievement type, title, date, short description, supporting file or link, skill tags and an optional reflection. These are design decisions informed by the literature, not features confirmed by user interviews.

There is also a difference between an achievement a student claims and one verified by a university or an external organisation. Until the system has a real verification process, the interface should not suggest that uploaded certificates are authenticated.

### 4.2 Analytics should explain, not just display

Paulsen and Lindsay [S6] and Matcha et al. [S7] argue that dashboards should be grounded in educational purposes, and Kaliisa et al. [S5] find that awareness alone often leads to little actionable insight. A chart of certificates per month shows how much a student uploaded, but not how deeply they learned. Alhazbi et al. [S8] add that behavioural indicators often lack theoretical validation.

A realistic first version of the dashboard would show counts by achievement category, a timeline and the skills tagged by the student, each with a short plain-language explanation. It should not rank students, infer ability or predict grades. It should also separate missing data from poor performance, since an empty dashboard may only mean the student has not entered anything yet.

### 4.3 Privacy and control over publication

A portfolio can hold names, photos, grades, project work and certificate numbers. Zhang and Tur [S1] and Hooshyar et al. [S11] raise questions of privacy, data ownership and transparency, and Kaliisa et al. [S5] note that privacy is often underrepresented in dashboard research. For the prototype this supports private-by-default profiles, explicit publication controls, restricted editing rights and the ability to delete an uploaded item.

If a student shares a public portfolio link, the interface should say exactly what becomes visible. Account security and safe file handling belong in the requirements and the verification plan. Access for employers or supervisors stays a proposed feature until the team has validated it with users and agreed the scope.

### 4.4 A prototype is not evidence of impact

Ifenthaler and Yau [S12] find little large-scale evidence linking analytics to study success, and Drugova et al. [S10] report that many analytics systems never got beyond development or pilot stages without measured improvements. Márquez et al. [S9] add that adoption takes more than a working technical system.

For this reason the diploma project will first assess task-level usefulness and usability: can a student add a record, attach evidence, find an achievement, understand a chart and change a visibility setting? Better grades, employability, motivation or institutional efficiency cannot be presented as benefits without proper studies.

### 4.5 Gap addressed by the project

The reviewed papers cover e-portfolios and learning analytics, but their questions and data sources usually differ. E-portfolio research focuses on evidence, reflection and presentation, while many analytics papers look at course activity, learning-management-system data or interventions. The project explores a narrow point where the two meet: a student-controlled evidence portfolio with transparent, descriptive summaries of the achievements the student has recorded.

This is a positioning statement, not proof that no existing product offers similar features. That question is handled in the existing system comparison, and the real needs of users are covered by the evidence of relevance (stakeholder interviews).

## 5. Requirements and evaluation implications

The review leads to the following proposed requirements, each with the sources that support it and a way to check it early:

- Add and edit achievement records with supporting evidence [S1, S3, S4]. Check: time and success rate for adding and editing a sample achievement.
- Classify records by type, date and skill tags [S2, S3, S6]. Check: can participants find an achievement using categories and search?
- Show a simple timeline and category summary [S6, S7, S8]. Check: ask users to interpret a sample chart and note misunderstandings.
- Optional reflections and goal-setting [S1, S4, S11]. Check: do participants understand the prompts and find them relevant?
- Explain metrics and their limits [S5, S7, S8]. Check: can users tell the difference between uploads and actual performance?
- Private-by-default records and controlled sharing [S1, S5, S11]. Check: a visibility-setting task and a review of the privacy wording.
- Collect stakeholder feedback before finalising the prototype [S9, S11]. Check: documented interviews and the revisions that followed.
## 6. Limitations of this review

This is a targeted review without a replicable database search and screening process. It relies heavily on existing reviews, which may overlap in the primary studies they cover. Several sources deal with learning analytics in general rather than with achievement portfolios, and others focus on teachers, health-profession students or institutional adoption, so their conclusions inform the design only with caution. The summaries are based on abstracts and, where accessible, full texts, so individual studies may be more nuanced than presented here.

## 7. Conclusion

The literature supports building the e-portfolio as a structured, reflective collection of student work and the analytics as interpretable feedback, not as an automatic measure of personal success. For the first stage of the diploma, the best-supported scope is a secure portfolio with structured achievements, a simple descriptive dashboard and usability evaluation with real participants. Predictive scores, automated verification and claims of academic or career improvement are out of scope and remain future research.

## References

[S1] Zhang, P., & Tur, G. (2024). A systematic review of e-portfolio use during the pandemic: Inspiration for post-COVID-19 practices. Open Praxis, 16(3), 429–444. https://doi.org/10.55982/openpraxis.16.3.656

[S2] Gutiérrez-Santiuste, E., García-Segura, S., Olivares-García, M. Á., & González-Alfaya, E. (2022). Higher education students' perception of the e-portfolio as a tool for improving their employability: Weaknesses and strengths. Education Sciences, 12(5), 321. https://doi.org/10.3390/educsci12050321

[S3] Hamilton, A., Downer, T., Flanagan, B., & Chilman, L. (2023). The use of ePortfolio in health profession education to demonstrate competency and enhance employability: A scoping review. Journal of Teaching and Learning for Graduate Employability, 14(1), 169–181. https://doi.org/10.21153/jtlge2023vol14no1art1704

[S4] Beckers, J., Dolmans, D., & Van Merriënboer, J. (2016). e-Portfolios enhancing students' self-directed learning: A systematic review of influencing factors. Australasian Journal of Educational Technology, 32(2). https://doi.org/10.14742/ajet.2528

[S5] Kaliisa, R., Jivet, I., & Prinsloo, P. (2023). A checklist to guide the planning, designing, implementation, and evaluation of learning analytics dashboards. International Journal of Educational Technology in Higher Education, 20, 28. https://doi.org/10.1186/s41239-023-00394-6

[S6] Paulsen, L., & Lindsay, E. (2024). Learning analytics dashboards are increasingly becoming about learning and not just analytics – A systematic review. Education and Information Technologies, 29, 14279–14308. https://doi.org/10.1007/s10639-023-12401-4

[S7] Matcha, W., Uzir, N. A., Gašević, D., & Pardo, A. (2020). A systematic review of empirical studies on learning analytics dashboards: A self-regulated learning perspective. IEEE Transactions on Learning Technologies, 13(2), 226–245. https://doi.org/10.1109/TLT.2019.2916802

[S8] Alhazbi, S., Al-ali, A., Tabassum, A., Al-Ali, A., Al-Emadi, A., Khattab, T., & Hasan, M. A. (2024). Using learning analytics to measure self-regulated learning: A systematic review of empirical studies in higher education. Journal of Computer Assisted Learning, 40(4), 1658–1674. https://doi.org/10.1111/jcal.12982

[S9] Márquez, L., Henríquez, V., Chevreux, H., Scheihing, E., & Guerra, J. (2024). Adoption of learning analytics in higher education institutions: A systematic literature review. British Journal of Educational Technology, 55(2), 439–459. https://doi.org/10.1111/bjet.13385

[S10] Drugova, E., Zhuravleva, I., Zakharova, U., & Latipov, A. (2024). Learning analytics driven improvements in learning design in higher education: A systematic literature review. Journal of Computer Assisted Learning, 40(2), 510–524. https://doi.org/10.1111/jcal.12894

[S11] Hooshyar, D., Tammets, K., Ley, T., Aus, K., & Kollom, K. (2023). Learning analytics in supporting student agency: A systematic review. Sustainability, 15(18), 13662. https://doi.org/10.3390/su151813662

[S12] Ifenthaler, D., & Yau, J. Y.-K. (2020). Utilising learning analytics to support study success in higher education: A systematic review. Educational Technology Research and Development, 68, 1961–1990. https://doi.org/10.1007/s11423-020-09788-z
