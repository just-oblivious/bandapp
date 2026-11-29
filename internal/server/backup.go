package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// backup serves a snapshot of the entire sqlite database as a file download.
func (s *server) backup(w http.ResponseWriter, r *http.Request) {
	f, err := os.CreateTemp("", "bandapp-backup-*.db")
	if err != nil {
		s.fail(w, r, fmt.Errorf("error creating backup file: %w", err))
		return
	}
	defer func() {
		_ = f.Close()
		if err := os.Remove(f.Name()); err != nil { //nolint:gosec // G703: path is from os.CreateTemp, not user input
			log.Printf("error removing backup file: %v", err)
		}
	}()

	if err := s.store.Backup(r.Context(), f.Name()); err != nil {
		s.fail(w, r, err)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "application/vnd.sqlite3")
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="bandapp-%s.db"`, time.Now().Format("20060102-150405")))
	h.Set("Cache-Control", "no-store")
	// ServeContent seeks to the end for the size, so it sees what VACUUM INTO wrote.
	http.ServeContent(w, r, "", time.Time{}, f)
}
