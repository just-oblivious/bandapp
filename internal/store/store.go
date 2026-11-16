package store

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

// NewStore initializes the db and returns a new Store.
func NewStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(ON)", path))

	if err != nil {
		return nil, fmt.Errorf("error opening db %s: %w", path, err)
	}

	store := &Store{db: db}
	if err := store.init(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

// init initializes the db schema.
func (s *Store) init(ctx context.Context) error {
	sql := `
	CREATE TABLE IF NOT EXISTS venue (
		venue_id INTEGER PRIMARY KEY AUTOINCREMENT,
		venue_name TEXT NOT NULL UNIQUE,
		venue_city TEXT NOT NULL,
		venue_logo BLOB,
		venue_note TEXT
	);

	CREATE TABLE IF NOT EXISTS band (
		band_id INTEGER PRIMARY KEY AUTOINCREMENT,
		band_name TEXT NOT NULL UNIQUE,
		band_logo BLOB,
		band_note TEXT
	);

	CREATE TABLE IF NOT EXISTS event (
		event_id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_date TEXT NOT NULL,
		event_name TEXT,
		event_note TEXT,
		venue_id INTEGER REFERENCES venue(venue_id) ON DELETE RESTRICT
		);

	CREATE TABLE IF NOT EXISTS band_event (
		event_id INTEGER,
		band_id INTEGER,
		play_order INTEGER NOT NULL,
		PRIMARY KEY (event_id, band_id),
		FOREIGN KEY(event_id) REFERENCES event(event_id) ON DELETE CASCADE,
		FOREIGN KEY(band_id) REFERENCES band(band_id) ON DELETE RESTRICT
	);`

	if _, err := s.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("error initializing database: %w", err)
	}

	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}
