package dive

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// Creating, renaming and deleting a trip.
// Another user's trip, an unknown ID or a bad ID is not found, and stays as it was
func TestPostgresCreateUpdateDeleteTrip(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	trip, err := s.CreateTrip(ctx, owner, "Raja Ampat")
	if err != nil || trip.ID == "" || trip.Name != "Raja Ampat" {
		t.Fatalf("create: got %+v, %v", trip, err)
	}

	// A new trip has no dives yet
	got, err := s.GetTrip(ctx, owner, trip.ID)
	if err != nil || got.DiveCount != 0 || got.FirstDive != nil || got.LastDive != nil {
		t.Fatalf("new trip: got %+v, %v", got, err)
	}

	komodo := "Komodo"
	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{Name: &komodo}); err != nil {
		t.Fatalf("rename: %v", err)
	}

	notFound := []struct {
		name, user, id string
	}{
		{"other user's trip", other, trip.ID},
		{"unknown ID", owner, "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", owner, "nope"},
	}

	for _, tt := range notFound {
		t.Run(tt.name, func(t *testing.T) {
			stolen := "Stolen"
			if err := s.UpdateTrip(ctx, tt.user, tt.id, TripChanges{Name: &stolen}); !errors.Is(err, ErrTripNotFound) {
				t.Errorf("rename: got %v, want ErrTripNotFound", err)
			}
			if err := s.DeleteTrip(ctx, tt.user, tt.id); !errors.Is(err, ErrTripNotFound) {
				t.Errorf("delete: got %v, want ErrTripNotFound", err)
			}
		})
	}

	// Still there, with the owner's name
	if got, err := s.GetTrip(ctx, owner, trip.ID); err != nil || got.Name != "Komodo" {
		t.Fatalf("after the not found cases: got %+v, %v", got, err)
	}

	if err := s.DeleteTrip(ctx, owner, trip.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetTrip(ctx, owner, trip.ID); !errors.Is(err, ErrTripNotFound) {
		t.Fatalf("deleted trip: got %v, want ErrTripNotFound", err)
	}
}

// Adds a photo to the pictures table for a user and returns its ID
func testPostgresPicture(t *testing.T, s *PostgresStore, userID string) string {
	var id string
	if err := s.pool.QueryRow(context.Background(), "INSERT INTO pictures (user_id) VALUES ($1) RETURNING id", userID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// A built-in drawing from schema.sql (the manta)
const testPostgresMantaID = "da26e91d-7be0-f7bb-b7c1-f06f8f5acd24"

// The built-in drawings: the cover picker's list. No one's photos, the user's own included
func TestPostgresDrawings(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	mine := testPostgresPicture(t, s, owner)
	theirs := testPostgresPicture(t, s, other)

	drawings, err := s.GetDrawings(ctx)
	if err != nil || len(drawings) < 2 {
		t.Fatalf("got %d drawings, %v", len(drawings), err)
	}

	var ids []string
	for _, drawing := range drawings {
		ids = append(ids, drawing.ID)
	}

	// The drawings, ex. the manta, and no photos
	if !slices.Contains(ids, testPostgresMantaID) {
		t.Errorf("got %v, want the drawings, ex. the manta", ids)
	}
	if slices.Contains(ids, mine) || slices.Contains(ids, theirs) {
		t.Errorf("listed a photo with the drawings")
	}
}

// Picking a drawing or the user's own photo, keeping it through a rename, and going back to the default.
// Another user's photo or an unknown ID is not found. Deleting a photo puts its trips back to the default
func TestPostgresTripCover(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	manta := testPostgresMantaID

	trip, _ := s.CreateTrip(ctx, owner, "Raja Ampat")
	if trip.CoverID != nil {
		t.Fatalf("new trip: got cover %q, want the default (nil)", *trip.CoverID)
	}

	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{CoverID: &manta}); err != nil {
		t.Fatalf("pick cover: %v", err)
	}

	// Renaming leaves the cover alone, and picking a cover left the name alone
	misool := "Misool"
	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{Name: &misool}); err != nil {
		t.Fatalf("rename: %v", err)
	}
	got, err := s.GetTrip(ctx, owner, trip.ID)
	if err != nil || got.Name != "Misool" || got.CoverID == nil || *got.CoverID != manta {
		t.Fatalf("after rename: got %+v, %v", got, err)
	}

	// The list has it too
	trips, err := s.GetTrips(ctx, owner)
	if err != nil || len(trips) != 1 || trips[0].CoverID == nil || *trips[0].CoverID != manta {
		t.Fatalf("list: got %+v, %v", trips, err)
	}

	// Another user's photo, or no such picture
	theirs := testPostgresPicture(t, s, other)
	unknown := "00000000-0000-0000-0000-000000000000"
	for _, id := range []string{theirs, unknown} {
		if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{CoverID: &id}); !errors.Is(err, ErrPictureNotFound) {
			t.Errorf("cover %s: got %v, want ErrPictureNotFound", id, err)
		}
	}

	// The owner's own photo. Deleting it puts the trip back to the default
	mine := testPostgresPicture(t, s, owner)
	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{CoverID: &mine}); err != nil {
		t.Fatalf("own photo: %v", err)
	}
	if got, err := s.GetTrip(ctx, owner, trip.ID); err != nil || got.CoverID == nil || *got.CoverID != mine {
		t.Fatalf("after own photo: got %+v, %v", got, err)
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM pictures WHERE id = $1", mine); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetTrip(ctx, owner, trip.ID); err != nil || got.CoverID != nil {
		t.Fatalf("after deleting the photo: got %+v, %v", got, err)
	}

	// Empty goes back to the default
	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{CoverID: &manta}); err != nil {
		t.Fatal(err)
	}
	empty := ""
	if err := s.UpdateTrip(ctx, owner, trip.ID, TripChanges{CoverID: &empty}); err != nil {
		t.Fatalf("default cover: %v", err)
	}
	if got, err := s.GetTrip(ctx, owner, trip.ID); err != nil || got.CoverID != nil || got.Name != "Misool" {
		t.Fatalf("after default: got %+v, %v", got, err)
	}
}

