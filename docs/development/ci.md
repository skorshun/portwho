# Continuous Integration (GitHub Actions)

## What CI is and why we need it

CI = a clean machine that builds and tests every change automatically. It answers one question on every pull request: **is it safe to merge into `main`?**

Why not just run `make check` locally?

- You forget sometimes. CI does not.
- Your Mac is not Linux. CI runs the tests on real Linux, where `/proc` code actually executes.
- Your machine has leftovers (cached files, installed tools, uncommitted files). CI starts from an empty machine, so "works on my machine" problems show up.

## Vocabulary

| Term | Meaning |
|---|---|
| **workflow** | a YAML file in `.github/workflows/`; ours is `ci.yml` |
| **trigger** (`on:`) | the event that starts the workflow: a push, a pull request |
| **job** | a group of steps that runs on one fresh machine; jobs run in parallel |
| **runner** | that machine: `ubuntu-latest`, `macos-latest` |
| **step** | one command (`run:`) or one ready-made action (`uses:`) |
| **action** | a reusable step published on GitHub, e.g. `actions/checkout` |
| **matrix** | run the same job several times with different values (here: two OSes) |
| **status check** | the green ✓ / red ✗ a job leaves on the PR |

## Our workflow, line by line

```yaml
name: CI                          # name shown in the GitHub "Actions" tab

on:
  pull_request:                   # every PR, from any branch
  push:
    branches: [main]              # and every push to main (i.e. after a merge)

permissions:
  contents: read                  # the job may read the code, nothing else
```

Why `permissions: contents: read`: by default a workflow gets a token that can write to the repository. Our CI only reads, so we give it only read access. If a malicious dependency or action ever runs inside CI, it cannot push code. This is the **least privilege** principle.

Why both `pull_request` and `push: main`: the PR run checks the change *before* merge; the `main` run confirms the merged result (two PRs can each be green and still conflict when combined).

### Job `test`

```yaml
  test:
    name: test (${{ matrix.os }})       # check names: "test (ubuntu-latest)", "test (macos-latest)"
    strategy:
      fail-fast: false                  # if one OS fails, let the other finish
      matrix:
        os: [ubuntu-latest, macos-latest]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v7       # 1. download the repository into the runner
      - uses: actions/setup-go@v7       # 2. install Go...
        with:
          go-version-file: go.mod       #    ...exactly the version from go.mod
      - run: make vet                   # 3. vet for this OS and for Linux
      - run: make build                 # 4. the binary builds
      - run: make test                  # 5. tests with -race
```

Decisions in this job:

- **Matrix of two OSes.** Linux is the main target and the only place `/proc` tests run. macOS is where you develop and will be supported later; building there catches `*_darwin.go` problems early. Public repositories get both runners for free.
- **`fail-fast: false`.** By default GitHub cancels the other matrix jobs as soon as one fails. We want to see both results: "fails only on Linux" is useful information.
- **`go-version-file: go.mod`.** The Go version is written in one place. Upgrade Go = edit `go.mod`, CI follows.
- **CI calls `make`.** The same commands as on your laptop ([makefile.md](makefile.md)); if `make check` is green locally, CI is almost always green too.

### Job `lint`

```yaml
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
      - uses: golangci/golangci-lint-action@v9
        with:
          version: v2.16.0              # pinned linter version
```

- Here we use the official action instead of `make lint`: it downloads the linter binary and caches its results between runs, so it is much faster than installing it every time.
- Lint runs only on Linux: linter results do not depend on the OS for our code, and Linux runners are the fastest.
- **Pinned version.** New golangci-lint releases add checks. Without a pin, CI could turn red one morning with no change in our code. We upgrade on purpose: change the version here, run `make lint` locally with the same version, fix findings in one PR.

### Why actions are pinned to a major version (`@v7`)

`@v7` = "latest 7.x". We get bug fixes automatically, but no breaking changes (those come only in `v8`). Larger projects pin to an exact commit hash for supply-chain safety; for us a major version is a reasonable balance.

## Reading a failed run

1. On the PR, click **Details** next to the red ✗.
2. Open the failed step (it has a red icon) and scroll to the first error, not the last line.
3. Reproduce locally with the same command: `make vet`, `make test`, `make lint`.
4. Only on Linux? → `make test-linux` reproduces it on your Mac.
5. Fix, commit, push to the same branch — CI re-runs automatically.

## Problems and solutions

| Problem | Solution |
|---|---|
| `no packages to vet` / `no packages to test`, exit code 1 | `go vet ./...` and `go test ./...` fail when the project has **no Go package at all**. We added `cmd/portwho/main.go` with an empty `main()` in the same PR as the tooling, so CI is green from the first run |
| Green on macOS, red on Linux | Linux-only code; run `make test-linux` |
| Lint red in CI, clean locally | different golangci-lint versions: compare `golangci-lint version` with `version:` in `ci.yml` |
| CI is not triggered | the file must be in `.github/workflows/` and end with `.yml`; YAML indentation errors show up in the Actions tab |
| Want to validate the workflow before pushing | `docker run --rm -v "$PWD":/repo -w /repo rhysd/actionlint:latest` |

## Next step (manual, on GitHub)

Make the checks **required** so a red PR cannot be merged: see "Protecting `main`" in [git-workflow.md](git-workflow.md#protecting-main-on-github-one-time-manual). The check names appear in the list only after CI has run at least once.
