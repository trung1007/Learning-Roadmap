# Start implementation — agent prompt

Read `AGENTS.md`, `README.md`, and every Markdown document in `.agent/`. Treat v0.3.1 as the implementation baseline for this task. Inspect the repository and preserve existing unrelated work. Build the full application, not just a plan or prototype.

Keep Next.js frontend and Go backend in the same repository. Run both on loopback first. Use hosted Supabase PostgreSQL exclusively through the Go server-side Data API adapter, with `SUPABASE_URL` and `SUPABASE_SECRET_KEY` from root `.env`; no local DB, browser Supabase client, login, secret exposure, or speculative infrastructure. AI is optional at startup, but valid reasoning grades require a real provider. Do not invent results.

Follow `.agent/IMPLEMENTATION_PLAN.md` M0–M7. Start by implementing M0/M1 and validating the full Phase 1 content; complete all unblocked work in subsequent milestones, including the remaining 59 lessons and real tests. Produce actual versioned SQL migrations and a step-by-step hosted SQL Editor runbook. Do not provision or reset the learner database automatically. When owner action is required, specify exactly what is needed and continue independent work where possible.

Implement `make setup`, `make dev`, `make test`, `make lint`, `make build`, and opt-in hosted integration tests. Ensure `make dev` starts the actual application at `http://127.0.0.1:3000` and `127.0.0.1:8080`. Run relevant checks and provide actual command results. Never mark a milestone passed when a required check is blocked or unrun. At each milestone report files changed, tests/results, blockers and deviations. At handoff include the exact startup procedure, remaining owner steps, and a completed/blocked milestone checklist.
