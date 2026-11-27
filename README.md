# Infrastructure Learning Platform

Personal, mastery-based Linux, networking, containers and Kubernetes learning application. This repository specification package precedes source code: commands below are target commands that the implementation agent must implement and verify, not claims that an application already exists.

## Start here
Read AGENTS.md and all authoritative specifications under `.agent/`. The consolidated implementation baseline is v0.3.1. The initial release is one local learner, one repository, eight roadmap phases, a Go backend, a Next.js frontend, Supabase hosted PostgreSQL and Markdown curriculum. The initial vertical slice contains complete Phase 1 lessons; subsequent milestones fill the remaining curriculum. Do not claim the full course is ready until all content passes its checks.

## Target developer setup
- Ubuntu or Apple Silicon macOS; Git, Make, Go, Node.js/npm installed. Pin compatible versions in the implemented repository and document them here.
- No local database server or container runtime required. A hosted Supabase project, internet access and applied SQL migrations are required; AI key is optional. Some labs need Docker or a dedicated Linux VM later.
- Create a dedicated project at https://supabase.com/dashboard. Copy its Project URL and a newly rotated server-side secret key into root `.env` (copy `.env.example` first). If a secret key was previously shared in chat or committed, revoke it; do not copy it into source or documentation. Never commit secrets. Enable the Data API for public schema. Apply the agent-generated ordered migrations in the hosted SQL Editor once, following the migration instructions below; no local database or Supabase CLI required. Backend loads configuration from repository root; frontend receives no Supabase or AI key.

```sh
make setup     # install frontend dependencies and download Go modules
make dev       # start both local processes; stop both on Ctrl+C
make test      # backend + frontend automated tests
make lint      # static checks
make build     # production-mode local build
make test-integration # explicitly configured separate hosted test project
```

Visit `http://127.0.0.1:3000`. Backend listens on `127.0.0.1:8080`. Both must remain loopback-only. Use the same hostname consistently. These ports are configurable but frontend proxy, origin validation and docs must agree.

## Environment contract
`APP_HOST=127.0.0.1`, `APP_PORT=8080`, `WEB_ORIGIN=http://127.0.0.1:3000`, `SUPABASE_URL=https://your-project.supabase.co`, `SUPABASE_SECRET_KEY=sb_secret_...`, `CURRICULUM_PATH=./curriculum`, `AI_ENABLED=false`, `AI_BASE_URL=`, `AI_API_KEY=`, `AI_MODEL=`, `AI_DAILY_REQUEST_LIMIT=50`, `AI_MAX_OUTPUT_TOKENS=1500`, `AI_TIMEOUT_SECONDS=90`. Limits are provisional defaults, not provider billing guarantees. The frontend proxy target is a private server-side setting. Fail startup for invalid host/path configuration, missing Supabase config or missing/incompatible remote schema; absent AI configuration disables AI and shows an actionable status. Never put secret keys in `NEXT_PUBLIC_*`. `SUPABASE_PUBLISHABLE_KEY` may be present but is unused; the backend must not require it or a JWKS URL. AI is disabled by default. Use the canonical browser URL `http://127.0.0.1:3000`; if using `localhost` instead, configure the exact matching origin and proxy validation consistently.

## One-time hosted schema setup
The implementation agent must generate ordered `backend/migrations/*.sql` and a migration runbook. Open Supabase SQL Editor in the dedicated learner project, review each migration, execute it in order, and verify the recorded schema version. The SQL scripts create tables, indexes, constraints, RLS/grants and transactional RPCs. They must be versioned, transactional and fail on incompatible state. Do not paste any API key into SQL. The runtime key cannot provision tables; startup only checks the version and initializes learner data via RPC. Apply upgrades the same way, with the app stopped and a backup where available. Never use a remote reset command on the learner project.

For tests, use in-memory test doubles for domain/API tests and a separate hosted Supabase test project (`TEST_SUPABASE_URL`, `TEST_SUPABASE_SECRET_KEY`) for persistence/E2E. Verify project separation before running integration tests. No local database required; without test credentials report integration checks as blocked.

Official references: [API keys](https://supabase.com/docs/guides/getting-started/api-keys), [Database functions](https://supabase.com/docs/guides/database/functions), [Backups](https://supabase.com/docs/guides/platform/backups).

## Data and safety
All learner records live in Supabase. Use the same project and compatible curriculum checkout to resume from another device; only one backend may actively use that project at a time. No local DB files. Supabase outages prevent authoritative learning operations. Export JSON for portability; use hosted backups/restore where available for the selected plan. Stop the backend before restore and back up before migrations. Never run destructive reset on the learner project. Lab commands are executed by the learner in dedicated practice environments; never use a production cluster. The platform does not execute commands.

## Documentation
| File | Ownership |
|---|---|
| .agent/PRODUCT_VISION.md | Goals and scope |
| .agent/REQUIREMENTS.md | Functional and quality requirements |
| .agent/BUSINESS_RULES.md | States, grading and progression |
| .agent/SYSTEM_ARCHITECTURE.md | Stack and repository structure |
| .agent/BACKEND_SPEC.md | API and service responsibilities |
| .agent/FRONTEND_SPEC.md | Pages and interaction behavior |
| .agent/DATABASE_SCHEMA.md | Hosted PostgreSQL schema, RPC and migration contract |
| .agent/LEARNING_ROADMAP.md | Ordered curriculum and content contracts |
| .agent/AI_MENTOR_SPEC.md | Mentor and grading behavior |
| .agent/IMPLEMENTATION_PLAN.md | Milestones and acceptance tests |

## Owner decision notes
Localhost-first and one repository supersede the earlier remote-access proposal. Supabase is the owner-requested replacement for local persistence. Next.js, the proposed passing threshold, exact lesson breakdown and AI defaults are proposed design choices. Accept this package before implementation or amend the affected documents. Source code and fully authored lessons are not included in this specification package.

## AI-disabled learning boundary
Without an AI provider you can read lessons, save progress and lab evidence, and draft assessments. Because all final assessments include technical reasoning questions, a normal final assessment requires real AI evaluation to pass; no fake score or manual unlock is provided. The UI must clearly explain this before submitting, retain drafts, and allow an evaluation error to be retried after configuration. Fully automated course progression requires a working AI provider. `make dev` does not provision the hosted schema or AI credentials.
