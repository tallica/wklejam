# Development

Setting up, building and testing wklejam. Design is in
[ARCHITECTURE.md](ARCHITECTURE.md); working rules are in
[AGENTS.md](../AGENTS.md).

## Prerequisites

`git`, `make`, and Node.js for `npx`, which runs Prettier.

<!-- Add the project's own tools and the versions needed. -->

## Layout

```
.
├── docs/        topic docs, runbooks, templates
├── scripts/     helper scripts
└── ...
```

## Make targets

| Target                          | What it does                                                      |
| ------------------------------- | ----------------------------------------------------------------- |
| `make check`                    | With `make fmt-check`, the gate before every commit; CI runs both |
| `make lint`                     | Linters                                                           |
| `make test`                     | Tests                                                             |
| `make fmt`                      | Format the tree; Prettier wraps Markdown at 80 columns            |
| `make fmt-check`                | Fails if Prettier would change anything; CI runs it               |
| `make release-notes TAG=vX.Y.Z` | Print a version's CHANGELOG section                               |

## Testing

<!-- What is unit-tested, what needs real hardware or services, and
the manual checklist to run before shipping. -->

## Go targets

Go and golangci-lint are prerequisites too: `make check`, `make fmt` and every
target below need them, and `make release-snapshot` also needs GoReleaser.
`make fmt` runs golangci-lint's formatters before Prettier, and `make lint` is
what checks Go formatting.

| Target                  | What it does                                    |
| ----------------------- | ----------------------------------------------- |
| `make run`              | Run from source with version stamping           |
| `make build`            | Static binary in `bin/`                         |
| `make install`          | Version-stamped binary into `$GOBIN`            |
| `make race`             | Tests with the race detector                    |
| `make audit`            | govulncheck: vulnerabilities the code can reach |
| `make notices`          | THIRD_PARTY_NOTICES.md from the linked modules  |
| `make notices-check`    | Fails if THIRD_PARTY_NOTICES.md is stale        |
| `make release-snapshot` | Local GoReleaser dry run into `dist/`           |
