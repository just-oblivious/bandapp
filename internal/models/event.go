package models

type EventCreate struct {
	Date    string
	Time    string // start time, "15:04" in the Europe/Amsterdam time zone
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
	ID    int64
	Date  string
	Time  string // start time, "15:04" in the Europe/Amsterdam time zone
	Name  *string
	Note  *string
	URL   *string
	Venue *VenueView
	Bands []BandView
}
