# CLI

## Commands

```
portwho [--json] PORT        who holds the port
portwho kill [-y] [-f] PORT  free the port
portwho --version
```

Flags go **before** the port: Go's `flag` package stops reading flags at the first plain argument.

| Flag | Description |
|---|---|
| `--json` | Machine-readable output |
| `-y` | `kill`: do not ask for confirmation |
| `-f` | `kill`: send `SIGKILL` right away instead of `SIGTERM` |
| `--version` | Print the version |

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Port is busy (or `kill` succeeded) |
| `1` | Port is free |
| `2` | Error |

So it works in scripts: `portwho 5432 > /dev/null || docker compose up -d db`.

## Output

Data goes to stdout; errors, warnings and hints go to stderr.

```
$ portwho 3000
:3000/tcp
  process  node (PID 48213), user dev
  cmd      node node_modules/.bin/next dev
  cwd      /home/dev/work/my-app
  git      my-app @ feature/auth-refresh (a1b2c3d)
```

```
$ portwho --json 3000
{
  "port": 3000,
  "pid": 48213,
  "process": {"name": "node", "cmd": "node node_modules/.bin/next dev", "user": "dev"},
  "cwd": "/home/dev/work/my-app",
  "git": {"root": "/home/dev/work/my-app", "branch": "feature/auth-refresh", "commit": "a1b2c3d"},
  "docker": null,
  "warnings": []
}
```
