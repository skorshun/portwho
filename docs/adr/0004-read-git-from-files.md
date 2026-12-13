# 0004. Read git from `.git` files

- Status: Accepted
- Date: 2026-12-13

## Context

We need the branch and commit. Running `git` works but teaches nothing and needs `git` installed.

## Decision

Read `.git/HEAD`, `.git/refs/heads/*` and `.git/packed-refs` directly.

## Consequences

Fast, no external program, and you learn how git stores branches. Unusual setups (worktrees, submodules) are not supported in v1.
