package models

type EventCreate struct {
	Date    string
	Name    *string
	Note    *string
	VenueID *int64
	BandIDs *[]int64
}

type EventPatch struct {
	ID      int64
	Date    *string
	Name    *string
	Note    *string
	VenueID *int64
	BandIDs *[]int64
}

type EventView struct {
	ID    int64
	Date  string
	Name  *string
	Note  *string
	Venue *VenueView
	Bands []BandView
}
