# Backups

The database is a single SQLite file. Download a consistent copy of the whole
database from a running instance at `/backup`:

```sh
curl -fOJ https://bandapp.example.com/backup   # saves bandapp-<date>-<time>.db
```

The snapshot is made with `VACUUM INTO` in the system temp directory and
deleted after the download. Like the rest of the app, the endpoint has no
authentication of its own and relies on the reverse proxy.

## Snapshots

AI agents can save a snapshot on the server with the [MCP](mcp.md) `backup`
tool. Snapshots go to a `backups` directory next to the database, such as
`/var/lib/bandapp/backups` for the Debian package or `/data/backups` in the
container image, named after the time they were made. The newest 10 are kept.

To restore one, stop the app, replace the database with the snapshot and
remove the old `-wal` and `-shm` files, then start it again:

```sh
sudo systemctl stop bandapp
cd /var/lib/bandapp
sudo -u bandapp cp backups/bandapp-20261209-213000.db app.db
sudo rm -f app.db-wal app.db-shm
sudo systemctl start bandapp
```

## On the server

On the server itself you can also use the sqlite3 CLI:

```sh
sqlite3 /var/lib/bandapp/app.db ".backup /path/to/backup.db"
```
