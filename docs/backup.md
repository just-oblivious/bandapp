# Backups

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
