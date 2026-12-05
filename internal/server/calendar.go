package server

import (
	"bandapp/internal/models"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// calendarTZ is the time zone of event start times.
const calendarTZ = "Europe/Amsterdam"

// calendarVTimezone describes calendarTZ for calendar apps: CET, with CEST from
// the last Sunday of March to the last Sunday of October.
var calendarVTimezone = []string{
	"BEGIN:VTIMEZONE",
	"TZID:" + calendarTZ,
	"BEGIN:DAYLIGHT",
	"TZOFFSETFROM:+0100",
	"TZOFFSETTO:+0200",
	"TZNAME:CEST",
	"DTSTART:19700329T020000",
	"RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU",
	"END:DAYLIGHT",
	"BEGIN:STANDARD",
	"TZOFFSETFROM:+0200",
	"TZOFFSETTO:+0100",
	"TZNAME:CET",
	"DTSTART:19701025T030000",
	"RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU",
	"END:STANDARD",
	"END:VTIMEZONE",
}

// calendar serves all events as an iCalendar (RFC 5545) feed that calendar apps
// can subscribe to. Events run from their start time until midnight; the title
// is the line-up, the location is the venue, and the description holds the
// line-up, event note and venue note.
func (s *server) calendar(w http.ResponseWriter, r *http.Request) {
	events, err := s.store.ListEvents(r.Context(), "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The event list doesn't load venue notes, so look them up separately.
	venues, err := s.store.ListVenues(r.Context(), "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	venueNotes := make(map[int64]string, len(venues))
	for _, v := range venues {
		if v.Note != nil {
			venueNotes[v.ID] = strings.TrimSpace(*v.Note)
		}
	}

	baseURL := requestBaseURL(r)
	stamp := time.Now().UTC().Format("20060102T150405Z")

	var c icalWriter
	c.line("BEGIN:VCALENDAR")
	c.line("VERSION:2.0")
	c.line("PRODID:-//bandapp//bandapp//EN")
	c.line("CALSCALE:GREGORIAN")
	c.line("METHOD:PUBLISH")
	c.prop("X-WR-CALNAME", "bandapp")
	c.line("REFRESH-INTERVAL;VALUE=DURATION:PT1H")
	c.line("X-PUBLISHED-TTL:PT1H")
	for _, l := range calendarVTimezone {
		c.line(l)
	}

	const localLayout = "20060102T150405"
	for _, e := range events {
		// Parsed as UTC only to format the wall-clock time; the TZID gives the zone.
		start, err := time.Parse(dateLayout+" "+timeLayout, e.Date+" "+e.Time)
		if err != nil {
			continue
		}
		end := time.Date(start.Year(), start.Month(), start.Day()+1, 0, 0, 0, 0, time.UTC)
		c.line("BEGIN:VEVENT")
		c.line(fmt.Sprintf("UID:event-%d@bandapp", e.ID))
		c.line("DTSTAMP:" + stamp)
		c.line("DTSTART;TZID=" + calendarTZ + ":" + start.Format(localLayout))
		c.line("DTEND;TZID=" + calendarTZ + ":" + end.Format(localLayout))
		c.prop("SUMMARY", calendarSummary(e))
		if e.Venue != nil {
			c.prop("LOCATION", e.Venue.Name+", "+e.Venue.City)
		}
		c.prop("DESCRIPTION", calendarDescription(e, venueNotes))
		c.prop("URL", fmt.Sprintf("%s/events/%d", baseURL, e.ID))
		c.line("END:VEVENT")
	}
	c.line("END:VCALENDAR")

	h := w.Header()
	h.Set("Content-Type", "text/calendar; charset=utf-8")
	h.Set("Content-Disposition", `inline; filename="bandapp.ics"`)
	h.Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(c.String()))
}

// calendarSummary returns the headliners of an event in playing order, joined by
// "+", or all its bands, comma separated, when none are marked as headliner.
// Events without bands fall back to the event title.
func calendarSummary(e models.EventView) string {
	var all, headliners []string
	for _, b := range e.Bands {
		all = append(all, b.Name)
		if b.Headliner {
			headliners = append(headliners, b.Name)
		}
	}
	switch {
	case len(headliners) > 0:
		return strings.Join(headliners, " + ")
	case len(all) > 0:
		return strings.Join(all, ", ")
	default:
		return eventTitle(e)
	}
}

// calendarDescription returns the line-up as a list, followed by the event's
// name and note and the venue's note when they are set.
func calendarDescription(e models.EventView, venueNotes map[int64]string) string {
	var sections []string

	if e.Name != nil && strings.TrimSpace(*e.Name) != "" {
		sections = append(sections, strings.TrimSpace(*e.Name))
	}

	if len(e.Bands) > 0 {
		var b strings.Builder
		b.WriteString("Line-up:")
		for _, band := range e.Bands {
			b.WriteString("\n- ")
			b.WriteString(band.Name)
		}
		sections = append(sections, b.String())
	}

	if e.Note != nil && strings.TrimSpace(*e.Note) != "" {
		sections = append(sections, "Notes:\n"+strings.TrimSpace(*e.Note))
	}

	if e.Venue != nil {
		venue := "Venue: " + e.Venue.Name + ", " + e.Venue.City
		if note := venueNotes[e.Venue.ID]; note != "" {
			venue += "\n" + note
		}
		sections = append(sections, venue)
	}

	return strings.Join(sections, "\n\n")
}

// requestBaseURL returns the scheme and host the request was made to, taking a
// reverse proxy's X-Forwarded-Proto and X-Forwarded-Host headers into account.
func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p == "http" || p == "https" {
		scheme = p
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host, _, _ = strings.Cut(h, ",")
		host = strings.TrimSpace(host)
	}
	return scheme + "://" + host
}

// icalWriter builds an iCalendar document with CRLF line endings, folding lines
// longer than 75 octets as RFC 5545 requires.
type icalWriter struct {
	strings.Builder
}

// line writes a content line, folded where needed.
func (c *icalWriter) line(s string) {
	const limit = 75
	n := 0 // octets on the current physical line
	for _, r := range s {
		size := utf8.RuneLen(r)
		if size < 0 {
			size = len(string(utf8.RuneError))
		}
		if n+size > limit {
			c.WriteString("\r\n ")
			n = 1 // the leading space counts towards the limit
		}
		c.WriteRune(r)
		n += size
	}
	c.WriteString("\r\n")
}

// prop writes a property with a text value, escaped as RFC 5545 requires.
func (c *icalWriter) prop(name, value string) {
	c.line(name + ":" + icalEscaper.Replace(value))
}

var icalEscaper = strings.NewReplacer(
	`\`, `\\`,
	";", `\;`,
	",", `\,`,
	"\r\n", `\n`,
	"\n", `\n`,
	"\r", `\n`,
)
