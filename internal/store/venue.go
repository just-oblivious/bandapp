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

	q, args := b.InsertSQL("venue")

	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating venue: %w", err)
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

	if len(b.cols) == 0 {
		return nil
	}

	q, args := b.UpdateSQL("venue", "venue_id = ?")
	args = append(args, venue.ID)

	if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("error updating venue %d: %w", venue.ID, err)
	}

	return nil
}

// DeleteVenue deletes a venue.
func (s *Store) DeleteVenue(ctx context.Context, id int64) error {
	q := "DELETE FROM venue WHERE venue_id = ?;"

	if _, err := s.db.ExecContext(ctx, q, id); err != nil {
		return fmt.Errorf("error deleting venue %d: %w", id, err)
	}

	return nil
}

// ListVenues lists all venues.
func (s *Store) ListVenues(ctx context.Context) ([]models.VenueView, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT venue_id, venue_name, venue_city, venue_note FROM venue;")
	if err != nil {
		return nil, fmt.Errorf("error listing venues: %w", err)
	}

	var venues []models.VenueView

	for rows.Next() {
		var v models.VenueView
		if err := rows.Scan(&v.ID, &v.Name, &v.City, &v.Note); err != nil {
			return nil, fmt.Errorf("error listing venues: %w", err)
		}
		venues = append(venues, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing venues: %w", err)
	}

	return venues, nil
}

// GetVenue gets a venue by ID.
func (s *Store) GetVenue(ctx context.Context, id int64) (models.VenueView, error) {
	row := s.db.QueryRowContext(ctx, "SELECT venue_id, venue_name, venue_city, venue_note FROM venue WHERE venue_id=?;", id)

	var v models.VenueView

	if err := row.Scan(&v.ID, &v.Name, &v.City, &v.Note); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return v, fmt.Errorf("venue not found: %d", id)
		}
		return v, err
	}

	return v, nil
}

// GetLogoForVenue returns the logo for a venue by ID.
func (s *Store) GetLogoForVenue(ctx context.Context, id int64) ([]byte, error) {
	row := s.db.QueryRowContext(ctx, "SELECT venue_logo FROM venue WHERE venue_id=?;", id)

	var l []byte

	if err := row.Scan(&l); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("venue not found: %d", id)
		}
		return nil, err
	}

	return l, nil
}
