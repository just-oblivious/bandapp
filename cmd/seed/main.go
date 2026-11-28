// This script is just for adding some sample data to the DB
package main

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"context"
	"fmt"
	"log"
	"slices"
)

func main() {
	ctx := context.Background()
	s, err := store.NewStore("app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()

	bandIDs, err := createTestBands(ctx, s)
	if err != nil {
		log.Fatal(err)
	}

	venueID, err := createTestVenue(ctx, s)
	if err != nil {
		log.Fatal(err)
	}

	eventName := "Weird mix"
	eventDate := "2026-11-11"
	eventNote := "What an evening"

	event := models.EventCreate{
		Name:    &eventName,
		Date:    eventDate,
		Note:    &eventNote,
		BandIDs: &bandIDs,
		VenueID: &venueID,
	}

	eventID, err := s.CreateEvent(ctx, &event)
	if err != nil {
		log.Fatal(err)
	}

	slices.Reverse(bandIDs)
	log.Print(bandIDs)
	orderChange := models.EventPatch{
		ID:      eventID,
		BandIDs: &bandIDs,
	}

	if err := s.UpdateEvent(ctx, &orderChange); err != nil {
		log.Fatal(err)
	}

	log.Printf("created event %d", eventID)

	events, err := s.ListEvents(ctx, "")
	if err != nil {
		log.Fatal(err)
	}

	for _, evt := range events {
		fmt.Printf("event: %s (%s)\n", *evt.Name, evt.Date)
		if evt.Venue != nil {
			fmt.Printf("  - venue: %s (%s)\n", evt.Venue.Name, evt.Venue.City)
		}
		for i, b := range evt.Bands {
			fmt.Printf("  - band #%d: %s\n", i, b.Name)
		}
	}

	vlogo, err := s.GetLogoForBand(ctx, 2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(vlogo)

}

func createTestBands(ctx context.Context, s *store.Store) ([]int64, error) {
	bandNames := []string{"Annisokay", "Carpenter Brut", "Epica"}
	bandIDs := make([]int64, len(bandNames))
	for i, bandName := range bandNames {
		bandID, err := createTestBand(ctx, s, bandName)
		if err != nil {
			return nil, err
		}
		bandIDs[i] = bandID
		log.Printf("band %s id: %d", bandName, bandID)
	}
	return bandIDs, nil
}

func createTestBand(ctx context.Context, s *store.Store, bandName string) (int64, error) {
	bandNote := "Cool music"

	band := models.BandCreate{
		Name: bandName,
		Note: &bandNote,
	}

	return s.CreateBand(ctx, &band)
}

func createTestVenue(ctx context.Context, s *store.Store) (int64, error) {
	venueName := "Effenaar"
	venueCity := "Eindhoven"
	venueNote := "Lockers are 3.50 euro"
	venueLogo := []byte{0xff, 0xaa}

	venue := models.VenueCreate{
		Name: venueName,
		City: venueCity,
		Note: &venueNote,
		Logo: &venueLogo,
	}

	return s.CreateVenue(ctx, &venue)
}
