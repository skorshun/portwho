# 0003. Plain functions, partial results

- Status: Accepted
- Date: 2026-12-13

## Context

Data comes from several places (process, cwd, git, Docker), and each can fail: no permission, Docker not installed, not a git repo. The user still wants whatever could be found. The project must stay simple for a Go beginner.

## Decision

`main` calls one function per step, in order. A failed step adds a warning to the output; the next steps still run if they have their input. No interfaces, goroutines or pipeline framework until there is a real need.

## Consequences

Easy to read and debug. If the steps ever multiply, they can be refactored later.
