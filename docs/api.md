# API

bandapp has no separate JSON API. The web UI submits ordinary HTML forms, and
the same endpoints accept form posts from curl or any other HTTP client. For AI
agents there is also an [MCP endpoint](mcp.md). Like
the rest of the app they have no authentication of their own; if your reverse
proxy asks for credentials, add them to the curl commands (e.g. `-u user:pass`).

The examples use a base URL in a shell variable:

```sh
BASE=http://localhost:8080
```

## Endpoints

| Method and path        | Fields                                             |
|------------------------|----------------------------------------------------|
| `POST /venues`         | `name`, `city` (both required), `note`, `url`, `logo` |
| `POST /bands`          | `name` (required), `note`, `url`, `country`, `logo` |
| `POST /events`         | `date` (required, `YYYY-MM-DD`), `time` (required, `HH:MM`, server's local time zone), `end_time` (`HH:MM`, on the next day when before `time`; optional; left out, empty or 3 hours after `time`, no end time is stored), `venue` (required), `name`, `note`, `url`, `band` (repeatable), `headliner` (repeatable) |

- Send fields urlencoded (`--data-urlencode`), or as multipart
  (`--form-string`, `-F`) when uploading a `logo` image (at most 8 MiB; any
  image format, such as PNG, JPEG, GIF, WebP or SVG).
- An event's `venue` is a venue **name** and must already exist. Its `band`
  fields are band names in running order; bands that don't exist yet are
  created from just the name. Its `headliner` fields name the bands in the
  line-up that headline the event (any number of them); the line-up keeps its
  running order.
- A `url` is a web address (`http` or `https`); `https://` is added when the
  scheme is left out.
- A band's `country` is a two-letter ISO 3166-1 code (`NL`) or its English
  name (`Netherlands`), ignoring case.
- Band and venue names are unique ignoring case, and are matched ignoring case.
- Values are trimmed; empty optional fields are left unset.
- A `note` is shown with a small markdown subset: `**bold**`, `*italic*`,
  `_underline_`, `[text](url)` links, and `-` or `1.` lists.

The same fields update a record with `POST /venues/{id}`, `/bands/{id}` and
`/events/{id}`, and `POST /…/{id}/delete` deletes it.

An update replaces the whole record, like the edit form does: send every field
you want to keep, because a `note`, `url`, `country`, `name`, `band` or `headliner` left out is
cleared. The logo is the exception: it stays unless you upload a new `logo`,
or send `remove_logo=1` to remove it.

### Logos

`POST /bands/{id}/logo` and `POST /venues/{id}/logo` set just the logo,
leaving the rest of the record alone. Send the image as the request body, or
as the `logo` file of a multipart form; send `remove_logo=1` as a form field
to remove the logo. They answer like the other endpoints: `303` to the record
when saved, `400` for a missing or invalid image, `404` for an unknown ID.

```sh
curl -sS -o /dev/null -w '%{http_code}\n' "$BASE/bands/42/logo" --data-binary @lacuna-coil.svg
curl -sS -o /dev/null -w '%{http_code}\n' "$BASE/bands/42/logo" -F logo=@lacuna-coil.png
curl -sS -o /dev/null -w '%{http_code}\n' "$BASE/bands/42/logo" -d remove_logo=1
```

`GET /calendar.ics` returns all events as an iCalendar feed (see the
[README](../README.md#calendar-feed)).

### Responses

| Status | Meaning                                                          |
|--------|------------------------------------------------------------------|
| `303`  | Saved. `Location` is the record, e.g. `/bands/42`                |
| `400`  | Invalid input: missing field, bad date or time, bad URL, unknown venue or country, bad logo |
| `404`  | No record with that ID (updates and deletes)                     |
| `409`  | A band or venue with that name already exists                    |
| `500`  | Server error                                                     |

Error responses are HTML pages; the message is in the `<strong>` and `<p>`
of the `error-box`, and the server log has the details.

## Single records

```sh
curl -sS -o /dev/null -w '%{http_code} %{redirect_url}\n' "$BASE/venues" \
  --data-urlencode name=Dynamo --data-urlencode city=Eindhoven

curl -sS -o /dev/null -w '%{http_code} %{redirect_url}\n' "$BASE/bands" \
  --form-string name="Lacuna Coil" -F logo=@lacuna-coil.png

curl -sS -o /dev/null -w '%{http_code} %{redirect_url}\n' "$BASE/events" \
  --data-urlencode date=2027-02-21 \
  --data-urlencode time=19:30 \
  --data-urlencode name="The Halo Effect + Lacuna Coil" \
  --data-urlencode venue=013 \
  --data-urlencode band="Omnium Gatherum" \
  --data-urlencode band="Lacuna Coil" \
  --data-urlencode band="The Halo Effect"
```

Use `--form-string` rather than `-F` for text fields: `-F` treats values
starting with `@` or `<` as file names.

## Bulk import

There is no bulk endpoint; loop over a file and post one record at a time.
Create venues first, because events refer to them by name. Bands are created
by events as needed, so a band list is only worth importing for notes or
logos.

The scripts read text files with one record per line and fields separated by
`|` (no header line). A field may be empty (`||`), and trailing empty fields
can be left out. Each script prints one status line per record.

Re-running them is safe: existing bands and venues give `409` and are
skipped. Events have no unique key, so importing the same event file twice
creates duplicates.

### Venues

`venues.txt`: name, city, note (optional)

```
Dynamo|Eindhoven
013|Tilburg|Main hall and two smaller rooms
TivoliVredenburg|Utrecht
```

```sh
while IFS='|' read -r name city note; do
  code=$(curl -sS -o /dev/null -w '%{http_code}' "$BASE/venues" \
    --data-urlencode "name=$name" --data-urlencode "city=$city" \
    --data-urlencode "note=$note")
  echo "$code $name"
done < venues.txt
```

### Bands

`bands.txt`: name, logo file (optional), note (optional)

```
Lacuna Coil|logos/lacuna-coil.png
Comastatic||Local support act
```

```sh
while IFS='|' read -r name logo note; do
  args=(--form-string "name=$name" --form-string "note=$note")
  [ -n "$logo" ] && args+=(-F "logo=@$logo")
  code=$(curl -sS -o /dev/null -w '%{http_code}' "$BASE/bands" "${args[@]}")
  echo "$code $name"
done < bands.txt
```

### Events

`events.txt`: date, start time, name (optional), venue, bands separated by
`;` in running order, note (optional).

```
2027-02-13|20:00||Dynamo|Comastatic
2027-02-21|19:30|The Halo Effect + Lacuna Coil|013|Omnium Gatherum;Lacuna Coil;The Halo Effect
2027-05-23|20:00|Night at TivoliVredenburg|TivoliVredenburg|Dead By April;Memphis May Fire|Bring earplugs
```

```sh
while IFS='|' read -r date time name venue bands note; do
  args=(--data-urlencode "date=$date" --data-urlencode "time=$time" --data-urlencode "name=$name"
        --data-urlencode "venue=$venue" --data-urlencode "note=$note")
  IFS=';' read -r -a lineup <<< "$bands"
  for band in "${lineup[@]}"; do args+=(--data-urlencode "band=$band"); done
  out=$(curl -sS -o /dev/null -w '%{http_code} %{redirect_url}' "$BASE/events" "${args[@]}")
  echo "$out $date $name"
done < events.txt
```

A `400` for an event usually means its venue doesn't exist yet, the date is
not `YYYY-MM-DD` or the time is not `HH:MM`; fix the line and import just that line again.
