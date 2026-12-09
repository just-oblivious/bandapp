package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// keepSnapshots is how many snapshots snapshot keeps; older ones are deleted.
	keepSnapshots = 10
	// snapshotPattern matches the names of snapshots, which sort by age.
	snapshotPattern = "bandapp-[0-9]*-[0-9]*.db"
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

// snapshot writes a snapshot of the database to dir, named after the time, and
// deletes all but the newest keepSnapshots snapshots there. It returns the path
// of the new snapshot and the names of the snapshots kept, newest first.
func (s *server) snapshot(ctx context.Context, dir string) (string, []string, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", nil, fmt.Errorf("error creating backup directory: %w", err)
	}

	path := filepath.Join(dir, "bandapp-"+time.Now().Format("20060102-150405")+".db")
	// Creating the file first claims the name: VACUUM INTO accepts an empty file.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640) //nolint:gosec // G304: path is built from the config and the time
	if errors.Is(err, fs.ErrExist) {
		return "", nil, badRequest("a snapshot was made this second already, try again in a moment")
	}
	if err != nil {
		return "", nil, fmt.Errorf("error creating backup file: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", nil, fmt.Errorf("error creating backup file: %w", err)
	}

	if err := s.store.Backup(ctx, path); err != nil {
		if rmErr := os.Remove(path); rmErr != nil {
			log.Printf("error removing incomplete backup: %v", rmErr)
		}
		return "", nil, err
	}

	kept, err := pruneSnapshots(dir)
	if err != nil {
		return "", nil, err
	}
	return path, kept, nil
}

// pruneSnapshots deletes all but the newest keepSnapshots snapshots in dir, and
// returns the names of those kept, newest first. Other files are left alone.
func pruneSnapshots(dir string) ([]string, error) {
	names, err := filepath.Glob(filepath.Join(dir, snapshotPattern))
	if err != nil {
		return nil, fmt.Errorf("error listing backups: %w", err)
	}
	for i, n := range names {
		names[i] = filepath.Base(n)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(b, a) })

	for _, old := range names[min(len(names), keepSnapshots):] {
		if err := os.Remove(filepath.Join(dir, old)); err != nil {
			return nil, fmt.Errorf("error deleting old backup: %w", err)
		}
	}
	return names[:min(len(names), keepSnapshots)], nil
}
