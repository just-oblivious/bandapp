package models

type BandCreate struct {
	Name string
	Logo *[]byte
	Note *string
	URL  *string
	// Country is an ISO 3166-1 alpha-2 code, such as "NL".
	Country *string
}

// BandPatch holds the fields to change; nil fields are left untouched.
// A Logo pointing to an empty slice removes the logo.
type BandPatch struct {
	ID   int64
	Name *string
	Logo *[]byte
	Note *string
	URL  *string
	// Country is an ISO 3166-1 alpha-2 code.
	Country *string
}

type BandView struct {
	ID      int64
	Name    string
	Logo    *[]byte
	Note    *string
	URL     *string // only set by GetBand
	Country string  // ISO 3166-1 alpha-2 code, empty when unknown
	// LogoVersion is a fingerprint of the logo, empty when the band has no logo.
	LogoVersion string
	// EventCount is the number of events the band played at. Only set by ListBands.
	EventCount int
	// Headliner reports whether the band headlined the event. Only set for an event's bands.
	Headliner bool
}
