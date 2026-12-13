# portwho documentation

| Document | What it covers |
|---|---|
| [architecture.md](architecture.md) | How the code is laid out |
| [cli.md](cli.md) | Commands, flags, exit codes, output |
| [internals.md](internals.md) | Where the data comes from: `/proc`, `.git`, Docker API, `lsof` |
| [roadmap.md](roadmap.md) | Milestones and the "Later" list |
| [development/](development/README.md) | How we work: git workflow, Makefile, linting, CI |
| [adr/](adr/) | Why things are the way they are |

Rules:

- When behaviour, a tool or a process changes, the docs change in the same PR.
- Development docs explain not only *what* we do but *why*, and record problems we hit with their solutions.
