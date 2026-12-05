package server

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"fmt"
	"net/http"
	"unicode"
	"unicode/utf8"
)

type letterGroup struct {
	Letter string
	Bands  []models.BandView
}

type bandListData struct {
	Q       string
	Letters []letterGroup
	Shown   int // bands in the list, which a search narrows down
	Total   int // all bands
	// Countries counts the listed bands per country, most bands first.
	Countries []countryCount
}

type countryCount struct {
	country
	Bands int
}

// countByCountry counts bands per country, ordered from most to fewest bands.
// Bands without a country are left out.
func countByCountry(bands []models.BandView) []countryCount {
	counts := make(map[string]int)
	for _, b := range bands {
		counts[b.Country]++
	}
	used, _ := splitCountries(counts)
	result := make([]countryCount, len(used))
	for i, c := range used {
		result[i] = countryCount{country: c, Bands: counts[c.Code]}
	}
	return result
}

// groupByLetter groups bands, sorted by name, under the upper-case first letter
// of their name. Names that don't start with a letter go under "#".
func groupByLetter(bands []models.BandView) []letterGroup {
	var groups []letterGroup
	index := make(map[string]int) // letter -> position in groups
	for _, b := range bands {
		letter := "#"
		if r, _ := utf8.DecodeRuneInString(b.Name); unicode.IsLetter(r) {
			letter = string(unicode.ToUpper(r))
		}
		// Bands are sorted, so a letter's bands are adjacent, except names starting
		// with symbols, which sort both before and after the letters.
		i, ok := index[letter]
		if !ok {
			i = len(groups)
			index[letter] = i
			groups = append(groups, letterGroup{Letter: letter})
		}
		groups[i].Bands = append(groups[i].Bands, b)
	}
	return groups
}

func (s *server) listBands(w http.ResponseWriter, r *http.Request) {
	q := formValue(r, "q")
	bands, err := s.store.ListBands(r.Context(), q)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	total := len(bands)
	if q != "" {
		if total, err = s.store.CountBands(r.Context()); err != nil {
			s.fail(w, r, err)
			return
		}
	}

	data := bandListData{
		Q: q, Letters: groupByLetter(bands), Shown: len(bands), Total: total,
		Countries: countByCountry(bands),
	}
	s.render(w, r, http.StatusOK, "bands", page{Tab: "bands", Title: "Bands", Data: data})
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

type bandFormData struct {
	models.BandView
	// The country choices: those with bands first, then the rest.
	UsedCountries  []country
	OtherCountries []country
}

func (s *server) renderBandForm(w http.ResponseWriter, r *http.Request, title string, band models.BandView) {
	counts, err := s.store.CountBandsByCountry(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}

	data := bandFormData{BandView: band}
	data.UsedCountries, data.OtherCountries = splitCountries(counts)
	s.render(w, r, http.StatusOK, "band_form", page{Tab: "bands", Title: title, Data: data})
}

func (s *server) newBand(w http.ResponseWriter, r *http.Request) {
	s.renderBandForm(w, r, "New band", models.BandView{})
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

	s.renderBandForm(w, r, "Edit "+band.Name, band)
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

	link, err := formURL(r, "url")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	land, err := formCountry(r, "country")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	id, err := s.store.CreateBand(r.Context(), &models.BandCreate{Name: name, Logo: logo, Note: optional(r, "note"), URL: nilIfEmpty(link), Country: nilIfEmpty(land)})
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

	link, err := formURL(r, "url")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	land, err := formCountry(r, "country")
	if err != nil {
		s.fail(w, r, err)
		return
	}

	patch := models.BandPatch{ID: id, Name: &name, Logo: logo, Note: ptr(formValue(r, "note")), URL: &link, Country: &land}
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
