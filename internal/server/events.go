package server

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

type monthGroup struct {
	Month  string // e.g. "March 2026"
	Events []models.EventView
}

type eventListData struct {
	Q        string
	Upcoming []monthGroup
	Past     []monthGroup
	// The number of events in Upcoming and Past, which a search narrows down.
	UpcomingCount int
	PastCount     int
}

// groupByMonth groups events, in chronological order, by the month of their date.
func groupByMonth(events []models.EventView) []monthGroup {
	var groups []monthGroup
	key := "" // "2006-01" of the last group
	for _, e := range events {
		if k := e.Date[:min(len(e.Date), 7)]; len(groups) == 0 || k != key {
			key = k
			groups = append(groups, monthGroup{Month: formatDate(e.Date, "January 2006")})
		}
		g := &groups[len(groups)-1]
		g.Events = append(g.Events, e)
	}
	return groups
}

func (s *server) listEvents(w http.ResponseWriter, r *http.Request) {
	q := formValue(r, "q")
	events, err := s.store.ListEvents(r.Context(), q)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	upcoming, past := splitByDate(events)
	data := eventListData{
		Q: q, Upcoming: groupByMonth(upcoming), Past: groupByMonth(past),
		UpcomingCount: len(upcoming), PastCount: len(past),
	}
	s.render(w, r, http.StatusOK, "events", page{Tab: "events", Title: "Events", Data: data})
}

// splitByDate splits events, sorted newest first, into upcoming events (today
// or later) and past events, both in chronological order (oldest first).
func splitByDate(events []models.EventView) (upcoming, past []models.EventView) {
	today := time.Now().Format(dateLayout)
	split := len(events)
	for i, e := range events {
		if e.Date < today {
			split = i
			break
		}
	}
	upcoming = slices.Clone(events[:split])
	slices.Reverse(upcoming)
	past = slices.Clone(events[split:])
	slices.Reverse(past)
	return upcoming, past
}

func (s *server) showEvent(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	event, err := s.store.GetEvent(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, "event", page{Tab: "events", Title: eventTitle(event), Data: event})
}

type eventFormData struct {
	Event      models.EventView
	BandNames  []string
	VenueNames []string
}

func (s *server) renderEventForm(w http.ResponseWriter, r *http.Request, title string, event models.EventView) {
	bands, err := s.store.ListBands(r.Context(), "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	venues, err := s.store.ListVenues(r.Context(), "")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	data := eventFormData{Event: event}
	for _, b := range bands {
		data.BandNames = append(data.BandNames, b.Name)
	}
	for _, v := range venues {
		data.VenueNames = append(data.VenueNames, v.Name)
	}

	s.render(w, r, http.StatusOK, "event_form", page{Tab: "events", Title: title, Data: data})
}

func (s *server) newEvent(w http.ResponseWriter, r *http.Request) {
	event := models.EventView{Date: time.Now().Format(dateLayout), Time: defaultEventTime}
	s.renderEventForm(w, r, "New event", event)
}

func (s *server) editEvent(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	event, err := s.store.GetEvent(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	s.renderEventForm(w, r, "Edit event", event)
}

// eventBandRow returns an empty band input row for the event form.
func (s *server) eventBandRow(w http.ResponseWriter, r *http.Request) {
	s.renderPartial(w, r, "bandRow", models.BandView{})
}

// defaultEventTime is the start time a new event gets in the form.
const defaultEventTime = "20:00"

// eventForm holds the parsed event form.
type eventForm struct {
	Date    string
	Time    string
	EndTime string // "" for the default end time
	Name    string
	Note    string
	URL     string
	VenueID int64
	Bands   []models.EventBand
}

// parseEventForm parses the event form, looking up the venue by name and looking up
// or creating the bands by name.
func (s *server) parseEventForm(w http.ResponseWriter, r *http.Request) (eventForm, error) {
	var f eventForm

	if err := parseForm(w, r); err != nil {
		return f, err
	}

	date, err := required(r, "date")
	if err != nil {
		return f, err
	}
	if f.Date, err = parseDate(date); err != nil {
		return f, err
	}

	start, err := required(r, "time")
	if err != nil {
		return f, err
	}
	if f.Time, err = parseTime(start); err != nil {
		return f, err
	}

	// The form fills in the default end time, which is only stored when the
	// user changed it, so it keeps following the start time otherwise.
	if f.EndTime, err = parseEndTime(r.FormValue("end_time")); err != nil {
		return f, err
	}
	if f.EndTime == models.DefaultEndTime(f.Time) {
		f.EndTime = ""
	}

	if f.URL, err = formURL(r, "url"); err != nil {
		return f, err
	}

	f.Name = formValue(r, "name")
	f.Note = formValue(r, "note")

	venue, err := required(r, "venue")
	if err != nil {
		return f, err
	}
	if f.VenueID, err = s.findVenue(r.Context(), venue); err != nil {
		return f, err
	}

	f.Bands, err = s.resolveBands(r.Context(), r.Form["band"], r.Form["headliner"])
	if err != nil {
		return f, err
	}

	return f, nil
}

// findVenue returns the ID of the venue with the given name, ignoring case.
func (s *server) findVenue(ctx context.Context, name string) (int64, error) {
	id, err := s.store.FindVenueIDByName(ctx, strings.TrimSpace(name))
	if errors.Is(err, store.ErrNotFound) {
		return 0, badRequest("venue %q does not exist yet, add it in the venues tab first: %w", name, err)
	}
	return id, err
}

// resolveBands returns the line-up for the given band names in order, creating bands
// that don't exist yet. Empty and duplicate names are skipped. Bands named in
// headliners (ignoring case) are marked as headliners.
func (s *server) resolveBands(ctx context.Context, names, headliners []string) ([]models.EventBand, error) {
	lineup := []models.EventBand{}
	seen := make(map[string]bool)
	headline := make(map[string]bool)
	for _, name := range headliners {
		headline[strings.ToLower(strings.TrimSpace(name))] = true
	}

	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true

		id, err := s.store.FindBandIDByName(ctx, name)
		if errors.Is(err, store.ErrNotFound) {
			id, err = s.store.CreateBand(ctx, &models.BandCreate{Name: name})
		}
		if err != nil {
			return nil, err
		}
		lineup = append(lineup, models.EventBand{BandID: id, Headliner: headline[key]})
	}

	return lineup, nil
}

// nilIfEmpty returns nil for an empty string, and a pointer to it otherwise.
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (s *server) createEvent(w http.ResponseWriter, r *http.Request) {
	f, err := s.parseEventForm(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	event := models.EventCreate{
		Date:    f.Date,
		Time:    f.Time,
		EndTime: nilIfEmpty(f.EndTime),
		Name:    nilIfEmpty(f.Name),
		Note:    nilIfEmpty(f.Note),
		URL:     nilIfEmpty(f.URL),
		VenueID: &f.VenueID,
		Bands:   &f.Bands,
	}

	id, err := s.store.CreateEvent(r.Context(), &event)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/events/%d", id))
}

func (s *server) updateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	f, err := s.parseEventForm(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	patch := models.EventPatch{
		ID:      id,
		Date:    &f.Date,
		Time:    &f.Time,
		EndTime: &f.EndTime,
		Name:    &f.Name,
		Note:    &f.Note,
		URL:     &f.URL,
		VenueID: &f.VenueID,
		Bands:   &f.Bands,
	}

	if err := s.store.UpdateEvent(r.Context(), &patch); err != nil {
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/events/%d", id))
}

func (s *server) deleteEvent(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	if err := s.store.DeleteEvent(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}

	redirect(w, r, "/events")
}
