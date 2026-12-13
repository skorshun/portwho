# 0005. Stop containers, never kill `docker-proxy`

- Status: Accepted
- Date: 2026-12-13

## Context

A published container port is held on the host by `docker-proxy`. Killing it breaks Docker networking while the container keeps running.

## Decision

`portwho kill` on a container port calls `docker stop` through the Docker API. For a normal process it sends `SIGTERM`, waits, then `SIGKILL`.

## Consequences

Killing is safe for containers. Requires access to the Docker socket.
