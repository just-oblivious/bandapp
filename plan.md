I'm creating a web application to keep track of the live events I've visited. This application will be written in Go with htmx for the front-end and sqlite for the database. The app is named 'bandapp'.

I want to keep track of events, venues, and bands. Bands play at an event, an event takes place at a venue. Events are single day events, only the date is important.

## Data model

Current sqlite3 database model:

```sql
CREATE TABLE IF NOT EXISTS venue (
		venue_id INTEGER PRIMARY KEY AUTOINCREMENT,
		venue_name TEXT NOT NULL UNIQUE,
		venue_city TEXT NOT NULL,
		venue_logo BLOB,
		venue_note TEXT
	);

	CREATE TABLE IF NOT EXISTS band (
		band_id INTEGER PRIMARY KEY AUTOINCREMENT,
		band_name TEXT NOT NULL UNIQUE,
		band_logo BLOB,
		band_note TEXT
	);

	CREATE TABLE IF NOT EXISTS event (
		event_id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_date TEXT NOT NULL,
		event_name TEXT,
		event_note TEXT,
		venue_id INTEGER REFERENCES venue(venue_id) ON DELETE RESTRICT
		);

	CREATE TABLE IF NOT EXISTS band_event (
		event_id INTEGER,
		band_id INTEGER,
		play_order INTEGER NOT NULL,
		PRIMARY KEY (event_id, band_id),
		FOREIGN KEY(event_id) REFERENCES event(event_id) ON DELETE CASCADE,
		FOREIGN KEY(band_id) REFERENCES band(band_id) ON DELETE RESTRICT
	);
```

## Backend requirements

The app will be used by a single user and does not require authentication (this is taken care of by the upstream proxy).

Requirements:
- Language: Go
- Code style: idiomatic Go with default project layout.
- Database: sqlite db without ORM.
- Libraries: Go stdlib with modernc.org/sqlite as sqlite driver
- Logging: application events and incoming requests are logged to stdout/stderr with the std log package.
- Tests: none.
- Input validation: basic, don't go overboard. Leave validation up to sqlite where possible.

The compiled binary must embed all static web resources (using //go:embed).

Images are stored in the database, serve them from dedicated endpoints with caching headers to instruct the browser to cache them.

Do not add `json` tags to structs to rewrite CamelCase to snake_case in responses.

Use appropriate HTTP response codes, include the complete unwrapped Go error chain in error responses.

## Frontend requirements

The web UI is primarily used on a mobile device (iPhone). Desktop should work, but is not the focus.

Use `htmx` with basic CSS. Absolutely no NPM packages or Javascript/CSS build process, just basic HTML + CSS + HTMX.

No external imports from CDN's for fonts and scripts, serve them as static content from the application server instead.

Main navigation:
- Bottom tab bar with tabs for events, bands, and venues.
- Event tab: lists events from newest to oldest with a divider line between upcoming and past events. Each line shows the following details: date, event name, venue + city and compact line with the band names. Tapping an event opens the event detail view.
- Band tab: shows an alphabetical list of bands with their name and logo. Tapping a band opens the band detail view.
- Venues: shows a list of venues grouped by city, each venue is listed with their name and logo. Tapping a venue opens the venue detail view.

List views:
- Each of the three top-level list views has a search box at the top to filter the items.
- Images displayed in list views are constrained to an appropriate size and shape without modifying the original image aspect ratio.

Detail views:
- Event details: shows the event name, date, venue with logo, a list of bands in the order they played, and the notes.
- Band view: shows the band name and logo, note, and a list of events they played at (showing date and name for each events).
- Venue view: shows the venue name and logo, note, and a list of events that took place these (showing date, name, and a compact list of bands that played at the event).

Navigation between the detail views is possible (e.g. tapping the venue in the event detail view opens the venue detail view for that venue).

Editing:
- Each of the three primary list views has an option to create a new record of the appropriate type (event, band, or venue).
- Each detail view has an edit button to edit the data for that event, band, or venue.
- In the event creation screen, autocomplete names for bands and venues. If a band does not exist yet, create it from just the name.

Overall style:
- Dark theme.
- UI can be whimsical, doesn't have to look flat and corporate.
