package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"strconv"
	"strings"

	"modernc.org/sqlite"
)

// ErrNotFound is returned (wrapped) when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// sqliteConstraint is the primary result code for SQLITE_CONSTRAINT.
const sqliteConstraint = 19

func init() {
	// logo_version returns a short fingerprint of a blob, used to version the logos
	// of databases from before 1.33 when moving them to their own tables.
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
	//nolint:gosec // G202: the logo tables come from logoTableSQL with constant names.
	sql := `
	CREATE TABLE IF NOT EXISTS venue (
		venue_id INTEGER PRIMARY KEY AUTOINCREMENT,
		venue_name TEXT NOT NULL UNIQUE,
		venue_city TEXT NOT NULL,
		venue_note TEXT,
		venue_url TEXT
	);

	CREATE TABLE IF NOT EXISTS band (
		band_id INTEGER PRIMARY KEY AUTOINCREMENT,
		band_name TEXT NOT NULL UNIQUE,
		band_note TEXT,
		band_url TEXT,
		band_country TEXT
	);

	CREATE TABLE IF NOT EXISTS event (
		event_id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_date TEXT NOT NULL,
		event_time TEXT NOT NULL DEFAULT '20:00',
		event_end_time TEXT,
		event_name TEXT,
		event_note TEXT,
		event_url TEXT,
		venue_id INTEGER REFERENCES venue(venue_id) ON DELETE RESTRICT
		);

	CREATE TABLE IF NOT EXISTS band_event (
		event_id INTEGER,
		band_id INTEGER,
		play_order INTEGER NOT NULL,
		headliner INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (event_id, band_id),
		FOREIGN KEY(event_id) REFERENCES event(event_id) ON DELETE CASCADE,
		FOREIGN KEY(band_id) REFERENCES band(band_id) ON DELETE RESTRICT
	);

	-- The primary key covers lookups by event; this covers those by band, like
	-- counting a band's events in the band list and checking a band before delete.
	CREATE INDEX IF NOT EXISTS band_event_band ON band_event(band_id);` + logoTableSQL("band", "band_logo") + logoTableSQL("venue", "venue_logo")

	if _, err := s.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("error initializing database: %w", err)
	}

	if err := s.migrate(ctx); err != nil {
		return err
	}

	// Names are looked up case-insensitively, so they must be unique ignoring case too.
	// Older databases may already hold names that differ only in case; they keep
	// working, and the index is created once those duplicates are renamed.
	indexes := []string{
		"CREATE UNIQUE INDEX IF NOT EXISTS band_name_nocase ON band(band_name COLLATE NOCASE);",
		"CREATE UNIQUE INDEX IF NOT EXISTS venue_name_nocase ON venue(venue_name COLLATE NOCASE);",
	}
	for _, q := range indexes {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			if !IsConstraintError(err) {
				return fmt.Errorf("error initializing database: %w", err)
			}
			log.Printf("warning: names that differ only in case exist, rename them to enforce unique names: %v", err)
		}
	}

	return nil
}

// migrate brings a database created by an older version up to the current schema.
func (s *Store) migrate(ctx context.Context) error {
	// 1.18 added the event start time; existing events start at 20:00.
	has, err := s.hasColumn(ctx, "event", "event_time")
	if err != nil {
		return err
	}
	if !has {
		q := "ALTER TABLE event ADD COLUMN event_time TEXT NOT NULL DEFAULT '20:00';"
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("error adding event start time: %w", err)
		}
		log.Printf("added a start time to events, set to 20:00 for existing events")
	}

	// 1.36 added the event end time; NULL stands for the default, a few hours
	// after the start time.
	has, err = s.hasColumn(ctx, "event", "event_end_time")
	if err != nil {
		return err
	}
	if !has {
		if _, err := s.db.ExecContext(ctx, "ALTER TABLE event ADD COLUMN event_end_time TEXT;"); err != nil {
			return fmt.Errorf("error adding event end time: %w", err)
		}
		log.Printf("added an end time to events, existing events use the default")
	}

	// 1.21 added headliners to the line-up; existing line-ups have none.
	has, err = s.hasColumn(ctx, "band_event", "headliner")
	if err != nil {
		return err
	}
	if !has {
		q := "ALTER TABLE band_event ADD COLUMN headliner INTEGER NOT NULL DEFAULT 0;"
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("error adding headliners: %w", err)
		}
		log.Printf("added headliners to event line-ups")
	}

	// 1.24 added an optional URL to events, bands and venues.
	for _, table := range []string{"event", "band", "venue"} {
		col := table + "_url"
		has, err = s.hasColumn(ctx, table, col)
		if err != nil {
			return err
		}
		if !has {
			q := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s TEXT;", table, col)
			if _, err := s.db.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("error adding %s URL: %w", table, err)
			}
			log.Printf("added a URL to %ss", table)
		}
	}

	// 1.26 added an optional country to bands.
	has, err = s.hasColumn(ctx, "band", "band_country")
	if err != nil {
		return err
	}
	if !has {
		if _, err := s.db.ExecContext(ctx, "ALTER TABLE band ADD COLUMN band_country TEXT;"); err != nil {
			return fmt.Errorf("error adding band country: %w", err)
		}
		log.Printf("added a country to bands")
	}

	// 1.33 moved logos to their own tables, so lists of bands and venues don't
	// read through them, and 1.34 added thumbnails. Vacuum to give back the space
	// the logos took before they were copied.
	changed, err := s.migrateLogos(ctx)
	if err != nil {
		return err
	}
	if changed {
		if _, err := s.db.ExecContext(ctx, "VACUUM;"); err != nil {
			return fmt.Errorf("error vacuuming after migrating logos: %w", err)
		}
	}
	return nil
}

// hasColumn reports whether table has a column named col.
func (s *Store) hasColumn(ctx context.Context, table, col string) (bool, error) {
	row := s.db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info(?) WHERE name = ?;", table, col)
	var n int
	if err := row.Scan(&n); err != nil {
		return false, fmt.Errorf("error reading schema of %s: %w", table, err)
	}
	return n > 0, nil
}

// checkAffected returns ErrNotFound when res affected no rows.
func checkAffected(res sql.Result, what string, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking %s %d: %w", what, id, err)
	}
	if n == 0 {
		return fmt.Errorf("%s %d: %w", what, id, ErrNotFound)
	}
	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// likePattern turns a search query into a LIKE pattern matching anywhere in a value.
// LIKE wildcards in the query are escaped, so queries using it need ESCAPE '\'.
func likePattern(q string) string {
	q = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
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
