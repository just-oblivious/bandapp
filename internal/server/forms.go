package server

import (
	"bandapp/internal/store"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	maxFormSize = 16 << 20 // 16 MiB, logos included
	maxLogoSize = 8 << 20
)

// pathID parses the {id} path value.
func pathID(r *http.Request) (int64, error) {
	v := r.PathValue("id")
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, badRequest("invalid id %q: %w", v, err)
	}
	return id, nil
}

// parseForm parses a urlencoded or multipart form with a size limit.
func parseForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	err := r.ParseMultipartForm(maxFormSize)
	if err != nil && !errors.Is(err, http.ErrNotMultipart) {
		return badRequest("invalid form: %w", err)
	}
	return nil
}

// formValue returns the trimmed form value.
func formValue(r *http.Request, name string) string {
	return strings.TrimSpace(r.FormValue(name))
}

// required returns the trimmed form value, or an error when it is empty.
func required(r *http.Request, name string) (string, error) {
	v := formValue(r, name)
	if v == "" {
		return "", badRequest("%s is required", name)
	}
	return v, nil
}

// optional returns a pointer to the trimmed form value, or nil when it is empty.
func optional(r *http.Request, name string) *string {
	v := formValue(r, name)
	if v == "" {
		return nil
	}
	return &v
}

// formURL returns the optional web address in the form value, or "" when it is
// empty. An address typed without a scheme, like "coolband.com", gets https.
func formURL(r *http.Request, name string) (string, error) {
	v := formValue(r, name)
	if v == "" {
		return "", nil
	}
	if !strings.Contains(v, "://") {
		v = "https://" + v
	}
	u, err := url.Parse(v)
	if err != nil {
		return "", badRequest("invalid URL %q: %w", v, err)
	}
	// User info is refused: it is never needed, and catches addresses like
	// "mailto:someone@example.com".
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", badRequest("invalid URL %q: expected a web address like https://example.com", v)
	}
	return u.String(), nil
}

// ptr returns a pointer to v.
func ptr[T any](v T) *T {
	return &v
}

// formLogo reads the uploaded logo. It returns nil when the logo should be left
// unchanged, and an empty slice when the logo should be removed.
func formLogo(r *http.Request) (*[]byte, error) {
	if r.FormValue("remove_logo") != "" {
		return ptr([]byte{}), nil
	}

	f, hdr, err := r.FormFile("logo")
	if errors.Is(err, http.ErrMissingFile) || errors.Is(err, http.ErrNotMultipart) {
		return nil, nil
	}
	if err != nil {
		return nil, badRequest("invalid logo upload: %w", err)
	}
	defer func() { _ = f.Close() }() // read-only upload; nothing to lose on close

	if hdr.Size == 0 {
		return nil, nil
	}
	if hdr.Size > maxLogoSize {
		return nil, badRequest("logo is too large (%d bytes, max %d)", hdr.Size, maxLogoSize)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("error reading logo upload: %w", err)
	}

	if ct := imageContentType(data); !strings.HasPrefix(ct, "image/") {
		return nil, badRequest("logo must be an image, got %s", ct)
	}

	return &data, nil
}

// imageContentType sniffs the content type of image data, including SVG.
func imageContentType(data []byte) string {
	ct := http.DetectContentType(data)
	if strings.HasPrefix(ct, "text/xml") || strings.HasPrefix(ct, "text/plain") {
		head := data[:min(len(data), 1024)]
		if bytes.Contains(head, []byte("<svg")) {
			return "image/svg+xml"
		}
	}
	return ct
}

// duplicateName explains a constraint error from saving a band or venue, which
// means another one already has that name (names are unique ignoring case).
func duplicateName(err error, kind, name string) error {
	if !store.IsConstraintError(err) {
		return err
	}
	return fmt.Errorf("a %s named %q already exists (names are unique ignoring case): %w", kind, name, err)
}
