package models

type EventCreate struct {
	Date    string
	Time    string // start time, "15:04" in the Europe/Amsterdam time zone
	Name    *string
	Note    *string
	VenueID *int64
	BandIDs *[]int64
}

// EventPatch holds the fields to change; nil fields are left untouched.
// A VenueID pointing to 0 removes the venue.
type EventPatch struct {
	ID      int64
	Date    *string
	Time    *string
	Name    *string
	Note    *string
	VenueID *int64
	BandIDs *[]int64
}

type EventView struct {
	ID    int64
	Date  string
	Time  string // start time, "15:04" in the Europe/Amsterdam time zone
	Name  *string
	Note  *string
	Venue *VenueView
	Bands []BandView
}
