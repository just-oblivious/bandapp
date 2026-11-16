package store

import (
	"bandapp/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// CreateEvent creates a new event record and returns the id.
func (s *Store) CreateEvent(ctx context.Context, event *models.EventCreate) (int64, error) {
	var b updateInsertBuilder

	b.AddString("event_date", &event.Date)
	b.AddString("event_name", event.Name)
	b.AddString("event_note", event.Note)
	b.AddInt64("venue_id", event.VenueID)

	q, args := b.InsertSQL("event")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("transaction error: %w", err)
	}

	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating event: %w", errors.Join(err, tx.Rollback()))
	}
	eventID, err := res.LastInsertId()

	if err := updateEventBands(ctx, tx, eventID, event.BandIDs); err != nil {
		return 0, errors.Join(err, tx.Rollback())
	}

	return eventID, tx.Commit()
}

// UpdateEvent patches an event record.
func (s *Store) UpdateEvent(ctx context.Context, event *models.EventPatch) error {
	var b updateInsertBuilder

	b.AddString("event_date", event.Date)
	b.AddString("event_name", event.Name)
	b.AddString("event_note", event.Note)
	b.AddInt64("venue_id", event.VenueID)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}

	if err := updateEventBands(ctx, tx, event.ID, event.BandIDs); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if len(b.cols) == 0 {
		return tx.Commit()
	}

	q, args := b.UpdateSQL("event", "event_id = ?")
	args = append(args, event.ID)

	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("error updating event %d: %w", event.ID, errors.Join(err, tx.Rollback()))
	}

	return tx.Commit()
}

// DeleteEvent deletes an event.
func (s *Store) DeleteEvent(ctx context.Context, id int64) error {
	q := "DELETE FROM event WHERE event_id = ?;"

	if _, err := s.db.ExecContext(ctx, q, id); err != nil {
		return fmt.Errorf("error deleting event %d: %w", id, err)
	}

	return nil
}

// updateEventBands associates bands with an event, play order is determined by the order of bandIDs.
func updateEventBands(ctx context.Context, tx *sql.Tx, eventID int64, bandIDs *[]int64) error {
	if bandIDs == nil {
		return nil
	}

	q := "DELETE from band_event WHERE event_id = ?;"
	if _, err := tx.ExecContext(ctx, q, eventID); err != nil {
		return fmt.Errorf("error associating bands with event %d: %w", eventID, err)
	}

	for i, bid := range *bandIDs {
		po := int64(i)
		var b updateInsertBuilder
		b.AddInt64("event_id", &eventID)
		b.AddInt64("band_id", &bid)
		b.AddInt64("play_order", &po)

		q, args := b.InsertSQL("band_event")

		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return fmt.Errorf("error associating band %d with event %d: %w", bid, eventID, err)
		}
	}
	return nil
}

// GetEvent gets an event by ID.
func (s *Store) GetEvent(ctx context.Context, id int64) (models.EventView, error) {
	row := s.db.QueryRowContext(ctx, "SELECT event_id, event_date, event_name, event_note, venue_id FROM event WHERE venue_id=?;", id)

	var e models.EventView
	var vid int64 = 0

	if err := row.Scan(&e.ID, &e.Date, &e.Name, &e.Note, &vid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e, fmt.Errorf("event not found: %d", id)
		}
		return e, err
	}

	if vid > 0 {
		v, err := s.GetVenue(ctx, vid)
		if err != nil {
			return e, fmt.Errorf("error getting venue for event %d: %w", e.ID, err)
		}
		e.Venue = &v
	}

	bands, err := s.ListBandsForEvent(ctx, e.ID)
	if err != nil {
		return e, err
	}
	e.Bands = bands

	return e, nil
}

// ListEvents lists all events in reverse-chronological order.
func (s *Store) ListEvents(ctx context.Context) ([]models.EventView, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT event_id, event_date, event_name, event_note, venue_id FROM event;")
	if err != nil {
		return nil, fmt.Errorf("error listing events: %w", err)
	}

	var events []models.EventView

	for rows.Next() {
		var e models.EventView
		var vid int64 = 0

		if err := rows.Scan(&e.ID, &e.Date, &e.Name, &e.Note, &vid); err != nil {
			return nil, fmt.Errorf("error listing events: %w", err)
		}

		if vid > 0 {
			v, err := s.GetVenue(ctx, vid)
			if err != nil {
				return nil, fmt.Errorf("error getting venue for event %d: %w", e.ID, err)
			}
			e.Venue = &v
		}

		bands, err := s.ListBandsForEvent(ctx, e.ID)
		if err != nil {
			return nil, err
		}
		e.Bands = bands

		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing events: %w", err)
	}

	return events, nil
}
