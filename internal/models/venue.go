package models

type VenueCreate struct {
	Name string
	City string
	Logo *[]byte
	Note *string
}

// VenuePatch holds the fields to change; nil fields are left untouched.
// A Logo pointing to an empty slice removes the logo.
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
	// LogoVersion is a fingerprint of the logo, empty when the venue has no logo.
	LogoVersion string
}
