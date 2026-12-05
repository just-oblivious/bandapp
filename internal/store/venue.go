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
	b.AddBytes("venue_logo", venue.Logo)
	b.AddString("venue_note", venue.Note)
	b.AddString("venue_url", venue.URL)

	q, args := b.InsertSQL("venue")

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating venue %q: %w", venue.Name, err)
	}

	return res.LastInsertId()
}

// UpdateVenue patches a venue record.
func (s *Store) UpdateVenue(ctx context.Context, venue *models.VenuePatch) error {
	var b updateInsertBuilder

	b.AddString("venue_name", venue.Name)
	b.AddString("venue_city", venue.City)
	b.AddBytes("venue_logo", venue.Logo)
	b.AddString("venue_note", venue.Note)
	b.AddString("venue_url", venue.URL)

	if len(b.cols) == 0 {
		return nil
	}

	q, args := b.UpdateSQL("venue", "venue_id = ?")
	args = append(args, venue.ID)

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("error updating venue %d: %w", venue.ID, err)
	}

	return checkAffected(res, "venue", venue.ID)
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
	SELECT venue_id, venue_name, venue_city, venue_note, venue_url, coalesce(logo_version(venue_logo), '')
	FROM venue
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
	q := "SELECT venue_id, venue_name, venue_city, venue_note, venue_url, coalesce(logo_version(venue_logo), '') FROM venue WHERE venue_id = ?;"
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

// GetLogoForVenue returns the logo for a venue by ID (nil if the venue has no logo).
func (s *Store) GetLogoForVenue(ctx context.Context, id int64) ([]byte, error) {
	row := s.db.QueryRowContext(ctx, "SELECT venue_logo FROM venue WHERE venue_id = ?;", id)

	var l []byte

	if err := row.Scan(&l); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("venue %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("error getting logo for venue %d: %w", id, err)
	}

	return l, nil
}
