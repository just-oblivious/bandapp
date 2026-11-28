package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"hash/fnv"
	"strconv"

	"modernc.org/sqlite"
)

// ErrNotFound is returned (wrapped) when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// sqliteConstraint is the primary result code for SQLITE_CONSTRAINT.
const sqliteConstraint = 19

func init() {
	// logo_version returns a short fingerprint of a blob, used to version logo URLs
	// so browsers can cache them indefinitely.
	err := sqlite.RegisterDeterministicScalarFunction("logo_version", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			b, ok := args[0].([]byte)
			if !ok || len(b) == 0 {
				return nil, nil
			}
			return LogoVersion(b), nil
		})
	if err != nil {
		panic(err)
	}
}

// LogoVersion returns a short fingerprint of logo data.
func LogoVersion(b []byte) string {
	h := fnv.New64a()
	h.Write(b)
	return strconv.FormatUint(h.Sum64(), 36)
}

// IsConstraintError reports whether err is caused by a sqlite constraint violation
// (UNIQUE, NOT NULL, FOREIGN KEY, ...).
func IsConstraintError(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code()&0xff == sqliteConstraint
}

type Store struct {
	db *sql.DB
}

// NewStore initializes the db and returns a new Store.
func NewStore(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(ON)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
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

// likePattern turns a search query into a LIKE pattern matching anywhere in a value.
func likePattern(q string) string {
	return "%" + q + "%"
}

// Backup writes a consistent copy of the database to path, which must not
// exist or be an empty file. It is safe to call while the database is in use.
func (s *Store) Backup(ctx context.Context, path string) error {
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return fmt.Errorf("error backing up database to %s: %w", path, err)
	}
	return nil
}
