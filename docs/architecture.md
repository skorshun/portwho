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
testdata/          sample /proc files, lsof output, Docker JSON
```

Each package returns its own small struct (`process.Info`, `gitinfo.Info`, …). `main` keeps them in one result struct for printing.

## Two platforms without interfaces

`sockets_linux.go` and `sockets_darwin.go` both define `FindPID`. Go compiles only the file that matches the target OS, so callers never know which one runs.

## Testing

Every parser takes text, not a path:

```go
func parseProcNet(r io.Reader) ([]entry, error) // tested with strings from testdata/
func FindPID(port int) (int, error)              // opens /proc/net/tcp and calls the parser
```

So most tests are plain table tests on strings and run on any OS.
