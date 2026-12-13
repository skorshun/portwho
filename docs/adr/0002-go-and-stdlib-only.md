# 0002. Go, standard library only

- Status: Accepted
- Date: 2026-12-13

## Context

Most of the work is "read a file → parse → combine". The tool should be one binary for Linux and macOS. The author wants to learn Go and how the OS works. Libraries like `gopsutil`, the Docker SDK or `cobra` would do exactly the parts worth learning.

## Decision

Go, using only the standard library and `golang.org/x/sys`. Arguments via `flag`, Docker via `net/http`, process data from `/proc` directly.

## Consequences

You write and understand every parser. More code than with libraries, but every line is yours.
