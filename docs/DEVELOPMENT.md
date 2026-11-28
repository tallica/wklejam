# Development

Setting up, building and testing wklejam. Design is in
[ARCHITECTURE.md](ARCHITECTURE.md); working rules are in
[AGENTS.md](../AGENTS.md).

## Prerequisites

The app is macOS-only, so development is too:

- macOS 13 or later, with the Xcode Command Line Tools
  (`xcode-select --install`) for the cgo compile of AppKit and WebKit.
- Go at the version in `go.mod`, and golangci-lint.
- Node.js with npm, for the frontend and for `npx`, which runs Prettier.
- `git` and `make`.

The Wails CLI needs no install: it is a `tool` in `go.mod`, so the make targets
run it as `go tool wails3`, at the same version as the Wails module.

## Layout

```
.
├── build/       Wails dev config and the app bundle's Info.plist
├── cmd/wklejam/ main package: wires the Wails app together
├── docs/        topic docs, runbooks, templates
├── frontend/    Svelte + TypeScript panel, built by Vite and embedded
├── internal/    the app's packages
└── scripts/     helper scripts
```

`frontend/dist/`, `frontend/node_modules/` and `frontend/bindings/` are written
by `make frontend` and not committed. Go's `//go:embed` needs `frontend/dist/`
to exist, so every make target that compiles the module builds the frontend
first.

## Make targets

| Target                          | What it does                                                      |
| ------------------------------- | ----------------------------------------------------------------- |
| `make check`                    | With `make fmt-check`, the gate before every commit; CI runs both |
| `make lint`                     | golangci-lint, and svelte-check for the frontend's types          |
| `make test`                     | Tests                                                             |
| `make fmt`                      | Format the tree; Prettier wraps Markdown at 80 columns            |
| `make fmt-check`                | Fails if Prettier would change anything; CI runs it               |
| `make release-notes TAG=vX.Y.Z` | Print a version's CHANGELOG section                               |

## Testing

<!-- What is unit-tested, what needs real hardware or services, and
the manual checklist to run before shipping. -->

## Go targets

`make release-snapshot` also needs GoReleaser. `make fmt` runs golangci-lint's
formatters before Prettier, and `make lint` is what checks Go formatting.

| Target                  | What it does                                    |
| ----------------------- | ----------------------------------------------- |
| `make frontend`         | Install npm packages and build `frontend/dist/` |
| `make bindings`         | Generate the frontend's Go bindings             |
| `make build`            | Ad-hoc signed `bin/wklejam.app`                 |
| `make run`              | Build, then run the app with logs in the shell  |
| `make dev`              | Rebuild on Go changes; Vite hot-reloads the UI  |
| `make install`          | Copy the app bundle to `~/Applications`         |
| `make race`             | Tests with the race detector                    |
| `make audit`            | govulncheck: vulnerabilities the code can reach |
| `make notices`          | THIRD_PARTY_NOTICES.md from what the app ships  |
| `make notices-check`    | Fails if THIRD_PARTY_NOTICES.md is stale        |
| `make release-snapshot` | Local GoReleaser dry run into `dist/`           |
