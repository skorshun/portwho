# Architecture

Small and boring on purpose: `main` calls a few functions one after another. No framework, no interfaces, no goroutines (ADR-0003).

## Flow

```
portwho 3000
  │
  main
   ├─ sockets.FindPID(3000)     → pid               Linux: /proc   macOS: lsof
   ├─ process.Get(pid)          → name, cmd, user, cwd
   ├─ gitinfo.Find(cwd)         → repo, branch, commit
   ├─ docker.FindByPort(3000)   → container          (only if Docker is running)
   └─ print text or JSON
```

If a step fails, `main` remembers the error as a warning and moves on. The user gets everything that could be found, plus a short note about what could not (for example "cwd: permission denied, try sudo").

For a PHP developer: think of a controller action that calls four services in a row and wraps each call in `try/catch`, so one failing service does not break the page.

## Packages

```
cmd/portwho/
  main.go          reads arguments, calls the packages, picks the exit code
  output.go        text and JSON output
internal/
  sockets/         port → PID          (sockets_linux.go, sockets_darwin.go)
  process/         PID → name, cmdline, user, cwd
  gitinfo/         directory → repo root, branch, commit
  docker/          port → container    (M5)
  kill/            TERM → wait → KILL  (M6)
  */testdata/      fixtures of each package: /proc files, lsof output, Docker JSON
```

Each package returns its own small struct (`process.Info`, `gitinfo.Info`, …). `main` keeps them in one result struct for printing.

## Two platforms without interfaces

`sockets_linux.go` and `sockets_darwin.go` both define `FindPID`. Go compiles only the file that matches the target OS, so callers never know which one runs.

## Testing

Every parser takes text, not a path:

```go
func parseProcNet(r io.Reader) ([]entry, error) // tested with fixtures from internal/sockets/testdata/
func FindPID(port int) (int, error)              // opens /proc/net/tcp and calls the parser
```

So most tests are plain table tests on strings and run on any OS. A parser file has no `_linux` suffix: parsing text works everywhere, only *opening* `/proc` is Linux-specific.

Fixtures live in a `testdata/` folder **next to the package** (`internal/sockets/testdata/`). `go test` runs each package's tests inside that package's folder, so a test simply opens `testdata/proc_net_tcp.txt`. The Go tool also ignores folders named `testdata` when looking for packages.

Fixtures are real output captured from a Linux container, for example:

```bash
docker run --rm busybox sh -c 'httpd -p 0.0.0.0:3000 && sleep 1 && cat /proc/net/tcp'
```

### Folder trees: pass the root as a parameter

Some code walks a folder tree instead of parsing one file, like the scan of `/proc/*/fd`. Such a function takes the root folder as a parameter:

```go
func findPIDByInode(procDir string, inode uint64) (int, error) // tests pass a t.TempDir(), FindPID passes "/proc"
```

The test builds a tiny fake `/proc` in `t.TempDir()`: folders `123/fd/` with symlinks like `3 -> socket:[48213]` made by `os.Symlink`. A symlink may point to a target that does not exist, so this works on macOS too, and the file needs no `_linux` suffix.

Problems hit while writing these tests:

- **Permission denied cannot be tested as root.** The test makes a folder unreadable with `chmod 000`, but root reads it anyway, and `make test-linux` runs as root inside Docker. The test calls `t.Skip` when `os.Getuid() == 0`; it still runs on macOS and in CI.
- **`t.TempDir` cannot delete an unreadable folder.** The test registers `t.Cleanup` that gives the permission back. Cleanups run in reverse order, so this one runs before `t.TempDir` deletes the tree.
