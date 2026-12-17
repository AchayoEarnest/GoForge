# GoForge Academy

**Learn. Code. Debug. Build. Compete.**

A partial but working build of the GoForge specification: accounts, a multi-language
editor, beginner courses and quizzes, real sandboxed execution (Go, Python,
JavaScript, TypeScript), server-side grading, XP and achievements, saved projects,
institutions and classes with assignments and feedback, competitions, discussions,
certificates and a basic admin page.
Most of the specification is **not built yet**: see [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md).

## Run it

Needs Docker with Compose (Docker Desktop on Windows or macOS) and `make`.

```sh
cp .env.example .env     # then edit the passwords
make images              # build the four sandbox images
docker compose up --build
```

Open http://localhost:3000. With `SEED_DEMO=true`, sign in as
`student@goforge.local` or `admin@goforge.local` with your `DEMO_PASSWORD`.
The admin account unlocks the Admin page (languages, moderation, new challenges and competitions). Set SMTP_* in `.env` to send real email.

On Windows without `make`, run the image loop from the Makefile by hand:
`docker build -t goforge-runtime-go runtimes/go` (then python, javascript, typescript).

> **Not yet verified:** the Dockerfiles and Compose file have never been built
> (the development environment could not reach Docker Hub). Expect to fix small
> issues on first run. Do not expose this setup to the internet.

## Layout

| Path | Contents |
|---|---|
| `cmd/api`, `cmd/worker` | HTTP API and execution worker (separate processes) |
| `internal/language` | Language registry and adapters |
| `internal/sandbox`, `internal/judge` | Isolation and grading |
| `internal/app`, `internal/httpapi` | Domain logic and HTTP layer |
| `database/` | SQL migrations and challenge seeds |
| `apps/web` | Next.js frontend |
| `runtimes/` | Sandbox images |
| `docs/` | Architecture, database, security, API |

## Tests

`make test` runs unit tests only. `make test-all` also runs real programs in the
sandbox and the end-to-end API tests; see the Makefile for what it needs.
