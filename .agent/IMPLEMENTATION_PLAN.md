# Implementation plan and acceptance criteria

Baseline v0.3.1. Implement after owner accepts the package. Work in dependency order; report actual verification, not planned verification. Each milestone must leave the app runnable or explain the blocker. No separate repository or production infrastructure beyond owner-configured hosted Supabase and optional AI. Unit/API tests may use test-only in-memory adapters; live storage/E2E tests require distinct TEST_SUPABASE_URL and TEST_SUPABASE_SECRET_KEY, explicit opt-in and project separation checks. Do not require local database; missing test credentials block live checks, not unit tests.

## M0 — Repository foundation
Inspect existing files, establish Go module, Next.js project and lockfiles, config validation, Make targets, .gitignore and safe .env.example. Implement loopback binding, fixed same-origin proxy and health. Document toolchain and actual commands. Acceptance: make setup/dev/test/build are wired; both processes stop cleanly, health reachable, non-loopback binding rejected, no AI key needed. Missing Supabase credentials/schema must report not ready; no fake persisted state. Verify dependency versions from official sources when necessary.

## M1 — Persistence and curriculum
Implement hosted PostgreSQL migrations, Data API repositories and transactional RPCs, fenced runtime lease, singleton settings, curriculum loader/validator and full 68-lesson manifest. Author Phase 1 content (9 lessons) including labs and two assessment variants per lesson; mark only complete reviewed lessons published. Implement compatibility checks, hosted migration runbook and restart recovery. Acceptance: owner applies migrations to dedicated hosted project, schema version checked, initialization idempotent, restart preserves rows, second backend rejected, stale fence writes denied, anon/publishable access denied, invalid paths or question banks fail validation, private assessment files not exposed, backup/restore documented and tested on separate hosted project if available; disclose limitations. Course coverage shown separately from mastery.

## M2 — Learning engine and API
Implement roadmap, dashboard, lesson reads/start/resume/study-complete, labs/evidence/attestation, state guards, settings, history/export. Acceptance: direct locked URL/API fails, only current or mastered content readable, required lab gates readiness, optional lab does not gate, resume persists; no false claims of lab verification. Test invalid JSON/IDs/origin/path traversal/Markdown injection and secret redaction.

## M3 — Assessments and progression
Implement immutable variant snapshots, draft autosave API, submit idempotency, worker claim/recovery, deterministic MCQ, validated grading adapter, transactional progression, weak concept tracking, retry/review. Use test-only provider until real integration available. Acceptance: same attempt resume; two tabs cannot create duplicate active attempt; unanswered submit rejected; skips zero; 79/100 fails, 80/100 passes only if critical criteria satisfied; test a high score (e.g. 90) with critical gate failure; malformed evaluation never passes/fails; duplicate submit does not duplicate result; interrupted evaluation retry same attempt; reviewed fail may unlock once, review disagreement never revokes mastery. Test transaction rollback, ambiguous commit and restart using isolated hosted Supabase test project; no local DB.

## M4 — Mentor integration
Implement provider config, secure context construction, consent, quota, streaming persistence/cancellation and lab review. Implement actual compatible HTTP adapter and test fixtures. Acceptance: relevant context, separate English feedback, lesson-scope practice, no secret transmission for recognized patterns, no direct state changes, quota/timeout failures clear, duplicate send no extra call, partial response persisted, active assessment mentor blocked. Live provider smoke test only with configured credentials and sanitized examples; report not run if absent.

## M5 — Complete frontend vertical slice
Build all specified pages, responsive workspace, real API state, assessment UX, error/loading/empty states, evidence preview, settings and history. Acceptance: end-to-end Phase 1 flow runs on localhost, including real persisted progress. Browser tests use test-only provider and separate hosted Supabase test project; actual live AI flow separately verified if credentials available. No seeded fake learner scores in production. Keyboard navigation, contrast, direct URL access, proxy streaming/cancellation and restart recovery checked.

## M6 — Expand curriculum to complete course
Author and validate Phases 2–8 in order. Each lesson has real Markdown, scoped examples, required/optional labs, private variants and references. Verify environment-specific commands and local cluster context; record tested vs untested instructions, no unsupported claims. Publish in sequence; no placeholder lesson can be marked published. Acceptance: all 68 published lessons validated; predecessor gating across phase boundaries; final capstone mastery shows course complete. This is the full course milestone, not M5.

