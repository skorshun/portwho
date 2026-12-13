# Roadmap

Small steps; each one ends with something you can run.

## M0 — Skeleton

- [x] `go mod init`, `cmd/portwho/main.go` (empty `main`)
- [x] Makefile, golangci-lint config, CI that runs vet, lint and tests ([docs/development/](development/README.md))
- [ ] `portwho --version`

## M1 — Port → PID (Linux)

- [ ] Parse `/proc/net/tcp`: find the LISTEN line for the port, take the inode
- [ ] Scan `/proc/*/fd` for that inode → PID
- [ ] Add `/proc/net/tcp6`
- [ ] Integration test: `net.Listen` in the test, `FindPID` returns `os.Getpid()`

## M2 — Process and cwd

- [ ] Name, cmdline, user, cwd from `/proc/<pid>/`

## M3 — Git

- [ ] Find `.git` upwards, read branch and commit (`HEAD`, `refs/heads`, `packed-refs`)
- [ ] Tests on small fake `.git` folders in `t.TempDir()`

## M4 — Output → **v0.1.0**

- [ ] Text output, `--json`, exit codes, "try sudo" hint
- [ ] README with real output; tag `v0.1.0`

## M5 — Docker

- [ ] Port → container via `GET /containers/json`
- [ ] Compose working dir → git

## M6 — Kill → **v0.2.0**

- [ ] Confirm, `SIGTERM`, wait a few seconds, `SIGKILL` if still alive; `-y`, `-f`
- [ ] Refuse PID 1 and portwho itself
- [ ] Container → `docker stop` instead of a signal

## M7 — macOS → **v0.3.0**

- [ ] `FindPID` and cwd via `lsof`

## M8 — Release → **v1.0.0**

- [ ] goreleaser binaries, `go install`, README with a GIF

## Later

Good ideas from the original plan, parked so they don't slow down v1. Pick one only after v1.0 and only if you want it.

- Several ports at once; `portwho ls` (all listening ports); `portwho check`
- UDP; established connections (`--all`)
- Colors, tree view, process uptime, parent chain (`npm ← zsh`)
- `--dirty` (uncommitted changes), git remote, git worktrees and submodules
- `kill --tree` (whole process group), `--signal`, `--timeout`
- Ports with **no** host process (Docker `userland-proxy: false`) — found only via the Docker API
- Container lookup via `/proc/<pid>/cgroup`; Docker contexts (colima, OrbStack)
- Shell completion, Homebrew tap
- systemd unit, `portwho wait`, TUI, Windows
- macOS via `libproc` (cgo); `portwho-lite.c` in C for comparison
