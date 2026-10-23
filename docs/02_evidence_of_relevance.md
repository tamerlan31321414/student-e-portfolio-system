# Evidence of Relevance: Preliminary User Research

**Project:** Web-Based Student E-Portfolio System with Achievement Analytics
**Team:** Murat Tamerlan, Dilnaz Kairkulova
**Responsible team member:** Dilnaz Kairkulova
**Supervisor:** Kamila Tanyrbergenova
**Date:** 24 October 2026

## 1\. Why we did this

Before building anything, we wanted to know whether the problem our project addresses actually exists for students. We asked a few people three things: where they keep their certificates and projects, whether they have trouble finding them later, and what they would want from a portfolio website. The answers are meant to help us decide what goes into the first version. They are not a test of the system, and we don't claim they show demand among students in general.

## 2\. How the answers were collected

We collected five sets of written answers. They came as Telegram messages that were passed on to the team, so this was not a set of live interviews. The answers were in Russian. We translated them into English and shortened them a little, keeping the meaning. We describe them below in our own words rather than as quotes. We left out names, usernames and any contact details, and refer to the respondents as P1 to P5.

The questions were roughly these:

1. Where do you keep your certificates, projects and other achievements?
2. Is it hard to find or organise older achievements?
3. Have you had to make a portfolio for study, work or a project?
4. Would a website for storing achievements and showing statistics be useful to you? Why or why not?
5. Which features would you want?

Not everyone got the questions in exactly the same form. Some answers are numbered and some are written more freely, and P2 answered from a slightly different angle (see below). Where an answer did not cover a question, we left it blank instead of guessing.

## 3\. What the respondents said

||P1|P2|P3|P4|P5|
|-|-|-|-|-|-|
|Where achievements are kept|At home or on the laptop desktop|Not stated|Google Drive, laptop folders, email|Mac folders, code on GitHub|One folder on the computer|
|Trouble finding them|Yes, often loses them|Yes, when there are no clear tags or structure|Sometimes, files are in several places|Sometimes, forgets dates and context|No|
|Has made a portfolio|Yes|For other people, not for themselves|Yes, but nothing consolidated|Yes, takes a lot of time|Yes|
|Would a site be useful|Yes|Yes|Yes|Yes|Not at the moment|

**P1** often loses track of things and prepares portfolios for work and study. P1 liked the idea mainly because achievements could be made public, and asked for scanning, optional public visibility and a link to GitHub or LinkedIn.

**P2** did not say where the records are stored. The problem P2 described is missing structure: without tags, things are hard to find. P2 makes portfolios for other people, so this is a somewhat different point of view from a student building their own. P2 asked for automatic grouping of skills, activity charts and easy portfolio links.

**P3** keeps files in Drive, on the laptop and in email, and has no single portfolio. P3 wants one place for everything, with file uploads, sorting by category and date, shareable links, statistics and, ideally, a portfolio that formats itself.

**P4** can usually find the files but forgets what a project was about and when it happened. Putting a portfolio together means digging through old work and formatting it by hand, which takes a long time. P4 asked for tags and technology filters, GitHub integration, text extraction from PDF certificates, skill analytics, public links and PDF export.

**P5** keeps everything in one folder, knows where things are, and does not see the need for a separate site. If the tool existed, P5 would care about simple storage and fast search.

## 4\. What we take from this

Four of the five (P1 to P4) described some difficulty finding or organising their achievements, and the same four said a central site would be useful. Four also mentioned public links or sharing. Two (P1, P4) asked for GitHub integration. Statistics or charts came up with P2, P3 and P4, and tags or category filters with P2, P3 and P4.

The pattern behind these answers is that files are not really being lost. They are spread over several places, and the context around them (what the project was, when it was done, what the result was) fades. Building a portfolio then means collecting all of it again by hand. This is why we think the system should store structured records with dates, descriptions and tags, and not only uploaded files.

P5 is a useful counterexample. A well-kept folder already works for some people, so the site has to offer something a folder does not: structure, a quick overview, statistics and an easy way to share selected items.

All of these are counts from five people. They tell us what to look at, not how many students feel the same way.

## 5\. Resulting requirements

The IDs below are only for this report and have not yet been compared with the main requirements document.

|ID|Requirement|Based on|Scope|How we would check it|
|-|-|-|-|-|
|UR-01|Create and edit achievement records with title, type, date, description and skills|P2, P3, P4|First version|A user saves a sample record and finds it again with all fields intact|
|UR-02|Sort and filter records by category, date or tag; basic search|P2, P3, P4, P5|First version, or soon after|A user finds a named record using the filters|
|UR-03|Attach a file, such as a certificate, to a record|P3, P4|First version|An allowed test file can be uploaded and opened later|
|UR-04|Simple statistics with clear explanations of what is counted|P2, P3, P4|First version|A user can say correctly what a sample chart shows|
|UR-05|Visibility settings, with an optional public portfolio link for chosen items|P1, P2, P3, P4|Planned, after privacy rules are settled|A private item cannot be opened through a public link, and sharing requires an explicit action|
|UR-06|Store a GitHub repository URL on a project record|P1, P4|Small addition|A valid link is saved and shown on the project|
|UR-07|Automation: GitHub import, LinkedIn connection, scanning and text recognition, PDF export|P1, P3, P4|Later|Needs its own review of feasibility, security and usability|

Two decisions follow from this. First, items are private by default, and the owner decides what to publish. Several respondents asked for public links, but none of them said their data should be public automatically. Second, we keep the first version small. Scanning, text recognition and integrations were requested, but they add technical and privacy work, so we treat them as later extensions and do not present them as features of the first release.

## 6\. Limitations

* Five people is a very small group, and they were not chosen at random.
* The answers came through one person on Telegram. Before final submission we need to confirm that they come from five different people and note the date of each message.
* These are short written answers, not full interviews. If more depth is needed, we can follow up with a few of the respondents and write down what they say.
* Question 4 asks whether a site would be useful, which makes a "yes" easy to give. Saying it would be useful is not the same as using it. Later questions should ask about what people actually did, for example when they last built a portfolio and what was hardest about it.
* Nobody tested a prototype. These are opinions about a tool that does not exist yet, so they say nothing about how well it will work.
* The original messages stay with the team, not in the public repository. With the respondents' permission and personal details hidden, we can show them to the supervisor on request. Anyone who does not want their answers used will be removed.

## 7\. Conclusion and next steps

The answers give us a reasonable starting point: students who keep achievements in several places find it hard to see them together and to build a portfolio from them, and a structured record with optional sharing and simple statistics might help. They do not prove that students want the product or that it will work. One of the five did not want it at all, and we take that seriously.

Next we plan to:

1. Go through these findings with the supervisor and adjust the requirements and prototype where the evidence supports it.
2. Ask a few more people, aiming for about 10 to 15 in total, including students who are applying for internships or jobs and one or two who are happy with folders like P5.
3. Ask them about a real recent case: when they last made a portfolio, how long it took and what was annoying.
4. Once a prototype exists, test it on a few tasks: add an achievement, find an old one, read a chart and change who can see an item.

