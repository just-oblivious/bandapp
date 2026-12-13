# Reverse proxy with basic authentication

bandapp has no authentication of its own: anyone who can reach it can read,
change and delete everything, download a [backup](backup.md) of the database
and use the [MCP endpoint](mcp.md). Put it behind a reverse proxy that asks for
a username and password, and let only the proxy reach the app.

This page sets that up with HTTP basic authentication, for
[Caddy](#caddy) or [nginx](#nginx), with an optional
[token header](#a-token-for-the-mcp-endpoint) for MCP clients. The examples use
`bandapp.example.com` and the app listening on `127.0.0.1:8080`.

## Before you start

- **Keep the app on loopback.** The [Debian package](deployment.md#debian-package-systemd)
  listens on `127.0.0.1:8080` already. Run the container with
  `-p 127.0.0.1:8080:8080`, and the standalone binary with
  `-addr 127.0.0.1:8080`, so the app can't be reached around the proxy.
- **Use HTTPS.** Basic authentication sends the password with every request,
  only base64 encoded. Caddy gets a certificate on its own; nginx needs one,
  for example from [certbot](https://certbot.eff.org).
- **Pass the host and scheme.** The [calendar feed](../README.md#calendar-feed)
  builds its links from `X-Forwarded-Proto` and `X-Forwarded-Host`, and the MCP
  endpoint compares a browser's `Origin` with the `Host` header to refuse
  cross-origin requests. Caddy sends these by default; the nginx example sets
  them.
- **Allow 16 MiB request bodies.** Forms with a logo can be up to 16 MiB, and a
  logo upload up to 8 MiB. Caddy has no limit by default; nginx allows 1 MiB
  unless told otherwise.

## Caddy

Caddy stores bcrypt password hashes in its configuration. Make one with:

```sh
caddy hash-password
```

Then add a site to the `Caddyfile` (`/etc/caddy/Caddyfile` for the Debian
package):

```caddy
bandapp.example.com {
	basic_auth {
		alice <hash from caddy hash-password>
	}

	reverse_proxy 127.0.0.1:8080
}
```

Add a line per user. Reload Caddy to apply it:

```sh
sudo systemctl reload caddy
```

The directive is called `basic_auth` since Caddy 2.8; older versions call it
`basicauth`.

## nginx

nginx reads users from an htpasswd file. Create it with `htpasswd` from the
`apache2-utils` package, using bcrypt (`-B`):

```sh
sudo htpasswd -c -B /etc/nginx/bandapp.htpasswd alice
```

Leave out `-c` to add more users to an existing file, since it overwrites the
file. Let nginx read it:

```sh
sudo chown root:www-data /etc/nginx/bandapp.htpasswd
sudo chmod 640 /etc/nginx/bandapp.htpasswd
```

Then add a site, such as `/etc/nginx/sites-available/bandapp`:

```nginx
server {
    listen 80;
    listen [::]:80;
    server_name bandapp.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name bandapp.example.com;

    ssl_certificate     /etc/letsencrypt/live/bandapp.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/bandapp.example.com/privkey.pem;

    auth_basic           "bandapp";
    auth_basic_user_file /etc/nginx/bandapp.htpasswd;

    # Forms with a logo can be up to 16 MiB.
    client_max_body_size 16m;

    proxy_set_header Host              $host;
    proxy_set_header X-Forwarded-Host  $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;

    location / {
        proxy_pass http://127.0.0.1:8080;
    }
}
```

Enable it, check the configuration and reload:

```sh
sudo ln -s /etc/nginx/sites-available/bandapp /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

`http2 on;` needs nginx 1.25.1 or later; on older versions, drop that line and
write `listen 443 ssl http2;` instead.

## The calendar feed

Calendar apps that can send a username and password with a subscription, such
as Apple Calendar, work with the feed behind basic authentication. Apps that
can't, such as Google Calendar, need the proxy to let `/calendar.ics` through
without a password. That makes the whole event list, with notes, readable by
anyone who has the URL, so only do it when that is acceptable.

In Caddy, protect everything but the feed with a matcher:

```caddy
bandapp.example.com {
	@protected not path /calendar.ics
	basic_auth @protected {
		alice <hash from caddy hash-password>
	}

	reverse_proxy 127.0.0.1:8080
}
```

In nginx, add a location that turns authentication off:

```nginx
    location = /calendar.ics {
        auth_basic off;
        proxy_pass http://127.0.0.1:8080;
    }
```

## A token for the MCP endpoint

Instead of a username and password, MCP clients can authenticate with a secret
token in a header, such as `X-Api-Key`. That suits clients that let you set a
static header, like a custom connector in Claude, and gives agents a credential
of their own that you can change without touching the users' passwords. The
proxy lets `/mcp` through when the header holds the token, and asks for basic
authentication otherwise.

The proxy accepts any header name, such as `X-Gateway-Api-Key`, but Claude
connectors only send
[standard names](https://claude.com/docs/connectors/building/authentication#static-credentials-in-request-headers)
(`Authorization`, `X-Api-Key` and `X-Auth-Token`) without approval from
Anthropic, so the examples use `X-Api-Key`.

Make a long random token:

```sh
openssl rand -hex 32
```

In Caddy, handle `/mcp` requests with the token before the rest:

```caddy
bandapp.example.com {
	@mcp_token {
		path /mcp
		header X-Api-Key <token>
	}
	handle @mcp_token {
		reverse_proxy 127.0.0.1:8080
	}

	handle {
		basic_auth {
			alice <hash from caddy hash-password>
		}
		reverse_proxy 127.0.0.1:8080
	}
}
```

In nginx, map the header to the realm `auth_basic` uses, where `off` turns
authentication off. The `map` goes outside the `server` blocks, at the top of
the site file, and the location inside the HTTPS `server`:

```nginx
map $http_x_api_key $bandapp_mcp_auth {
    "<token>"  off;
    default    "bandapp";
}
```

```nginx
    location = /mcp {
        auth_basic $bandapp_mcp_auth;
        proxy_pass http://127.0.0.1:8080;
    }
```

The token grants everything the MCP endpoint can do, changes and deletes
included, so keep it as secret as a password, and only send it over HTTPS.

## Clients

Browsers ask for the username and password and remember them for the session.
Other clients pass them along:

- **curl** and the [API](api.md): add `-u alice:password`.
- **MCP clients** send an `Authorization` header, or the
  [token header](#a-token-for-the-mcp-endpoint). For Claude Code:

  ```sh
  claude mcp add --transport http bandapp https://bandapp.example.com/mcp \
    --header "Authorization: Basic $(printf 'alice:password' | base64)"
  ```

  or, with a token:

  ```sh
  claude mcp add --transport http bandapp https://bandapp.example.com/mcp \
    --header "X-Api-Key: <token>"
  ```

  For a custom connector in Claude, use `https://bandapp.example.com/mcp` as
  the URL and add the `X-Api-Key` header with the token. A connector can also
  send `Authorization` with the same `Basic …` value as above, if you'd rather
  not set up a token.

## Checking it

Without credentials, the proxy answers `401`; with them, the app redirects to
the event list:

```sh
curl -sS -o /dev/null -w '%{http_code}\n' https://bandapp.example.com/
curl -sS -o /dev/null -w '%{http_code}\n' -u alice:password https://bandapp.example.com/
```

The first prints `401`, the second `302`. Also check that the app itself can't
be reached from another machine on port 8080.
