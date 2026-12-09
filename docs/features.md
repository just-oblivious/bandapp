# Features

- **Events** are single-day: a date, the time doors open, an optional end
  time, name, note and URL, a venue, and the bands that played in running
  order. The form suggests an end time 3 hours after the start and keeps it
  only when it's changed. An end time before the start is on the next day.
  The event page shows the start time, and the end time when it is set. An
  event without a name is titled after its headliners and venue ("A + B at
  Venue"), or "Night at Venue" when no headliner is marked. The event list is
  chronological, grouped by month, and opens scrolled to where past gigs end
  and upcoming ones begin.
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
