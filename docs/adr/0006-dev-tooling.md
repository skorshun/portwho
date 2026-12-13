# 0006. Developer tooling: make, golangci-lint, GitHub Actions

- Status: Accepted
- Date: 2026-12-13

## Context

`main` must always be green, and the same checks must run on the laptop and on every pull request. Development is on macOS, but the main target is Linux, where `/proc` code only runs there. Tooling must stay simple: it supports learning Go, it is not a goal in itself.

## Decision

- **make** is the single entry point for everyday commands (`build`, `test`, `test-linux`, `vet`, `fmt`, `lint`, `check`). CI calls the same targets.
- **golangci-lint v2** with the `standard` linter set plus `errorlint`, `revive` (a short rule list), `misspell`, `bodyclose`; formatters `gofmt` and `goimports`. The version is pinned in CI.
- **GitHub Actions**: on every PR and push to `main`, a `test` job on `ubuntu-latest` and `macos-latest` and a `lint` job on Ubuntu. Read-only permissions.
- Branch names follow `<type>/<short-description>` with the commit types; no milestone numbers.

## Consequences

- One command before pushing: `make check`.
- Linux bugs are caught in CI even though development is on macOS.
- Small linter set = few false alarms; linters are added only when a real problem calls for them.
- Upgrading golangci-lint is a deliberate PR (pinned version).
- Details: [docs/development/](../development/README.md).
