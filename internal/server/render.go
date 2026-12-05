package server

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed templates
var templateFS embed.FS

const (
	dateLayout = "2006-01-02"
	timeLayout = "15:04"
)

// templates holds one template set per page, each combined with the shared layout and partials.
type templates struct {
	pages    map[string]*template.Template
	partials *template.Template
}

var funcs = template.FuncMap{
	"static": staticURL,
	"deref": func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	},
	"fmtDate":     func(s string) string { return formatDate(s, "Mon 2 Jan 2006") },
	"day":         func(s string) string { return formatDate(s, "2") },
	"month":       func(s string) string { return formatDate(s, "Jan") },
	"year":        func(s string) string { return formatDate(s, "2006") },
	"weekday":     func(s string) string { return formatDate(s, "Mon") },
	"isToday":     func(s string) bool { return s == time.Now().Format(dateLayout) },
	"eventTitle":  eventTitle,
	"domain":      domain,
	"countries":   func() []country { return countries },
	"countryName": countryName,
	"flag":        flagEmoji,
	"markdown":    renderMarkdown,
	// logoURL returns the versioned URL of a logo, or "" when there is no logo.
	"logoURL": func(kind string, id int64, version string) string {
		if version == "" {
			return ""
		}
		return fmt.Sprintf("/%s/%d/logo?v=%s", kind, id, version)
	},
	// dict builds a map from key/value pairs, for passing several values to a template.
	"dict": func(kv ...any) (map[string]any, error) {
		if len(kv)%2 != 0 {
			return nil, errors.New("dict needs an even number of arguments")
		}
		m := make(map[string]any, len(kv)/2)
		for i := 0; i < len(kv); i += 2 {
			k, ok := kv[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict key %v is not a string", kv[i])
			}
			m[k] = kv[i+1]
		}
		return m, nil
	},
	// initial returns the first letter of a name, used for logo placeholders.
	"initial": func(name string) string {
		for _, r := range name {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return strings.ToUpper(string(r))
			}
		}
		r, _ := utf8.DecodeRuneInString(name)
		return string(r)
	},
	// hue derives a stable color hue from a name, so placeholders get their own color.
	"hue": func(name string) int {
		h := fnv.New32a()
		h.Write([]byte(name))
		return int(h.Sum32() % 360)
	},
}

// eventTitle returns the event name. Unnamed events are titled after their
// headliners ("A + B at Venue"), or "Night at Venue" when none are marked.
func eventTitle(e models.EventView) string {
	if e.Name != nil && strings.TrimSpace(*e.Name) != "" {
		return *e.Name
	}
	// The forms require a venue, but the database column allows none.
	if e.Venue == nil {
		return "Untitled gig"
	}
	var headliners []string
	for _, b := range e.Bands {
		if b.Headliner {
			headliners = append(headliners, b.Name)
		}
	}
	if len(headliners) == 0 {
		return "Night at " + e.Venue.Name
	}
	return strings.Join(headliners, " + ") + " at " + e.Venue.Name
}

// domain returns the host of a URL without a leading "www.", used as the text
// of a link to it. A value without a host is returned as is.
func domain(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return s
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func formatDate(s, layout string) string {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return s
	}
	return t.Format(layout)
}

func loadTemplates() (*templates, error) {
	shared := []string{"templates/layout.html", "templates/partials.html"}

	partials, err := template.New("partials").Funcs(funcs).ParseFS(templateFS, shared[1])
	if err != nil {
		return nil, fmt.Errorf("error parsing partials: %w", err)
	}

	pageFiles, err := fs.Glob(templateFS, "templates/pages/*.html")
	if err != nil {
		return nil, fmt.Errorf("error listing templates: %w", err)
	}

	t := &templates{pages: make(map[string]*template.Template), partials: partials}
	for _, f := range pageFiles {
		name := strings.TrimSuffix(strings.TrimPrefix(f, "templates/pages/"), ".html")
		pt, err := template.New(name).Funcs(funcs).ParseFS(templateFS, append(shared, f)...)
		if err != nil {
			return nil, fmt.Errorf("error parsing template %s: %w", f, err)
		}
		t.pages[name] = pt
	}

	return t, nil
}

