# Development guide

How we work on portwho: the tools, the rules, and *why* each rule exists.
Every document follows the same pattern: **what it is → how we use it → the rules → problems we hit and how we solved them**.

| Guide | What you learn |
|---|---|
| [git-workflow.md](git-workflow.md) | Branches, commit messages, pull requests, keeping `main` green |
| [makefile.md](makefile.md) | `make`: one entry point for every command; each target explained |
| [linting.md](linting.md) | `gofmt`, `go vet`, `golangci-lint`: what each one catches and how to fix findings |
| [ci.md](ci.md) | GitHub Actions: what runs on every pull request, how to read a failure |

## First-time setup

```bash
git clone git@github.com:skorshun/portwho.git
cd portwho
brew install golangci-lint   # the linter; Go and Docker you already have
make                         # list all commands
make check                   # vet + lint + test: should be green on a fresh clone
```

Tools and why we need them:

| Tool | Why |
|---|---|
| Go (version in `go.mod`) | compiler, tests, `go vet`, `gofmt` |
| GNU make | short names for long commands (`make test`) |
| golangci-lint | many linters in one binary, configured in `.golangci.yml` |
| Docker | run Linux-only tests (`/proc`) on a Mac: `make test-linux` |

## The daily loop

```bash
git switch main && git pull           # start from the latest main
git switch -c feat/version-flag       # one branch per task
# ... write code + tests ...
make fmt                              # format
make check                            # the same checks CI will run
git add -p && git commit              # small, focused commits
git push -u origin feat/version-flag  # then open a pull request on GitHub
```

Details of each step are in the guides above.
