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

## Run without Docker (macOS or Linux, your own machine only)

Install Go 1.24+, Node 22, Python 3, PostgreSQL 16 and Redis (on a Mac:
`brew install go node@22 python postgresql@16 redis`), start the two services,
create a database, then from the project folder:

```sh
export DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:5432/goforge'
export APP_ORIGIN=http://localhost:3000 SECURE_COOKIES=false DEV_SHOW_VERIFY_LINK=true
export SEED_DEMO=true DEMO_PASSWORD='at-least-10-characters'
export SANDBOX_MODE=local LOCAL_UNSAFE_OK=I-understand-this-is-not-a-sandbox
(cd apps/web && npm install && npm run build)
go run ./cmd/api        # terminal 1
go run ./cmd/worker     # terminal 2 (same exports)
(cd apps/web && npm start)   # terminal 3
```

**Local mode is not a sandbox.** Programs run as you, with your files and network,
and no memory limit; only the time limit and output cap still apply. Never use it
for anyone else's code or on a server. Run both `go run` commands from the project
folder so TypeScript finds its type definitions.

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
