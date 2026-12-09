package store

import (
	"bandapp/internal/models"
	"context"
	"database/sql"
	"fmt"
)

// CreateEvent creates a new event record and returns the id.
func (s *Store) CreateEvent(ctx context.Context, event *models.EventCreate) (int64, error) {
	var b updateInsertBuilder

	b.AddString("event_date", &event.Date)
	b.AddString("event_time", &event.Time)
	b.AddNullString("event_end_time", event.EndTime)
	b.AddString("event_name", event.Name)
	b.AddString("event_note", event.Note)
	b.AddString("event_url", event.URL)
	b.AddRef("venue_id", event.VenueID)

	q, args := b.InsertSQL("event")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("error creating event: %w", err)
	}

	eventID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error creating event: %w", err)
	}

	if err := updateEventBands(ctx, tx, eventID, event.Bands); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error creating event: %w", err)
	}

	return eventID, nil
}

// UpdateEvent patches an event record.
func (s *Store) UpdateEvent(ctx context.Context, event *models.EventPatch) error {
	var b updateInsertBuilder

	b.AddString("event_date", event.Date)
	b.AddString("event_time", event.Time)
	b.AddNullString("event_end_time", event.EndTime)
	b.AddString("event_name", event.Name)
	b.AddString("event_note", event.Note)
	b.AddString("event_url", event.URL)
	b.AddRef("venue_id", event.VenueID)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction error: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	// Update the event row first, so a missing event is reported as not found
	// rather than as a foreign key error from the band associations.
	var res sql.Result
	if len(b.cols) > 0 {
		q, args := b.UpdateSQL("event", "event_id = ?")
		args = append(args, event.ID)
		res, err = tx.ExecContext(ctx, q, args...)
	} else {
		res, err = tx.ExecContext(ctx, "UPDATE event SET event_id = event_id WHERE event_id = ?", event.ID)
	}
	if err != nil {
		return fmt.Errorf("error updating event %d: %w", event.ID, err)
	}
	if err := checkAffected(res, "event", event.ID); err != nil {
		return err
	}

	if err := updateEventBands(ctx, tx, event.ID, event.Bands); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error updating event %d: %w", event.ID, err)
	}

	return nil
}

// DeleteEvent deletes an event.
func (s *Store) DeleteEvent(ctx context.Context, id int64) error {
	q := "DELETE FROM event WHERE event_id = ?;"

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("error deleting event %d: %w", id, err)
	}

	return checkAffected(res, "event", id)
}

// updateEventBands associates bands with an event, play order is determined by the order of bands.
func updateEventBands(ctx context.Context, tx *sql.Tx, eventID int64, bands *[]models.EventBand) error {
	if bands == nil {
		return nil
	}

	q := "DELETE FROM band_event WHERE event_id = ?;"
	if _, err := tx.ExecContext(ctx, q, eventID); err != nil {
		return fmt.Errorf("error associating bands with event %d: %w", eventID, err)
	}

	for i, band := range *bands {
		bid := band.BandID
		po := int64(i)
		var headliner int64
		if band.Headliner {
			headliner = 1
		}
		var b updateInsertBuilder
		b.AddInt64("event_id", &eventID)
		b.AddInt64("band_id", &bid)
		b.AddInt64("play_order", &po)
		b.AddInt64("headliner", &headliner)

		q, args := b.InsertSQL("band_event")

		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return fmt.Errorf("error associating band %d with event %d: %w", bid, eventID, err)
		}
	}
	return nil
}

// GetEvent gets an event by ID, including its venue and bands.
func (s *Store) GetEvent(ctx context.Context, id int64) (models.EventView, error) {
	events, err := s.listEvents(ctx, "e.event_id = ?", id)
	if err != nil {
		return models.EventView{}, fmt.Errorf("error getting event %d: %w", id, err)
	}
	if len(events) == 0 {
		return models.EventView{}, fmt.Errorf("event %d: %w", id, ErrNotFound)
	}
	return events[0], nil
}

