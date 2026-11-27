# AGENTS.md — Implementation contract

Baseline: v0.3.1 (2026-11-27). This is the consolidated implementation baseline. The owner approved product vision v0.1.0, requested one repository, localhost-first execution, hosted Supabase with a server-side secret key and no local database, and requested the full source-code implementation guide. Other product defaults are proposed; using this package to instruct the agent authorizes them unless the owner says otherwise. Do not claim each default was individually approved.

## Mission
Implement a real personal infrastructure learning application in this repository, not a mock dashboard. Keep the Go backend and Next.js frontend together. Start with localhost; Supabase hosted PostgreSQL is required for persistence; AI provider remains optional. No local database or local Supabase stack.

## Read in order
1. `.agent/PRODUCT_VISION.md`, `.agent/REQUIREMENTS.md`, `.agent/BUSINESS_RULES.md`
2. `.agent/LEARNING_ROADMAP.md`, `.agent/AI_MENTOR_SPEC.md`
3. `.agent/SYSTEM_ARCHITECTURE.md`, `.agent/DATABASE_SCHEMA.md`, `.agent/BACKEND_SPEC.md`, `.agent/FRONTEND_SPEC.md`
4. `.agent/IMPLEMENTATION_PLAN.md`, then `README.md`.

Product scope belongs to PRODUCT_VISION; requirements to REQUIREMENTS; progression rules to BUSINESS_RULES; curriculum scope to LEARNING_ROADMAP; AI behavior to AI_MENTOR_SPEC; architecture, API, persistence and UI details to their respective specs. These documents complement one another. If a genuine conflict remains, report it and do not silently choose a conflicting behavior. Accepting this baseline authorizes the explicitly labeled defaults, not additional scope. Record material changes in the affected specifications and summarize them.

## Non-negotiable engineering rules
- Use Supabase Data API from Go only; runtime config is SUPABASE_URL and SUPABASE_SECRET_KEY. Generate versioned SQL migrations for owner application in the hosted SQL Editor; never attempt DDL with an API key. No SQLite, local database fallback, browser Supabase client or public database access. Tests that need live storage use a separate explicitly configured hosted test project; never reset the learner project.
- Inspect the existing repository before changes; preserve unrelated files and user modifications. No destructive git commands or broad rewrites.
- Use real persistence and server-side prerequisite checks; frontend state is never authoritative. Pass decisions and mastery are committed atomically through a hosted PostgreSQL RPC; next-lesson availability derives from committed mastery.
- Do not hardcode scores, pretend AI ran, fabricate terminal outputs, invent assessment results or ship placeholder lessons as complete.
- AI cannot mutate data, run commands, unlock lessons, or access arbitrary files. Provider keys remain server-side. AI output is untrusted.
- Keep static content usable without AI configuration. An unavailable AI cannot produce a passing free-text grade. Test doubles are test-only, never a live learner mode.
- No public listener, remote terminal, multi-user system, Redis, NATS, Docker or deployment infrastructure in MVP. Never use company production systems for labs.
- Do not expose answer keys/rubrics to the client during assessments. Sanitize Markdown; do not execute code snippets. Do not log secrets or full private prompts.
- Pin resolved dependencies in lockfiles; choose mutually compatible supported versions. Do not invent dependency APIs; verify locally.
- Each implementation milestone must include tests, commands actually run, outcomes, and any blocked work. Do not mark unrun checks as passing. Update README with real commands and `.env.example` with safe placeholders.
- Generate curriculum content from approved objectives with accurate explanations, safe labs, references and meaningful assessment rubrics. Do not treat the proposed lesson outline as reviewed lesson content. Do not assess future objectives.

## Workflow
Follow IMPLEMENTATION_PLAN milestone gates. Build the complete vertical slice first, then expand content. At each gate report changed files, validation, limitations and next milestone. Prefer smallest maintainable implementation over speculative abstractions. If an external credential is missing, complete all credential-free tests and report the live integration unverified. Do not claim the application is fully working without the hosted schema and credentials.

## Implementation handoff (v0.3.1)
- Start coding, not another requirements document. Implement M0 through M7 in order, completing all unblocked work. A missing hosted migration or credential blocks only the checks that require it; never bypass it with local persistence, and report the exact owner action needed. Continue independent implementation/tests if possible; do not claim the blocked gate passed.
- At delivery, list completed vs blocked milestones, real test outputs, and exact local startup instructions. All 68 lessons must have actual authored content before claiming full course completion. The original lesson breakdown was reconstructed; do not invent past mastery records.
- Never request that the owner paste secret credentials into chat or include them in generated artifacts. Read a newly rotated key from root `.env`. The optional publishable key and JWKS URL are not runtime dependencies; no Supabase Auth or browser database client in this MVP.