// page is the data passed to every page template.
type page struct {
	Tab   string // active tab: events, bands, or venues
	Title string
	Data  any
	// Form is set for create and edit screens, which hide the tab bar.
	Form bool
}

// render renders a full page (htmx swaps the parts it needs).
func (s *server) render(w http.ResponseWriter, r *http.Request, status int, name string, p page) {
	t, ok := s.tmpl.pages[name]
	if !ok {
		s.fail(w, r, fmt.Errorf("template %q does not exist", name))
		return
	}

	p.Form = strings.HasSuffix(name, "_form")

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", p); err != nil {
		s.fail(w, r, fmt.Errorf("error rendering %s: %w", name, err))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// renderPartial renders a single named partial template.
func (s *server) renderPartial(w http.ResponseWriter, r *http.Request, name string, data any) {
	var buf bytes.Buffer
	if err := s.tmpl.partials.ExecuteTemplate(&buf, name, data); err != nil {
		s.fail(w, r, fmt.Errorf("error rendering %s: %w", name, err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

// isHTMX reports whether the request was made by htmx.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// redirect sends the browser to url after a successful form submission.
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if isHTMX(r) {
		w.Header().Set("HX-Location", url)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// statusError attaches an HTTP status code to an error.
type statusError struct {
	status int
	err    error
}

func (e *statusError) Error() string { return e.err.Error() }
func (e *statusError) Unwrap() error { return e.err }

// badRequest returns an error that results in a 400 response.
func badRequest(format string, args ...any) error {
	return &statusError{status: http.StatusBadRequest, err: fmt.Errorf(format, args...)}
}

// statusFor maps an error to an HTTP status code.
func statusFor(err error) int {
	var se *statusError
	switch {
	case errors.As(err, &se):
		return se.status
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound
	case store.IsConstraintError(err):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// errorChain flattens an error into each layer of its wrap chain, outermost first.
func errorChain(err error) []string {
	var chain []string
	var walk func(error)
	walk = func(e error) {
		for e != nil {
			chain = append(chain, fmt.Sprintf("%T: %s", e, e.Error()))
			switch u := e.(type) { //nolint:errorlint // walks the wrap chain by hand, one layer at a time
			case interface{ Unwrap() []error }:
				for _, inner := range u.Unwrap() {
					walk(inner)
				}
				return
			case interface{ Unwrap() error }:
				e = u.Unwrap()
			default:
				return
			}
		}
	}
	walk(err)
	return chain
}

type errorData struct {
	Status     int
	StatusText string
	Message    string
	Chain      []string
}

// fail logs err and writes an error response containing the complete error chain.
// htmx requests get the error rendered into the toast area instead of the page.
func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status := statusFor(err)
	log.Printf("error: %s %s: %d: %v", r.Method, r.URL.RequestURI(), status, err) //nolint:gosec // G706: RequestURI is percent-encoded, no raw newlines

	data := errorData{
		Status:     status,
		StatusText: http.StatusText(status),
		Message:    err.Error(),
		Chain:      errorChain(err),
	}

	var buf bytes.Buffer
	if err := s.tmpl.partials.ExecuteTemplate(&buf, "error", data); err != nil {
		log.Printf("error rendering error template: %v", err)
		http.Error(w, data.Message, status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if isHTMX(r) {
		w.Header().Set("HX-Retarget", "#toast")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.Header().Set("HX-Reselect", ".error-box")
		// Keep the address bar on the page that is still shown, not on the form action.
		w.Header().Set("HX-Push-Url", "false")
		w.WriteHeader(status)
		_, _ = buf.WriteTo(w)
		return
	}

	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%d %s</title><link rel="stylesheet" href="%s"></head>
<body><main class="page">`, status, template.HTMLEscapeString(data.StatusText), staticURL("style.css"))
	_, _ = buf.WriteTo(w)
	_, _ = fmt.Fprint(w, `<p><a href="/events">Back to events</a></p></main></body></html>`)
}
