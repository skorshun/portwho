# portwho

> `lsof` tells you the PID. `portwho` tells you the project.

Port 3000 is busy — but which of your five open projects is holding it? portwho follows the chain **port → process → folder → git branch → docker container** and can free the port.

> **Status: early development.** Nothing is released yet. See the [roadmap](docs/roadmap.md).

## Example

```
$ portwho 3000
:3000/tcp
  process  node (PID 48213), user dev
  cmd      node node_modules/.bin/next dev
  cwd      /home/dev/work/my-app
  git      my-app @ feature/auth-refresh (a1b2c3d)
```

```
$ portwho kill 3000
node (PID 48213) — /home/dev/work/my-app @ feature/auth-refresh
Send SIGTERM? [y/N] y
Port 3000 is free.
```

For a Docker container, portwho shows the container and its compose project, and `kill` runs `docker stop` instead of killing `docker-proxy`.

## Usage

```bash
portwho 3000              # who holds the port
portwho kill 3000         # free it (asks first)
portwho --json 3000       # JSON for scripts
```

Flags and exit codes: [docs/cli.md](docs/cli.md).

## Install

Not released yet. Planned: `go install github.com/skorshun/portwho/cmd/portwho@latest`.

Linux first, macOS later.

## Development

```bash
make         # list all commands
make build   # bin/portwho
make check   # vet + lint + test, the same checks as CI
```

How we work (git, Makefile, linting, CI): [docs/development/](docs/development/README.md). How it works inside: [docs/](docs/).

## License

MIT
