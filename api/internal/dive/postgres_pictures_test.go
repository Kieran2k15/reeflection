package dive

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// An uploaded photo gets a new ID from Postgres and keeps its trip and the time it was taken, as the camera's
// clock showed it. It's listed with the user's pictures, and stays when its trip is deleted, with no trip
func TestPostgresCreatePicture(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Similan Islands")

	takenAt := "2026-12-16T19:01:12"
	id := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{TripID: &tripID}, ID: id, TakenAt: &takenAt, Width: 2048, Height: 1365}); err != nil {
		t.Fatalf("create: %v", err)
	}

	// What was stored: no dive, the trip, and the camera's clock unchanged by any time zone
	readBack := func() (userID string, diveID, savedTrip *string, taken *time.Time) {
		query := `SELECT user_id, dive_id, trip_id, taken_at FROM pictures WHERE id = $1`
		if err := s.pool.QueryRow(ctx, query, id).Scan(&userID, &diveID, &savedTrip, &taken); err != nil {
			t.Fatalf("read back: %v", err)
		}
		return
	}
	userID, diveID, savedTrip, taken := readBack()
	if userID != owner || diveID != nil || savedTrip == nil || *savedTrip != tripID {
		t.Errorf("got user %s, dive %v, trip %v; want %s, none, %s", userID, derefString(diveID), derefString(savedTrip), owner, tripID)
	}
	if taken == nil || taken.Format("2006-01-02T15:04:05") != takenAt {
		t.Errorf("taken_at: got %v, want %s", taken, takenAt)
	}

	// Listed with the trip's pictures, with its time as it was sent
	pictures, err := s.GetPictures(ctx, owner, PictureFilter{TripID: &tripID})
	if err != nil {
		t.Fatal(err)
	}
	if len(pictures) != 1 || pictures[0].ID != id || derefString(pictures[0].TakenAt) != takenAt {
		t.Fatalf("got %+v, want the new picture %s taken %s", pictures, id, takenAt)
	}
	if w, h := pictures[0].Width, pictures[0].Height; w == nil || h == nil || *w != 2048 || *h != 1365 {
		t.Errorf("got size %v x %v, want 2048 x 1365", w, h)
	}

	// Deleting the trip keeps the photo, now with no trip
	if err := s.DeleteTrip(ctx, owner, tripID); err != nil {
		t.Fatalf("delete trip: %v", err)
	}
	if _, _, savedTrip, _ := readBack(); savedTrip != nil {
		t.Errorf("after deleting its trip: got trip %s, want none", *savedTrip)
	}
}

// With nothing but its owner, a photo is saved unassigned, with no time
func TestPostgresCreatePictureUnassigned(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	id := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{ID: id}); err != nil {
		t.Fatalf("create: %v", err)
	}

	var diveID, tripID *string
	var taken *time.Time
	query := `SELECT dive_id, trip_id, taken_at FROM pictures WHERE id = $1`
	if err := s.pool.QueryRow(ctx, query, id).Scan(&diveID, &tripID, &taken); err != nil {
		t.Fatal(err)
	}
	if diveID != nil || tripID != nil || taken != nil {
		t.Errorf("got dive %v, trip %v, taken %v; want none", derefString(diveID), derefString(tripID), taken)
	}
}

// The database refuses a photo with both a dive and a trip: a dive's photo is in the dive's trip
func TestPostgresPictureDiveOrTrip(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Similan Islands")

	diveID, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 16), DurationSeconds: 3180, MaxDepthM: 8.7}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &diveID}, ID: newPictureID()}); err != nil {
		t.Errorf("dive only: %v", err)
	}
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &diveID, TripID: &tripID}, ID: newPictureID()}); err == nil {
		t.Errorf("dive and trip: saved, want refused by pictures_dive_or_trip")
	}
}

