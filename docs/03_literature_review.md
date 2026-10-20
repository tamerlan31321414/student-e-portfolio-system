# Literature Review

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics  
**Team:** Murat Tamerlan and Dilnaz Kairkulova  
**Responsible team member:** Dilnaz Kairkulova  
**Supervisor:** Kamila Tanyrbergenova  
**Prepared:** 20 October 2026  
**Status:** Research-based draft for team review; source summaries must be checked against the original papers before final submission.

## 1. Purpose and research questions

A student e-portfolio stores structured evidence of learning and achievement, including projects, certificates, skills, and reflections. The proposed system also introduces an achievement analytics view, which requires separate consideration: visualising stored records is not the same as proving an improvement in academic performance. The literature review therefore addresses three questions:

- **RQ1:** Which functions of electronic portfolios help university students record, reflect on, and present achievements?
- **RQ2:** What makes a student-facing analytics dashboard useful and interpretable rather than merely decorative?
- **RQ3:** Which usability, privacy, research-evidence, and implementation limitations should guide an initial prototype?

The goal is to identify design implications for the proposed diploma project, not to claim that the system has already been implemented or evaluated.

## 2. Search and selection approach

This is a **targeted narrative literature review**, not a PRISMA systematic review. The preliminary selection was made from journal/publisher pages and DOI records covering e-portfolios in higher education, self-directed learning, learning analytics dashboards, student agency, adoption, and privacy. The set contains **12 scholarly journal articles**, including systematic and scoping reviews and one empirical student-perception study. Their publication years range from 2016 to 2024, with an emphasis on 2022–2024. Earlier work is retained where it establishes important design principles. Source descriptions below are based on publisher abstracts and, where accessible, fuller article text. This selection should not be described as exhaustive.

The papers are grouped into two complementary research streams: (i) e-portfolios and evidence of achievement and (ii) learning analytics, interpretation, and trustworthy dashboards. The analytical table includes each work's approach, findings, limitations, and implications rather than only bibliographic details.

## 3. Critical comparison of the selected literature

| ID | Authors / year | Focus and method | Main findings | Limitations or cautions | Implication for this project |
|---|---|---|---|---|---|
| S1 | Zhang & Tur (2024) | Systematic review of 12 selected empirical papers on e-portfolios during the pandemic | E-portfolios enabled evidence collection and reflection; implementation also raised guidance, privacy, and plagiarism concerns | Pandemic-era practices and the selected contexts may not generalise to routine campus use | Include clear instructions, owner-controlled visibility, and responsible evidence handling |
| S2 | Gutiérrez-Santiuste et al. (2022) | Quantitative pre/post study of students' perceptions of professional e-portfolios | Students reported greater perceived usefulness for professional planning after building portfolios | Perceptions and a context-specific sample do not establish actual employment outcomes | Support project/certificate showcasing and evaluate perceived usefulness separately from real-world outcomes |
| S3 | Hamilton et al. (2023) | Scoping review of e-portfolios in health and social care education; nine studies in qualitative synthesis | E-portfolios can bring together evidence of competency and encourage deeper, self-directed learning | Profession-specific evidence; relatively small final study set | Let users associate achievements with demonstrated skills; avoid assuming employability effects |
| S4 | Beckers, Dolmans & Van Merriënboer (2016) | Systematic review of 17 studies on self-directed learning with e-portfolios | Coaching, integration into routines, scaffolding, goal-setting, and self-evaluation support effective use | Effectiveness depends on educational context and support, not the software alone | Design optional goals, reflection prompts, and a simple recurring update workflow |
| S5 | Kaliisa, Jivet & Prinsloo (2023) | Systematic review of 50 teacher-facing learning analytics dashboard studies | Many dashboards increase awareness, but offer limited actionable insight; privacy and rigorous evaluation are often neglected | Teacher-facing focus means not every conclusion transfers to students | Connect every student chart to a clear interpretation; consider privacy during design |
| S6 | Paulsen & Lindsay (2024) | Systematic review of 39 student-facing dashboard studies | Student-facing dashboards increasingly use pedagogical frameworks and multiple data sources | Prototype-heavy and heterogeneous evidence limits claims about effectiveness | Use understandable trends and meaningful categories, not unsupported predictive scores |
| S7 | Matcha et al. (2020) | Systematic review of empirical learning analytics dashboards through self-regulated learning theory | Dashboards have often lacked links to learning theory and useful feedback for self-regulation | Review includes older dashboard studies and diverse designs | Add explanatory text, reflection, and next-step prompts rather than charts alone |
| S8 | Alhazbi et al. (2024) | Systematic review of 25 studies measuring self-regulated learning through trace data | Many indicators concern time management and participation, but their interpretation is not always theoretically validated | Online trace metrics should not be treated as direct measures of competence | Do not equate number of uploaded certificates or logins with achievement quality |
| S9 | Márquez et al. (2024) | Systematic review of learning analytics adoption in higher education | Adoption depends on stakeholder, organisational, technical, pedagogical, and ethical factors | Institutional deployment differs from a two-student prototype | Keep scope small and document access, ownership, and possible institutional integration as future work |
| S10 | Drugova et al. (2024) | Systematic review of 49 empirical papers on analytics-driven learning-design changes | Evidence of measured improvement remains limited; many systems are pilots or prototypes | Research addresses teaching design rather than e-portfolio achievements specifically | Evaluate the prototype on defined tasks; never claim achievement improvement without measurement |
| S11 | Hooshyar et al. (2023) | Systematic review of 15 papers concerning learning analytics and student agency | Customisation, decision support, transparency, privacy, and co-design are recurrent design needs | Relatively small and conceptually specific study set | Give students control over what to show and seek real user feedback on dashboard usefulness |
| S12 | Ifenthaler & Yau (2020) | Systematic review of 46 key empirical papers about analytics and study success | Learning analytics may help student support, but rigorous large-scale evidence of effectiveness remains limited | Largely centred on institutional learning traces and retention | Describe project analytics as descriptive; validate with usability tests, not invented outcome gains |

