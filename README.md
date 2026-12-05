# bandapp

A small web application to keep track of the live events you've been to:
the concerts and festivals you visited, the bands that played, and the venues
they took place at.

- **Events** are single-day: a date and the time doors open, an optional
  name, note and URL, a venue, and the bands that played in running order. The
  time is shown on the event page only. An event without a name is titled
  after its headliners and venue ("A + B at Venue"), or "Night at Venue"
  when no headliner is marked. The event list is chronological, grouped by
  month, and opens scrolled to where past gigs end and upcoming ones begin.
- **Bands** have a name, logo, note, URL and country (shown as a flag), and list the events they played at.
  The band list shows the number of bands, is grouped by first letter, and
  shows how many gigs a band played (from 2×), or "No gigs" for bands not on
  any event yet. A filter next to the search box narrows it down to one country.
- **Venues** have a name, city, logo, note and URL, are grouped by city, and list
  the events held there.

Band and venue names are unique ignoring case. A database from an older
version that already holds names differing only in case keeps working; the
server logs a warning at startup until those duplicates are renamed.

URLs are optional; an address typed without `https://` gets it added. The
detail page links to it, showing just the domain (`coolband.com` for
`https://coolband.com/tour/dates`).

Every list has a search box, and every record can be created, edited and
deleted. Notes support a small markdown subset: `**bold**`, `*italic*`,
`_underline_`, `[links](https://…)`, and `-` or `1.` lists. When you add an
event, band and venue names autocomplete, and a band that doesn't exist yet is
created from just its name.

The UI is a dark-themed, mobile-first (iPhone) htmx front end with a bottom
tab bar. It is a single user app without authentication; put it behind a
reverse proxy that handles access control.

## Calendar feed

`GET /calendar.ics` is an iCalendar feed of all events, for subscribing from
a calendar app (e.g. `https://bandapp.example.com/calendar.ics`, or
`webcal://…`). Each event runs from its start time until midnight, is titled
with its headliners joined by "+" (or all its bands, comma separated, when
none are marked), located at its venue, with the line-up, the event note and
the venue note in the description. Calendar apps that can't send credentials
need the reverse proxy to let this path through.

Start times are in the Europe/Amsterdam time zone. Upgrading from 1.17 or
earlier gives existing events a start time of 20:00.

## Documentation

- [Development](docs/development.md): tech stack, project layout, running locally
- [Building](docs/building.md): binaries, Debian packages, container image, releases
- [API](docs/api.md): creating events, bands and venues with curl, including in bulk

## Configuration

Flags take precedence over environment variables.

| Flag    | Environment    | Default  | Description                   |
|---------|----------------|----------|-------------------------------|
| `-db`   | `BANDAPP_DB`   | `app.db` | path to the SQLite database   |
| `-addr` | `BANDAPP_ADDR` | `:8080`  | address to listen on          |

Requests and application events are logged to stdout/stderr. The first log
line shows the version, e.g. `bandapp 1.30`.

## Deployment

### Debian package (systemd)

```sh
sudo apt install ./bandapp_1.30_amd64.deb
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

## License

[MIT](LICENSE)