// Deleting removes the user's own picture. Another user's photo, a built-in drawing, an unknown ID and one that isn't
// a UUID are not found, and left alone
func TestPostgresDeletePicture(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	mine, theirs := newPictureID(), newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{ID: mine}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePicture(ctx, other, NewPicture{ID: theirs}); err != nil {
		t.Fatal(err)
	}

	if err := s.DeletePicture(ctx, owner, mine); err != nil {
		t.Fatalf("delete mine: %v", err)
	}
	for _, id := range []string{theirs, testPostgresMantaID, newPictureID(), "not-a-uuid", mine} {
		if err := s.DeletePicture(ctx, owner, id); !errors.Is(err, ErrPictureNotFound) {
			t.Errorf("delete %s: got %v, want ErrPictureNotFound", id, err)
		}
	}

	exists := func(id string) bool {
		var found bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pictures WHERE id = $1)`, id).Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	if exists(mine) {
		t.Error("the owner's picture is still there")
	}
	if !exists(theirs) || !exists(testPostgresMantaID) {
		t.Error("deleted another user's photo or a built-in drawing")
	}
}

// A dive's photos, and a trip's: its own and its dives'. Each in the order taken, ones with no time last. All the user's
// photos are newest first, still with no time last, and never the drawings.
// A dive moved into the trip brings its photos, and a deleted dive's photos leave it. Another user's are never listed
func TestPostgresPicturesByDiveAndTrip(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	trip := testPostgresTrip(t, s, owner, "Raja Ampat")

	newDive := func(day int) string {
		id, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 11, day), DurationSeconds: 3600, MaxDepthM: 20}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	setTrip := func(diveID string, tripID *string) {
		if _, err := s.pool.Exec(ctx, `UPDATE dives SET trip_id = $1 WHERE id = $2`, tripID, diveID); err != nil {
			t.Fatal(err)
		}
	}
	newPicture := func(userID string, picture NewPicture) string {
		picture.ID = newPictureID()
		if err := s.CreatePicture(ctx, userID, picture); err != nil {
			t.Fatal(err)
		}
		return picture.ID
	}
	at := func(clock string) *string { v := "2026-11-19T" + clock; return &v }
	ids := func(filter PictureFilter) []string {
		pictures, err := s.GetPictures(ctx, owner, filter)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, p := range pictures {
			out = append(out, p.ID)
		}
		return out
	}

	manta := newDive(19) // in the trip
	setTrip(manta, &trip)
	later := newDive(20) // not in it, yet

	mantaSecond := newPicture(owner, NewPicture{PicturePlace: PicturePlace{DiveID: &manta}, TakenAt: at("11:02:00")})
	mantaFirst := newPicture(owner, NewPicture{PicturePlace: PicturePlace{DiveID: &manta}, TakenAt: at("10:58:00")})
	jetty := newPicture(owner, NewPicture{PicturePlace: PicturePlace{TripID: &trip}}) // the trip's own, no time
	laterPhoto := newPicture(owner, NewPicture{PicturePlace: PicturePlace{DiveID: &later}, TakenAt: at("09:00:00")})
	newPicture(other, NewPicture{PicturePlace: PicturePlace{TripID: &trip}}) // not the owner's

	if got, want := ids(PictureFilter{DiveID: &manta}), []string{mantaFirst, mantaSecond}; !slices.Equal(got, want) {
		t.Errorf("dive: got %v, want %v (in the order taken)", got, want)
	}
	if got, want := ids(PictureFilter{TripID: &trip}), []string{mantaFirst, mantaSecond, jetty}; !slices.Equal(got, want) {
		t.Errorf("trip: got %v, want %v (its dive's in the order taken, then its own with no time)", got, want)
	}

	if got, want := ids(PictureFilter{}), []string{mantaSecond, mantaFirst, laterPhoto, jetty}; !slices.Equal(got, want) {
		t.Errorf("all: got %v, want %v (newest first, no time last, not the other user's)", got, want)
	}

	// The other dive joins the trip: its photo comes too, nothing to copy
	setTrip(later, &trip)
	if got, want := ids(PictureFilter{TripID: &trip}), []string{laterPhoto, mantaFirst, mantaSecond, jetty}; !slices.Equal(got, want) {
		t.Errorf("after moving a dive in: got %v, want %v", got, want)
	}

	// A deleted dive's photos leave the trip
	if _, err := s.pool.Exec(ctx, `UPDATE dives SET deleted_at = now() WHERE id = $1`, manta); err != nil {
		t.Fatal(err)
	}
	if got, want := ids(PictureFilter{TripID: &trip}), []string{laterPhoto, jetty}; !slices.Equal(got, want) {
		t.Errorf("after deleting a dive: got %v, want %v", got, want)
	}
}

// A dive exists for its owner while it's showing. Another user's, a deleted one, an unknown ID or one that
// isn't a UUID doesn't, and none of those is an error
func TestPostgresDiveExists(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	newDive := func(userID string) string {
		id, err := s.CreateDive(ctx, userID, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 16), DurationSeconds: 3180, MaxDepthM: 8.7}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	mine, theirs, deleted := newDive(owner), newDive(other), newDive(owner)
	if _, err := s.pool.Exec(ctx, `UPDATE dives SET deleted_at = now() WHERE id = $1`, deleted); err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		diveID string
		want   bool
	}{
		"mine":            {mine, true},
		"another user's":  {theirs, false},
		"deleted":         {deleted, false},
		"unknown":         {"00000000-0000-4000-8000-000000000000", false},
		"not even a UUID": {"no-such-dive", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := s.DiveExists(ctx, owner, tc.diveID)
			if err != nil || got != tc.want {
				t.Errorf("got %v, %v; want %v, no error", got, err, tc.want)
			}
		})
	}
}

// A trip exists for its owner. Another user's, an unknown ID or one that isn't a UUID doesn't, and none of those is an error
func TestPostgresTripExists(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	mine := testPostgresTrip(t, s, owner, "Raja Ampat")
	theirs := testPostgresTrip(t, s, other, "Similan Islands")

	cases := map[string]struct {
		tripID string
		want   bool
	}{
		"mine":            {mine, true},
		"another user's":  {theirs, false},
		"unknown":         {"00000000-0000-4000-8000-000000000000", false},
		"not even a UUID": {"no-such-trip", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := s.TripExists(ctx, owner, tc.tripID)
			if err != nil || got != tc.want {
				t.Errorf("got %v, %v; want %v, no error", got, err, tc.want)
			}
		})
	}
}

// A photo saved again (by its file's SHA-256) gives ErrPictureExists and saves nothing new; finding it gives the first.
// Another user's copy is their own, and photos with no hash never clash
func TestPostgresPictureDuplicate(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	hash := "3f2c9b…" + owner // made unique to this test run

	first := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{ID: first, OriginalSHA256: hash}); err != nil {
		t.Fatal(err)
	}

	found, err := s.FindPictureByOriginalHash(ctx, owner, hash)
	if err != nil || found == nil || found.ID != first {
		t.Errorf("find: got %+v, %v; want %s", found, err, first)
	}
	if found, err := s.FindPictureByOriginalHash(ctx, other, hash); err != nil || found != nil {
		t.Errorf("find for another user: got %+v, %v; want none", found, err)
	}

	if err := s.CreatePicture(ctx, owner, NewPicture{ID: newPictureID(), OriginalSHA256: hash}); !errors.Is(err, ErrPictureExists) {
		t.Errorf("again: got %v, want ErrPictureExists", err)
	}

	if err := s.CreatePicture(ctx, other, NewPicture{ID: newPictureID(), OriginalSHA256: hash}); err != nil {
		t.Errorf("another user: got %v, want a new picture", err)
	}

	errA := s.CreatePicture(ctx, owner, NewPicture{ID: newPictureID()})
	errB := s.CreatePicture(ctx, owner, NewPicture{ID: newPictureID()})
	if errA != nil || errB != nil {
		t.Errorf("no hash: got %v and %v, want two pictures", errA, errB)
	}

	// Only the first of the owner's copies was saved
	if pictures, err := s.GetPictures(ctx, owner, PictureFilter{}); err != nil || len(pictures) != 3 {
		t.Errorf("owner has %d pictures (%v), want 3: the photo once, and the two with no hash", len(pictures), err)
	}
}

// A picture is saved under the ID made beforehand (its files are saved under it first), and can't be saved without one
func TestPostgresCreatePictureWithID(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	if err := s.CreatePicture(ctx, owner, NewPicture{}); err == nil {
		t.Errorf("no ID: saved, want an error")
	}

	want := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{ID: want}); err != nil {
		t.Fatal(err)
	}

	pictures, err := s.GetPictures(ctx, owner, PictureFilter{})
	if err != nil || len(pictures) != 1 || pictures[0].ID != want {
		t.Errorf("listed %+v (%v), want the picture %s", pictures, err, want)
	}
}

// Finding a photo by its file's hash gives where it is and when it was taken, for telling the user it's already there
func TestPostgresFindPictureByOriginalHash(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Similan Islands")
	takenAt := "2026-12-16T19:01:12"
	hash := "a1b2c3" + owner

	id := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{TripID: &tripID}, ID: id, TakenAt: &takenAt, OriginalSHA256: hash}); err != nil {
		t.Fatal(err)
	}

	found, err := s.FindPictureByOriginalHash(ctx, owner, hash)
	if err != nil || found == nil {
		t.Fatalf("got %+v, %v", found, err)
	}
	if found.ID != id || found.DiveID != nil || derefString(found.TripID) != tripID || derefString(found.TakenAt) != takenAt {
		t.Errorf("got %+v (trip %v, taken %v); want %s in trip %s, taken %s", found, derefString(found.TripID), derefString(found.TakenAt), id, tripID, takenAt)
	}
}

// A photo on a deleted dive lists, and is found as a duplicate, with no dive: nothing links to a dive that's hidden.
// It's back on the dive when the dive comes back
func TestPostgresPictureOnDeletedDive(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	hash := "d1ed" + owner

	diveID, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 16), DurationSeconds: 3600, MaxDepthM: 18}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pictureID := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &diveID}, ID: pictureID, OriginalSHA256: hash}); err != nil {
		t.Fatal(err)
	}
	setDeleted := func(deleted bool) {
		query := `UPDATE dives SET deleted_at = CASE WHEN $2 THEN now() END WHERE id = $1`
		if _, err := s.pool.Exec(ctx, query, diveID, deleted); err != nil {
			t.Fatal(err)
		}
	}
	// The dive the photo shows on, as listed and as found by its hash
	shownOn := func() (listed, found *string) {
		pictures, err := s.GetPictures(ctx, owner, PictureFilter{})
		if err != nil || len(pictures) != 1 || pictures[0].ID != pictureID {
			t.Fatalf("listed %+v (%v), want the picture %s", pictures, err, pictureID)
		}
		existing, err := s.FindPictureByOriginalHash(ctx, owner, hash)
		if err != nil || existing == nil || existing.ID != pictureID {
			t.Fatalf("found %+v (%v), want the picture %s", existing, err, pictureID)
		}
		return pictures[0].DiveID, existing.DiveID
	}

	if listed, found := shownOn(); derefString(listed) != diveID || derefString(found) != diveID {
		t.Errorf("before: on %v and %v, want the dive %s", derefString(listed), derefString(found), diveID)
	}

	setDeleted(true)
	if listed, found := shownOn(); listed != nil || found != nil {
		t.Errorf("dive deleted: on %v and %v, want no dive", derefString(listed), derefString(found))
	}

	setDeleted(false)
	if listed, found := shownOn(); derefString(listed) != diveID || derefString(found) != diveID {
		t.Errorf("dive back: on %v and %v, want the dive %s", derefString(listed), derefString(found), diveID)
	}
}

// One of the user's pictures, with where it is, when it was taken and its size. Another user's, an unknown ID, or one
// that isn't a UUID is not found. A deleted dive shows as no dive, like GetPictures
func TestPostgresGetPicture(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Similan Islands")
	diveID, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 16), DurationSeconds: 3600, MaxDepthM: 18}, nil)
	if err != nil {
		t.Fatal(err)
	}

	taken := "2026-12-16T19:01:12"
	inTrip, onDive := newPictureID(), newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{TripID: &tripID}, ID: inTrip, TakenAt: &taken, Width: 2048, Height: 1365}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &diveID}, ID: onDive}); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetPicture(ctx, owner, inTrip)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != inTrip || got.DiveID != nil || derefString(got.TripID) != tripID || derefString(got.TakenAt) != taken ||
		got.Width == nil || *got.Width != 2048 || got.Height == nil || *got.Height != 1365 {
		t.Errorf("got %+v, want %s in trip %s, taken %s, 2048x1365", got, inTrip, tripID, taken)
	}

	// No time or size is null, not zero
	got, err = s.GetPicture(ctx, owner, onDive)
	if err != nil || derefString(got.DiveID) != diveID || got.TakenAt != nil {
		t.Errorf("on the dive: got %+v, %v; want dive %s, no time", got, err, diveID)
	}

	if _, err := s.pool.Exec(ctx, `UPDATE dives SET deleted_at = now() WHERE id = $1`, diveID); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetPicture(ctx, owner, onDive); err != nil || got.DiveID != nil {
		t.Errorf("dive deleted: got dive %v, %v; want none", derefString(got.DiveID), err)
	}

	for name, try := range map[string]struct{ userID, id string }{
		"another user's": {other, inTrip},
		"unknown":        {owner, newPictureID()},
		"not a UUID":     {owner, "not-a-uuid"},
	} {
		if _, err := s.GetPicture(ctx, try.userID, try.id); !errors.Is(err, ErrPictureNotFound) {
			t.Errorf("%s: got %v, want ErrPictureNotFound", name, err)
		}
	}
}

// Changing sets only what's given: an ID sets the dive or trip and clears the other, "" clears it, nil leaves it.
// Setting both is refused. Another user's, an unknown or a non-UUID ID is not found
func TestPostgresUpdatePicture(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Raja Ampat")
	diveID, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 16), DurationSeconds: 3600, MaxDepthM: 18}, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := newPictureID()
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &diveID}, ID: id}); err != nil {
		t.Fatal(err)
	}

	where := func() (dive, trip any) {
		p, err := s.GetPicture(ctx, owner, id)
		if err != nil {
			t.Fatal(err)
		}
		return derefString(p.DiveID), derefString(p.TripID)
	}

	clear := ""
	steps := []struct {
		name       string
		changes    PictureChanges
		dive, trip any
	}{
		{"dive to trip", PictureChanges{TripID: &tripID}, "none", tripID},
		{"trip to dive", PictureChanges{DiveID: &diveID}, diveID, "none"},
		{"nothing", PictureChanges{}, diveID, "none"},
		{"off the dive", PictureChanges{DiveID: &clear}, "none", "none"},
		{"into the trip", PictureChanges{TripID: &tripID}, "none", tripID},
		{"out of the trip", PictureChanges{TripID: &clear}, "none", "none"},
	}
	for _, step := range steps {
		if err := s.UpdatePicture(ctx, owner, id, step.changes); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if dive, trip := where(); dive != step.dive || trip != step.trip {
			t.Errorf("%s: on dive %v, trip %v; want %v, %v", step.name, dive, trip, step.dive, step.trip)
		}
	}

	// When it was taken: set, left alone by a move, then cleared
	taken := "2026-12-16T19:01:00"
	takenAt := func() any {
		p, err := s.GetPicture(ctx, owner, id)
		if err != nil {
			t.Fatal(err)
		}
		return derefString(p.TakenAt)
	}
	if err := s.UpdatePicture(ctx, owner, id, PictureChanges{TakenAt: &taken}); err != nil {
		t.Fatal(err)
	}
	if got := takenAt(); got != taken {
		t.Errorf("set: taken at %v, want %s", got, taken)
	}
	if err := s.UpdatePicture(ctx, owner, id, PictureChanges{TripID: &tripID}); err != nil {
		t.Fatal(err)
	}
	if got := takenAt(); got != taken {
		t.Errorf("after a move: taken at %v, want %s still", got, taken)
	}
	if err := s.UpdatePicture(ctx, owner, id, PictureChanges{TakenAt: &clear, TripID: &clear}); err != nil {
		t.Fatal(err)
	}
	if got := takenAt(); got != "none" {
		t.Errorf("cleared: taken at %v, want none", got)
	}

	if err := s.UpdatePicture(ctx, owner, id, PictureChanges{DiveID: &diveID, TripID: &tripID}); err == nil || errors.Is(err, ErrPictureNotFound) {
		t.Errorf("both: got %v, want refused", err)
	}

	for name, try := range map[string]struct{ userID, id string }{
		"another user's": {other, id},
		"unknown":        {owner, newPictureID()},
		"not a UUID":     {owner, "not-a-uuid"},
	} {
		if err := s.UpdatePicture(ctx, try.userID, try.id, PictureChanges{TripID: &tripID}); !errors.Is(err, ErrPictureNotFound) {
			t.Errorf("%s: got %v, want ErrPictureNotFound", name, err)
		}
	}
	if dive, trip := where(); dive != "none" || trip != "none" {
		t.Errorf("after the refused changes: on dive %v, trip %v; want unassigned still", dive, trip)
	}
}

// The dives list says how many photos each dive has: only its own photos, none for a dive without any
func TestPostgresListDivesPhotoCount(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	tripID := testPostgresTrip(t, s, owner, "Similan Islands")

	newDive := func(day int) string {
		id, err := s.CreateDive(ctx, owner, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, day), DurationSeconds: 3600, MaxDepthM: 18}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	withPhotos, without := newDive(16), newDive(17)

	for range 3 {
		if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{DiveID: &withPhotos}, ID: newPictureID()}); err != nil {
			t.Fatal(err)
		}
	}
	// Not on a dive, so not counted
	if err := s.CreatePicture(ctx, owner, NewPicture{PicturePlace: PicturePlace{TripID: &tripID}, ID: newPictureID()}); err != nil {
		t.Fatal(err)
	}
	// Another user's photo, even claiming the owner's dive (the handler never allows it), isn't counted for the owner
	if err := s.CreatePicture(ctx, other, NewPicture{PicturePlace: PicturePlace{DiveID: &withPhotos}, ID: newPictureID()}); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListDives(ctx, owner, "")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, d := range list {
		counts[d.ID] = d.PhotoCount
	}
	if counts[withPhotos] != 3 || counts[without] != 0 {
		t.Errorf("got %d and %d photos, want 3 and 0", counts[withPhotos], counts[without])
	}

	// A trip's list counts its dives' photos too
	if _, err := s.pool.Exec(ctx, `UPDATE dives SET trip_id = $1 WHERE id = $2`, tripID, withPhotos); err != nil {
		t.Fatal(err)
	}
	inTrip, err := s.ListDives(ctx, owner, tripID)
	if err != nil || len(inTrip) != 1 || inTrip[0].PhotoCount != 3 {
		t.Errorf("trip's list: got %+v, %v; want the dive with 3 photos", inTrip, err)
	}

	// And an empty list is still a list, not null
	if empty, err := s.ListDives(ctx, owner, newPictureID()); err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("unknown trip: got %v, %v; want []", empty, err)
	}
}
