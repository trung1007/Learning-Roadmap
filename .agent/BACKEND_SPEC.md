# Backend and API specification

Go REST, prefix `/api/v1`, JSON UTF-8 except SSE and export. Implement standard errors `{ "error": { "code": "LESSON_LOCKED", "message": "...", "request_id": "...", "details": {} } }`. Success responses are JSON objects; lists use `{items:[...],next_cursor:null}`. Stable IDs are strings; times UTC; JSON field names snake_case. Validate IDs against manifest; max JSON body 256 KiB, mentor text 8,000 chars, lab evidence 20,000 chars, assessment answer 8,000 chars, review reason 1,000 chars. Bound list limit 1–100 default 30; cursor opaque. Reject unknown mutation fields and malformed payloads. No secrets, private snapshots or provider error bodies in responses. Return 400 validation, 403 access/lesson locked/assessment active, 404 missing, 409 invalid state/idempotency conflict, 429 quota, 503 dependency unavailable, 500 unexpected error. Use 201 create, 202 queued, 200 reads/updates; no fake success. Health may return 503 when DB/curriculum not ready; AI availability separate.

## Read DTOs
- LessonSummary: id, phase_id, title, order, objectives [{id,text,critical}], prerequisite_ids, published, availability (available/locked/coming_soon/mastered), lock_reason, state (BR-02 or null if no progress).
- LessonDetail: summary plus version, body_markdown, lab summaries [{id,title,required,completed}], section IDs, study_completed, resume_section. No private assessment fields.
- Dashboard: current_lesson (summary or null), next_action (start/study/lab/assess/resume_assessment/retry_evaluation/remediate/coming_soon/course_complete), mastered_count, total_count, published_count, phase summaries, recent_attempts, weaknesses.
- Attempt: id, lesson_id, version, status, questions [{id,type,prompt,options [{id,text}] for MCQ}], saved_answers [{question_id,answer}], created_at, submitted_at, error_code, result (null until graded). Result contains score,max_score,passed,critical_pass, question feedback [{question_id,score,max_score,feedback,objective_ids}], weakness summaries, revision history with disagreement. No private rubric anchors or keys on active attempts; post-grade feedback may explain correct reasoning.
- Settings: lab_os, english_correction, ai_status (enabled/disabled/misconfigured/quota_exhausted), usage_today, daily_limit.

## Endpoints
| Method/path | Input / outcome |
|---|---|
| GET /health | DB/curriculum readiness, AI status; no internal paths |
| GET /dashboard | Dashboard |
| GET /roadmap | version, phases [{id,title,order,lessons:LessonSummary[]}] |
| GET /lessons/{id} | LessonDetail; locked/unpublished -> 403 |
| POST /lessons/{id}/start | {} -> LessonDetail; idempotent, mastered read-only |
| PUT /lessons/{id}/resume | {section_id} -> LessonDetail |
| POST /lessons/{id}/study-complete | {} -> LessonDetail; idempotent |
| GET /lessons/{id}/labs/{lab_id} | title, required, body_markdown, environment, evidence_text, attested_at, review_text |
| PUT /lessons/{id}/labs/{lab_id}/evidence | {evidence_text} -> lab detail; learner-reviewed redacted text |
| POST /lessons/{id}/labs/{lab_id}/complete | {attested:true} -> lab detail + lesson state |
| POST /lessons/{id}/labs/{lab_id}/review | {confirm_external_send:true} -> lab detail with AI review; if AI unavailable leave evidence intact |
| GET /lessons/{id}/mentor/messages | paginated chronological messages, thread id; older pages via cursor |
| POST /lessons/{id}/mentor/messages | {client_message_id,mode,text,confirm_external_send:true} -> SSE stream (below) |
| POST /lessons/{id}/attempts | {confirm_external_send:true} with Idempotency-Key -> 201 Attempt; if active exists return existing attempt (200) |
| GET /attempts/{id} | Attempt |
| PUT /attempts/{id}/answers/{question_id} | {answer:{kind:"choice" or "text" or "skip",value?:string}} -> saved answer; DRAFT only |
| POST /attempts/{id}/submit | {} with Idempotency-Key -> 202 Attempt; already submitted -> current attempt |
| POST /attempts/{id}/cancel | {} -> Attempt; DRAFT only |
| POST /attempts/{id}/retry-evaluation | {} -> 202 Attempt; EVALUATION_ERROR only |
| POST /attempts/{id}/review | {reason} -> 202 review status; one request per graded attempt |
| GET /history | paginated attempts and review status; optional lesson_id |
| GET /weaknesses | items of objective_id,lesson_id,status,evidence_summary,updated_at |
| GET /settings | Settings |
| PATCH /settings | {lab_os?,english_correction?} -> Settings |
| GET /export | JSON attachment, documented schema version |

