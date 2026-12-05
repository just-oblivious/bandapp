package store

import (
	"bandapp/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// CreateBand creates a new band record and returns the id.
func (s *Store) CreateBand(ctx context.Context, band *models.BandCreate) (int64, error) {
	var b updateInsertBuilder

	b.AddString("band_name", &band.Name)
	b.AddBytes("band_logo", band.Logo)
	b.AddString("band_note", band.Note)
	b.AddString("band_url", band.URL)
	b.AddString("band_country", band.Country)

	q, args := b.InsertSQL("band")

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating band %q: %w", band.Name, err)
	}

	return res.LastInsertId()
}

// UpdateBand patches a band record.
func (s *Store) UpdateBand(ctx context.Context, band *models.BandPatch) error {
	var b updateInsertBuilder

	b.AddString("band_name", band.Name)
	b.AddBytes("band_logo", band.Logo)
	b.AddString("band_note", band.Note)
	b.AddString("band_url", band.URL)
	b.AddString("band_country", band.Country)

	if len(b.cols) == 0 {
		return nil
	}

	q, args := b.UpdateSQL("band", "band_id = ?")
	args = append(args, band.ID)

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("error updating band %d: %w", band.ID, err)
	}

	return checkAffected(res, "band", band.ID)
}

// DeleteBand deletes a band.
func (s *Store) DeleteBand(ctx context.Context, id int64) error {
	q := "DELETE FROM band WHERE band_id = ?;"

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("error deleting band %d: %w", id, err)
	}

	return checkAffected(res, "band", id)
}

// ListBands lists bands alphabetically. A non-empty query filters on band name.
// Logos are not loaded, only their version.
func (s *Store) ListBands(ctx context.Context, query string) ([]models.BandView, error) {
	q := `
	SELECT band_id, band_name, coalesce(band_country, ''), coalesce(logo_version(band_logo), ''),
		(SELECT count(*) FROM band_event AS be WHERE be.band_id = band.band_id)
	FROM band
	WHERE ? = '' OR band_name LIKE ? ESCAPE '\'
	ORDER BY band_name COLLATE NOCASE;
	`
	rows, err := s.db.QueryContext(ctx, q, query, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("error listing bands: %w", err)
	}
	defer rows.Close()

	var bands []models.BandView

	for rows.Next() {
		var b models.BandView
		if err := rows.Scan(&b.ID, &b.Name, &b.Country, &b.LogoVersion, &b.EventCount); err != nil {
			return nil, fmt.Errorf("error listing bands: %w", err)
		}
		bands = append(bands, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing bands: %w", err)
	}

	return bands, nil
}

// GetBand gets a band by ID. The logo itself is not loaded, only its version.
func (s *Store) GetBand(ctx context.Context, id int64) (models.BandView, error) {
	q := "SELECT band_id, band_name, band_note, band_url, coalesce(band_country, ''), coalesce(logo_version(band_logo), '') FROM band WHERE band_id = ?;"
	row := s.db.QueryRowContext(ctx, q, id)

	var b models.BandView

	if err := row.Scan(&b.ID, &b.Name, &b.Note, &b.URL, &b.Country, &b.LogoVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return b, fmt.Errorf("band %d: %w", id, ErrNotFound)
		}
		return b, fmt.Errorf("error getting band %d: %w", id, err)
	}

	return b, nil
}

// CountBandsByCountry returns the number of bands per country code, leaving out
// bands without a country.
func (s *Store) CountBandsByCountry(ctx context.Context) (map[string]int, error) {
	q := "SELECT band_country, count(*) FROM band WHERE band_country <> '' GROUP BY band_country;"
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("error counting bands per country: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var code string
		var n int
		if err := rows.Scan(&code, &n); err != nil {
			return nil, fmt.Errorf("error counting bands per country: %w", err)
		}
		counts[code] = n
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error counting bands per country: %w", err)
	}

	return counts, nil
}

// CountBands returns the total number of bands.
func (s *Store) CountBands(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM band;").Scan(&n); err != nil {
		return 0, fmt.Errorf("error counting bands: %w", err)
	}
	return n, nil
}

// FindBandIDByName returns the ID of the band with the given name (case-insensitive).
func (s *Store) FindBandIDByName(ctx context.Context, name string) (int64, error) {
	row := s.db.QueryRowContext(ctx, "SELECT band_id FROM band WHERE band_name = ? COLLATE NOCASE LIMIT 1;", name)

	var id int64
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("band %q: %w", name, ErrNotFound)
		}
		return 0, fmt.Errorf("error finding band %q: %w", name, err)
	}

	return id, nil
}

// ListBandsForEvent lists bands for an event (in the order they played).
func (s *Store) ListBandsForEvent(ctx context.Context, eventID int64) ([]models.BandView, error) {
	q := `
	SELECT b.band_id, b.band_name, b.band_note, coalesce(b.band_country, ''), coalesce(logo_version(b.band_logo), '')
	FROM band_event AS be
	JOIN band AS b ON b.band_id = be.band_id
	WHERE be.event_id = ?
	ORDER BY be.play_order ASC;
	`

	rows, err := s.db.QueryContext(ctx, q, eventID)
	if err != nil {
		return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
	}
	defer rows.Close()

	var bands []models.BandView

	for rows.Next() {
		var b models.BandView
		if err := rows.Scan(&b.ID, &b.Name, &b.Note, &b.Country, &b.LogoVersion); err != nil {
			return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
		}
		bands = append(bands, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
	}

	return bands, nil
}

// GetLogoForBand returns the logo for a band by ID (nil if the band has no logo).
func (s *Store) GetLogoForBand(ctx context.Context, id int64) ([]byte, error) {
	row := s.db.QueryRowContext(ctx, "SELECT band_logo FROM band WHERE band_id = ?;", id)

	var l []byte

	if err := row.Scan(&l); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("band %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("error getting logo for band %d: %w", id, err)
	}

	return l, nil
}
