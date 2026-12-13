# Formatting and linting

Three layers, from simplest to strictest:

| Tool | What it does | Ships with Go? |
|---|---|---|
| `gofmt` | rewrites code into the one standard format | yes |
| `go vet` | finds code that compiles but is almost certainly wrong | yes |
| `golangci-lint` | runs ~100 optional linters; we enable a handful | no: `brew install golangci-lint` |

If you come from PHP: `gofmt` ≈ PHP-CS-Fixer with zero options, `go vet` + `golangci-lint` ≈ PHPStan.

## gofmt: no style debates

Go has exactly one formatting style, and `gofmt` applies it: tabs for indentation, alignment, spacing, import grouping. There are no options to argue about, so every Go project looks the same.

```bash
make fmt          # gofmt -w .   — rewrite files
gofmt -l .        # list files that are not formatted (CI-style check)
```

Tip: enable "format on save" in GoLand (Settings → Tools → Actions on Save → Reformat code + Optimize imports) and you will never think about it again.

`goimports` = `gofmt` + adds missing imports and removes unused ones. golangci-lint checks both.

## go vet: compiles, but wrong

Examples of what `vet` reports:

```go
fmt.Printf("%d", "port")        // wrong verb for the argument type
fmt.Errorf("read: %v", err)     // fine for vet, but see errorlint below
return                          // unreachable code after it
```

`make vet` runs it twice: for the current OS and with `GOOS=linux` (see [makefile.md](makefile.md#why-goos-linux-go-vet-on-a-mac)).

## golangci-lint

One binary that runs many linters in parallel, with one config file: `.golangci.yml`.

### Our configuration, line by line

```yaml
version: "2"              # config format of golangci-lint v2 (v1 files look different)

linters:
  default: standard       # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - errorlint
    - revive
    - misspell
    - bodyclose
  settings:
    revive:
      rules: [exported, package-comments, error-strings, var-naming, indent-error-flow]

formatters:
  enable: [gofmt, goimports]
```

What each linter is for:

| Linter | Catches | Why we want it |
|---|---|---|
| `errcheck` | an ignored error: `os.Remove(path)` | In Go an error is a return value; ignoring it silently hides failures |
| `govet` | the same as `go vet` | |
| `ineffassign` | a value assigned and never used | usually a logic bug |
| `staticcheck` | hundreds of bug patterns and deprecated APIs | the most valuable single linter |
| `unused` | unused functions, types, fields | dead code |
| `errorlint` | `err == ErrX` instead of `errors.Is(err, ErrX)`; `%v` instead of `%w` | our CLAUDE.md rule on error wrapping, enforced automatically |
| `revive` | missing doc comments, bad names (`userId`), `Error strings like this.` | our doc-comment rule, enforced |
| `misspell` | typos in comments and strings | public repo |
| `bodyclose` | an HTTP response body that is never closed | needed later for the Docker client: an unclosed body leaks a connection |

Why only these: each extra linter adds noise. For a learning project, every warning should teach something real. We add a linter when a real bug shows we need it.

Why `revive` has an explicit rule list: its full default set includes rules like `unused-parameter` that fire on perfectly fine code and would make you fight the linter instead of learning Go.

### What findings look like

A deliberately bad file:

```go
package demo

import (
	"errors"
	"os"
)

var ErrNotFound = errors.New("Not found.")

func Read(path string) error {
	_, err := os.ReadFile(path)
	if err == ErrNotFound {
		return err
	}
	os.Remove(path)
	return nil
}
```

`golangci-lint run` output:

```
demo.go:15:11: Error return value of `os.Remove` is not checked (errcheck)
demo.go:12:5:  comparing with == will fail on wrapped errors. Use errors.Is to check for a specific error (errorlint)
demo.go:1:1:   package-comments: should have a package comment (revive)
demo.go:8:30:  error-strings: error strings should not be capitalized or end with punctuation or a newline (revive)
demo.go:10:1:  exported: exported function Read should have comment or be unexported (revive)
```

How to read a line: `file:line:column: message (linter)`. The linter name in brackets is what you search for in the docs.

The fixed version:

```go
// Package demo shows how lint findings are fixed.
package demo

import (
	"errors"
	"fmt"
	"os"
)

// ErrNotFound is returned when the file does not exist.
var ErrNotFound = errors.New("not found")

// Read reads path and removes it afterwards.
func Read(path string) error {
	_, err := os.ReadFile(path)
	if errors.Is(err, ErrNotFound) {
		return err
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
```

### Doc comment rules (what `revive` checks)

- Starts with the name it documents: `// Read reads …`, `// ErrNotFound is …`.
- Package comment: `// Package sockets finds which process owns a port.` For `package main`: `// Command portwho …`.
- Only exported (capitalised) names need it.

### Silencing a finding: `//nolint`

```go
defer f.Close() //nolint:errcheck // read-only file, close error is irrelevant
```

Rules: always name the linter, always give a reason. A bare `//nolint` hides everything, including future real bugs. Prefer fixing the code; silence only when the linter is clearly wrong.

## Problems and solutions

| Problem | Solution |
|---|---|
| `golangci-lint: command not found` | `brew install golangci-lint`. CI pins a version (see [ci.md](ci.md)); if local and CI results differ, compare `golangci-lint version` with the version in `ci.yml` |
| Config errors after a golangci-lint upgrade | `golangci-lint config verify` checks `.golangci.yml` against the installed version |
| Linter complains about formatting | `make fmt`, then commit the formatting **separately** from logic |
| Lint passes on Mac but fails in CI on `*_linux.go` | locally: `GOOS=linux golangci-lint run` |
