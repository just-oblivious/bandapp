package server

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"fmt"
	"net/http"
	"strings"
)

type cityGroup struct {
	City   string
	Venues []models.VenueView
}

type venueListData struct {
	Q      string
	Cities []cityGroup
}

func (s *server) listVenues(w http.ResponseWriter, r *http.Request) {
	q := formValue(r, "q")
	venues, err := s.store.ListVenues(r.Context(), q)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	// Venues are sorted by city, so grouping only needs to look at the last group.
	var cities []cityGroup
	for _, v := range venues {
		// Cities are sorted ignoring case, so group them ignoring case too.
		if n := len(cities); n == 0 || !strings.EqualFold(cities[n-1].City, v.City) {
			cities = append(cities, cityGroup{City: v.City})
		}
		g := &cities[len(cities)-1]
		g.Venues = append(g.Venues, v)
	}

	s.render(w, r, http.StatusOK, "venues", page{Tab: "venues", Title: "Venues", Data: venueListData{Q: q, Cities: cities}})
}

type venueData struct {
	Venue    models.VenueView
	Upcoming []models.EventView
	Past     []models.EventView
}

func (s *server) showVenue(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	venue, err := s.store.GetVenue(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	events, err := s.store.ListEventsForVenue(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	upcoming, past := splitByDate(events)
	s.render(w, r, http.StatusOK, "venue", page{Tab: "venues", Title: venue.Name, Data: venueData{Venue: venue, Upcoming: upcoming, Past: past}})
}

func (s *server) newVenue(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "venue_form", page{Tab: "venues", Title: "New venue", Data: models.VenueView{}})
}

func (s *server) editVenue(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	venue, err := s.store.GetVenue(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, "venue_form", page{Tab: "venues", Title: "Edit " + venue.Name, Data: venue})
}

func (s *server) createVenue(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		s.fail(w, r, err)
		return
	}

	name, err := required(r, "name")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	city, err := required(r, "city")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, err := formLogo(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	link, err := formURL(r, "url")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	venue := models.VenueCreate{Name: name, City: city, Logo: logo, Note: optional(r, "note"), URL: nilIfEmpty(link)}
	id, err := s.store.CreateVenue(r.Context(), &venue)
	if err != nil {
		err = duplicateName(err, "venue", name)
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/venues/%d", id))
}

func (s *server) updateVenue(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	if err := parseForm(w, r); err != nil {
		s.fail(w, r, err)
		return
	}

	name, err := required(r, "name")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	city, err := required(r, "city")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, err := formLogo(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	link, err := formURL(r, "url")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	patch := models.VenuePatch{ID: id, Name: &name, City: &city, Logo: logo, Note: ptr(formValue(r, "note")), URL: &link}
	if err := s.store.UpdateVenue(r.Context(), &patch); err != nil {
		err = duplicateName(err, "venue", name)
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/venues/%d", id))
}

func (s *server) deleteVenue(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	if err := s.store.DeleteVenue(r.Context(), id); err != nil {
		if store.IsConstraintError(err) {
			err = fmt.Errorf("cannot delete a venue that has events: %w", err)
		}
		s.fail(w, r, err)
		return
	}

	redirect(w, r, "/venues")
}
