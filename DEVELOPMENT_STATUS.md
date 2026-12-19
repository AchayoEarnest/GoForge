# Development status

Last updated: 17 December 2026. Read this and check the code before continuing.

## Phases
| Phase | State | Done | Still missing |
|---|---|---|---|
| 0 Architecture | Done | Architecture, ER diagrams, security design, adapter contract, roadmap | |
| 1 Foundation | Partial | Monorepo, Next.js, Go API, PostgreSQL, Redis, migrations, register/verify/login/logout, password reset, password change, SMTP email (untested against a real provider), data export, account deletion, admin role | OAuth, avatars, fine-grained permissions, shadcn/ui |
| 2 Execution | Mostly | Job model, queue, adapters, worker, limits, cancellation, idempotency, heartbeat, isolation tests | Metrics, memory-usage reporting, stronger isolation, fair scheduling beyond a per-user cap |
| 3 Go and IDE | Partial | Monaco, multiple files, stdin, diagnostics, gofmt, server-saved projects with history and zip download | Folders, rename, resizable panels, go vet, live diagnostics |
| 4-6 Python, JS, TS | Partial | Run, diagnostics, graded tests, beginner, intermediate and advanced course each | Ruff, pytest, ESLint, Prettier, formatters, browser/DOM sandbox |
| 7 Learning | Partial | 12 courses (beginner, intermediate and advanced in each language; 100 lessons) with levels, quizzes, links to practice challenges, progress, lesson XP, course certificates | More advanced topics, learning paths, video/documents, authoring UI |
| 8 Challenges and assessment | Partial | 38 challenges in 4 languages, hidden tests, grading, admin challenge creation with scheduled release, class assignments | Timed exams, attempt limits, grading policies, the 85-challenge seed target (38 exist) |
| 9 Gamification | Partial | XP ledger, levels, 7 achievements, streaks, all-time and class leaderboards, opt-out | Missions, daily/weekly/language boards |
| 10 Projects | Partial | Saved multi-file projects, versions, export | Templates, milestones, instructor review, portfolios |
| 11 Institutions | Partial | Organisations, instructor and class join codes, classes, assignments, instructor view of assigned work, feedback, tenant isolation tests | Departments, cohorts, branding, reports, institution roles beyond admin/instructor/student, bulk student provisioning |
| 12 Competitions and community | Partial | Competitions with scheduled start, server-side ranking, hidden release; solver-only discussions, reports, moderation | Private contests, participant limits, certificates for winners, forums |
| 13 AI mentor, certificates | Partial | Verifiable certificates with QR code and public verification page | AI mentor (needs a provider account), public portfolios |
| 14 SaaS and payments | Not started | | Plans, quotas, M-Pesa and card integration (need provider accounts) |
| 15 Hardening | Started | CI file (never run), tests | Security review, load tests, backups, deployment, user guides |

## Acceptance workflows (spec part 36)
| # | Workflow | State |
|---|---|---|
| 1 | Registration | Works; real email only if SMTP is configured |
| 2 | Language selection | Works |
| 3, 4, 5 | Execution, errors, standard input | Work |
| 6, 7 | Challenge evaluation, gamification | Work |
| 8 | Multi-language comparison | Partial: static examples only |
| 9 | Project building | Works: saved multi-file projects run in the sandbox |
| 10 | Instructor management | Partial: classes, assignments (existing challenges), feedback; no course authoring UI |
| 11 | Institution management | Partial: classes and students; no departments or reports |
| 12 | Competition | Works |
| 13 | Certificates | Works for course completion |
| 14 | Security containment | Tested, with the limits in docs/security |
| 15 | Deployment | Not verified |

## Tests (17 December 2026)
All pass: unit tests; sandbox attacks (timeout, memory, fork bomb, output flood,
network, read-only filesystem, privileges, secrets); 100 lesson examples and all
starters; every reference solution (30 challenges x 4 languages); and an
end-to-end HTTP suite covering registration, grading, XP, quizzes, projects,
password reset, deletion, institutions (cross-tenant access returns 404),
assignments and feedback, notifications, certificates, competitions (early
access, ranking), discussions and admin. Production web build and type check
pass. A manual browser walkthrough passed for the main flows and the new pages
(not part of the repository). No frontend unit or accessibility tests exist.

## Local (no Docker) mode
Added `internal/sandbox/local.go`: unsandboxed execution for one person's own
machine, enabled by `SANDBOX_MODE=local` plus an acknowledgement variable.
Verified on Linux: language, lesson, starter and full end-to-end tests pass, and
the worker cross-compiles for macOS (arm64). Not run on a Mac. Containment tests
do not apply to it.

## Not verified
- `runtimes/*/Dockerfile`, `infrastructure/docker/*`, `docker-compose.yml`
  (syntax only), the CI workflow. Docker Hub was unreachable, so tests used an
  image assembled by `scripts/build-local-test-images.sh`.
- SMTP delivery to a real provider; gVisor; macOS, Windows, cgroup v2.

## Known issues
- `internal/pgwire` and `internal/redis` are hand-written because Go modules
  could not be fetched. Replace with pgx and go-redis before production.
- Any exit code 137 is reported as a memory limit.
- Streak days are UTC.
- Quizzes give per-question feedback; they are practice, not assessment.
- Lesson text has not been reviewed by a teacher.
- Joining a class lets its instructor see your progress and attempts at assigned
  challenges (the join page says so). There is no data-sharing consent beyond that.
- A class instructor sees only submissions made after the assignment was created.
- Admin accounts can only be created by the demo seed or by a database update.
- Competition scoring uses the challenge XP as points; wrong attempts add penalty minutes.
- Security gaps are listed in docs/security.

## Files
All code was created during this build. See README.md for the layout. Migrations
0001 to 0005 are in `database/migrations`.

## Next tasks
1. Build the real images, run Compose and CI; fix what breaks.
2. Replace pgwire and the Redis client with pgx and go-redis.
3. Grow the challenge library toward the 85 target; review lesson text.
4. Instructor course authoring, timed assessments, institution reports.
5. Plans, quotas and payments; AI mentor (both need provider accounts).
6. Security review, backups, monitoring, deployment guide, user guides.
