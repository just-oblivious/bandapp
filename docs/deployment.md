# Deployment

bandapp has no authentication of its own; put it behind a reverse proxy that
handles access control. The `-db` and `-addr` settings are listed under
[Configuration](../README.md#configuration), and [backup.md](backup.md)
describes backups.

## Debian package (systemd)

```sh
sudo apt install ./bandapp_1.31_amd64.deb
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

## Standalone binary

Copy `bin/bandapp-linux-<arch>` to the server and run it under any process
manager, setting `-db` and `-addr` (or `BANDAPP_DB` and `BANDAPP_ADDR`).
