package server

import (
	"bandapp/internal/store"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"
)

func (s *server) bandLogo(w http.ResponseWriter, r *http.Request) {
	s.serveLogo(w, r, "band", s.store.GetLogoForBand)
}

func (s *server) venueLogo(w http.ResponseWriter, r *http.Request) {
	s.serveLogo(w, r, "venue", s.store.GetLogoForVenue)
}

// serveLogo serves a logo image. Logo URLs carry a version parameter that changes
// with the image, so responses can be cached by the browser indefinitely.
func (s *server) serveLogo(w http.ResponseWriter, r *http.Request, kind string,
	get func(context.Context, int64) ([]byte, error)) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, err := get(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(logo) == 0 {
		s.fail(w, r, fmt.Errorf("logo for %s %d: %w", kind, id, store.ErrNotFound))
		return
	}

	version := store.LogoVersion(logo)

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
