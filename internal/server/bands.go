package server

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"fmt"
	"net/http"
)

type bandListData struct {
	Q     string
	Bands []models.BandView
}

func (s *server) listBands(w http.ResponseWriter, r *http.Request) {
	q := formValue(r, "q")
	bands, err := s.store.ListBands(r.Context(), q)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "bands", page{Tab: "bands", Title: "Bands", Data: bandListData{Q: q, Bands: bands}})
}

type bandData struct {
	Band     models.BandView
	Upcoming []models.EventView
	Past     []models.EventView
}

func (s *server) showBand(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	band, err := s.store.GetBand(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	events, err := s.store.ListEventsForBand(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	upcoming, past := splitByDate(events)
	s.render(w, r, http.StatusOK, "band", page{Tab: "bands", Title: band.Name, Data: bandData{Band: band, Upcoming: upcoming, Past: past}})
}

func (s *server) newBand(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "band_form", page{Tab: "bands", Title: "New band", Data: models.BandView{}})
}

func (s *server) editBand(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	band, err := s.store.GetBand(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, "band_form", page{Tab: "bands", Title: "Edit " + band.Name, Data: band})
}

func (s *server) createBand(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		s.fail(w, r, err)
		return
	}

	name, err := required(r, "name")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, err := formLogo(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	id, err := s.store.CreateBand(r.Context(), &models.BandCreate{Name: name, Logo: logo, Note: optional(r, "note")})
	if err != nil {
		err = duplicateName(err, "band", name)
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/bands/%d", id))
}

func (s *server) updateBand(w http.ResponseWriter, r *http.Request) {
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

	logo, err := formLogo(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	patch := models.BandPatch{ID: id, Name: &name, Logo: logo, Note: ptr(formValue(r, "note"))}
	if err := s.store.UpdateBand(r.Context(), &patch); err != nil {
		err = duplicateName(err, "band", name)
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/bands/%d", id))
}

func (s *server) deleteBand(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	if err := s.store.DeleteBand(r.Context(), id); err != nil {
		if store.IsConstraintError(err) {
			err = fmt.Errorf("cannot delete a band that played at events: %w", err)
		}
		s.fail(w, r, err)
		return
	}

	redirect(w, r, "/bands")
}
