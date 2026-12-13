# Makefile

## What it is

`make` is a 1970s build tool that is still everywhere. A `Makefile` maps short names (**targets**) to shell commands (**recipes**). `make test` runs whatever the `test` target says.

If you come from PHP: it plays the role of `"scripts"` in `composer.json` (`composer test`, `composer lint`).

## Why we use it

| Problem | How `make` solves it |
|---|---|
| Long commands are hard to remember: `docker run --rm -v "$PWD":/src -w /src golang:1 go test -race ./...` | `make test-linux` |
| CI and your laptop drift apart: CI runs one thing, you run another | CI calls the same `make` targets ([ci.md](ci.md)) |
| A new contributor does not know where to start | `make` with no arguments prints the list of targets |

Go itself does not need `make`: `go build` and `go test` are enough. `make` is only a thin, documented layer of shortcuts.

## Targets

Run `make` (or `make help`) to see this list in the terminal.

| Target | Command | When to use |
|---|---|---|
| `help` | prints the target list | default when you just type `make` |
| `build` | `go build -ldflags "-X main.version=…" -o bin/portwho ./cmd/portwho` | get a binary to try: `./bin/portwho` |
| `test` | `go test -race ./...` | after every change |
| `test-linux` | the same tests inside a `golang` Docker container | when you touched `*_linux.go` code |
| `vet` | `go vet ./...` twice: for macOS and with `GOOS=linux` | catches suspicious code; the Linux pass checks `*_linux.go` files, which the Mac build skips |
| `fmt` | `gofmt -w .` | rewrite all files into standard formatting |
| `lint` | `golangci-lint run` | style and bug patterns ([linting.md](linting.md)) |
| `check` | `vet` + `lint` + `test` | **before every push** — the same checks CI runs |
| `clean` | `rm -rf bin/` | remove build output |

### Why `-race`

The race detector finds two goroutines touching the same memory without synchronisation. We have no goroutines yet, but it costs nothing now and catches real bugs later (the Docker HTTP client uses goroutines internally). Always on, so we never forget it.

### Why `GOOS=linux go vet` on a Mac

Go picks files by suffix: on macOS `sockets_linux.go` is **not compiled at all**, so a typo there is invisible until CI. `GOOS=linux` tells the compiler "pretend this is Linux" — it type-checks those files without running them.

### Why `test-linux` uses Docker

`/proc` exists only on Linux. To *run* Linux code on a Mac we need a Linux machine; a container is the cheapest one.

```make
docker run --rm \
    -v "$(CURDIR)":/src -w /src \
    -v portwho-gocache:/root/.cache/go-build \
    -v portwho-gomod:/go/pkg/mod \
    golang:1 go test -race ./...
```

| Part | Meaning |
|---|---|
| `--rm` | delete the container when it exits |
| `-v "$(CURDIR)":/src -w /src` | mount the project into the container and work inside it |
| `-v portwho-gocache:/root/.cache/go-build` | keep compiled packages between runs |
| `-v portwho-gomod:/go/pkg/mod` | keep downloaded modules (and Go toolchains, if the image's Go is older than `go.mod` asks for) |
| `golang:1` | official image with the latest Go 1.x |

Problem we hit: without the two cache volumes, every run recompiles the standard library with `-race` (slow). Named volumes (`portwho-gocache`, `portwho-gomod`) survive between runs, so only changed code is rebuilt. Remove them with `docker volume rm portwho-gocache portwho-gomod` if they ever get large.

### How the version gets into the binary

```make
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)
```

- `git describe --tags --always --dirty` → `v0.1.0` on a tag, `v0.1.0-3-g7b8859d` three commits after it, just `7b8859d` before the first tag; `-dirty` is added when tracked files have uncommitted changes.
- `-ldflags "-X main.version=…"` asks the **linker** to overwrite the string variable `version` in package `main` at build time. The code only needs `var version = "dev"`; `go run` without `make` will print `dev`.
- If the variable does not exist yet, `-X` silently does nothing — that is why `make build` already works with an empty `main()`.

## Makefile syntax in 2 minutes

```make
BINARY  := portwho          # variable, assigned once
VERSION ?= $(shell ...)     # assigned only if not already set: `make build VERSION=test` overrides it

.PHONY: build test          # these are command names, not files (see below)

build: ## Build bin/portwho # target: ## text after it is what `make help` prints
	go build ...            # recipe: MUST start with a TAB, not spaces

check: vet lint test        # a target can just depend on other targets
```

Things that surprise everyone once:

| Surprise | Explanation |
|---|---|
| `Makefile:12: *** missing separator. Stop.` | A recipe line starts with spaces. It must be a **tab**. Configure your editor to keep tabs in Makefiles. |
| `make: 'test' is up to date.` | Without `.PHONY`, make thinks `test` is a *file*; if a file or folder named `test` exists, nothing runs. `.PHONY` says "always run it". |
| `$$1` inside a recipe | `$` is make's own variable sign. To pass a literal `$` to the shell (e.g. for `awk`), write `$$`. |
| `$(CURDIR)` instead of `$PWD` | `CURDIR` is make's own, reliable "directory of the Makefile" variable. |
| Each recipe line runs in a **new shell** | `cd dir` on one line does not affect the next line. Chain with `&&` on one line if needed. |

macOS ships GNU make 3.81 (from 2006); Linux CI has 4.x. Our Makefile uses only features that work in both.

## Rules

- Every target has a `## description` so `make help` stays complete.
- A new everyday command gets a target; one-off commands do not.
- CI calls `make` targets instead of repeating commands, so there is one source of truth.
- Keep recipes to plain commands. If a recipe needs `if`/loops, it probably belongs in a Go program or a script.
