package models

type BandCreate struct {
	Name string
	Logo *[]byte
	Note *string
}

// BandPatch holds the fields to change; nil fields are left untouched.
// A Logo pointing to an empty slice removes the logo.
type BandPatch struct {
	ID   int64
	Name *string
	Logo *[]byte
	Note *string
}

type BandView struct {
	ID   int64
	Name string
	Logo *[]byte
	Note *string
	// LogoVersion is a fingerprint of the logo, empty when the band has no logo.
	LogoVersion string
}
