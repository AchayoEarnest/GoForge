# Architecture

A modular monolith (one Go module, two binaries) plus disposable sandboxes.

```mermaid
flowchart LR
  B[Browser] --> W[Next.js] -->|/api proxy| A[Go API]
  A --> P[(PostgreSQL)]
  A -->|job id| R[(Redis queue)]
  R --> K[Worker] --> P
  K -->|docker run / exec| S[Single-use sandbox]
```

PostgreSQL is the source of truth for jobs; Redis only signals workers and holds
rate-limit counters. The worker claims a job with one conditional UPDATE, so
duplicate queue entries are harmless, and a sweeper re-queues lost ones.

## Domain boundaries
identity (`httpapi` auth) · languages (`language`) · execution (`sandbox`, `judge`,
`app/jobs`) · challenges (`app`) · learning (`app/learning`) · gamification (`app/rewards`).
Planned: organisations, projects, assessment, competitions, community.

## Language adapter contract
`Info`, `Prepare`, `Compile`, `Run`, `Format`, `Diagnose` (see
`internal/language/language.go`). To add a language: write an adapter, register
it, add `runtimes/<id>/Dockerfile`, add starters and reference solutions, and
pass the sandbox tests. The engine does not change.

## Decisions
| Decision | Why | Revisit when |
|---|---|---|
| No third-party Go modules; own `database/sql` driver (`pgwire`) and Redis client | The build environment could not fetch Go modules | Before production: move to pgx and go-redis |
| Standard library router | Method and path patterns are enough | Never, unless needs grow |
| PBKDF2-SHA256, 600k iterations | In the standard library | If memory-hard hashing is required |
| Server sessions, not JWT | Easy revocation | Multi-region |
| Client polls for results | Simple and reliable | Live competitions (SSE) |
| Docker CLI sandbox | Portable; gVisor by setting `SANDBOX_RUNTIME=runsc` | Untrusted public traffic |
| Plain React state and Tailwind | shadcn/ui, TanStack Query, Zod, Recharts not needed yet | Larger forms and dashboards |

## UI design system
Tokens in `apps/web/app/globals.css` (navy `#0B1220`, surface `#111827`, blue,
emerald; light `#F8FAFC`), dark and light themes, components `card`, `btn`,
`btn-ghost`, `field`. Verdicts always carry text, never colour alone.

## Roadmap
1. Finish the foundation: email delivery, password reset, account settings, pgx.
2. Deepen the courses: intermediate lessons and learning paths.
3. Challenge authoring and more content toward the seed targets.
4. Server-saved multi-file projects.
5. Organisations, classes, instructor tools, assessments (tenant isolation first).
6. Competitions, community, notifications.
7. Certificates, AI mentor, payments.
8. Hardening: stronger isolation, load tests, backups, monitoring, deployment.
