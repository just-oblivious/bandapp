# Development

## Tech stack

- Go standard library (`net/http`, `html/template`, `log`)
- SQLite through the pure-Go [modernc.org/sqlite](https://modernc.org/sqlite)
  driver, so no cgo is needed
- [htmx](https://htmx.org) and plain CSS; no npm or front-end build step

All templates and static files (including htmx) are embedded in the binary
with `//go:embed`, so the binary is the whole application. Band and venue
logos are stored in the database and served with caching headers; lists use
small copies of raster logos, made with
[golang.org/x/image](https://pkg.go.dev/golang.org/x/image) when they are
stored.

## Project layout

```
cmd/serve/              web server entry point
cmd/seed/               fills an empty database with sample data (development only)
internal/models/        data types
internal/store/         SQLite schema and queries
internal/thumbnail/     small copies of logos for list views
internal/server/        HTTP handlers, templates, static files and MCP endpoint
build/package/deb/      Debian package build script, systemd unit, maintainer scripts
Dockerfile              container image
.golangci.yml           linter configuration
VERSION                 release version
AGENTS.md               instructions for AI coding agents (CLAUDE.md imports it)
docs/                   feature, deployment, backup, dev, build, API, MCP, agent docs
```

## Running locally

```sh
go run ./cmd/serve                 # http://localhost:8080, database ./app.db
go run ./cmd/seed                  # optional: fill a new ./app.db with sample data
```

The database is created on first start. The seed program adds fictional metal
bands, venues and festivals, with generated logos for some of them and events
both in the past and upcoming. It accepts `-db` (or `BANDAPP_DB`) like the
server, and refuses to run on a database that already has data.

## Linting and tests

```sh
make lint                          # golangci-lint, configured in .golangci.yml
go test ./...                      # only the markdown renderer has a test
```

`make lint` needs [golangci-lint](https://golangci-lint.run) v2. Besides the
standard checks it runs gosec, errorlint, revive and the SQL rows/close
checks, and checks formatting with gofmt and goimports. A finding that is a
false positive gets a `//nolint:<linter> // <reason>` comment on that line.

The only test is `internal/server/markdown_test.go`; new tests aren't added.
Check changes with `make lint` and by trying them in the running app.
[AGENTS.md](../AGENTS.md) gives AI coding agents the same rule.

See the [README](../README.md#configuration) for the `-db` and `-addr`
settings, [building.md](building.md) for builds and releases, and
[api.md](api.md) for scripting the server with curl.