All paths relative to `/api/v1`. Before serving lesson-specific content or mutation, enforce availability and state. Mastered lessons permit reading and mentor practice but no formal attempt or progress regression; lab records are read-only after mastery. For available not-started lessons, UI calls start before editing progress/labs/mentor. Locked metadata is available through roadmap only. History returns persisted records independent of current AI availability. AI actions require explicit confirmation for user-submitted external text; assessment start screen explains submission sends answers to configured provider, with explicit consent captured on start (persist `confirm_external_send:true` in attempt metadata; reject false). Provider disabled still permits drafting with notice; submit queues then yields evaluation error if free-text needs provider. Never issue provider calls if consent absent. A review request uses the same consent and snapshot.

## Streaming mentor protocol
Response `Content-Type: text/event-stream`, `Cache-Control: no-cache`; events `start` {message_id}, `delta` {text}, `done` {message_id,usage?}, `error` {code,message}. Persist user message exactly once by client_message_id, assistant record streaming then complete or interrupted; duplicate client_message_id returns 409 with existing message ID (client reloads history, does not issue second charge). Store accumulated partial assistant text on interruption; label partial. Reject concurrent stream for same thread. Handle browser cancellation, timeout and graceful shutdown; no silent automatic resend. On startup mark stale streaming messages interrupted. Redact known secret patterns before persistence/provider; preview evidence locally; no arbitrary command or file access.

## Evaluation worker
Poll SUBMITTED and pending review rows at bounded interval (default 1s), claim atomically, score MCQ locally, request structured grading for free text (one bounded call per attempt where size permits), validate each criterion and exact question coverage, compute policy in Go, commit transaction per DB spec. On malformed/timeout/quota response set recoverable error. UI polls attempt status (2s while pending, stop on terminal/error or navigation); no external job broker. Pending review status included in attempt response. Review error is terminal for that single review request; original grade retained. Never retry provider automatically. All provider interactions pass through quota, timeout and redaction adapter.

## Supabase persistence adapter
Implement typed HTTPS Data API client in internal/storage; configuration SUPABASE_URL and SUPABASE_SECRET_KEY server-only, fixed origin, `apikey` header, bounded timeouts, no redirects. Check schema version and acquire fenced lease before serving learning operations. Use RPCs defined in DATABASE_SCHEMA for atomic writes and state checks, never a sequence of independent REST mutations for an atomic workflow. Keep provider calls outside RPCs; use idempotency/state reconciliation for ambiguous timeouts. Fail closed on missing credentials, schema mismatch, outage or lost lease; no local DB fallback. Readiness and API errors expose only safe actionable status. Do not run DDL at startup. Runtime storage requires only project URL and secret key; one-time schema application is through hosted SQL Editor. Integration checks require separately configured hosted test project, not learner credentials.

## Service tests
Test direct locked API requests, double start/submit, concurrent tabs, skipped answers, critical gate, invalid/missing criterion scores, worker crash recovery, failed review, successful fail-to-pass review, monotonic mastery, private answer leakage, invalid origins, traversal, export, DB restart and AI disabled paths. Use fake provider only inside tests with deterministic fixtures and explicit assertions.

## Contract clarifications (v0.3.1)
- Answer union: choice requires exactly one valid option ID as `value`; text requires nonempty trimmed `value`; skip omits `value`. Reject an invalid type for the question. Never serialize private correctness or rubric fields in an active attempt.
- A retry requeues the same frozen attempt as SUBMITTED; claim it with the normal worker RPC. Review and new attempt operations use the common row lock and BR-11 gates; return 409 with `REVIEW_PENDING` or `ASSESSMENT_ACTIVE` as applicable. Return effective result separately from original/review revisions, and never allow old revisions to overwrite newer weakness evidence.
- With valid local configuration but an unavailable hosted service or unapplied schema, serve only safe health/readiness information and 503 on state-dependent routes; do not initialize data or acquire a lease until schema validation succeeds. Prefer bounded reconnect attempts or an explicit restart with instructions. Missing/invalid config may exit immediately. Never report ready before lease, curriculum and learner initialization succeed.
- Go storage sends `apikey: <SUPABASE_SECRET_KEY>` to the fixed hosted HTTPS origin. A modern secret key is not a JWT; do not send it as a bearer token. Do not require a publishable key, JWKS, database password or browser Supabase SDK. Read `.env` server-side; only proxy destination and safe public settings reach frontend runtime.