## M7 — Final local QA and handoff
Run make test/lint/build, isolated hosted integration/E2E, plan-supported hosted backup/restore checks, performance check (NFR-05), manual accessibility, secret scan, git status and setup from clean checkout. Check localhost ports and startup with no AI config. Document known issues, exact dependencies, sample safe config, backup/reset procedure, provider setup, local development and how to add curriculum. Record actual measured results and unverified environments. Do not claim deployment or production security. Full release is complete only when all MUST requirements pass or owner explicitly accepts documented exceptions.

## Minimum test matrix (traceable)
| Case | Expected | Requirements |
|---|---|---|
| T01 fresh setup/restart | Singleton and progress durable | FR-01,16; NFR-03,08 |
| T02 locked URL/API | 403, no private content | FR-03,13,22; NFR-01,02 |
| T03 study + lab required | READY only when both complete | FR-05,07–09 |
| T04 optional lab | Does not block READY | FR-09 |
| T05 draft reload / skip | Answers restored; explicit skip zero | FR-10,11 |
| T06 threshold + critical rule | Correct boundary, high-score critical fail blocked | FR-12,13 |
| T07 malformed AI / timeout | EVALUATION_ERROR, unchanged mastery | FR-12,19 |
| T08 duplicate submit / multi-tab | One active attempt and one initial revision | FR-13; NFR-04 |
| T09 interrupted worker / retry | Same attempt, no duplicate results | FR-14,16 |
| T10 failed then new pass | Remediation then next unlock | FR-13–15 |
| T11 review disagreement | Original retained; no mastery revocation | FR-14 |
| T12 AI stream interruption | Partial saved, no fake completion | FR-06,19; NFR-06 |
| T13 assessment hint attempt | Mentor blocked for active lesson; no private fields | FR-20; NFR-02 |
| T14 curriculum edit | Snapshot retained; incompatible changes refused | FR-21 |
| T15 evidence redaction | Preview, known secrets removed, self-reported label | FR-08; NFR-14 |
| T16 no AI config / quota | Static study available, no fake free-text grades | FR-17,19; NFR-11 |
| T17 export and restore | No secrets/private rubric in export; hosted restore verified where supported | FR-18; NFR-12 |
| T18 final lesson | All mastered, 100%, course complete | FR-02,15 |
| T19 HTTP security | Loopback, disallowed origin/host rejected, unsafe Markdown inert, anonymous Data API/RPC access denied | NFR-01,02,13 |
| T20 quality checks | p95 recorded, accessible layout, clean build/lint/logs | NFR-05,07–10 |

## Definition of done for each task
Implemented behavior matches spec; tests cover happy path and meaningful negative cases; actual commands/results recorded; no secret or placeholder production behavior; affected specifications in `.agent/` updated; code reviewed for scope and data integrity; any unresolved deviation explicitly reported. No source code generation is claimed by this documentation package itself.

## Suggested initial coding-agent prompt
Read `AGENTS.md`, `README.md`, and all specifications in `.agent/` before changing files. Treat v0.3.1 as the accepted baseline if I approve it. Inspect the repository and implement M0–M1 first. Build working code, real migrations and validated Phase 1 curriculum, not placeholders. Run the relevant tests and report actual commands, results, changed files, blockers and remaining work. Do not introduce external infrastructure beyond Supabase and optional AI or alter business rules silently. After each milestone, proceed only when its acceptance criteria are satisfied; report any material conflict before implementing the affected behavior. Continue through M2–M7 incrementally until the local learning platform and full course are complete.

## Additional acceptance checks for v0.3.1
| Case | Expected |
|---|---|
| T21 pending review vs new attempt | One operation wins; other is rejected by server/RPC; no overlapping state transition. |
| T22 historical review | Earlier review cannot overwrite newer weakness evidence or regress existing mastery. |
| T23 evaluation retry | Same immutable attempt requeued and claimed once; no auto retry or duplicate revision. |
| T24 invalid/missing schema | Not ready with actionable error; no runtime DDL or fallback DB. |
| T25 secret-only config | Backend works with SUPABASE_URL and SUPABASE_SECRET_KEY, no publishable key/JWKS required; verify no secret in browser assets or logs. |

## Owner-only prerequisites
The agent must generate migration files and document their exact order, not ask the owner to design SQL. The owner applies the SQL via hosted Supabase SQL Editor, configures root `.env` with a newly rotated secret key, and optionally configures an AI provider. Do not automatically modify the learner project with destructive SQL or run integration tests against it. If credentials or schema are unavailable, still implement all independent code and testable behavior; explicitly identify the blocked checks and resume once owner prerequisites are satisfied. Full-course completion requires M6, not just the Phase 1 vertical slice.
