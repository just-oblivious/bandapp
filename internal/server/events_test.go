package server

import (
	"bandapp/internal/models"
	"reflect"
	"strconv"
	"testing"
)

func TestGroupByMonth(t *testing.T) {
	events := []models.EventView{
		{ID: 1, Date: "2025-12-31"},
		{ID: 2, Date: "2026-01-03"},
		{ID: 3, Date: "2026-01-20"},
		{ID: 4, Date: "2026-03-01"},
		{ID: 5, Date: "2027-03-01"},
	}

	var got []string
	for _, g := range groupByMonth(events) {
		ids := ""
		for _, e := range g.Events {
			ids += " " + strconv.FormatInt(e.ID, 10)
		}
		got = append(got, g.Month+":"+ids)
	}

	want := []string{
		"December 2025: 1",
		"January 2026: 2 3",
		"March 2026: 4",
		"March 2027: 5",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("groupByMonth()\n got: %q\nwant: %q", got, want)
	}

	if g := groupByMonth(nil); g != nil {
		t.Errorf("groupByMonth(nil) = %v, want nil", g)
	}
}
