# Security

## Execution sandbox
Each job gets a new container: no network, read-only root, uid 65534, all
capabilities dropped, no-new-privileges, Docker's default seccomp profile,
1 CPU, 256 MB (Python, JavaScript) or 512 MB (Go, TypeScript) with no swap,
128 processes, 64 KB output, tmpfs scratch space, forced removal on timeout.
Expected outputs never enter the container; comparison happens in the worker.
Commands and limits are fixed server-side.

Tested: infinite loop, memory bomb, fork bomb, output flood, network access,
writing to the root filesystem, identity and capabilities, environment secrets,
hidden-test redaction, path traversal, cross-user job access, cross-origin writes.
(Tested with a locally assembled image, on one Linux host with cgroup v1.)

## Local mode
`SANDBOX_MODE=local` runs code with no isolation (see README). It needs an explicit acknowledgement variable and the worker logs a warning. It is tested for correct results, not for containment.

## Limitations. Read before any public deployment
- Containers share the host kernel. A kernel or runtime bug can escape. Use
  gVisor (`SANDBOX_RUNTIME=runsc`, untested) or microVMs, on dedicated hosts.
- The worker holds the Docker socket, which equals root on that host. Run it on
  its own machine, or use rootless Docker.
- Tests of one submission share a container. A program could keep state between
  them and leak bits about hidden inputs through verdicts or timing.
- No disk or I/O bandwidth quota beyond tmpfs size and file-size limits.
- Fairness is only a cap of two active jobs per user over a FIFO queue.
- `pgwire` has no TLS and has had limited testing.

## Application
PBKDF2 password hashes; hashed session and email tokens; HttpOnly SameSite
cookies; Origin and Content-Type checks; parameterised SQL; React escaping;
rate limits; request size limits.

## Known gaps
No MFA, expired-session cleanup or Content-Security-Policy. Password reset, deletion and export exist but have only been tested locally. The registration limit is global (60 an hour), so one
abuser can block sign-ups. The per-email login limit can lock a user out for a
minute. Names appear on the leaderboard unless the user opts out.

## Institutions
Every class query goes through one access check; non-members get 404. Instructors see only
submissions to challenges assigned in their own classes, made after the assignment. Discussions
are locked until the reader has solved the challenge. Unreleased challenges are hidden from
non-admins. Tested in `internal/httpapi/api_test.go`.
