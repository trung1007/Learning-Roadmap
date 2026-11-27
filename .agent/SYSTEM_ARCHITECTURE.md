# System architecture

Baseline v0.3.1 — proposed local implementation.

## Decisions
- Monorepo, two processes: Next.js App Router + TypeScript/Tailwind/shadcn/ui; Go modular monolith REST backend using net/http and a typed Supabase Data API adapter over HTTPS. Runtime needs no PostgreSQL connection string or database password.
- Choose compatible maintained toolchain versions, pin dependency lockfiles and document the tested versions. No requirement for Docker, Redis, NATS, a local PostgreSQL server, Kubernetes or CI at startup. Hosted Supabase is required.
- Backend is the sole owner of database, curriculum access, grading policy and AI credentials. Frontend is presentation only.
- Browser uses `/api/v1/...` on the frontend origin. Next.js server-side proxy streams to Go without buffering, propagates cancellation/status, forwards only necessary headers; no client-selectable target. Backend binds 127.0.0.1. Both server processes reject non-loopback host configuration. Next.js allowed hosts/origins restricted; validate browser mutation Origin, reject cross-site requests, no wildcard CORS. Backend checks configured web origin on browser-facing requests; proxy preserves origin, validates host, and sets internal target Host. CLI/internal health checks are read-only exceptions. No auth because loopback-only single trusted OS user; other local processes/users remain a residual risk. Do not expose ports to LAN or tunnels.

```mermaid
flowchart TD
    Browser[Browser 127.0.0.1:3000] --> Web[Next.js UI and fixed API proxy]
    Web --> API[Go REST 127.0.0.1:8080]
    API --> Learning[Learning and grading services]
    Learning --> DB[(Supabase hosted PostgreSQL via HTTPS)]
    Learning --> Content[Versioned Markdown and private assessment JSON]
    Learning --> Mentor[AI provider adapter]
    Mentor --> LLM[Configured remote or local AI API]
```

## Target repository layout
```text
infrastructure-learning/
  AGENTS.md
  README.md
  Makefile
  .env.example
  .gitignore
  .agent/                       # authoritative project specifications
  frontend/
    app/                        # routes and same-origin API proxy
    components/                 # UI and feature components
    lib/                        # typed API client, validation
    tests/
    package.json
    package-lock.json
  backend/
    cmd/server/main.go
    internal/config/
    internal/httpapi/
    internal/curriculum/
    internal/learning/
    internal/assessment/
    internal/mentor/
    internal/storage/
    internal/platform/           # logging, clock, IDs
    migrations/                 # ordered hosted PostgreSQL SQL scripts
    go.mod
    go.sum
  curriculum/
    manifest.json
    phase-01/<lesson-id>/lesson.md
    phase-01/<lesson-id>/lab-01.md
    phase-01/<lesson-id>/assessment.private.json
    ...
  exports/                      # optional ignored JSON exports; no local DB
  scripts/                      # local setup/dev/check scripts
```

## Responsibilities and dependencies
HTTP handlers parse inputs, enforce local access and call services. Learning/assessment own rules; repository interfaces hide database queries. Curriculum loader validates manifest/content and provides read-only typed structures. Mentor adapter only returns typed text/evaluations; it has no repository mutation or command execution capability. Grading service combines deterministic scoring and validated provider output, then writes authoritative state atomically. Keep transaction boundaries within services/storage, never inside HTTP or model prompts. Frontend uses typed HTTP responses; no direct DB or private content imports.

## Runtime and lifecycle
Startup validates environment and HTTPS project URL, checks remote schema version (no runtime migrations), validates curriculum, acquires remote fenced runtime lease, initializes learner and recovers interrupted work, then serves API. Missing AI config is nonfatal; missing Supabase config/schema or unavailable DB blocks readiness with actionable logs. Graceful shutdown cancels work, then releases lease. Renew lease and stop writes/work on lease loss; see DATABASE_SCHEMA. Worker claims work via atomic RPC; no external queue. Never call AI within a database transaction. On temporary database outage return 503; no optimistic success or local fallback.

## Persistence and security
Supabase holds all authoritative learner data. Use server-only secret key in apikey header for the fixed HTTPS Data API origin; no browser SDK or public grants. Restrict redirects, enforce bounded timeouts, and never log credentials. Enable RLS and revoke anon/authenticated access, including RPC EXECUTE. Use single database-function calls for atomic mutations. Backup through hosted plan capabilities; local JSON export is not a full DB backup. Private curriculum must not be bundled into frontend/public assets. Resolve files beneath fixed curriculum root and validate relative paths, rejecting traversal/symlinks escaping root. All rendering treats content and AI output as untrusted. Use bounded HTTP timeouts (stream-specific exception), request IDs and sanitized logs.

## Future evolution
Only when explicitly requested: containerize existing services; deploy on Kubernetes as a lab. No speculative abstraction beyond a clear storage interface and AI provider adapter.