## 4. Synthesis and critical discussion

### 4.1 Portfolios as evidence and reflection

E-portfolio research suggests that simply providing a file upload feature is an incomplete design. Beckers et al. [S4] emphasise goal-setting, ongoing guidance, and self-evaluation; Zhang and Tur [S1] identify reflection and feedback alongside evidence collection. Hamilton et al. [S3] show why students may need to associate portfolio artefacts with competencies, while Gutiérrez-Santiuste et al. [S2] examine the professional presentation and planning benefits perceived by students.

For the proposed system, an **Achievement** record should therefore have more than a title. A useful draft schema includes the achievement type, title, date, short description, supporting file/link, skill tags, and optional student reflection. These are proposed design decisions informed by the literature, **not features confirmed by user interviews or a completed implementation**.

An important distinction is between an achievement claimed by a student and one independently verified by a university or external organisation. Without an actual verification process, the interface should not imply that all uploaded certificates are authenticated.

### 4.2 Analytics should explain, not just display

Paulsen and Lindsay [S6] and Matcha et al. [S7] argue for dashboards informed by educational purposes. Kaliisa et al. [S5] find that awareness alone may produce limited actionable insight. A chart of certificates by month may tell students how much they uploaded, but it does not measure the depth or quality of their learning. Alhazbi et al. [S8] warn that behavioural indicators may lack adequate theoretical validation.

A realistic first-stage dashboard could show **counts by achievement category, a timeline, and skills tagged by the student**, accompanied by plain-language explanations. It should avoid ranking students, inferring learning ability, or predicting grades without a suitable evidence base. The design should distinguish missing records from poor performance: a blank dashboard might simply mean a student has not entered information.

### 4.3 Privacy and control over publication

A portfolio may contain names, images, grades, project work, certificate identifiers, and other personal information. Zhang and Tur [S1] and Hooshyar et al. [S11] raise privacy, data ownership, and transparency issues; Kaliisa et al. [S5] observe that privacy has often received insufficient attention in the reviewed dashboards. For this project, **private-by-default profiles**, explicit publication controls, restricted editing permissions, and the possibility of removing an uploaded item are appropriate initial design proposals.

If a student shares a public portfolio link, the interface should explain which information becomes public. Account security and safe file handling belong in the requirements and verification plan. Any employer-facing or supervisor-facing access remains a proposed feature until the team validates it with users and agrees the scope.

### 4.4 Why a prototype is not evidence of impact

Ifenthaler and Yau [S12] find limitations in large-scale evidence connecting analytics to study success. Drugova et al. [S10] similarly report that many reviewed analytics systems remained at development or pilot stages without measured improvements. Márquez et al. [S9] highlight that adoption requires more than a working technical system.

Accordingly, the diploma should initially assess **task-level usefulness and usability**: can a student add a record, attach evidence, find an achievement, understand a chart, and change a visibility setting? These outcomes can be tested during prototype evaluation. Improved academic grades, employability, motivation, or institutional efficiency must not be presented as confirmed benefits without appropriate studies.

### 4.5 Critical gap addressed by the project

The reviewed literature covers e-portfolios and learning analytics, but their research questions and measurement sources frequently differ. E-portfolio papers emphasise evidence, reflection, and presentation; many analytics papers examine course activity, learning-management-system data, or intervention design. The proposed diploma explores a **narrow integration point**: a student-controlled evidence portfolio accompanied by transparent, descriptive summaries of the achievements the student has recorded.

This is a *project positioning statement*, not a verified claim that no existing commercial product offers such features. Existing-system comparison and real stakeholder interviews are needed to evaluate the usefulness and differentiation of this concept.

## 5. Requirements and evaluation implications

