# Frontend specification

Next.js App Router, TypeScript strict mode, Tailwind and accessible shadcn/ui primitives. Desktop-first, responsive; no independent progression calculations or AI keys in browser. Use a typed fetch client, server-backed state, explicit loading/error/empty states. UI reads only public DTOs. No direct filesystem or database access, Supabase browser SDK or exposed database credentials. Display database unavailable and retry states; do not show unsaved progress as persisted. Keep frontend and backend in same repository.

## Navigation and screens
| Route | Screen / key requirements |
|---|---|
| / | Dashboard: next action, mastered/total and published coverage, phase progress, recent attempts, weaknesses; no fabricated metrics. |
| /roadmap | Eight ordered phases with expandable lessons, objectives, prerequisites, lock reasons, coming-soon and mastery indicators; available/mastered lesson links only. |
| /learn/[lessonId] | Three-panel workspace: collapsible roadmap sidebar, Markdown lesson center, resizable/collapsible AI mentor right panel. Show study completion, labs, assessment readiness and resume section. |
| /learn/[lessonId]/labs/[labId] | Lab objective, OS-specific instructions, safe commands/copy buttons, expected behavior, checks, cleanup, evidence editor, self-attestation and AI review. |
| /assessments/[attemptId] | Sequential question workspace, numbered navigation, save status, explicit skip, confirmation before submit, resume draft, evaluation/retry state; no answers/hints until valid grade. |
| /history | Attempts with score, pass/fail, evaluation errors, dates, version; review result and request review where eligible. |
| /settings | OS preference, English correction toggle, AI status/usage, export; instructions for hosted backup, export and configuration. |

## Lesson and mentor workspace
Header: phase/lesson breadcrumb, state, previous mastered lesson, next action. Left nav shows all phases; locked items show reason and objectives without body. Center renders objectives first, theory, examples, diagrams, misconceptions, practice, lab links, references and completion button. Markdown: sanitized renderer, code highlighting, copy with explicit click, no raw HTML, no script execution, safe links, accessible headings; use static text/diagram fallback if diagram parsing unsupported. Store resume section only on meaningful navigation, not every scroll. Mastered view remains readable and allows practice but cannot regress state. Direct locked URL shows explanatory error and roadmap link.

Right panel: tabs Teach, Practice, Troubleshoot; single persistent thread per lesson, message mode labels, timestamp, technical and English feedback distinguished. Stream deltas, allow stop, show interrupted label, reload persisted history; prevent double-send; do not automatically re-send after network error. When formal attempt active, disable mentor for that lesson and display reason. Show AI unavailable/quota message with settings link; reading remains functional. Vietnamese explanation requested in chat; English remains default. Never present an AI guess as verified.

## Lab UX
Default to preferred OS, let learner select appropriate instructions without overwriting global setting unless explicitly saved. Use warnings for privileged/destructive commands; commands copy only, never execute. Show evidence text, client-side redaction preview and warning, save sanitized evidence; confirm external send before AI review. Require nonempty observation and explicit self-attestation for required labs. Label completion self-reported, not verified. Save/complete failures must leave previous server state visible. No company host examples or actual credentials.

## Assessment UX
Start only from server READY/REMEDIATION state. Explain rubric-based grading, consent for external AI evaluation, current scope, number of questions and no hints. One question visible at a time; navigation allowed during draft. Save answer on explicit Next/Save (debounce optional); before submit await all pending writes. Display unsaved indicator and warn on navigation. Skip explicit, unanswered distinct. Server determines eligibility and state. Confirmation summarizes answered/skipped. Submit uses stable idempotency key, disables double-click; reload attempt after timeout. While grading show pending, poll every 2 seconds until terminal/error; no fake progress bar. Evaluation error has retry same attempt, not retake. Results show question feedback, score, critical misunderstandings, weaknesses, remediation and next action. Failed result offers new attempt only after review guidance; passed unlock from refreshed server data. Review displays original and reviewed evaluation, disagreement and effective mastery outcome. No manual pass button.

## Style and usability
Neutral dark/light themes, compact developer-oriented layout, high-contrast code blocks, consistent spacing, clear state text and icon labels (not color alone). Desktop three panels; narrower screens collapse navigation and mentor into accessible drawers/tabs. Keyboard support and focus management for dialogs, form errors and streaming updates; avoid automatically scrolling away when user reads earlier messages. Use responsive table/list layouts. Do not build unnecessary animated dashboards.

## Frontend tests
Component tests for locked state, AI disabled, assessment draft/save/skip, grading error, result/review and Markdown safety. Browser E2E against Go backend connected to an isolated hosted Supabase test project with test-only provider: start lesson, complete study/lab, fail assessment, remediation, pass, unlock, refresh/restart, direct locked URL, duplicate submit, outage, export. Use real API contracts, no production mock data. Ensure proxy streams and cancels correctly. Document accessibility/manual checks and actual browser test results.

## Final UX clarifications
Use `http://127.0.0.1:3000` as canonical development origin. Display real health/dependency errors and actionable migration/credential instructions without revealing values. With AI disabled, show a clear notice before assessment submission that free-text evaluation needs a provider; recommend saving a draft instead. Render original/review/effective results separately; disable a new attempt while a review is pending and review requests while an attempt is active. Do not use a client-side flag as the security or consistency enforcement. Keep the learning workspace usable without provider configuration, subject to hosted database availability and curriculum prerequisites.