// ListEvents lists events in reverse-chronological order (by date and start time). A non-empty query filters
// on date, event name, venue name, city, and band names.
func (s *Store) ListEvents(ctx context.Context, query string) ([]models.EventView, error) {
	if query == "" {
		return s.listEvents(ctx, "1 = 1")
	}

	where := `(
		e.event_date LIKE ?1 ESCAPE '\' OR e.event_name LIKE ?1 ESCAPE '\' OR v.venue_name LIKE ?1 ESCAPE '\' OR v.venue_city LIKE ?1 ESCAPE '\'
		OR EXISTS (
			SELECT 1 FROM band_event AS sbe JOIN band AS sb ON sb.band_id = sbe.band_id
			WHERE sbe.event_id = e.event_id AND sb.band_name LIKE ?1 ESCAPE '\'
		)
	)`
	return s.listEvents(ctx, where, likePattern(query))
}

// ListEventsForBand lists the events a band played at in reverse-chronological order.
func (s *Store) ListEventsForBand(ctx context.Context, bandID int64) ([]models.EventView, error) {
	where := "EXISTS (SELECT 1 FROM band_event AS sbe WHERE sbe.event_id = e.event_id AND sbe.band_id = ?)"
	return s.listEvents(ctx, where, bandID)
}

// ListEventsForVenue lists the events at a venue in reverse-chronological order.
func (s *Store) ListEventsForVenue(ctx context.Context, venueID int64) ([]models.EventView, error) {
	return s.listEvents(ctx, "e.venue_id = ?", venueID)
}

// listEvents lists events (with venue and bands) matching the where clause, which may
// reference the event table as e and the venue table as v.
func (s *Store) listEvents(ctx context.Context, where string, args ...any) ([]models.EventView, error) {
	from := "FROM event AS e LEFT JOIN venue AS v ON v.venue_id = e.venue_id"

	//nolint:gosec // G202: where is a constant fragment from this package; values go in as args.
	q := `
	SELECT e.event_id, e.event_date, e.event_time, e.event_end_time, e.event_name, e.event_note, e.event_url,
		v.venue_id, v.venue_name, v.venue_city, coalesce(vl.logo_version, '')
	` + from + `
	LEFT JOIN venue_logo AS vl ON vl.venue_id = v.venue_id
	WHERE ` + where + `
	ORDER BY e.event_date DESC, e.event_time DESC, e.event_id DESC;`

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("error listing events: %w", err)
	}
	defer rows.Close()

	var events []models.EventView
	index := make(map[int64]int)

	for rows.Next() {
		var e models.EventView
		var vid sql.NullInt64
		var vname, vcity sql.NullString
		var vlogo string

		if err := rows.Scan(&e.ID, &e.Date, &e.Time, &e.EndTime, &e.Name, &e.Note, &e.URL, &vid, &vname, &vcity, &vlogo); err != nil {
			return nil, fmt.Errorf("error listing events: %w", err)
		}

		if vid.Valid {
			e.Venue = &models.VenueView{ID: vid.Int64, Name: vname.String, City: vcity.String, LogoVersion: vlogo}
		}

		index[e.ID] = len(events)
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error listing events: %w", err)
	}

	if len(events) == 0 {
		return events, nil
	}

	//nolint:gosec // G202: same constant from clause as above.
	bq := `
	SELECT be.event_id, b.band_id, b.band_name, coalesce(b.band_country, ''), coalesce(bl.logo_version, ''), be.headliner
	FROM band_event AS be
	JOIN band AS b ON b.band_id = be.band_id
	LEFT JOIN band_logo AS bl ON bl.band_id = b.band_id
	WHERE be.event_id IN (SELECT e.event_id ` + from + ` WHERE ` + where + `)
	ORDER BY be.event_id, be.play_order;`

	brows, err := s.db.QueryContext(ctx, bq, args...)
	if err != nil {
		return nil, fmt.Errorf("error listing bands for events: %w", err)
	}
	defer brows.Close()

	for brows.Next() {
		var eid int64
		var b models.BandView
		if err := brows.Scan(&eid, &b.ID, &b.Name, &b.Country, &b.LogoVersion, &b.Headliner); err != nil {
			return nil, fmt.Errorf("error listing bands for events: %w", err)
		}
		if i, ok := index[eid]; ok {
			events[i].Bands = append(events[i].Bands, b)
		}
	}

	if err := brows.Err(); err != nil {
		return nil, fmt.Errorf("error listing bands for events: %w", err)
	}

	return events, nil
}
