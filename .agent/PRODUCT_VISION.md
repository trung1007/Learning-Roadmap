# Product vision — Infrastructure Learning Platform

Version 0.3.1 | Proposed baseline updating approved v0.1.0 | 2026-11-27

## Purpose
Build a personal application that teaches infrastructure systematically, from Linux fundamentals to production engineering. The learner is a software developer who wants to reason about how systems work, diagnose failures, and explain technical concepts in simple English. The platform must teach, not merely present articles or provide a generic chat window.

## Confirmed owner decisions
- One learner, personal use; predefined curriculum plus AI-generated explanations and practice.
- Full AI mentor: teaching, assessment, English correction, weakness identification and adaptive exercises.
- Labs run locally outside the application; Ubuntu natively and Linux VM/containers on macOS when necessary.
- Preserve the original eight infrastructure phases, in order.
- Complete each lesson and pass its final assessment before moving to the next.
- One source repository containing frontend and backend; run on localhost first.
- Supabase hosted database configured through environment variables using the server-only secret key; no local database and no user login in the strictly loopback-only MVP.

## Product principles
Understand mechanisms over memorizing commands; practise safely; require evidence of reasoning; use progressively scoped assessments; preserve mastery and history; correct English separately from technical accuracy. AI is supplementary, never the owner of the curriculum or authoritative state.

## MVP
A dashboard, ordered roadmap, readable lessons, lesson-scoped mentor, local labs with evidence review, final assessments, remediation, history and basic settings. Predefined content and saved progress remain available when AI is unavailable and Supabase is reachable. Database availability requires internet access. One full Phase 1 vertical slice first, then complete the rest of the eight-phase roadmap. The final course release must contain real lesson material, not placeholders.

## Exclusions
Public access, registration, multi-user accounts, role management, billing, browser terminals, remote execution, administrative CMS, gamification, unrelated tracks, advanced analytics, automated infrastructure provisioning, CI/CD and Kubernetes deployment. The website itself may become a future practice project, only after the corresponding lesson is reached. No shared company resources are default lab targets.

## Success
The learner can run the application locally, resume a lesson, read accurate predefined content, ask lesson-relevant questions, submit a local lab observation, complete a final assessment, see why they passed or failed, review weak concepts, and continue only after a valid pass. Restarting the application preserves committed records. Invalid grading, duplicate submissions, direct URL access and AI outages cannot bypass prerequisites.

## Baseline decisions proposed for acceptance
Next.js/Go/Supabase Data API (hosted PostgreSQL), no authentication while strictly loopback-only, one persistent identity, Markdown curriculum, per-lesson mentor thread, sequential final assessment with feedback after submission, 80% threshold plus critical-objective gate, required labs selectively, English default with Vietnamese on request, no separate phase exam in MVP (the final lesson integrates prior concepts), hosted backup guidance and local JSON export, AI configuration through environment. Exact phase names are recovered; individual lesson grouping is a proposed reconstruction. See the remaining specifications in `.agent/` for implementation rules.

## Limitations
AI may hallucinate or grade inconsistently; structured rubrics and review reduce but do not remove risk. User-pasted lab evidence is not independently verified. Hosted storage allows sequential access from different devices with matching curriculum, but requires connectivity and external data storage. Remote AI sends selected text to its provider. No provider, model or paid budget has been approved. The agent may implement this baseline when instructed by the owner; unconfirmed defaults are documented above.
