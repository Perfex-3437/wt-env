# wt-env

A lightweight, local-first Go CLI for solo and indie developers who run multiple
Git worktrees at the same time and want isolated `.env` files without manually
reassigning development ports.

`wt-env` is intentionally small. It is not an enterprise secrets platform or a
team environment-management service. It is a practical desktop utility for one
developer working across parallel branches.

## Release positioning

Current release: **v0.1.0-beta**

Target users:

- Solo developers
- Indie hackers
- Small side-project teams
- Local full-stack developers using parallel Git branches

The standalone binaries do not require Go at runtime, but they do require Git to
be installed and available on `PATH`.

The Linux binary has been tested in a Linux environment. The Windows binary is
cross-compiled for Windows amd64 and should be tested on Windows before relying
on it for an important project.

## Build

Build for the current platform:

```bash
go build ./...
```

Build standalone Linux and Windows binaries:

```bash
make all
```

This creates:

```text
bin/wt-env-linux
bin/wt-env-windows.exe
```

The Makefile uses standard Go cross-compilation flags:

```bash
GOOS=linux GOARCH=amd64 go build -trimpath -o bin/wt-env-linux .
GOOS=windows GOARCH=amd64 go build -trimpath -o bin/wt-env-windows.exe .
```

## Core workflow

Run these commands from a Git repository:

```bash
# Detect the repository root and base .env, then create .wt-env.toml.
wt-env init

# Create ../feature/login from the existing feature/login branch and copy .env.
wt-env add feature/login

# Show all active worktrees.
wt-env list

# Propagate master .env changes without overwriting local overrides.
wt-env sync
```

`wt-env init` writes:

```toml
version = 1
base_env = ".env"
```

If the repository has no `.env`, initialization succeeds with a warning. `wt-env add` and `wt-env sync` will then return a helpful error until the base file exists.

## Commands

### `wt-env init`

- Finds the repository root using `git rev-parse --show-toplevel`.
- Checks for an existing `.env` in that root.
- Creates `.wt-env.toml` in the repository root.
- Refuses to overwrite an existing configuration.
- Supports `-config /path/to/config.toml`.

### `wt-env add <branch>`

Runs the equivalent of:

```bash
git worktree add ../<branch> <branch>
```

Then copies the configured base `.env` into the new worktree. The copy is installed with mode `0600`. If the worktree path already exists, the command stops before invoking Git. If Git rejects the branch or worktree, the command prints the Git error. If environment copying fails after worktree creation, the newly created worktree is removed.

Before finishing, `add` offsets numeric environment variables whose names end in `PORT` by the number of active worktrees that existed before creation. Comments, blank lines, non-port variables, and non-numeric port values are preserved. A `.wt-env.base` sidecar records the generated values for future safe synchronization; add `.wt-env.base` to the target repository’s ignore rules.

### `wt-env sync`

`sync` scans all active worktrees and propagates changes from the master repository’s configured base `.env`.

For worktrees created by `wt-env add`, the `.wt-env.base` sidecar lets the command distinguish managed values from local overrides:

- Values that still match the last managed baseline are updated from master.
- Worktree values changed locally are preserved.
- New variables from master are appended.
- Port variables are adjusted using the worktree’s stored offset.

For an existing worktree without a sidecar, `sync` is conservative: existing variables are preserved and only new master variables are appended. This avoids overwriting unknown local changes.

If an active worktree has no `.env`, `sync` initializes it from master, applies its worktree offset, and records a baseline.

## Privacy and practical limitations

`wt-env` is designed for local solo development:

- It runs Git commands locally through `os/exec`.
- It does not upload `.env` contents to a server.
- It does not encrypt, rotate, or centrally manage secrets.
- It copies environment values between local worktrees, so protect the machine and repository appropriately.
- It assumes the developer trusts the local repository, Git installation, and worktree paths.
- It does not automatically update Docker port mappings, hardcoded application ports, or external service URLs.

Do not treat `wt-env` as a replacement for a dedicated secrets manager when working in a team,
shared machine, CI environment, or production infrastructure.

## Support scope

The beta release is intended to be straightforward to install and use for common solo-project
workflows. Support should focus on:

- Installation and PATH issues
- Git worktree command failures
- `.env` merge behavior
- Port-offset behavior
- Reproducible bugs on supported Linux amd64 and Windows amd64 environments

There is no hosted service, account system, telemetry, or lifetime update promise attached to the
local binary. Future versions may be sold separately.

Example:

```dotenv
# master .env
PORT=3010
API_URL=https://new.example
NEW_FLAG=true
```

A worktree with a local `API_URL` override becomes:

```dotenv
PORT=3011
API_URL=https://local.example
NEW_FLAG=true
```

### `wt-env list`

Reads active worktrees from:

```bash
git worktree list --porcelain
```

Then prints a table with branch name, worktree path, and `clean`, `dirty`, or `unavailable` status. Use `-repo /path/to/repository` to inspect another repository.

## Structure

```text
wt-env/
├── .gitignore
├── .wt-env.toml.example
├── Makefile
├── README.md
├── go.mod
├── main.go
├── cmd/
│   ├── root.go
│   ├── init.go
│   ├── add.go
│   ├── sync.go
│   └── list.go
└── internal/
    ├── config/
    │   └── config.go
    ├── env/
    │   ├── env.go
    │   ├── merge.go
    │   ├── merge_test.go
    │   ├── ports.go
    │   └── ports_test.go
    └── git/
        └── git.go
```
