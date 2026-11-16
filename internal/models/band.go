package models

type BandCreate struct {
	Name string
	Logo *[]byte
	Note *string
}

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
}
