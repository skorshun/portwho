# portwho

CLI that answers "who holds this port?": **port → process → cwd → git branch → docker container**, plus `portwho kill 3000`.
Go, stdlib + `golang.org/x/sys` only. Linux first (`/proc`), macOS later (`lsof`).

Docs: `docs/architecture.md` (how the code is laid out), `docs/cli.md` (flags, exit codes), `docs/internals.md` (`/proc`, `.git`, Docker API), `docs/roadmap.md` (milestones), `docs/adr/` (decisions — don't contradict them, propose a new ADR instead).

## Keep it simple — the most important rule

This is a 1/5-difficulty learning project for someone new to Go. Complexity kills the motivation to learn.

- Plain functions and structs. No interfaces, goroutines, generics or design patterns until a concrete second use forces them.
- Build only what `docs/roadmap.md` lists for the current milestone. New ideas go to the "Later" list there, not into code.
- When explaining or suggesting code, show the simplest version that works. Mention an edge case only if the author will actually hit it now.
- No new flags or commands beyond `docs/cli.md`.

## Working mode: mentor

- Logic in `internal/` is written by the author. Claude explains, gives step-by-step hints, reviews, points out bugs.
- Claude writes that logic only when explicitly asked ("write it", "do it yourself").
- Without asking, Claude may write scaffolding: Makefile, CI, linter config, `testdata/` fixtures, test skeletons, docs.
- Reviews: findings by severity (critical / major / minor / nit), each with a before → after example.
- Before a notable change: a short plan, then code.
- New `go.mod` dependencies only after the author agrees.
- Commit, push, tag or release only when explicitly asked.

## Commands

```bash
make build        # go build -o bin/portwho ./cmd/portwho
make test         # go test -race ./...
make test-linux   # same, inside a golang Docker container
make lint         # golangci-lint run
```

Development is on macOS (arm64), where Linux code cannot run:
- compile check: `GOOS=linux go vet ./...`
- Linux tests: `docker run --rm -v "$PWD":/src -w /src golang:1 go test -race ./...`

## Code rules

- Linux code in `*_linux.go`, macOS code in `*_darwin.go`, same function names; Go picks the file by its suffix.
- Parsers take an `io.Reader` (or a string), so tests feed them text from `testdata/`. Opening `/proc/...` is a thin wrapper around the parser.
- Wrap errors with context: `fmt.Errorf("read %s: %w", path, err)`. No `panic`.
- `context.Context` only where something can hang: Docker HTTP calls and external commands (`lsof`).
- One failed step does not stop the others: it becomes a warning in the output (ADR-0003).
- Data → stdout, errors and hints → stderr. Exit codes: `0` found, `1` port free, `2` error.
- Every exported identifier has a doc comment.

## Tests

- Table-driven, stdlib `testing` only, always with `-race`.
- Socket integration test: `net.Listen("tcp", "127.0.0.1:0")` inside the test; finding that port must return `os.Getpid()`.
- `kill` tests signal **only** a child the test started (`exec.Command("sleep", "60")`).
- Linux-only tests live in `*_linux_test.go`.

## Git

- `main` is always green.
- Branches: `feat/m1-procnet`, `fix/...`, `chore/...`.
- Conventional Commits, scope = package: `feat(sockets): parse /proc/net/tcp6`.
- Everything in the repo is in English: code, comments, docs, commits.
- Release tags at milestone ends (see `docs/roadmap.md`).

## Definition of Done

1. `gofmt -l .` empty; `go vet ./...` and `golangci-lint run` clean.
2. `go test -race ./...` green on macOS, and in Docker for Linux code.
3. New logic has a test; new flags are in `docs/cli.md`.
