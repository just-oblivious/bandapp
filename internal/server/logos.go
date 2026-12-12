package server

import (
	"bandapp/internal/models"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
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

// setBandLogo sets or removes the logo of a band (see uploadedLogo).
func (s *server) setBandLogo(w http.ResponseWriter, r *http.Request) {
	s.setLogo(w, r, "bands", func(ctx context.Context, id int64, logo *[]byte) error {
		if _, err := s.store.GetBand(ctx, id); err != nil {
			return err
		}
		return s.store.UpdateBand(ctx, &models.BandPatch{ID: id, Logo: logo})
	})
}

// setVenueLogo sets or removes the logo of a venue (see uploadedLogo).
func (s *server) setVenueLogo(w http.ResponseWriter, r *http.Request) {
	s.setLogo(w, r, "venues", func(ctx context.Context, id int64, logo *[]byte) error {
		if _, err := s.store.GetVenue(ctx, id); err != nil {
			return err
		}
		return s.store.UpdateVenue(ctx, &models.VenuePatch{ID: id, Logo: logo})
	})
}

// setLogo saves the uploaded logo with save and redirects to the record.
func (s *server) setLogo(w http.ResponseWriter, r *http.Request, kind string,
	save func(context.Context, int64, *[]byte) error) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	logo, err := uploadedLogo(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	if err := save(r.Context(), id, logo); err != nil {
		s.fail(w, r, err)
		return
	}

	redirect(w, r, fmt.Sprintf("/%s/%d", kind, id))
}

// uploadedLogo reads the logo posted to a logo endpoint, returning an empty
// slice to remove it. The image is either the request body itself, or the
// "logo" file of a multipart form. The body is sniffed rather than trusting its
// content type, because curl --data-binary labels it as a urlencoded form. A
// form with remove_logo set removes the logo.
func uploadedLogo(w http.ResponseWriter, r *http.Request) (*[]byte, error) {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct == "multipart/form-data" {
		if err := parseForm(w, r); err != nil {
			return nil, err
		}
		logo, err := formLogo(r)
		if err != nil {
			return nil, err
		}
		if logo == nil {
			return nil, badRequest("no logo: upload a logo file, or send remove_logo=1 to remove it")
		}
		return logo, nil
	}

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLogoSize))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, badRequest("logo is too large (max %d bytes)", maxLogoSize)
	}
	if err != nil {
		return nil, badRequest("error reading logo: %w", err)
	}
	if len(data) == 0 {
		return nil, badRequest("no logo: send the image as the request body")
	}
	if !strings.HasPrefix(imageContentType(data), "image/") {
		if q, err := url.ParseQuery(string(data)); err == nil && q.Get("remove_logo") != "" {
			return ptr([]byte{}), nil
		}
	}
	if err := checkLogo(data); err != nil {
		return nil, err
	}
	return &data, nil
}
