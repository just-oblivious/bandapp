// Package server implements the bandapp web UI.
package server

import (
	"bandapp/internal/store"
	"embed"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"time"
)

//go:embed static
var static embed.FS

// staticVersion fingerprints the embedded static files. It is added to their URLs,
// so browsers fetch new files after an upgrade instead of using cached old ones.
var staticVersion = func() string {
	h := fnv.New64a()
	err := fs.WalkDir(static, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(static, path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write(b)
		return nil
	})
	if err != nil {
		panic(fmt.Sprintf("error reading static files: %v", err))
	}
	return strconv.FormatUint(h.Sum64(), 36)
}()

// staticURL returns the versioned URL of a static file.
func staticURL(name string) string {
	return "/static/" + name + "?v=" + staticVersion
}

type server struct {
	store *store.Store
	tmpl  *templates
	opts  Options
}

// Options configures the server.
type Options struct {
	// MCP serves the MCP endpoint for AI agents at /mcp.
	MCP bool
	// Version is the app version, reported to MCP clients.
	Version string
	// BackupDir is where the MCP backup tool keeps its snapshots.
	BackupDir string
}

// Serve starts the HTTP server on addr.
func Serve(st *store.Store, addr string, opts Options) error {
	tmpl, err := loadTemplates()
	if err != nil {
		return err
	}

	s := &server{store: st, tmpl: tmpl, opts: opts}

	srv := &http.Server{
		Addr:              addr,
		Handler:           logRequests(s.routes()),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", cacheFor(24*time.Hour, http.FileServerFS(static)))
	// Files at fixed root paths: browsers and iOS look for icons there regardless
	// of the <link> tags in the layout, and the web app manifest is served from
	// the root so its scope can cover the whole site.
	for path, f := range map[string]struct{ file, contentType string }{
		"/favicon.ico":                      {"static/favicon-32.png", "image/png"},
		"/apple-touch-icon.png":             {"static/apple-touch-icon.png", "image/png"},
		"/apple-touch-icon-precomposed.png": {"static/apple-touch-icon.png", "image/png"},
		"/manifest.webmanifest":             {"static/manifest.webmanifest", "application/manifest+json"},
	} {
		mux.Handle("GET "+path, cacheFor(24*time.Hour, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", f.contentType)
			http.ServeFileFS(w, r, static, f.file)
		})))
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/events", http.StatusFound)
	})

	mux.HandleFunc("GET /events", s.listEvents)
	mux.HandleFunc("GET /events/new", s.newEvent)
	mux.HandleFunc("GET /events/band-row", s.eventBandRow)
	mux.HandleFunc("POST /events", s.createEvent)
	mux.HandleFunc("GET /events/{id}", s.showEvent)
	mux.HandleFunc("GET /events/{id}/edit", s.editEvent)
	mux.HandleFunc("POST /events/{id}", s.updateEvent)
	mux.HandleFunc("POST /events/{id}/delete", s.deleteEvent)

	mux.HandleFunc("GET /bands", s.listBands)
	mux.HandleFunc("GET /bands/new", s.newBand)
	mux.HandleFunc("POST /bands", s.createBand)
	mux.HandleFunc("GET /bands/{id}", s.showBand)
	mux.HandleFunc("GET /bands/{id}/edit", s.editBand)
	mux.HandleFunc("GET /bands/{id}/logo", s.bandLogo(false))
	mux.HandleFunc("GET /bands/{id}/logo/small", s.bandLogo(true))
	mux.HandleFunc("POST /bands/{id}/logo", s.setBandLogo)
	mux.HandleFunc("POST /bands/{id}", s.updateBand)
	mux.HandleFunc("POST /bands/{id}/delete", s.deleteBand)

	mux.HandleFunc("GET /venues", s.listVenues)
	mux.HandleFunc("GET /venues/new", s.newVenue)
	mux.HandleFunc("POST /venues", s.createVenue)
	mux.HandleFunc("GET /venues/{id}", s.showVenue)
	mux.HandleFunc("GET /venues/{id}/edit", s.editVenue)
	mux.HandleFunc("GET /venues/{id}/logo", s.venueLogo(false))
	mux.HandleFunc("GET /venues/{id}/logo/small", s.venueLogo(true))
	mux.HandleFunc("POST /venues/{id}/logo", s.setVenueLogo)
	mux.HandleFunc("POST /venues/{id}", s.updateVenue)
	mux.HandleFunc("POST /venues/{id}/delete", s.deleteVenue)

	mux.HandleFunc("GET /backup", s.backup)
	mux.HandleFunc("GET /calendar.ics", s.calendar)

	if s.opts.MCP {
		mux.Handle("/mcp", s.mcpHandler())
		log.Printf("MCP endpoint at /mcp")
	} else {
		log.Printf("MCP endpoint disabled")
	}

	return mux
}

// cacheFor sets a Cache-Control header on all responses of h.
func cacheFor(d time.Duration, h http.Handler) http.Handler {
	v := fmt.Sprintf("public, max-age=%d", int(d.Seconds()))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", v)
		h.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests logs every request with its response status and duration.
func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, r)
		//nolint:gosec // G706: RequestURI is percent-encoded, no raw newlines
		log.Printf("%s %s %d %s", r.Method, r.URL.RequestURI(), rec.status, time.Since(start).Round(time.Microsecond))
	})
}
