# Deployment

bandapp has no authentication of its own; put it behind a reverse proxy that
handles access control, such as the [basic authentication setups](reverse-proxy.md)
for Caddy and nginx. That includes the [MCP endpoint](mcp.md) at `/mcp`,
which can change content and is on unless turned off with `BANDAPP_MCP=false`.
The `-db`, `-addr` and `-mcp` settings are listed under
[Configuration](../README.md#configuration), and [backup.md](backup.md)
describes backups.

## Debian package (systemd)

### apt repository

Releases are published as an apt repository for amd64 and arm64, so
`apt upgrade` keeps bandapp up to date. Add the signing key and the
repository once:

```sh
sudo curl -fsSLo /etc/apt/keyrings/bandapp.asc https://just-oblivious.github.io/bandapp/apt/bandapp.asc
echo 'deb [signed-by=/etc/apt/keyrings/bandapp.asc] https://just-oblivious.github.io/bandapp/apt ./' |
  sudo tee /etc/apt/sources.list.d/bandapp.list
sudo apt update
sudo apt install bandapp
```

The key's fingerprint is `7A0CCE89090C66B3EEDA181F07F5A36DD3456B5E`. The
repository holds only the latest release; older packages are on the
[GitHub releases](https://github.com/just-oblivious/bandapp/releases).

### Package file

To install a downloaded package without the repository:

```sh
sudo apt install ./bandapp_1.37_amd64.deb
```

### What the package installs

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
Environment=BANDAPP_MCP=false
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

## Container image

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

## Time zone

Event start and end times are entered and stored without a time zone, and are read in
the server's local time zone, for example to put them in the
[calendar feed](../README.md#calendar-feed) (in UTC). The zone is read at
startup and logged, e.g. `using time zone Europe/Amsterdam (CET +01:00)`.

- **Debian package:** the service uses the system time zone. Set it with
  `sudo timedatectl set-timezone Europe/Amsterdam`, then
  `sudo systemctl restart bandapp`.
- **Container image:** the image has no time zone of its own and runs in UTC,
  so set one with `TZ`, e.g. `container run -e TZ=Europe/Amsterdam …`. The
  binary includes the time zone database, so any zone name works.
- **Standalone binary:** uses the system time zone, or `TZ` when it is set.

Changing the time zone shifts every event's time in the feed, since the stored
times stay the same.

## Standalone binary

Copy `bin/bandapp-linux-<arch>` to the server and run it under any process
manager, setting `-db` and `-addr` (or `BANDAPP_DB` and `BANDAPP_ADDR`).