// A trip's first and last dive and its dive count come from its dives, deleted dives don't count.
// Trips with no dives yet come first in the list
func TestPostgresTripDates(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	// The 14:00 dive moved to the next day, so the trip spans two days
	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	dives[1].DiveDate = LocalDate{dives[1].DiveDate.AddDate(0, 0, 1)}
	firstDay, lastDay := dives[0].DiveDate.Time, dives[1].DiveDate.Time
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	// The later dive, then the earlier one
	list, _ := s.ListDives(ctx, owner, "")

	both, _ := s.CreateTrip(ctx, owner, "Both dives")
	for _, dive := range list {
		if err := s.UpdateDive(ctx, owner, dive.ID, DiveChanges{TripID: &both.ID}); err != nil {
			t.Fatal(err)
		}
	}
	empty, _ := s.CreateTrip(ctx, owner, "No dives yet")

	trips, err := s.GetTrips(ctx, owner)
	if err != nil || len(trips) != 2 || trips[0].ID != empty.ID || trips[1].ID != both.ID {
		t.Fatalf("got %+v, %v, want the empty trip then the one with dives", trips, err)
	}

	got := trips[1]
	if got.DiveCount != 2 || got.FirstDive == nil || !got.FirstDive.Equal(firstDay) || got.LastDive == nil || !got.LastDive.Equal(lastDay) {
		t.Fatalf("trip with dives: got %+v", got)
	}

	// Delete the later dive: the trip now ends on the first day with one dive
	if _, _, err := s.DeleteDives(ctx, owner, []string{list[0].ID}); err != nil {
		t.Fatal(err)
	}

	got, err = s.GetTrip(ctx, owner, both.ID)
	if err != nil || got.DiveCount != 1 || got.LastDive == nil || !got.LastDive.Equal(firstDay) {
		t.Fatalf("after deleting a dive: got %+v, %v", got, err)
	}
}

// A trip's photo count: its own photos and its dives', not a deleted dive's or another trip's
func TestPostgresTripPhotoCount(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")
	trip, _ := s.CreateTrip(ctx, owner, "Raja Ampat")
	elsewhere, _ := s.CreateTrip(ctx, owner, "Bonaire")
	for _, dive := range list {
		if err := s.UpdateDive(ctx, owner, dive.ID, DiveChanges{TripID: &trip.ID}); err != nil {
			t.Fatal(err)
		}
	}

	add := func(place PicturePlace) {
		if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: place, ID: newPictureID()}); err != nil {
			t.Fatal(err)
		}
	}
	add(PicturePlace{TripID: &trip.ID})    // the trip's own
	add(PicturePlace{DiveID: &list[0].ID}) // on its dives
	add(PicturePlace{DiveID: &list[1].ID})
	add(PicturePlace{TripID: &elsewhere.ID}) // another trip's
	add(PicturePlace{})                      // on nothing

	count := func(id string) int {
		got, err := s.GetTrip(ctx, owner, id)
		if err != nil {
			t.Fatal(err)
		}
		return got.PhotoCount
	}
	if got := count(trip.ID); got != 3 {
		t.Errorf("got %d photos, want 3", got)
	}
	if trips, _ := s.GetTrips(ctx, owner); len(trips) != 2 || trips[0].PhotoCount+trips[1].PhotoCount != 4 {
		t.Errorf("list: got %+v, want 3 and 1 photos", trips)
	}

	// A deleted dive's photo no longer counts, like it no longer shows on the trip's Photos tab
	if _, _, err := s.DeleteDives(ctx, owner, []string{list[0].ID}); err != nil {
		t.Fatal(err)
	}
	if got := count(trip.ID); got != 2 {
		t.Errorf("after deleting a dive: got %d photos, want 2", got)
	}
}

