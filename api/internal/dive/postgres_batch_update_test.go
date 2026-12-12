package dive

import (
	"context"
	"errors"
	"testing"
)

// Changing several dives at once. Moving them into a trip sets trip_assigned on each.
// Another user's trip, an unknown trip or a bad trip ID is not found.
// Another user's dives, deleted dives and bad dive IDs are skipped. "" takes the dives out of their trip
func TestPostgresBatchUpdateDives(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")
	diveIDs := []string{list[0].ID, list[1].ID, "nope"}

	mine, _ := s.CreateTrip(ctx, owner, "Mine")
	theirs, _ := s.CreateTrip(ctx, other, "Theirs")

	updated, err := s.BatchUpdateDives(ctx, owner, diveIDs, DiveChanges{TripID: &mine.ID})
	if err != nil || updated != 2 {
		t.Fatalf("move: got %d, %v, want 2", updated, err)
	}

	// Both dives are in the trip, and marked as assigned
	var assigned int
	query := `SELECT count(*) FROM dives WHERE trip_id = $1 AND trip_assigned`

	if err := s.pool.QueryRow(ctx, query, mine.ID).Scan(&assigned); err != nil || assigned != 2 {
		t.Fatalf("assigned: got %d, %v, want 2", assigned, err)
	}

	notFound := []struct {
		name, tripID string
	}{
		{"other user's trip", theirs.ID},
		{"unknown trip", "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", "nope"},
	}

	for _, tt := range notFound {
		t.Run(tt.name, func(t *testing.T) {
			tripID := tt.tripID
			if _, err := s.BatchUpdateDives(ctx, owner, diveIDs, DiveChanges{TripID: &tripID}); !errors.Is(err, ErrTripNotFound) {
				t.Errorf("got %v, want ErrTripNotFound", err)
			}
		})
	}

	// Another user can't change the owner's dives
	excluded := true
	if updated, err := s.BatchUpdateDives(ctx, other, diveIDs, DiveChanges{ExcludeFromStats: &excluded}); err != nil || updated != 0 {
		t.Fatalf("other user: got %d, %v, want 0", updated, err)
	}
	if trip, _ := s.GetTrip(ctx, owner, mine.ID); trip.DiveCount != 2 {
		t.Fatalf("after the other user: got %d dives in the trip, want 2", trip.DiveCount)
	}

	// A deleted dive is skipped
	if _, _, err := s.DeleteDives(ctx, owner, []string{list[0].ID}); err != nil {
		t.Fatal(err)
	}

	// "" takes the dives out of the trip
	noTrip := ""
	if updated, err := s.BatchUpdateDives(ctx, owner, diveIDs, DiveChanges{TripID: &noTrip}); err != nil || updated != 1 {
		t.Fatalf("take out: got %d, %v, want 1 (the deleted dive is skipped)", updated, err)
	}
	if trip, _ := s.GetTrip(ctx, owner, mine.ID); trip.DiveCount != 0 {
		t.Fatalf("after taking out: got %d dives in the trip, want 0", trip.DiveCount)
	}
}
