# Internals

Where the data comes from, and the traps you will actually hit.

## Linux: port → PID

```
/proc/net/tcp, /proc/net/tcp6   find the line for the port in LISTEN state → socket inode
/proc/*/fd/*                    find the fd that points to "socket:[<inode>]" → PID
```

A line of `/proc/net/tcp` (header skipped):

```
sl  local_address rem_address   st ...  uid  timeout inode
0:  0100007F:0BB8 00000000:0000 0A ...  1000       0 48213
```

- `0BB8` is the port in hex: 3000.
- `0100007F` is the IP `127.0.0.1` with the bytes reversed (on amd64/arm64). For finding a port you can ignore the IP at first.
- `0A` means LISTEN.
- Check `tcp6` too: many servers listen only on `[::]`.

Scanning `/proc/*/fd`:

- `readlink` each entry; a socket looks like `socket:[48213]`.
- A process can exit while you scan: skip "no such file" errors.
- Another user's process gives "permission denied": skip it, but remember it, so you can say "try sudo" instead of "port is free".

## Linux: PID → process

| File | What to take |
|---|---|
| `/proc/<pid>/comm` | process name |
| `/proc/<pid>/cmdline` | arguments, separated by `\0` bytes |
| `/proc/<pid>/status` | line `Uid:` → user name via `os/user` |
| `/proc/<pid>/cwd` | symlink: `os.Readlink` gives the directory |

## Git: directory → branch

1. Walk up from the directory until a folder contains `.git`.
2. Read `.git/HEAD`:
   - `ref: refs/heads/main` → branch `main`;
   - just a hash → detached HEAD, no branch.
3. Commit of the branch: file `.git/refs/heads/main`; if it does not exist, find the line ending with `refs/heads/main` in `.git/packed-refs`.

## Docker (M5)

- Docker listens on a unix socket, `/var/run/docker.sock` (Docker Desktop on macOS: `~/.docker/run/docker.sock`). Talk to it with a normal `http.Client` whose transport dials that socket.
- `GET /containers/json` returns running containers; match `Ports[].PublicPort` with the port.
- The label `com.docker.compose.project.working_dir` is the project folder, so git works for containers too.
- A published port on the host is held by a `docker-proxy` process. Its cwd is useless; Docker tells the real owner. Never kill `docker-proxy`: stop the container instead (`POST /containers/{id}/stop`).
- No Docker or no access to the socket: just skip, no error.

## macOS (M7)

No `/proc`. Run `lsof` and read its output:

- port → PID: `lsof -nP -iTCP:3000 -sTCP:LISTEN -F pcu`
- cwd: `lsof -a -p <PID> -d cwd -Fn`

`-F` prints one field per line, the first letter tells the field (`p` = PID, `c` = command, `n` = name).
