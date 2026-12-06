package store

import (
	"bandapp/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// CreateVenue creates a new venue record and returns the id.
func (s *Store) CreateVenue(ctx context.Context, venue *models.VenueCreate) (int64, error) {
	var b updateInsertBuilder

	b.AddString("venue_name", &venue.Name)
	b.AddString("venue_city", &venue.City)
	b.AddString("venue_note", venue.Note)
	b.AddString("venue_url", venue.URL)

	q, args := b.InsertSQL("venue")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating venue %q: %w", venue.Name, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error creating venue %q: %w", venue.Name, err)
	}

	if err := setLogo(ctx, tx, "venue", id, venue.Logo); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error creating venue %q: %w", venue.Name, err)
	}

	return id, nil
}

// UpdateVenue patches a venue record.
func (s *Store) UpdateVenue(ctx context.Context, venue *models.VenuePatch) error {
	var b updateInsertBuilder

	b.AddString("venue_name", venue.Name)
	b.AddString("venue_city", venue.City)
	b.AddString("venue_note", venue.Note)
	b.AddString("venue_url", venue.URL)

	if len(b.cols) == 0 && venue.Logo == nil {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	// Update the venue row first, also when only the logo changes, so a missing
	// venue is reported as not found rather than as a foreign key error.
	q, args := "UPDATE venue SET venue_id = venue_id WHERE venue_id = ?", []any{}
	if len(b.cols) > 0 {
		q, args = b.UpdateSQL("venue", "venue_id = ?")
	}
	args = append(args, venue.ID)

	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("error updating venue %d: %w", venue.ID, err)
	}
	if err := checkAffected(res, "venue", venue.ID); err != nil {
		return err
	}

	if err := setLogo(ctx, tx, "venue", venue.ID, venue.Logo); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error updating venue %d: %w", venue.ID, err)
	}

	return nil
}

// DeleteVenue deletes a venue.
func (s *Store) DeleteVenue(ctx context.Context, id int64) error {
	q := "DELETE FROM venue WHERE venue_id = ?;"

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("error deleting venue %d: %w", id, err)
	}

	return checkAffected(res, "venue", id)
}

// ListVenues lists venues ordered by city and name. A non-empty query filters on
// venue name and city. Logos are not loaded, only their version.
func (s *Store) ListVenues(ctx context.Context, query string) ([]models.VenueView, error) {
	q := `
	SELECT venue_id, venue_name, venue_city, venue_note, venue_url, coalesce(vl.logo_version, '')
	FROM venue
	LEFT JOIN venue_logo AS vl USING (venue_id)
	WHERE ? = '' OR venue_name LIKE ? ESCAPE '\' OR venue_city LIKE ? ESCAPE '\'
	ORDER BY venue_city COLLATE NOCASE, venue_name COLLATE NOCASE;
	`
	p := likePattern(query)
	rows, err := s.db.QueryContext(ctx, q, query, p, p)
	if err != nil {
		return nil, fmt.Errorf("error listing venues: %w", err)
	}
	defer rows.Close()

	var venues []models.VenueView

	for rows.Next() {
		var v models.VenueView
		if err := rows.Scan(&v.ID, &v.Name, &v.City, &v.Note, &v.URL, &v.LogoVersion); err != nil {
			return nil, fmt.Errorf("error listing venues: %w", err)
		}
		venues = append(venues, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing venues: %w", err)
	}

	return venues, nil
}

// GetVenue gets a venue by ID. The logo itself is not loaded, only its version.
func (s *Store) GetVenue(ctx context.Context, id int64) (models.VenueView, error) {
	q := `
	SELECT venue_id, venue_name, venue_city, venue_note, venue_url, coalesce(vl.logo_version, '')
	FROM venue LEFT JOIN venue_logo AS vl USING (venue_id) WHERE venue_id = ?;
	`
	row := s.db.QueryRowContext(ctx, q, id)

	var v models.VenueView

	if err := row.Scan(&v.ID, &v.Name, &v.City, &v.Note, &v.URL, &v.LogoVersion); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return v, fmt.Errorf("venue %d: %w", id, ErrNotFound)
		}
		return v, fmt.Errorf("error getting venue %d: %w", id, err)
	}

	return v, nil
}

// FindVenueIDByName returns the ID of the venue with the given name (case-insensitive).
func (s *Store) FindVenueIDByName(ctx context.Context, name string) (int64, error) {
	row := s.db.QueryRowContext(ctx, "SELECT venue_id FROM venue WHERE venue_name = ? COLLATE NOCASE LIMIT 1;", name)

	var id int64
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("venue %q: %w", name, ErrNotFound)
		}
		return 0, fmt.Errorf("error finding venue %q: %w", name, err)
	}

	return id, nil
}
