---
title: "Development"
description: "Build targets, dev loop, and requirements for contributing to lazyagent."
sidebar:
  order: 4
---

## Requirements

- **Go 1.26.10+** — the minimum toolchain used by the release build.
- **Wails CLI 3.0.0** — required for desktop bindings and Linux packaging. Install it with `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`, adding `-tags gtk3` to `go install` on Linux.
- **Node.js 18+** — required only for the desktop app frontend (Svelte 5 + Tailwind 4). The TUI and API build without it.
- **macOS**, or **Linux with GTK3 + WebKitGTK 4.1 development libraries** — required for the desktop app. The TUI and HTTP API are otherwise cross-platform.

## Build targets

```bash
# Install frontend deps (first time only)
make install

# Full build: TUI + desktop app + API
make build

# TUI only — no Wails, no Node.js required
make tui

# Quick dev cycle (rebuild + relaunch tray)
make dev

# Linux desktop release artifacts: DEB, RPM, Arch package, AppImage
make linux-packages VERSION=0.13.6

# Clean all artifacts
make clean
```

All binaries land in the repository root.

## Dev loop

For TUI and API work:

```bash
make tui && ./lazyagent --tui --api
```

For tray/frontend work:

```bash
make dev
```

`make dev` rebuilds the embedded frontend, re-runs the Go build, and relaunches the tray process.

## Tests

```bash
go test ./...
```

On Linux, use `go test -tags gtk3 ./...` to test against GTK3 and WebKitGTK 4.1.

Every package with behavior under test (`internal/amp`, `claude`, `codex`, `core`, `grok`, `kimi`, `pi`, `api`, `search`, `limits`) has real fixture files that exercise parsers and provider behavior end to end. Keep the fixtures realistic — synthetic JSONL has a way of missing the edge cases that break in production.

## Repository layout

See [Architecture](architecture.md) for the full module map.

## Contributing

Pull requests and issues are welcome at [github.com/illegalstudio/lazyagent](https://github.com/illegalstudio/lazyagent). A few conventions:

- Commit messages follow the conventional-commits style (`feat:`, `fix:`, `refactor:`, `docs:`, `chore:`). Scope to the relevant package when possible, e.g. `feat(compact):`, `fix(amp):`.
- Adding a new agent means adding a provider under `internal/<agent>/` that implements the `SessionProvider` interface from `internal/core/provider.go`. For the maintenance commands to cover it, also add a mutator under `internal/compact/<agent>.go` and deletion hooks under `internal/prune/delete.go`.
- Keep the documentation in `docs/` in the same PR as the behavior change — the site at [lazyagent.dev/docs](https://lazyagent.dev/docs) tracks this repository as upstream.
