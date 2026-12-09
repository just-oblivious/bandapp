package models

import "time"

type EventCreate struct {
	Date    string
	Time    string  // start time, "15:04" in the server's local time zone
	EndTime *string // end time, "15:04"; nil or empty for the default, see DefaultEndTime
	Name    *string
	Note    *string
	URL     *string
	VenueID *int64
	Bands   *[]EventBand
}

// EventPatch holds the fields to change; nil fields are left untouched.
// A VenueID pointing to 0 removes the venue.
type EventPatch struct {
	ID      int64
	Date    *string
	Time    *string
	EndTime *string // empty returns to the default end time
	Name    *string
	Note    *string
	URL     *string
	VenueID *int64
	Bands   *[]EventBand
}

// EventBand is a band in an event's line-up.
type EventBand struct {
	BandID    int64
	Headliner bool
}

type EventView struct {
	ID      int64
	Date    string
	Time    string  // start time, "15:04" in the server's local time zone
	EndTime *string // end time as set, nil when it is the default; use End
	Name    *string
	Note    *string
	URL     *string
	Venue   *VenueView
	Bands   []BandView
}

// End returns the event's end time: the one set, or the default for its start
// time. An end time before the start time is on the next day.
func (e EventView) End() string {
	if e.EndTime != nil && *e.EndTime != "" {
		return *e.EndTime
	}
	return DefaultEndTime(e.Time)
}

// DefaultEventLength is how long an event lasts when no end time is set.
const DefaultEventLength = 3 * time.Hour

// DefaultEndTime returns the end time of an event starting at start ("15:04")
// that has no end time set, or "" when start is not a valid time.
func DefaultEndTime(start string) string {
	t, err := time.Parse("15:04", start)
	if err != nil {
		return ""
	}
	return t.Add(DefaultEventLength).Format("15:04")
}
