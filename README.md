# bandapp

> **Vibecoding alert!**
> 
> *This application was made with assistance from [Claude](https://claude.com/claude-code).*
>
> *The initial data model and database layer were tradcoded, the clanker took it over from there. No mistakes.*

A small self-hosted web app to keep track of the live events you've been to and
the ones coming up: the concerts and festivals, the bands that played, and the
venues they took place at.

<p align="center">
  <img src="docs/images/journey.png" alt="Three overlapping iPhone screens: the event list, then the Enemy Inside event, then the Enemy Inside band page on top" width="720">
</p>

## What it does

- **Events**: a chronological list grouped by month, which opens where past
  gigs end and upcoming ones begin. Each event has a date, a doors-open time, an
  optional end time, a venue and a line-up in running order with the
  headliners marked.
- **Bands**: logo, country and the events they played at, with a count of how
  often you've seen them and a filter by country.
- **Venues**: grouped by city, each listing the events held there.
- **Search, notes and links** on every record, with autocomplete for band and
  venue names when adding an event.
- **Calendar feed** of all events to subscribe to from a calendar app.
- **Backup download** of the whole database from the running app.
- **MCP endpoint** for AI agents to search and manage the content.

It is a mobile-first (iPhone), dark-themed htmx front end, written in Go with a
SQLite database and shipped as a single binary. It is a single user app without
authentication; put it behind a reverse proxy that handles access control, as
described in [Reverse proxy](docs/reverse-proxy.md).

See [Features](docs/features.md) for the details.

## Calendar feed

`GET /calendar.ics` is an iCalendar feed of all events, for subscribing from
a calendar app (e.g. `https://bandapp.example.com/calendar.ics`, or
`webcal://…`). Each event runs from its start time until its end time, on the
next day when that comes before the start, or for 3 hours when it has none (the
description then says the end time is unknown). It is titled with its
headliners joined by "+" (or all its bands, comma separated, when none are
marked), located at its venue, with the line-up, the event note and
the venue note in the description. Calendar apps that can't send credentials
need the reverse proxy to let this path through.

Start and end times are in the server's local time zone, which the server logs at
startup; see [Deployment](docs/deployment.md#time-zone) to set it. The feed
gives times in UTC, and calendar apps show them in the viewer's own time zone.
Upgrading from 1.17 or earlier gives existing events a start time of 20:00;
upgrading from 1.35 or earlier leaves them without an end time.

## Documentation

- [Features](docs/features.md): how events, bands and venues behave
- [Deployment](docs/deployment.md): apt repository and Debian package, container image, standalone binary
- [Reverse proxy](docs/reverse-proxy.md): basic authentication with Caddy or nginx, and a token for MCP clients
- [Backups](docs/backup.md): downloading or copying the database
- [Development](docs/development.md): tech stack, project layout, running locally
- [Building](docs/building.md): binaries, Debian packages, container image, releases
- [API](docs/api.md): creating events, bands and venues with curl, including in bulk
- [MCP](docs/mcp.md): the endpoint for AI agents, and turning it off
- [Agents](docs/agents.md): using an AI agent to add and update content

## Configuration

Flags take precedence over environment variables.

| Flag    | Environment    | Default  | Description                   |
|---------|----------------|----------|-------------------------------|
| `-db`   | `BANDAPP_DB`   | `app.db` | path to the SQLite database   |
| `-addr` | `BANDAPP_ADDR` | `:8080`  | address to listen on          |
| `-mcp`  | `BANDAPP_MCP`  | `true`   | serve the [MCP endpoint](docs/mcp.md) at `/mcp` |

Requests and application events are logged to stdout/stderr. The first log
line shows the version, e.g. `bandapp 1.37`.

## License

[MIT](LICENSE)
