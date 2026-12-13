# Git workflow

We use **GitHub Flow**: `main` plus short-lived branches, merged through pull requests. It is the simplest flow that still gives code review and CI on every change.

## The rule behind everything: `main` is always green

"Green" means: it builds, tests pass, the linter is clean. Anyone (including future you) can clone `main` and it works.

How we keep it that way:

1. Nobody commits to `main` directly. Every change goes through a branch and a pull request (PR).
2. CI runs on every PR ([ci.md](ci.md)). A red PR is not merged.
3. You run `make check` before pushing, so CI is rarely a surprise.

## Branches

### Naming: `<type>/<short-description>`

| Part | Rule | Example |
|---|---|---|
| `type` | the same types as commit messages (see below) | `feat`, `fix`, `docs` |
| `short-description` | 2–4 words, lowercase, words joined by `-`, says **what** changes | `procnet-parser` |

Good names:

```
feat/version-flag        new --version flag
feat/procnet-parser      parse /proc/net/tcp
fix/tcp6-byte-order      bug fix
docs/ci-guide            documentation only
chore/dev-tooling        Makefile, linter, CI
test/git-fixtures        tests only
```

Bad names, and why:

| Name | Problem |
|---|---|
| `m0`, `feat/m1-procnet` | milestone numbers mean nothing outside the roadmap and go stale; the roadmap already tracks milestones |
| `sergey-work`, `wip` | says nothing about the change |
| `feat/Parse_ProcNet` | mixed case and underscores are hard to type and read |
| `feat/procnet-and-git-and-docker` | too much for one branch; split it |

### One branch = one task

A branch should be small enough to review in 10–15 minutes. If the description needs "and", it is probably two branches.

Why: small PRs are easy to review, easy to revert, and CI points at the exact change that broke something.

### Lifecycle

```bash
git switch main && git pull                # 1. fresh main
git switch -c feat/version-flag            # 2. new branch
# ... commits ...
git push -u origin feat/version-flag       # 3. publish (-u: remember the remote, later just `git push`)
# 4. open a PR on GitHub, wait for green CI, merge
git switch main && git pull                # 5. get the merged result
git branch -d feat/version-flag            # 6. delete the local branch (GitHub can delete the remote one)
```

## Commits: Conventional Commits

Format:

```
<type>(<scope>): <what changed, imperative, lowercase>

<optional body: why, not how>
```

| Type | Use for |
|---|---|
| `feat` | new behaviour for the user |
| `fix` | bug fix |
| `test` | tests only |
| `docs` | documentation only |
| `refactor` | code change without behaviour change |
| `chore` | tooling, dependencies, housekeeping |
| `ci` | CI configuration |

`scope` is the package name: `sockets`, `process`, `gitinfo`, `docker`, `kill`. Omit it for repo-wide changes.

Examples:

```
feat(sockets): parse /proc/net/tcp
fix(gitinfo): handle detached HEAD
test(process): add status fixtures
docs: explain the CI workflow
chore: add Makefile and golangci-lint config
ci: run tests on macOS
```

Rules and why:

- **Imperative mood** ("add", not "added"/"adds"): reads as "this commit will … add X". Same style as Git itself.
- **One logical change per commit.** Formatting is never mixed with logic: a diff full of whitespace hides the real change.
- **English** (public repository).
- The type tells a reader (and later, release tools) what kind of change it is without reading the diff.

### Small commits with `git add -p`

`git add -p` shows each changed hunk and asks `y/n`. It lets you split one messy working tree into several clean commits.

## Pull requests

- **Title** = the main commit message (`feat(sockets): parse /proc/net/tcp`).
- **Description**: what and why in 2–3 sentences; which roadmap item it covers; how you tested it.
- **Merge** with "Squash and merge" when the branch has messy "fix typo" commits, otherwise "Create a merge commit" or "Rebase and merge". Pick one and stay consistent; for a solo project, squash keeps `main` history one-commit-per-PR.
- Ask for a review: "review the branch" — the diff against `main` is what gets reviewed.

## Protecting `main` on GitHub (one-time, manual)

Settings → Branches → Add branch ruleset (or "branch protection rule") for `main`:

- Require a pull request before merging.
- Require status checks to pass: `test (ubuntu-latest)`, `test (macos-latest)`, `lint`.

Then GitHub itself refuses a direct push or a red merge — the rule no longer depends on discipline.

## Problems and solutions

| Problem | Solution |
|---|---|
| Started work on `main` by accident | `git switch -c feat/name` — uncommitted changes move to the new branch |
| `main` moved while you worked on a branch | `git switch main && git pull && git switch - && git rebase main` (or merge `main` into the branch) |
| Committed to the wrong branch | `git switch right-branch && git cherry-pick <hash>`, then remove it from the wrong one |
| Commit message typo in the last, unpushed commit | `git commit --amend` |
| Tags and releases | only at the end of a milestone, see [roadmap.md](../roadmap.md) |