// Moving a dive into a trip sets trip_assigned, so automatic grouping will leave it alone.
// Another user's trip, an unknown trip or a bad ID changes nothing. "" takes the dive out of its trip
func TestPostgresUpdateDiveTrip(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")
	diveID := list[0].ID

	mine, _ := s.CreateTrip(ctx, owner, "Mine")
	theirs, _ := s.CreateTrip(ctx, other, "Theirs")

	// trip_assigned isn't in the API, so read it from the table
	tripAssigned := func() bool {
		t.Helper()

		var assigned bool
		query := `SELECT trip_assigned FROM dives WHERE id = $1`

		if err := s.pool.QueryRow(ctx, query, diveID).Scan(&assigned); err != nil {
			t.Fatal(err)
		}
		return assigned
	}

	// Changing something else leaves trip_assigned alone
	siteName := "Blue Corner"
	if err := s.UpdateDive(ctx, owner, diveID, DiveChanges{SiteName: &siteName}); err != nil || tripAssigned() {
		t.Fatalf("site name: got %v, assigned %v, want nil and false", err, tripAssigned())
	}

	// Into my trip
	if err := s.UpdateDive(ctx, owner, diveID, DiveChanges{TripID: &mine.ID}); err != nil {
		t.Fatalf("move: %v", err)
	}
	dive, _ := s.GetDive(ctx, owner, diveID)
	if dive.TripID == nil || *dive.TripID != mine.ID || !tripAssigned() {
		t.Fatalf("moved: got trip %v, assigned %v", dive.TripID, tripAssigned())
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
			if err := s.UpdateDive(ctx, owner, diveID, DiveChanges{TripID: &tripID}); !errors.Is(err, ErrTripNotFound) {
				t.Errorf("got %v, want ErrTripNotFound", err)
			}
		})
	}

	// Still in my trip
	if dive, _ := s.GetDive(ctx, owner, diveID); dive.TripID == nil || *dive.TripID != mine.ID {
		t.Fatalf("after the not found cases: got trip %v, want %s", dive.TripID, mine.ID)
	}

	// "" takes it out, and it stays assigned so automatic grouping won't put it back
	noTrip := ""
	if err := s.UpdateDive(ctx, owner, diveID, DiveChanges{TripID: &noTrip}); err != nil {
		t.Fatalf("take out: %v", err)
	}
	if dive, _ := s.GetDive(ctx, owner, diveID); dive.TripID != nil || !tripAssigned() {
		t.Fatalf("taken out: got trip %v, assigned %v, want none and true", dive.TripID, tripAssigned())
	}
}

// The summary counts trips with at least one counted dive: not empty trips, trips of only excluded dives, or other users' trips
func TestPostgresSummaryTrips(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, owner, "uploads/test/trips.uddf", "trips.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, other, "uploads/test/other.uddf", "other.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	saved, err := s.ListDives(ctx, owner, "")
	if err != nil || len(saved) != 2 {
		t.Fatalf("listing: got %d dives, %v", len(saved), err)
	}
	otherSaved, err := s.ListDives(ctx, other, "")
	if err != nil || len(otherSaved) != 2 {
		t.Fatalf("listing the other user's: got %d dives, %v", len(otherSaved), err)
	}

	// Komodo: a counted dive. Bonaire: no dives. Tahoe: one dive, excluded from stats
	komodo, err := s.CreateTrip(ctx, owner, "Komodo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTrip(ctx, owner, "Bonaire"); err != nil {
		t.Fatal(err)
	}
	tahoe, err := s.CreateTrip(ctx, owner, "Tahoe")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDive(ctx, owner, saved[0].ID, DiveChanges{TripID: &komodo.ID}); err != nil {
		t.Fatal(err)
	}
	excluded := true
	if err := s.UpdateDive(ctx, owner, saved[1].ID, DiveChanges{TripID: &tahoe.ID, ExcludeFromStats: &excluded}); err != nil {
		t.Fatal(err)
	}

	// The other user's trip with both their dives doesn't count for the owner
	theirs, err := s.CreateTrip(ctx, other, "Theirs")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.BatchUpdateDives(ctx, other, []string{otherSaved[0].ID, otherSaved[1].ID}, DiveChanges{TripID: &theirs.ID}); err != nil {
		t.Fatal(err)
	}

	summary, err := s.GetSummary(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Trips != 1 {
		t.Errorf("trips: got %d, want 1", summary.Trips)
	}
}