| Proposed requirement | Literature rationale | Suggested early evaluation |
|---|---|---|
| Add and edit achievement records with supporting evidence | [S1], [S3], [S4] | Time and success rate for adding/editing a sample achievement |
| Classify records by type, date, and skill tags | [S2], [S3], [S6] | Can participants find an achievement using categories and search? |
| Present a simple timeline and category summary | [S6], [S7], [S8] | Ask users to interpret a sample graph; record misunderstandings |
| Optional reflections and goal-setting | [S1], [S4], [S11] | Ask whether participants understand and find prompts relevant |
| Explain metrics and their limits | [S5], [S7], [S8] | Check if users can distinguish uploads from actual performance |
| Private-by-default records and controlled sharing | [S1], [S5], [S11] | Test a visibility-setting task and inspect privacy wording |
| Collect stakeholder feedback before finalising the prototype | [S9], [S11] | Document genuine interviews and actionable revisions |

## 6. Limitations of this review

This draft is a targeted review, not a systematic search with a replicable database screening process. It relies heavily on existing reviews, which can overlap in the primary studies they discuss. Several studies address general learning analytics rather than achievement portfolios, and some focus on teachers, health-profession students, or institutional adoption. Their conclusions should therefore inform design choices cautiously. Before the final submission, the responsible team member should inspect the original articles (especially methodology, context, and limitations), correct any summary that needs refinement, and record the final search/access dates.

## 7. Conclusion

Published research supports designing an e-portfolio as a structured, reflective collection of student work and designing analytics as interpretable feedback rather than an automatic measure of personal success. For the first diploma stage, the best-supported scope is a secure portfolio with structured achievements, a simple descriptive dashboard, and usability evaluation with real participants. Predictive scores, automated verification, and claims of academic or career improvement should be treated as out-of-scope or future research until evidence and implementation justify them.

## References

**[S1]** Zhang, P., & Tur, G. (2024). A systematic review of e-portfolio use during the pandemic: Inspiration for post-COVID-19 practices. *Open Praxis, 16*(3), 429–444. https://doi.org/10.55982/openpraxis.16.3.656

**[S2]** Gutiérrez-Santiuste, E., García-Segura, S., Olivares-García, M. Á., & González-Alfaya, E. (2022). Higher education students’ perception of the e-portfolio as a tool for improving their employability: Weaknesses and strengths. *Education Sciences, 12*(5), 321. https://doi.org/10.3390/educsci12050321

**[S3]** Hamilton, A., Downer, T., Flanagan, B., & Chilman, L. (2023). The use of ePortfolio in health profession education to demonstrate competency and enhance employability: A scoping review. *Journal of Teaching and Learning for Graduate Employability, 14*(1), 169–181. https://doi.org/10.21153/jtlge2023vol14no1art1704

**[S4]** Beckers, J., Dolmans, D., & Van Merriënboer, J. (2016). e-Portfolios enhancing students’ self-directed learning: A systematic review of influencing factors. *Australasian Journal of Educational Technology, 32*(2). https://doi.org/10.14742/ajet.2528

**[S5]** Kaliisa, R., Jivet, I., & Prinsloo, P. (2023). A checklist to guide the planning, designing, implementation, and evaluation of learning analytics dashboards. *International Journal of Educational Technology in Higher Education, 20*, 28. https://doi.org/10.1186/s41239-023-00394-6

**[S6]** Paulsen, L., & Lindsay, E. (2024). Learning analytics dashboards are increasingly becoming about learning and not just analytics – A systematic review. *Education and Information Technologies, 29*, 14279–14308. https://doi.org/10.1007/s10639-023-12401-4

**[S7]** Matcha, W., Uzir, N. A., Gašević, D., & Pardo, A. (2020). A systematic review of empirical studies on learning analytics dashboards: A self-regulated learning perspective. *IEEE Transactions on Learning Technologies, 13*(2), 226–245. https://doi.org/10.1109/TLT.2019.2916802

**[S8]** Alhazbi, S., Al-ali, A., Tabassum, A., Al-Ali, A., Al-Emadi, A., Khattab, T., & Hasan, M. A. (2024). Using learning analytics to measure self-regulated learning: A systematic review of empirical studies in higher education. *Journal of Computer Assisted Learning, 40*(4), 1658–1674. https://doi.org/10.1111/jcal.12982

**[S9]** Márquez, L., Henríquez, V., Chevreux, H., Scheihing, E., & Guerra, J. (2024). Adoption of learning analytics in higher education institutions: A systematic literature review. *British Journal of Educational Technology, 55*(2), 439–459. https://doi.org/10.1111/bjet.13385

**[S10]** Drugova, E., Zhuravleva, I., Zakharova, U., & Latipov, A. (2024). Learning analytics driven improvements in learning design in higher education: A systematic literature review. *Journal of Computer Assisted Learning, 40*(2), 510–524. https://doi.org/10.1111/jcal.12894

**[S11]** Hooshyar, D., Tammets, K., Ley, T., Aus, K., & Kollom, K. (2023). Learning analytics in supporting student agency: A systematic review. *Sustainability, 15*(18), 13662. https://doi.org/10.3390/su151813662

**[S12]** Ifenthaler, D., & Yau, J. Y.-K. (2020). Utilising learning analytics to support study success in higher education: A systematic review. *Educational Technology Research and Development, 68*, 1961–1990. https://doi.org/10.1007/s11423-020-09788-z
