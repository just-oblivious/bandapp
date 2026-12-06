package server

import (
	"bytes"
	"context"
	"net/http"
	"time"
)

// bandLogo serves the logo of a band, or its thumbnail for list views when small
// is set (the full logo when it has no thumbnail).
func (s *server) bandLogo(small bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.serveLogo(w, r, s.store.GetLogoForBand, small)
	}
}

// venueLogo serves the logo of a venue, or its thumbnail for list views when
// small is set (the full logo when it has no thumbnail).
func (s *server) venueLogo(small bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.serveLogo(w, r, s.store.GetLogoForVenue, small)
	}
}

// serveLogo serves a logo image. Logo URLs carry a version parameter that changes
// with the image, so responses can be cached by the browser indefinitely.
func (s *server) serveLogo(w http.ResponseWriter, r *http.Request,
	get func(context.Context, int64, bool) ([]byte, string, error), small bool) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, version, err := get(r.Context(), id, small)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	h := w.Header()
	h.Set("Content-Type", imageContentType(logo))
	h.Set("ETag", `"`+version+`"`)
	if r.URL.Query().Get("v") == version {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=0, must-revalidate")
	}
	if h.Get("Content-Type") == "image/svg+xml" {
		// SVGs can contain scripts; never run them.
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}

	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(logo))
}
