# Requirements

Baseline v0.3.1. All MUST requirements apply to the full local MVP; milestones may deliver subsets but must label unavailable features honestly. Proposed product defaults are specified in PRODUCT_VISION and BUSINESS_RULES.

## Functional requirements
| ID | Requirement / observable outcome |
|---|---|
| FR-01 | Initialize exactly one persistent learner in Supabase and default settings; no sign-up. |
| FR-02 | Dashboard displays current available lesson, mastered/total counts, current phase, recent attempts, weak concepts and next action. |
| FR-03 | Roadmap displays all eight phases, lesson sequence, objectives, prerequisites and availability. Locked/unpublished lesson bodies and assessments are unavailable through UI and API. |
| FR-04 | Show published lesson theory, objectives, examples, diagrams, commands, references, practice and lab links using sanitized Markdown. |
| FR-05 | Persist learner section/resume position; allow review of mastered lessons without changing mastery. |
| FR-06 | Provide teaching, practice and troubleshooting mentor modes within each lesson, with contextual responses and English correction separate from technical grading. Persist conversations and support response streaming. |
| FR-07 | Display safe lab prerequisites, platform-specific instructions, expected behavior, verification, warnings and cleanup. |
| FR-08 | Accept learner observations and terminal text; validate length, provide secret-redaction review, save submission, and optionally request AI feedback. Label all evidence self-reported. |
| FR-09 | Support explicit learner lab completion and required-lab readiness gate; optional labs do not block assessments. |
| FR-10 | Start final assessment only when eligible; display one question at a time, persist drafts and resume after refresh. Support MCQ and rubric-graded free text/troubleshooting. |
| FR-11 | Submit immutable attempt; do not disclose answers or corrective feedback until assessment evaluation completes. Store rubric, answers, grading status, feedback and policy version. |
| FR-12 | Grade MCQ deterministically and use validated AI rubric output for free text; unavailable/invalid evaluation does not pass or fail. |
| FR-13 | Apply server-side pass policy and prerequisite progression atomically; failed attempts preserve locked next lesson and supply remediation. |
| FR-14 | Support retry of failed assessments and one re-evaluation request per completed attempt; preserve historical evaluations; never manually grant mastery in MVP. |
| FR-15 | Display history and concept-level weaknesses based on rubric evidence; no invented percentage of understanding. |
| FR-16 | Preserve progress, drafts, attempts and messages across application restart. |
| FR-17 | Settings support preferred lab OS, English correction toggle and Vietnamese explanations on request. AI provider status visible; secrets never returned. |
| FR-18 | Export learning records locally as JSON, document hosted database backup/restore options for the selected plan. No destructive reset UI in MVP; document explicit backup-first reset procedure. |
| FR-19 | Gracefully disable AI actions if not configured or quota exhausted, and allow static study, local labs and existing history. |
| FR-20 | Prevent mentor from providing assessment-specific answers/hints during an active attempt for that lesson, including mode-switch attempts. |
| FR-21 | Version curriculum content; preserve attempt question/rubric snapshots across edits. Reject incompatible curriculum changes rather than silently dropping history. |
| FR-22 | Show unpublished lessons as coming soon; only verified/published content is eligible for learning. Show clear reason for every lock. |

## Non-functional requirements
| ID | Requirement / verification |
|---|---|
| NFR-01 | Bind frontend/backend to 127.0.0.1; reject disallowed Host/Origin for browser API access; no wildcard CORS. Verify with startup and HTTP tests. |
| NFR-02 | Validate input, constrain body sizes and IDs, prevent traversal and HTML/script injection. No secrets in frontend bundle, logs or export. |
| NFR-03 | Hosted PostgreSQL migrations versioned and transactional; native constraints, RLS/grants, atomic RPCs and durable committed state. No local database or runtime DDL. Verify schema at startup. |
| NFR-04 | Atomic grading + mastery; idempotent submit, no duplicate attempt from repeated request, recover interrupted evaluation. |
| NFR-05 | Proposed local performance target: p95 non-AI requests <500 ms on documented development machine and network/region, 100 warm requests with concurrency 1 and realistic seed data; record actual results. Exclude backup/export and AI operations; no invented performance claim. |
| NFR-06 | Stream mentor responses; timeout/cancellation visible; no automatic unlimited provider calls. |
| NFR-07 | Accessible keyboard interaction, visible focus, semantic headings, readable contrast, responsive layout; desktop-first. |
| NFR-08 | Reproducible setup on Ubuntu and Apple Silicon macOS, lockfiles and documented toolchain. Test on available platform, disclose untested platform. |
| NFR-09 | Structured operational logs (request ID, operation, status, duration; not raw prompts), health endpoint, useful error messages. |
| NFR-10 | Automated unit, repository, API and end-to-end tests for progression, grading, failures and persistence. |
| NFR-11 | Bounded prompt/context, request/output budget and provider timeouts; usage accounting best-effort where provider reports tokens; no promised exact costs. |
| NFR-12 | Supabase connectivity is required for learning state. Test hosted backup/restore on a separate hosted project if supported/configured; document plan restrictions and unverified checks. On outage fail closed, do not simulate persisted progress. |
| NFR-13 | No automatic shell execution, external lab runner, access to arbitrary files or network discovery. |
| NFR-14 | Redact known secret patterns locally and warn redaction is imperfect; preview before transmitting learner terminal evidence. Provider requests contain only needed context. |

## Release acceptance
See IMPLEMENTATION_PLAN gates. A demo with dummy progress or fake AI pass does not satisfy FR-11–16. The vertical slice may be accepted as an intermediate milestone, not as the complete curriculum. No public deployment or separate synchronization system is required. The same hosted project is the authoritative data source across sequential device sessions.
