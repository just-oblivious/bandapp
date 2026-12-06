package store

import (
	"bandapp/internal/thumbnail"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

// Logos live in their own table per owner (band_logo, venue_logo), keyed by the
// owner's id and deleted with it. Keeping the blobs out of the owner's rows means
// listing bands or venues never reads through them; lists read only the version.
// Raster logos also get a thumbnail for list views, made when the logo is stored.

// logoTableSQL returns the statement that creates the logo table of a band or
// venue (owner) under the given name. The thumbnail comes before the logo, so
// reading it doesn't read through the logo.
func logoTableSQL(owner, table string) string {
	return fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS %[2]s (
		%[1]s_id INTEGER PRIMARY KEY REFERENCES %[1]s(%[1]s_id) ON DELETE CASCADE,
		logo_version TEXT NOT NULL,
		logo_thumb BLOB,
		logo_data BLOB NOT NULL
	);`, owner, table)
}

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
	INSERT INTO %[1]s_logo (%[1]s_id, logo_version, logo_thumb, logo_data) VALUES (?, ?, ?, ?)
	ON CONFLICT (%[1]s_id) DO UPDATE SET
		logo_version = excluded.logo_version, logo_thumb = excluded.logo_thumb, logo_data = excluded.logo_data;`, owner)
	if _, err := tx.ExecContext(ctx, q, id, LogoVersion(*logo), thumbValue(*logo), *logo); err != nil {
		return fmt.Errorf("error storing logo of %s %d: %w", owner, id, err)
	}
	return nil
}

// thumbValue returns the thumbnail of a logo to store, or nil (NULL) when it has none.
func thumbValue(logo []byte) any {
	if t := thumbnail.Make(logo); t != nil {
		return t
	}
	return nil
}

// getLogo returns the logo of a band or venue (owner) and its version, or its
// thumbnail when small is set and it has one. It returns ErrNotFound when the
// owner doesn't exist or has no logo.
func (s *Store) getLogo(ctx context.Context, owner string, id int64, small bool) ([]byte, string, error) {
	col := "logo_data"
	if small {
		col = "coalesce(logo_thumb, logo_data)"
	}
	//nolint:gosec // G201: owner is "band" or "venue", and col a constant, from this package.
	q := fmt.Sprintf("SELECT %[2]s, logo_version FROM %[1]s_logo WHERE %[1]s_id = ?;", owner, col)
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

// GetLogoForBand returns the logo of a band and its version, or its thumbnail
// when small is set and it has one.
func (s *Store) GetLogoForBand(ctx context.Context, id int64, small bool) ([]byte, string, error) {
	return s.getLogo(ctx, "band", id, small)
}

// GetLogoForVenue returns the logo of a venue and its version, or its thumbnail
// when small is set and it has one.
func (s *Store) GetLogoForVenue(ctx context.Context, id int64, small bool) ([]byte, string, error) {
	return s.getLogo(ctx, "venue", id, small)
}

// migrateLogos brings the logos of databases from older versions up to date, and
// reports whether it changed any, after which the database is worth vacuuming:
//   - before 1.33, logos were kept in the band and venue rows; they are moved to
//     their own tables;
//   - before 1.34, logo tables had no thumbnails; they are rebuilt with them.
func (s *Store) migrateLogos(ctx context.Context) (bool, error) {
	changed := false
	for _, owner := range []string{"band", "venue"} {
		inRows, err := s.hasColumn(ctx, owner, owner+"_logo")
		if err != nil {
			return changed, err
		}
		hasThumbs, err := s.hasColumn(ctx, owner+"_logo", "logo_thumb")
		if err != nil {
			return changed, err
		}

		switch {
		case inRows:
			// The logo table was just created, with thumbnails.
			if err := s.migrateLogosOf(ctx, owner, "moving", fmt.Sprintf(`
			INSERT INTO %[1]s_logo (%[1]s_id, logo_version, logo_data)
			SELECT %[1]s_id, logo_version(%[1]s_logo), %[1]s_logo FROM %[1]s WHERE length(%[1]s_logo) > 0;
			ALTER TABLE %[1]s DROP COLUMN %[1]s_logo;`, owner)); err != nil {
				return changed, err
			}
			log.Printf("moved %s logos to their own table", owner)
		case !hasThumbs:
			// Columns can only be added at the end, after the logo, so rebuild the
			// table to put the thumbnail before it.
			if err := s.migrateLogosOf(ctx, owner, "adding thumbnails to", logoTableSQL(owner, owner+"_logo_new")+fmt.Sprintf(`
			INSERT INTO %[1]s_logo_new (%[1]s_id, logo_version, logo_data)
			SELECT %[1]s_id, logo_version, logo_data FROM %[1]s_logo;
			DROP TABLE %[1]s_logo;
			ALTER TABLE %[1]s_logo_new RENAME TO %[1]s_logo;`, owner)); err != nil {
				return changed, err
			}
		default:
			continue
		}
		changed = true
	}
	return changed, nil
}

// migrateLogosOf runs the statements q, which leave the logo table of a band or
// venue (owner) with empty thumbnails, and fills in the thumbnails, all in one
// transaction. What describes the change for errors, like "moving".
func (s *Store) migrateLogosOf(ctx context.Context, owner, what, q string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	if _, err := tx.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("error %s %s logos: %w", what, owner, err)
	}
	if err := fillThumbs(ctx, tx, owner); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error %s %s logos: %w", what, owner, err)
	}
	return nil
}

// fillThumbs makes the thumbnails of all logos of bands or venues (owner).
func fillThumbs(ctx context.Context, tx *sql.Tx, owner string) error {
	ids, err := logoIDs(ctx, tx, owner)
	if err != nil {
		return err
	}

	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	get := fmt.Sprintf("SELECT logo_data FROM %[1]s_logo WHERE %[1]s_id = ?;", owner)
	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	set := fmt.Sprintf("UPDATE %[1]s_logo SET logo_thumb = ? WHERE %[1]s_id = ?;", owner)
	made := 0
	for _, id := range ids {
		var logo []byte
		if err := tx.QueryRowContext(ctx, get, id).Scan(&logo); err != nil {
			return fmt.Errorf("error getting logo of %s %d: %w", owner, id, err)
		}
		thumb := thumbValue(logo)
		if thumb == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, set, thumb, id); err != nil {
			return fmt.Errorf("error storing thumbnail of %s %d: %w", owner, id, err)
		}
		made++
	}
	log.Printf("made thumbnails for %d of %d %s logos", made, len(ids), owner)
	return nil
}

// logoIDs returns the ids of the bands or venues (owner) that have a logo.
func logoIDs(ctx context.Context, tx *sql.Tx, owner string) ([]int64, error) {
	//nolint:gosec // G201: owner is "band" or "venue", from this package.
	rows, err := tx.QueryContext(ctx, fmt.Sprintf("SELECT %[1]s_id FROM %[1]s_logo;", owner))
	if err != nil {
		return nil, fmt.Errorf("error listing %s logos: %w", owner, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("error listing %s logos: %w", owner, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing %s logos: %w", owner, err)
	}
	return ids, nil
}
