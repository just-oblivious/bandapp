# bandapp

A small web application to keep track of the live events you've been to:
the concerts and festivals you visited, the bands that played, and the venues
they took place at.

- **Events** are single-day: a date, an optional name and note, a venue, and
  the bands that played in running order. The event list shows upcoming and
  past events, newest first.
- **Bands** have a name, logo and note, and list the events they played at.
- **Venues** have a name, city, logo and note, are grouped by city, and list
  the events held there.

Band and venue names are unique ignoring case. A database from an older
version that already holds names differing only in case keeps working; the
server logs a warning at startup until those duplicates are renamed.

Every list has a search box, and every record can be created, edited and
deleted. When you add an event, band and venue names autocomplete, and a band
that doesn't exist yet is created from just its name.

The UI is a dark-themed, mobile-first (iPhone) htmx front end with a bottom
tab bar. It is a single user app without authentication; put it behind a
reverse proxy that handles access control.

## Tech stack

- Go standard library (`net/http`, `html/template`, `log`)
- SQLite through the pure-Go [modernc.org/sqlite](https://modernc.org/sqlite)
  driver, so no cgo is needed
- [htmx](https://htmx.org) and plain CSS; no npm or front-end build step

All templates and static files (including htmx) are embedded in the binary
with `//go:embed`, so the binary is the whole application. Band and venue
logos are stored in the database and served with caching headers.

## Project layout

```
cmd/serve/              web server entry point
cmd/seed/               fills an empty database with sample data (development only)
internal/models/        data types
internal/store/         SQLite schema and queries
internal/server/        HTTP handlers, templates and static files
build/package/deb/      Debian package build script, systemd unit, maintainer scripts
Dockerfile              container image
VERSION                 release version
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

## Configuration

Flags take precedence over environment variables.

| Flag    | Environment    | Default  | Description                   |
|---------|----------------|----------|-------------------------------|
| `-db`   | `BANDAPP_DB`   | `app.db` | path to the SQLite database   |
| `-addr` | `BANDAPP_ADDR` | `:8080`  | address to listen on          |

Requests and application events are logged to stdout/stderr. The first log
line shows the version, e.g. `bandapp 1.4`.

## Building

You need Go 1.26 or later. For container images and for Debian packages on
macOS you also need [Apple container](https://github.com/apple/container) or
Docker.

The release version is set in the `VERSION` file and embedded in the binary
at build time (`-ldflags "-X main.version=..."`). Builds without these flags,
such as `go run`, report `dev`. Override the version for a single build with
`make VERSION=1.4.1 ...`.

| Command                    | Output                                         |
|----------------------------|------------------------------------------------|
| `make build`               | `bin/bandapp-linux-amd64`                      |
| `make build GOARCH=arm64`  | `bin/bandapp-linux-arm64`                      |
| `make build GOOS=darwin GOARCH=arm64` | `bin/bandapp-darwin-arm64` (local macOS binary) |
| `make deb`                 | `bin/bandapp_<version>_amd64.deb`              |
| `make deb GOARCH=arm64`    | `bin/bandapp_<version>_arm64.deb`              |
| `make debs`                | Debian packages for amd64 and arm64            |
| `make all`                 | binary and Debian package for `GOARCH`         |
| `make image`               | container image `bandapp:latest`               |
| `make clean`               | removes `bin/`                                 |

The binary is static (`CGO_ENABLED=0`), so cross-compiling needs no extra
toolchain.

`make deb` runs `build/package/deb/build.sh` directly when `dpkg-deb` is
installed. Without it, as on macOS, it runs the script in a `golang:1.26`
container. Apple `container` is used by default; use Docker with
`make deb CONTAINER=docker` (the same works for `make image`).

## Deployment

### Debian package (systemd)

```sh
sudo apt install ./bandapp_1.4_amd64.deb
```

The package installs `/usr/bin/bandapp` and a hardened `bandapp.service`
systemd unit, creates a `bandapp` system user, and enables and starts the
service.

|           |                                         |
|-----------|-----------------------------------------|
| Database  | `/var/lib/bandapp/app.db`               |
| Listens   | `127.0.0.1:8080`                        |
| Logs      | `journalctl -u bandapp`                 |
| Docs      | `/usr/share/doc/bandapp/README`         |

Change settings with an override (`sudo systemctl edit bandapp`) rather than
editing the unit file:

```ini
[Service]
Environment=BANDAPP_ADDR=:8080
Environment=BANDAPP_DB=/srv/bandapp/app.db
ReadWritePaths=/srv/bandapp
```

The service's filesystem is read-only apart from `/var/lib/bandapp`, so a
database elsewhere needs `ReadWritePaths=` and a directory the `bandapp` user
can write to:

```sh
sudo install -d -o bandapp -g bandapp -m 0750 /srv/bandapp
```

Removing or purging the package keeps `/var/lib/bandapp` and the `bandapp`
user, so reinstalling doesn't lose your data.

### Container image

`make image` builds a minimal image on `gcr.io/distroless/static-debian12`
that runs as a non-root user. The database is kept at `/data/app.db` in the
`/data` volume, and the app listens on port 8080.

```sh
make image                                     # or: make image GOARCH=arm64
mkdir -p ~/bandapp-data
container run -d --name bandapp -p 8080:8080 -v ~/bandapp-data:/data bandapp:latest
```

Use a host directory for `/data` with Apple container. Its named volumes are
owned by root, so the non-root app can't create the database and the
container exits with `unable to open database file`.

With Docker, use `make image CONTAINER=docker`. A named volume
(`-v bandapp-data:/data`) works there because Docker copies the image's
`/data` ownership into a new volume.

### Standalone binary

Copy `bin/bandapp-linux-<arch>` to the server and run it under any process
manager, setting `-db` and `-addr` (or `BANDAPP_DB` and `BANDAPP_ADDR`).

## Backups

The database is a single SQLite file. Download a consistent copy of the whole
database from a running instance at `/backup`:

```sh
curl -fOJ https://bandapp.example.com/backup   # saves bandapp-<date>-<time>.db
```

The snapshot is made with `VACUUM INTO` in the system temp directory and
deleted after the download. Like the rest of the app, the endpoint has no
authentication of its own and relies on the reverse proxy.

On the server itself you can also use the sqlite3 CLI:

```sh
sqlite3 /var/lib/bandapp/app.db ".backup /path/to/backup.db"
```
