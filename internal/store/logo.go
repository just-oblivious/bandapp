package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

// Logos live in their own table per owner (band_logo, venue_logo), keyed by the
// owner's id and deleted with it. Keeping the blobs out of the owner's rows means
// listing bands or venues never reads through them; lists read only the version.

// setLogo stores, replaces or removes the logo of a band or venue (owner). A nil
// logo leaves it as is; an empty one removes it.
func setLogo(ctx context.Context, tx *sql.Tx, owner string, id int64, logo *[]byte) error {
	if logo == nil {
		return nil
	}

	if len(*logo) == 0 {
		//nolint:gosec // G201: owner is "band" or "venue", from this package.
		q := fmt.Sprintf("DELETE FROM %[1]s_logo WHERE %[1]s_id = ?;", owner)
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("error removing logo of %s %d: %w", owner, id, err)
		}
		return nil
	}

	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	q := fmt.Sprintf(`
	INSERT INTO %[1]s_logo (%[1]s_id, logo_version, logo_data) VALUES (?, ?, ?)
	ON CONFLICT (%[1]s_id) DO UPDATE SET logo_version = excluded.logo_version, logo_data = excluded.logo_data;`, owner)
	if _, err := tx.ExecContext(ctx, q, id, LogoVersion(*logo), *logo); err != nil {
		return fmt.Errorf("error storing logo of %s %d: %w", owner, id, err)
	}
	return nil
}

// getLogo returns the logo of a band or venue (owner) and its version. It returns
// ErrNotFound when the owner doesn't exist or has no logo.
func (s *Store) getLogo(ctx context.Context, owner string, id int64) ([]byte, string, error) {
	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	q := fmt.Sprintf("SELECT logo_data, logo_version FROM %[1]s_logo WHERE %[1]s_id = ?;", owner)
	row := s.db.QueryRowContext(ctx, q, id)

	var data []byte
	var version string
	if err := row.Scan(&data, &version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", fmt.Errorf("logo of %s %d: %w", owner, id, ErrNotFound)
		}
		return nil, "", fmt.Errorf("error getting logo of %s %d: %w", owner, id, err)
	}
	return data, version, nil
}

// GetLogoForBand returns the logo of a band and its version.
func (s *Store) GetLogoForBand(ctx context.Context, id int64) ([]byte, string, error) {
	return s.getLogo(ctx, "band", id)
}

// GetLogoForVenue returns the logo of a venue and its version.
func (s *Store) GetLogoForVenue(ctx context.Context, id int64) ([]byte, string, error) {
	return s.getLogo(ctx, "venue", id)
}

// moveLogos moves logos from the band and venue rows, where databases from before
// 1.33 keep them, into their own tables, and reports whether it moved any.
func (s *Store) moveLogos(ctx context.Context) (bool, error) {
	moved := false
	for _, owner := range []string{"band", "venue"} {
		has, err := s.hasColumn(ctx, owner, owner+"_logo")
		if err != nil {
			return moved, err
		}
		if !has {
			continue
		}
		if err := s.moveLogosOf(ctx, owner); err != nil {
			return moved, err
		}
		log.Printf("moved %s logos to their own table", owner)
		moved = true
	}
	return moved, nil
}

// moveLogosOf moves the logos of a band or venue (owner) from its rows into its
// logo table, dropping the old column.
func (s *Store) moveLogosOf(ctx context.Context, owner string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	q := fmt.Sprintf(`
	INSERT INTO %[1]s_logo (%[1]s_id, logo_version, logo_data)
	SELECT %[1]s_id, logo_version(%[1]s_logo), %[1]s_logo FROM %[1]s WHERE length(%[1]s_logo) > 0;
	ALTER TABLE %[1]s DROP COLUMN %[1]s_logo;`, owner)
	if _, err := tx.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("error moving %s logos: %w", owner, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error moving %s logos: %w", owner, err)
	}
	return nil
}
