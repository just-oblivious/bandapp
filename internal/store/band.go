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

	q, args := b.InsertSQL("band")

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating band: %w", err)
	}

	return res.LastInsertId()
}

// UpdateBand patches a band record.
func (s *Store) UpdateBand(ctx context.Context, band *models.BandPatch) error {
	var b updateInsertBuilder

	b.AddString("band_name", band.Name)
	b.AddBytes("band_logo", band.Logo)
	b.AddString("band_note", band.Note)

	if len(b.cols) == 0 {
		return nil
	}

	q, args := b.UpdateSQL("band", "band_id = ?")
	args = append(args, band.ID)

	if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("error updating band %d: %w", band.ID, err)
	}

	return nil
}

// DeleteBand deletes a band.
func (s *Store) DeleteBand(ctx context.Context, id int64) error {
	q := "DELETE FROM band WHERE band_id = ?;"

	if _, err := s.db.ExecContext(ctx, q, id); err != nil {
		return fmt.Errorf("error deleting band %d: %w", id, err)
	}

	return nil
}

// ListBands lists all bands.
func (s *Store) ListBands(ctx context.Context) ([]models.BandView, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT band_id, band_name, band_logo FROM band;")
	if err != nil {
		return nil, fmt.Errorf("error listing bands: %w", err)
	}

	var bands []models.BandView

	for rows.Next() {
		var b models.BandView
		if err := rows.Scan(&b.ID, &b.Name, &b.Logo); err != nil {
			return nil, fmt.Errorf("error listing bands: %w", err)
		}
		bands = append(bands, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing bands: %w", err)
	}

	return bands, nil
}

// GetBand gets a band by ID.
func (s *Store) GetBand(ctx context.Context, id int64) (models.BandView, error) {
	row := s.db.QueryRowContext(ctx, "SELECT band_id, band_name, band_note FROM band WHERE band_id=?;", id)

	var b models.BandView

	if err := row.Scan(&b.ID, &b.Name, &b.Note); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return b, fmt.Errorf("band not found: %d", id)
		}
		return b, err
	}

	return b, nil
}

// ListBandsForEvent lists bands for an event (in the order they played).
func (s *Store) ListBandsForEvent(ctx context.Context, eventID int64) ([]models.BandView, error) {
	q := `
	SELECT b.band_id, b.band_name, b.band_note
	FROM band_event AS be
	JOIN band AS b ON b.band_id = be.band_id
	WHERE be.event_id = ?
	ORDER BY be.play_order ASC;
	`

	rows, err := s.db.QueryContext(ctx, q, eventID)

	if err != nil {
		return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
	}

	var bands []models.BandView

	for rows.Next() {
		var b models.BandView
		if err := rows.Scan(&b.ID, &b.Name, &b.Note); err != nil {
			return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
		}
		bands = append(bands, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing bands for event %d: %w", eventID, err)
	}

	return bands, nil
}

// GetLogoForBand returns the logo for a band by ID.
func (s *Store) GetLogoForBand(ctx context.Context, id int64) ([]byte, error) {
	row := s.db.QueryRowContext(ctx, "SELECT band_logo FROM band WHERE band_id=?;", id)

	var l []byte

	if err := row.Scan(&l); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("band not found: %d", id)
		}
		return nil, err
	}

	return l, nil
}
