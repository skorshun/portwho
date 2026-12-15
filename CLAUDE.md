# portwho

CLI that answers "who holds this port?": **port → process → cwd → git branch → docker container**, plus `portwho kill 3000`.
Go, stdlib + `golang.org/x/sys` only. Linux first (`/proc`), macOS later (`lsof`).

Docs: `docs/architecture.md` (how the code is laid out), `docs/cli.md` (flags, exit codes), `docs/internals.md` (`/proc`, `.git`, Docker API), `docs/roadmap.md` (milestones), `docs/development/` (git workflow, Makefile, linting, CI), `docs/adr/` (decisions — don't contradict them, propose a new ADR instead).

Documentation is part of every change, and it is a learning tool: when Claude adds or changes a tool, rule or process, it documents in `docs/` what was done, why, and the problems hit with their solutions.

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
make              # list targets
make build        # bin/portwho, version injected via -ldflags
make test         # go test -race ./...
make test-linux   # same, inside a golang Docker container
make vet          # go vet for this OS and GOOS=linux
make fmt          # gofmt -w .
make lint         # golangci-lint run (config: .golangci.yml)
make check        # vet + lint + test — what CI runs
```

Development is on macOS (arm64), where Linux code cannot run: `make vet` type-checks `*_linux.go`, `make test-linux` runs it. CI (`.github/workflows/ci.yml`) tests on ubuntu and macos and lints on ubuntu.

## Code rules

- Linux code in `*_linux.go`, macOS code in `*_darwin.go`, same function names; Go picks the file by its suffix.
- Parsers take an `io.Reader` (or a string), so tests feed them text from the package's own `testdata/` folder (e.g. `internal/sockets/testdata/`). Opening `/proc/...` is a thin wrapper around the parser.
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

Full guide: `docs/development/git-workflow.md`.

- `main` is always green; changes go through a branch and a PR.
- Branches: `<type>/<short-description>`, type as in commits, lowercase kebab-case, **no milestone numbers**: `feat/procnet-parser`, `fix/tcp6-byte-order`, `chore/dev-tooling`.
- Conventional Commits, scope = package: `feat(sockets): parse /proc/net/tcp6`.
- Everything in the repo is in English: code, comments, docs, commits.
- Release tags at milestone ends (see `docs/roadmap.md`).

## Definition of Done

1. `make check` is green (format, vet for macOS and Linux, lint, tests with `-race`).
2. Linux code: `make test-linux` is green too.
3. New logic has a test; new flags are in `docs/cli.md`; tooling or process changes are in `docs/development/`.
