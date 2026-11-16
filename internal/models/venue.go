package models

type VenueCreate struct {
	Name string
	City string
	Logo *[]byte
	Note *string
}

type VenuePatch struct {
	ID   int64
	Name *string
	City *string
	Logo *[]byte
	Note *string
}

type VenueView struct {
	ID   int64
	Name string
	City string
	Logo *[]byte
	Note *string
}
