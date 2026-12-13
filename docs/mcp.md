# MCP endpoint

bandapp serves a [Model Context Protocol](https://modelcontextprotocol.io)
endpoint at `/mcp`, so AI agents can search and manage events, bands and
venues with typed tools instead of posting HTML forms. It runs in the same
process as the web app, on the same address and database.

Like the rest of the app it has no authentication of its own: whatever access
control your reverse proxy applies to the app applies to `/mcp` too. Anyone who
can reach it can change and delete content, as they can with the web forms.

## Turning it off

The endpoint is on by default. Turn it off with `-mcp=false` or
`BANDAPP_MCP=false`; `/mcp` then answers `404`. The startup log says which
applies: `MCP endpoint at /mcp` or `MCP endpoint disabled`.

- **Debian package:** `sudo systemctl edit bandapp`, add
  `Environment=BANDAPP_MCP=false` under `[Service]`, then
  `sudo systemctl restart bandapp`.
- **Container image:** `container run -e BANDAPP_MCP=false …`.

## Connecting an agent

The endpoint uses the Streamable HTTP transport, statelessly: every request
stands on its own, so it works behind any reverse proxy and needs no session
affinity. For Claude Code:

```sh
claude mcp add --transport http bandapp https://bandapp.example.com/mcp
```

Add `--header "Authorization: Basic …"` (or whatever your proxy asks for)
when the proxy wants credentials. Custom connectors in Claude can also send
[static headers](https://claude.com/docs/connectors/building/authentication#static-credentials-in-request-headers),
either that `Authorization` header or a secret token in an `X-Api-Key` header
that the proxy checks; [reverse-proxy.md](reverse-proxy.md#a-token-for-the-mcp-endpoint)
shows how with Caddy and nginx. Clients that only support OAuth need a proxy
that lets them through some other way.

Browsers are refused for cross-origin requests, so a web page someone visits
can't use the endpoint behind their back.

## Tools

Every record in a result has its `id` and a `page` path on the web app, such as
`/events/42`. Errors come back as tool errors with a message saying what to fix.

| Tool | What it does |
|------|--------------|
| `search_events` | Events, newest first, matching a `query` (date, event name, venue, city or band names), optionally between `from` and `to` dates. At most `limit` (default 50), with the `total` number of matches. |
| `get_event` | An event with its venue and line-up. |
| `search_bands` | Bands alphabetically, matching a name `query` and an optional `country`, with how many events each played. At most `limit` (default 100). |
| `get_band` | A band with its events. |
| `search_venues` | Venues by city and name, matching a name or city `query`. |
| `get_venue` | A venue with its events. |
| `create_venue` | `name` and `city` (required), `note`, `url`. |
| `create_band` | `name` (required), `country`, `note`, `url`. |
| `create_event` | `date`, `time` and `venue` (required), `end_time` (optional), `name`, `bands`, `headliners`, `note`, `url`. Refuses when the venue already has an event on that date, unless `allow_duplicate` is set. |
| `update_venue`, `update_band`, `update_event` | Change the fields passed, by `id`. Fields left out stay as they are, and an empty string clears one. |
| `backup` | Save a snapshot of the whole database on the server (see [below](#snapshots)), and return its path and the snapshots kept. |
| `delete_event`, `delete_band`, `delete_venue` | Delete by `id`. A band in a line-up or a venue with events can't be deleted. |

The fields follow the same rules as the [form endpoints](api.md#endpoints):
dates are `YYYY-MM-DD`, times `HH:MM` in the server's local time zone (an end
time before the start time is on the next day), a venue is named and must
exist, bands in a line-up are named in running order and created when missing,
and countries are ISO codes or English names.

There is no tool for logos: passing images through tool calls proved
unreliable. Agents upload them over HTTP to the
[logo endpoints](api.md#logos) instead, and the server instructions tell them
how. `has_logo` in a band or venue shows whether it has one.

In `update_event`, `bands` replaces the line-up, keeping the headliners that
are still in it, and `headliners` replaces which bands headline; pass either or
both.

Read tools are marked read-only, and updates and deletes destructive, so
clients can ask before the changes only.

The server also sends agents short instructions about the content: running
order, how to choose headliners, and to search before creating an event. See
[agents.md](agents.md) for a workflow to build on.

Tool calls that change content, and all failed calls, are logged as lines
starting with `mcp:`.

## Snapshots

The `backup` tool gives an agent a restore point before a batch of changes. It
writes a consistent copy of the database to a `backups` directory next to it,
such as `/var/lib/bandapp/backups/bandapp-20261209-213000.db` for the Debian
package, and keeps the newest 10 snapshots there, deleting older ones. The
snapshots stay on the server; see [backup.md](backup.md#snapshots) to restore
one. There is no tool to restore a snapshot.
