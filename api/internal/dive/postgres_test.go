package dive

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Kieran2k15/reeflection/internal/db"
)

// These tests need a real Postgres and are skipped unless TEST_DATABASE_URL is set:
//
//	TEST_DATABASE_URL=postgres:///rktube_test go test ./...
//
// Each test creates its own users, so they don't clash with other tests' data.
func testPostgres(t *testing.T) *PostgresStore {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	pool, err := db.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	return NewPostgresStore(pool)
}

// Adds a user to the users table (dives belong to a user) and returns its ID
func testPostgresUser(t *testing.T, s *PostgresStore) string {
	var id string
	if err := s.pool.QueryRow(context.Background(), "INSERT INTO users DEFAULT VALUES RETURNING id").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Adds a trip to the trips table for a user and returns its ID
func testPostgresTrip(t *testing.T, s *PostgresStore, userID, name string) string {
	var id string
	if err := s.pool.QueryRow(context.Background(), "INSERT INTO trips (user_id, name) VALUES ($1, $2) RETURNING id", userID, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Dives saved from a file come back from the list (newest first) and one by one with samples
func TestPostgresSaveAndRead(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	// The first (10:00) dive has a start and end location, the second doesn't
	latitude, longitude := 27.8134, 33.9206
	endLatitude, endLongitude := 27.8150, 33.9220
	dives[0].StartLatitude, dives[0].StartLongitude = &latitude, &longitude
	dives[0].EndLatitude, dives[0].EndLongitude = &endLatitude, &endLongitude
	siteName, location := "SS Thistlegorm", "Red Sea, Egypt"
	dives[0].SiteName, dives[0].Location = &siteName, &location

	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}

	// The 14:00 dive is newer than the 10:00 one, so it comes first
	if len(list) != 2 || testStart(list[0]).Hour() != 14 || testStart(list[1]).Hour() != 10 || list[0].StartTimeUTC != nil {
		t.Fatalf("got %+v", list)
	}
	if list[0].Samples != nil || list[0].Format != FormatUDDF || list[0].Filename != "two.uddf" {
		t.Errorf("list entry: %+v", list[0])
	}

	// The location comes back for the dive that has one, and stays empty for the one that doesn't
	hasLocation := isNear(list[1].StartLatitude, 27.8134) && isNear(list[1].StartLongitude, 33.9206) &&
		isNear(list[1].EndLatitude, 27.8150) && isNear(list[1].EndLongitude, 33.9220)
	noLocation := list[0].StartLatitude == nil && list[0].StartLongitude == nil &&
		list[0].EndLatitude == nil && list[0].EndLongitude == nil
	hasLocation = hasLocation && derefString(list[1].SiteName) == "SS Thistlegorm" && derefString(list[1].Location) == "Red Sea, Egypt"
	noLocation = noLocation && list[0].SiteName == nil && list[0].Location == nil
	if !hasLocation || !noLocation {
		t.Errorf("locations: 10:00 dive start %v, %v end %v, %v; 14:00 dive start %v, %v",
			deref(list[1].StartLatitude), deref(list[1].StartLongitude),
			deref(list[1].EndLatitude), deref(list[1].EndLongitude),
			deref(list[0].StartLatitude), deref(list[0].StartLongitude))
	}

	// One dive comes back with its samples, temperatures included
	one, err := s.GetDive(ctx, user, list[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Samples) != 3 || one.Samples[1].DepthM != 12.5 || one.MinTempC == nil || *one.MinTempC != 25 {
		t.Errorf("got %+v", one)
	}
	if !isNear(one.StartLatitude, 27.8134) || !isNear(one.StartLongitude, 33.9206) || !isNear(one.EndLatitude, 27.8150) {
		t.Errorf("single dive location: got start %v, %v end %v",
			deref(one.StartLatitude), deref(one.StartLongitude), deref(one.EndLatitude))
	}
}

// Saving the same file twice keeps one copy of each dive
func TestPostgresSaveTwice(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	for range 2 {
		if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
			t.Fatal(err)
		}
	}

	if list, _ := s.ListDives(ctx, user, ""); len(list) != 2 {
		t.Fatalf("got %d dives, want 2", len(list))
	}
}

// Dives are private: another user's dive, or an ID that doesn't exist, is "not found"
func TestPostgresGetDiveNotFound(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")

	tests := []struct {
		name, user, id string
	}{
		{"other user's dive", other, list[0].ID},
		{"unknown ID", owner, "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", owner, "nope"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.GetDive(ctx, tt.user, tt.id); !errors.Is(err, ErrDiveNotFound) {
				t.Fatalf("got %v, want ErrDiveNotFound", err)
			}
		})
	}

	// A user with no dives gets an empty list, not nil (so the API returns [])
	if list, err := s.ListDives(ctx, other, ""); err != nil || list == nil || len(list) != 0 {
		t.Fatalf("got %v, %v", list, err)
	}
}

// Deleting one of a file's dives only hides it, and re-processing the file leaves it hidden.
// Restoring shows it again. Deleting the last one showing removes all of the file's rows.
// Another user's dive, an unknown ID or a bad ID is skipped
func TestPostgresDeleteDive(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	const key = "uploads/test/del.uddf"
	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, key, "del.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")
	first, second := list[0].ID, list[1].ID

	for _, tt := range []struct{ name, user, id string }{
		{"other user's dive", other, first},
		{"unknown ID", owner, "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", owner, "nope"},
	} {
		if n, emptied, err := s.DeleteDives(ctx, tt.user, []string{tt.id}); err != nil || n != 0 || emptied != nil {
			t.Errorf("%s: got %d deleted, emptied %v, err %v; want nothing deleted", tt.name, n, emptied, err)
		}
	}

	countRows := func() int {
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM dives WHERE file_key = $1 AND user_id = $2`, key, owner).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// One of two: hidden, not removed
	if n, emptied, err := s.DeleteDives(ctx, owner, []string{first}); err != nil || n != 1 || emptied != nil {
		t.Fatalf("got %d deleted, emptied %v, err %v; want 1 deleted and no file emptied", n, emptied, err)
	}
	if _, err := s.GetDive(ctx, owner, first); !errors.Is(err, ErrDiveNotFound) {
		t.Fatalf("after delete: got %v, want ErrDiveNotFound", err)
	}
	if n, _, err := s.DeleteDives(ctx, owner, []string{first}); err != nil || n != 0 {
		t.Fatalf("deleting it again: got %d deleted, err %v; want 0", n, err)
	}
	if n := countRows(); n != 2 {
		t.Fatalf("got %d rows, want 2 (one hidden)", n)
	}

	// Re-processing the file (saving its dives again) doesn't bring it back
	if err := s.SaveDives(ctx, owner, key, "del.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDives(ctx, owner, ""); len(l) != 1 {
		t.Fatalf("after re-processing: got %d dives, want 1", len(l))
	}

	// Restoring (uploading the file again) shows it again
	if err := s.RestoreDives(ctx, owner, key); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDives(ctx, owner, ""); len(l) != 2 {
		t.Fatalf("after restore: got %d dives, want 2", len(l))
	}

	// Delete one, then the last one showing: all of the file's rows go, samples too
	if _, emptied, err := s.DeleteDives(ctx, owner, []string{first}); err != nil || emptied != nil {
		t.Fatalf("got emptied %v err %v, want no file emptied", emptied, err)
	}
	if _, emptied, err := s.DeleteDives(ctx, owner, []string{second}); err != nil || len(emptied) != 1 || emptied[0] != key {
		t.Fatalf("got emptied %v err %v, want [%s]", emptied, err, key)
	}
	if n := countRows(); n != 0 {
		t.Fatalf("got %d rows left, want 0", n)
	}
	var samples int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM samples WHERE dive_id IN ($1, $2)`, first, second).Scan(&samples); err != nil || samples != 0 {
		t.Fatalf("got %d samples left (err %v), want 0", samples, err)
	}
}

// Deleting dives from two files at once: one file is emptied, the other keeps a dive
func TestPostgresDeleteDivesBatch(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	for _, key := range []string{"uploads/test/a.uddf", "uploads/test/b.uddf"} {
		if err := s.SaveDives(ctx, owner, key, "x.uddf", FormatUDDF, dives); err != nil {
			t.Fatal(err)
		}
	}

	// Both of a.uddf's dives and one of b.uddf's
	rows, _ := s.pool.Query(ctx,
		`SELECT id FROM dives WHERE user_id = $1 AND (file_key = 'uploads/test/a.uddf' OR file_dive_index = 0)`, owner)
	ids, _ := pgx.CollectRows(rows, pgx.RowTo[string])

	n, emptied, err := s.DeleteDives(ctx, owner, ids)
	if err != nil || n != 3 || len(emptied) != 1 || emptied[0] != "uploads/test/a.uddf" {
		t.Fatalf("got %d deleted, emptied %v, err %v; want 3 deleted and only a.uddf emptied", n, emptied, err)
	}
	if l, _ := s.ListDives(ctx, owner, ""); len(l) != 1 {
		t.Fatalf("got %d dives left, want 1", len(l))
	}
}

// Two deletes of a file's two dives at the same time: exactly one of them must empty the file.
// Without the row locks in DeleteDives, both can decide the other dive is still showing
func TestPostgresConcurrentDeletes(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)

	for round := 0; round < 50; round++ {
		key := fmt.Sprintf("uploads/test/race-%d.uddf", round)
		if err := s.SaveDives(ctx, owner, key, "race.uddf", FormatUDDF, dives); err != nil {
			t.Fatal(err)
		}
		rows, _ := s.pool.Query(ctx, `SELECT id FROM dives WHERE user_id = $1 AND file_key = $2`, owner, key)
		ids, _ := pgx.CollectRows(rows, pgx.RowTo[string])

		var wg sync.WaitGroup
		emptied := make([][]string, 2)
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, emptied[i], errs[i] = s.DeleteDives(ctx, owner, []string{ids[i]})
			}()
		}
		wg.Wait()

		if errs[0] != nil || errs[1] != nil {
			t.Fatalf("round %d: errors %v", round, errs)
		}
		if len(emptied[0])+len(emptied[1]) != 1 {
			t.Fatalf("round %d: emptied %v, want the file emptied exactly once", round, emptied)
		}
	}
}

// The latest dive is the newest one showing, with samples. A deleted dive is skipped
func TestPostgresGetLatestDive(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)

	if _, err := s.GetLatestDive(ctx, owner); !errors.Is(err, ErrDiveNotFound) {
		t.Fatalf("no dives: got %v, want ErrDiveNotFound", err)
	}

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/latest.uddf", "latest.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	latest, err := s.GetLatestDive(ctx, owner)
	if err != nil || testStart(latest).Hour() != 14 || len(latest.Samples) == 0 {
		t.Fatalf("got %v at %v with %d samples, want the 14:00 dive with samples", err, testStart(latest), len(latest.Samples))
	}

	// Delete it: the 10:00 dive is the latest now
	if _, _, err := s.DeleteDives(ctx, owner, []string{latest.ID}); err != nil {
		t.Fatal(err)
	}
	if d, err := s.GetLatestDive(ctx, owner); err != nil || testStart(d).Hour() != 10 {
		t.Fatalf("after delete: got %v at %v, want the 10:00 dive", err, testStart(d))
	}
}

// Re-processing in Postgres: the file is listed once, dives get the new values and samples, and a deleted dive stays deleted
func TestPostgresUpdateDives(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	fileKey := "uploads/test/two.uddf"

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, user, fileKey, "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	// Delete the 14:00 dive (the second in the file)
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.DeleteDives(ctx, user, []string{list[0].ID}); err != nil {
		t.Fatal(err)
	}

	files, err := s.ListFiles(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Key != fileKey || files[0].Filename != "two.uddf" || files[0].Format != FormatUDDF {
		t.Fatalf("files: got %+v", files)
	}

	// One dive's file, for re-processing just that dive
	if file, err := s.GetDiveFile(ctx, user, list[1].ID); err != nil || file != files[0] {
		t.Fatalf("dive's file: got %+v, %v; want %+v", file, err, files[0])
	}

	// The deleted dive, another user's view of it, or an ID that isn't a UUID: not found
	other := testPostgresUser(t, s)
	for _, c := range []struct{ user, dive string }{{user, list[0].ID}, {other, list[1].ID}, {user, "nope"}} {
		if _, err := s.GetDiveFile(ctx, c.user, c.dive); !errors.Is(err, ErrDiveNotFound) {
			t.Errorf("user %s, dive %s: got %v, want ErrDiveNotFound", c.user, c.dive, err)
		}
	}

	// The parser now finds a start and end location, a site, and one sample fewer on the first dive
	siteName := "SS Thistlegorm"
	dives[0].SiteName = &siteName
	latitude, longitude := 27.8134, 33.9206
	endLatitude, endLongitude := 27.8150, 33.9220
	dives[0].StartLatitude, dives[0].StartLongitude = &latitude, &longitude
	dives[0].EndLatitude, dives[0].EndLongitude = &endLatitude, &endLongitude
	dives[0].Samples = dives[0].Samples[:2]

	// ...and different highlights (set by hand), which should replace the ones saved first
	rate := 26.0
	dives[0].Highlights = []DiveHighlight{{Kind: HighlightDescent, Level: LevelWarn, StartSeconds: 0, EndSeconds: 60, StartDepthM: 0, EndDepthM: 12.5, MaxRateMMin: &rate}}

	updated, err := s.UpdateDives(ctx, user, fileKey, dives)
	if err != nil || updated != 2 {
		t.Fatalf("got %d updated, %v; want 2", updated, err)
	}

	// Only the 10:00 dive is showing, with its location and the new samples
	list, err = s.ListDives(ctx, user, "")
	if err != nil || len(list) != 1 || testStart(list[0]).Hour() != 10 {
		t.Fatalf("after update: got %v, %+v; want just the 10:00 dive (the other stays deleted)", err, list)
	}
	one, err := s.GetDive(ctx, user, list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if derefString(one.SiteName) != "SS Thistlegorm" {
		t.Errorf("site after update: got %v, want SS Thistlegorm", derefString(one.SiteName))
	}
	if !isNear(one.StartLatitude, 27.8134) || !isNear(one.EndLatitude, 27.8150) || len(one.Samples) != 2 {
		t.Errorf("got start %v, end %v and %d samples, want 27.8134, 27.8150 and 2",
			deref(one.StartLatitude), deref(one.EndLatitude), len(one.Samples))
	}

	// Only the new highlight is left
	if len(one.Highlights) != 1 || one.Highlights[0].Kind != HighlightDescent || one.Highlights[0].StartSeconds != 0 {
		t.Errorf("highlights: got %+v, want just the new descent", one.Highlights)
	}
}

// A reflection is saved per dive, replaced when saved again, and only readable by the dive's owner
func TestPostgresReflection(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	otherUser := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}
	diveID := list[0].ID

	if _, err := s.GetReflection(ctx, user, diveID); !errors.Is(err, ErrReflectionNotFound) {
		t.Fatalf("before saving: got %v, want ErrReflectionNotFound", err)
	}

	first := Reflection{Text: "First.", Model: "model-a", CreatedAt: time.Now().UTC().Truncate(time.Microsecond)}
	second := Reflection{Text: "Second.", Model: "model-b", CreatedAt: first.CreatedAt.Add(time.Minute)}

	for _, reflection := range []Reflection{first, second} {
		if err := s.SaveReflection(ctx, user, diveID, reflection); err != nil {
			t.Fatal(err)
		}
	}

	// The second save replaced the first
	got, err := s.GetReflection(ctx, user, diveID)
	if err != nil || got.Text != "Second." || got.Model != "model-b" || !got.CreatedAt.Equal(second.CreatedAt) {
		t.Errorf("got %+v, %v", got, err)
	}

	// Another user can't read it or write to that dive
	if _, err := s.GetReflection(ctx, otherUser, diveID); !errors.Is(err, ErrReflectionNotFound) {
		t.Errorf("other user read: got %v", err)
	}
	if err := s.SaveReflection(ctx, otherUser, diveID, first); !errors.Is(err, ErrDiveNotFound) {
		t.Errorf("other user save: got %v", err)
	}

	// Not even a UUID
	if _, err := s.GetReflection(ctx, user, "not-a-uuid"); !errors.Is(err, ErrReflectionNotFound) {
		t.Errorf("bad ID: got %v", err)
	}
}

// Highlights are saved with their dive and come back from GetDive in time order, every column intact
// (a safety stop has no rate, so max_rate_m_min is NULL)
func TestPostgresHighlights(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	// Set by hand, so the test doesn't depend on the analysis rules
	rate := 14.4
	ascent := DiveHighlight{Kind: HighlightAscent, Level: LevelWarn, StartSeconds: 60, EndSeconds: 90, StartDepthM: 12.5, EndDepthM: 5.3, MaxRateMMin: &rate}
	stop := DiveHighlight{Kind: HighlightSafetyStop, Level: LevelMinor, StartSeconds: 95, EndSeconds: 110, StartDepthM: 5.1, EndDepthM: 3.0}
	dives[0].Highlights = []DiveHighlight{stop, ascent}
	dives[1].Highlights = nil

	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	// Newest first: list[1] is the 10:00 dive with the highlights
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}

	withHighlights, err := s.GetDive(ctx, user, list[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	got := withHighlights.Highlights
	if len(got) != 2 {
		t.Fatalf("got %d highlights, want 2: %+v", len(got), got)
	}

	// Ascent (60 s) comes back before the stop (95 s)
	first, second := got[0], got[1]
	if first.Kind != ascent.Kind || first.Level != ascent.Level || first.StartSeconds != 60 || first.EndSeconds != 90 ||
		first.StartDepthM != 12.5 || first.EndDepthM != 5.3 || first.MaxRateMMin == nil || *first.MaxRateMMin != 14.4 {
		t.Errorf("ascent: got %+v (rate %v)", first, deref(first.MaxRateMMin))
	}
	if second.Kind != stop.Kind || second.Level != stop.Level || second.StartSeconds != 95 || second.EndSeconds != 110 ||
		second.StartDepthM != 5.1 || second.EndDepthM != 3.0 || second.MaxRateMMin != nil {
		t.Errorf("stop: got %+v (rate %v)", second, deref(second.MaxRateMMin))
	}

	// A dive without highlights gives an empty list, not an error
	without, err := s.GetDive(ctx, user, list[0].ID)
	if err != nil || len(without.Highlights) != 0 {
		t.Errorf("dive without highlights: got %+v, %v", without.Highlights, err)
	}

	// The list has the flags: the fast ascent, and the short (minor) stop, not anything ok
	flags := list[1].Flags
	if len(flags) != 2 ||
		flags[0] != (DiveFlag{Kind: HighlightAscent, Level: LevelWarn, StartSeconds: 60}) ||
		flags[1] != (DiveFlag{Kind: HighlightSafetyStop, Level: LevelMinor, StartSeconds: 95}) {
		t.Errorf("list flags: got %+v, want the ascent and the short stop", flags)
	}
	if len(list[0].Flags) != 0 {
		t.Errorf("dive without highlights: got flags %+v, want none", list[0].Flags)
	}

	// A trip's list has its dives' flags too (the flags are read for just that trip)
	trip, err := s.CreateTrip(ctx, user, "Cozumel")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDive(ctx, user, list[1].ID, DiveChanges{TripID: &trip.ID}); err != nil {
		t.Fatal(err)
	}
	tripList, err := s.ListDives(ctx, user, trip.ID)
	if err != nil || len(tripList) != 1 || len(tripList[0].Flags) != 2 {
		t.Errorf("trip's list: got %+v, %v; want the one dive with its 2 flags", tripList, err)
	}

	// An ok stop isn't a flag
	if _, err := s.UpdateDives(ctx, user, "uploads/test/two.uddf", []Dive{{
		DiveDate: dives[0].DiveDate, DiveTime: dives[0].DiveTime, DurationSeconds: dives[0].DurationSeconds, MaxDepthM: dives[0].MaxDepthM,
		Samples:    dives[0].Samples,
		Highlights: []DiveHighlight{{Kind: HighlightSafetyStop, Level: LevelOK, StartSeconds: 95, EndSeconds: 290, StartDepthM: 5.1, EndDepthM: 3.0}},
	}}); err != nil {
		t.Fatal(err)
	}
	list, err = s.ListDives(ctx, user, "")
	if err != nil || len(list[1].Flags) != 0 {
		t.Errorf("after an ok stop: got flags %+v, %v; want none", list[1].Flags, err)
	}
}

func TestPostgresEvents(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	// Out of order, with a duplicate, which is only saved once
	dives[0].Events = []DiveEvent{
		{EventSafetyStopComplete, 280},
		{EventSafetyStopStarted, 100},
		{EventSafetyStopStarted, 100},
	}

	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	// Newest first: list[1] is the 10:00 dive with the events
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}

	// In time order, from GetDive and GetLatestDive alike
	want := []DiveEvent{{EventSafetyStopStarted, 100}, {EventSafetyStopComplete, 280}}
	with, err := s.GetDive(ctx, user, list[1].ID)
	if err != nil || len(with.Events) != 2 || with.Events[0] != want[0] || with.Events[1] != want[1] {
		t.Errorf("events: got %+v, %v; want %+v", with.Events, err, want)
	}

	// The other dive has none, an empty list rather than an error
	latest, err := s.GetLatestDive(ctx, user)
	if err != nil || latest.ID != list[0].ID || len(latest.Events) != 0 {
		t.Errorf("latest dive: got %s with events %+v, %v; want %s with none", latest.ID, latest.Events, err, list[0].ID)
	}

	// Reprocessing replaces them
	dives[0].Events = []DiveEvent{{EventSafetyStopPaused, 150}}
	if _, err := s.UpdateDives(ctx, user, "uploads/test/two.uddf", dives); err != nil {
		t.Fatal(err)
	}
	after, err := s.GetDive(ctx, user, list[1].ID)
	if err != nil || len(after.Events) != 1 || after.Events[0] != (DiveEvent{EventSafetyStopPaused, 150}) {
		t.Errorf("after update: got %+v, %v; want just the pause", after.Events, err)
	}
}

// Every kind of event the FIT parser makes is allowed by the database (the CHECK in schema.sql)
func TestPostgresEventKinds(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	// One of each, a second apart
	kinds := []string{EventSafetyStopStarted, EventSafetyStopPaused, EventSafetyStopResumed, EventSafetyStopComplete}
	for _, kind := range fitAlertEvents {
		kinds = append(kinds, kind)
	}
	dives[0].Events = nil
	for i, kind := range kinds {
		dives[0].Events = append(dives[0].Events, DiveEvent{kind, i})
	}

	if err := s.SaveDives(ctx, user, "uploads/test/kinds.uddf", "kinds.uddf", FormatUDDF, dives); err != nil {
		t.Fatalf("saving every event kind: %v", err)
	}
}

// Safety counts come from the highlights, places from the location text
func TestPostgresSummarySafetyAndPlaces(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	// First: a good safety stop, in Mexico. Second: a missed stop, a critical ascent and deco, in Egypt
	mexico, egypt := "Quintana Roo, Mexico", "South Sinai, Egypt"
	dives[0].Location, dives[1].Location = &mexico, &egypt
	dives[0].Highlights = []DiveHighlight{{Kind: HighlightSafetyStop, Level: LevelOK, StartSeconds: 100, EndSeconds: 280}}
	dives[1].Highlights = []DiveHighlight{
		{Kind: HighlightSafetyStop, Level: LevelWarn, StartSeconds: 200, EndSeconds: 200},
		{Kind: HighlightAscent, Level: LevelCritical, StartSeconds: 150, EndSeconds: 170},
		{Kind: HighlightDeco, Level: LevelWarn, StartSeconds: 100, EndSeconds: 140},
	}

	if err := s.SaveDives(ctx, user, "uploads/test/safety.uddf", "safety.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	summary, err := s.GetSummary(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if summary.CleanDives != 1 || summary.StopNeededDives != 2 || summary.MissedStopDives != 1 || summary.ShortStopDives != 0 || summary.FastAscentDives != 1 {
		t.Errorf("safety: got %d clean, %d needed a stop, %d missed, %d short, %d fast ascents; want 1, 2, 1, 0, 1",
			summary.CleanDives, summary.StopNeededDives, summary.MissedStopDives, summary.ShortStopDives, summary.FastAscentDives)
	}
	if summary.TotalDecoDives != 1 {
		t.Errorf("deco dives: got %d, want 1", summary.TotalDecoDives)
	}
	if summary.Countries != 2 || summary.Regions != 2 {
		t.Errorf("places: got %d countries, %d regions; want 2, 2", summary.Countries, summary.Regions)
	}
}

// Totals and records cover only the user's own dives that are still showing
func TestPostgresSummary(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	otherUser := testPostgresUser(t, s)

	// No dives: zeros and no records
	empty, err := s.GetSummary(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if empty.TotalDives != 0 || empty.TotalSeconds != 0 || empty.AverageMaxDepth != 0 || empty.AverageDuration != 0 ||
		empty.Deepest != nil || empty.Longest != nil || empty.Coldest != nil || empty.Warmest != nil {
		t.Errorf("no dives: got %+v", empty)
	}

	// First dive: 32 m (deep), 25 minutes, 25 °C, two years ago.
	// Second dive: 5 m, 15 minutes, no temperature, last week (counts even though it's under 20 minutes)
	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	dives[0].DurationSeconds = 25 * 60
	dives[0].MaxDepthM = 32
	dives[1].DurationSeconds = 15 * 60
	dives[0].DiveDate, dives[0].DiveTime = splitLocal(time.Now().UTC().AddDate(-2, 0, 0))
	dives[1].DiveDate, dives[1].DiveTime = splitLocal(time.Now().UTC().AddDate(0, 0, -7))

	// The first in salt water an hour after the previous dive, the second with no water setting, two days after its previous dive
	salt, hour, twoDays := "salt", 3600, 2*24*3600
	dives[0].WaterType, dives[0].SurfaceIntervalSeconds = &salt, &hour
	dives[1].SurfaceIntervalSeconds = &twoDays

	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	// Newest first: list[0] is last week's dive, list[1] the one from two years ago
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}
	first, second := list[1].ID, list[0].ID

	summary, err := s.GetSummary(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalDives != 2 || summary.TotalCountedDives != 1 || summary.TotalSeconds != 40*60 {
		t.Errorf("totals: got %d dives, %d counted, %d s; want 2, 1, 2400", summary.TotalDives, summary.TotalCountedDives, summary.TotalSeconds)
	}

	// (32 + 5) / 2 m and (25 + 15) / 2 minutes
	if summary.AverageMaxDepth != 18.5 || summary.AverageDuration != 20*60 {
		t.Errorf("averages: got %v m, %v s; want 18.5, 1200", summary.AverageMaxDepth, summary.AverageDuration)
	}

	// Dives by month: 12 months, only last week's dive in them (the other is two years ago)
	lastWeek := dives[1].DiveDate.Format("2006-01")
	total := 0
	for _, m := range summary.DivesByMonth {
		total += m.DiveCount
		if m.Month == lastWeek && m.DiveCount != 1 {
			t.Errorf("dives by month: %s has %d dives, want 1", m.Month, m.DiveCount)
		}
	}
	if len(summary.DivesByMonth) != 12 || total != 1 {
		t.Errorf("dives by month: got %+v, want 12 months with 1 dive in all", summary.DivesByMonth)
	}
	if summary.TotalYearDives != 1 || summary.DeepDivesCount != 1 {
		t.Errorf("got %d dives this year, %d deep; want 1, 1", summary.TotalYearDives, summary.DeepDivesCount)
	}
	if summary.SaltWaterDives != 1 || summary.FreshWaterDives != 0 || summary.EN13319WaterDives != 0 {
		t.Errorf("got %d salt, %d fresh and %d EN13319 water dives; want 1, 0, 0", summary.SaltWaterDives, summary.FreshWaterDives, summary.EN13319WaterDives)
	}
	if summary.ShortestSurfaceInterval == nil || summary.ShortestSurfaceInterval.DiveID != first || summary.ShortestSurfaceInterval.Value != 3600 {
		t.Errorf("shortest surface interval: got %+v, want the first dive's hour", summary.ShortestSurfaceInterval)
	}
	if summary.LongestSurfaceInterval == nil || summary.LongestSurfaceInterval.DiveID != second || summary.LongestSurfaceInterval.Value != 2*24*3600 {
		t.Errorf("longest surface interval: got %+v, want the second dive's two days", summary.LongestSurfaceInterval)
	}
	if summary.Deepest == nil || summary.Deepest.DiveID != first || summary.Deepest.Value != 32 {
		t.Errorf("deepest: got %+v", summary.Deepest)
	}
	if summary.Longest == nil || summary.Longest.DiveID != first || summary.Longest.Value != 25*60 {
		t.Errorf("longest: got %+v", summary.Longest)
	}
	if summary.Coldest == nil || summary.Coldest.DiveID != first || summary.Coldest.Value != 25 {
		t.Errorf("coldest: got %+v", summary.Coldest)
	}
	if summary.Warmest == nil || summary.Warmest.DiveID != first || summary.Warmest.Value != 25 {
		t.Errorf("warmest: got %+v", summary.Warmest)
	}

	// Another user's summary doesn't include them
	other, err := s.GetSummary(ctx, otherUser)
	if err != nil || other.TotalDives != 0 || other.Deepest != nil {
		t.Errorf("other user: got %+v, %v", other, err)
	}

	// An excluded dive no longer counts, the same as deleting it below
	yes, no := true, false
	if err := s.UpdateDive(ctx, user, first, DiveChanges{ExcludeFromStats: &yes}); err != nil {
		t.Fatal(err)
	}
	excluded, err := s.GetSummary(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if excluded.TotalDives != 1 || excluded.TotalCountedDives != 0 || excluded.TotalSeconds != 15*60 || excluded.DeepDivesCount != 0 ||
		excluded.Deepest == nil || excluded.Deepest.DiveID != second || excluded.Coldest != nil || excluded.Warmest != nil {
		t.Errorf("after exclude: got %+v", excluded)
	}

	// Averages only cover the dive left: 5 m, 15 minutes
	if excluded.AverageMaxDepth != 5 || excluded.AverageDuration != 15*60 {
		t.Errorf("averages after exclude: got %v m, %v s; want 5, 900", excluded.AverageMaxDepth, excluded.AverageDuration)
	}

	// The dive itself still shows, with the flag set
	excludedDive, err := s.GetDive(ctx, user, first)
	if err != nil || !excludedDive.ExcludeFromStats {
		t.Errorf("excluded dive: got exclude_from_stats %v, %v; want true", excludedDive.ExcludeFromStats, err)
	}

	// Including it again brings the totals back
	if err := s.UpdateDive(ctx, user, first, DiveChanges{ExcludeFromStats: &no}); err != nil {
		t.Fatal(err)
	}
	included, err := s.GetSummary(ctx, user)
	if err != nil || included.TotalDives != 2 {
		t.Errorf("after including again: got %d dives, %v; want 2", included.TotalDives, err)
	}

	// Another user's dive, an unknown ID and a non-UUID are all not found
	for _, c := range []struct{ userID, diveID string }{{otherUser, first}, {user, "00000000-0000-0000-0000-000000000000"}, {user, "not-a-uuid"}} {
		if err := s.UpdateDive(ctx, c.userID, c.diveID, DiveChanges{ExcludeFromStats: &yes}); !errors.Is(err, ErrDiveNotFound) {
			t.Errorf("exclude %s as %s: got %v, want ErrDiveNotFound", c.diveID, c.userID, err)
		}
	}

	// A deleted dive no longer counts: last week's dive holds the records now, and nothing has a temperature
	if _, _, err := s.DeleteDives(ctx, user, []string{first}); err != nil {
		t.Fatal(err)
	}
	after, err := s.GetSummary(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if after.TotalDives != 1 || after.TotalCountedDives != 0 || after.TotalSeconds != 15*60 ||
		after.Deepest == nil || after.Deepest.DiveID != second || after.Coldest != nil || after.Warmest != nil {
		t.Errorf("after delete: got %+v", after)
	}
}

// Site names and locations: set, changed one at a time, cleared, and kept by reprocessing
func TestPostgresUpdateDiveNames(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	fileKey := "uploads/test/two.uddf"

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, user, fileKey, "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListDives(ctx, user, "")
	if err != nil {
		t.Fatal(err)
	}
	id := list[1].ID // the 10:00 dive

	names := func() (string, string) {
		d, err := s.GetDive(ctx, user, id)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(derefString(d.SiteName)), fmt.Sprint(derefString(d.Location))
	}
	str := func(s string) *string { return &s }

	// Both at once
	if err := s.UpdateDive(ctx, user, id, DiveChanges{SiteName: str("Palancar Reef"), Location: str("Cozumel, Mexico")}); err != nil {
		t.Fatal(err)
	}
	if site, location := names(); site != "Palancar Reef" || location != "Cozumel, Mexico" {
		t.Errorf("set both: got %q, %q", site, location)
	}

	// Only the location changes, and excluding from stats leaves both alone
	yes := true
	if err := s.UpdateDive(ctx, user, id, DiveChanges{Location: str("Cozumel")}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDive(ctx, user, id, DiveChanges{ExcludeFromStats: &yes}); err != nil {
		t.Fatal(err)
	}
	if site, location := names(); site != "Palancar Reef" || location != "Cozumel" {
		t.Errorf("one at a time: got %q, %q", site, location)
	}

	// Notes, with their line breaks
	if err := s.UpdateDive(ctx, user, id, DiveChanges{DiveNotes: str("Turtle\nMask fogged")}); err != nil {
		t.Fatal(err)
	}

	// Reprocessing keeps the user's names, even when the file has its own
	dives[0].SiteName, dives[0].Location = str("Somewhere else"), nil
	if _, err := s.UpdateDives(ctx, user, fileKey, dives); err != nil {
		t.Fatal(err)
	}
	if site, location := names(); site != "Palancar Reef" || location != "Cozumel" {
		t.Errorf("after reprocess: got %q, %q", site, location)
	}
	if d, err := s.GetDive(ctx, user, id); err != nil || derefString(d.DiveNotes) != "Turtle\nMask fogged" {
		t.Errorf("notes after reprocess: got %v, %v", derefString(d.DiveNotes), err)
	}

	// An empty name clears it
	if err := s.UpdateDive(ctx, user, id, DiveChanges{SiteName: str("")}); err != nil {
		t.Fatal(err)
	}
	if site, location := names(); site != "none" || location != "Cozumel" {
		t.Errorf("cleared: got %q, %q", site, location)
	}
}

// A user's trips, one trip by ID, and a trip's dives. Another user's trip is not found
func TestPostgresTrips(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	owner := testPostgresUser(t, s)
	other := testPostgresUser(t, s)

	dives, _ := ParseFile(FormatUDDF, twoDiveUDDF)
	if err := s.SaveDives(ctx, owner, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, owner, "")

	// Put the first dive in a trip
	tripID := testPostgresTrip(t, s, owner, "Sipadan, Malaysia")
	if _, err := s.pool.Exec(ctx, "UPDATE dives SET trip_id = $1 WHERE id = $2", tripID, list[0].ID); err != nil {
		t.Fatal(err)
	}

	trips, err := s.GetTrips(ctx, owner)
	if err != nil || len(trips) != 1 || trips[0].ID != tripID || trips[0].Name != "Sipadan, Malaysia" {
		t.Fatalf("got %+v, %v", trips, err)
	}

	// A user with no trips gets an empty list, not nil (so the API returns [])
	if trips, err := s.GetTrips(ctx, other); err != nil || trips == nil || len(trips) != 0 {
		t.Fatalf("other user: got %v, %v", trips, err)
	}

	if trip, err := s.GetTrip(ctx, owner, tripID); err != nil || trip.Name != "Sipadan, Malaysia" {
		t.Fatalf("get: got %+v, %v", trip, err)
	}

	notFound := []struct {
		name, user, id string
	}{
		{"other user's trip", other, tripID},
		{"unknown ID", owner, "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", owner, "nope"},
	}

	for _, tt := range notFound {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.GetTrip(ctx, tt.user, tt.id); !errors.Is(err, ErrTripNotFound) {
				t.Fatalf("got %v, want ErrTripNotFound", err)
			}
		})
	}

	// The trip's dives: just the first one, with its trip ID
	tripDives, err := s.ListDives(ctx, owner, tripID)
	if err != nil || len(tripDives) != 1 || tripDives[0].ID != list[0].ID || tripDives[0].TripID == nil || *tripDives[0].TripID != tripID {
		t.Fatalf("trip's dives: got %+v, %v", tripDives, err)
	}

	// All dives: the one not in a trip has no trip ID
	all, _ := s.ListDives(ctx, owner, "")
	if len(all) != 2 || all[1].TripID != nil {
		t.Fatalf("all dives: got %+v", all)
	}

	// The trip ID written another way (capitals, no hyphens) finds the same dive
	for _, written := range []string{strings.ToUpper(tripID), strings.ReplaceAll(tripID, "-", "")} {
		if l, err := s.ListDives(ctx, owner, written); err != nil || len(l) != 1 || l[0].ID != list[0].ID {
			t.Errorf("trip %s: got %+v, %v", written, l, err)
		}
	}

	// Another user's trip, or a trip ID that isn't a UUID, finds no dives
	for _, tt := range []struct{ user, trip string }{{other, tripID}, {owner, "nope"}} {
		if l, err := s.ListDives(ctx, tt.user, tt.trip); err != nil || len(l) != 0 {
			t.Errorf("user %s, trip %s: got %d dives, %v", tt.user, tt.trip, len(l), err)
		}
	}
}

// The diver's positions in Postgres: saved apart from the file's GPS, kept by re-processing, cleared back to the file's.
// The location shown is the typed one, or the point's area, or the file's
func TestPostgresDivePosition(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	other := testPostgresUser(t, s)
	fileKey := "uploads/test/two.uddf"

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDives(ctx, user, fileKey, "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDives(ctx, user, "")
	id := list[1].ID

	// Changes the dive the way the handler does: checked first, which works out the position's area
	update := func(userID, diveID string, changes DiveChanges) error {
		if problem := checkDiveChanges(&changes); problem != "" {
			t.Fatalf("changes %+v: %s", changes, problem)
		}
		return s.UpdateDive(ctx, userID, diveID, changes)
	}

	// Off Cozumel, which the places data knows
	latitude, longitude := 20.42, -86.92
	area := Position{Latitude: &latitude, Longitude: &longitude}.area()
	if area == nil {
		t.Fatal("test point: no area for it")
	}
	if err := update(user, id, DiveChanges{Position: &Position{Latitude: &latitude, Longitude: &longitude}}); err != nil {
		t.Fatal(err)
	}

	// Re-processing the file keeps it, and the point's area wins over the file's location
	fileLocation := "Phang Nga, Thailand"
	dives[0].Location = &fileLocation
	if _, err := s.UpdateDives(ctx, user, fileKey, dives); err != nil {
		t.Fatal(err)
	}
	d, err := s.GetDive(ctx, user, id)
	if err != nil || positionText(d.Position) != "20.42, -86.92" {
		t.Fatalf("got %s, %v; want the position kept", positionText(d.Position), err)
	}
	if d.StartLatitude != nil || d.EndLatitude != nil {
		t.Errorf("the file's GPS changed: got %v, %v", deref(d.StartLatitude), deref(d.EndLatitude))
	}
	if derefString(d.Location) != *area {
		t.Errorf("location: got %v, want the point's %q", derefString(d.Location), *area)
	}

	// Cleared: no position of its own, and the file's location again
	if err := update(user, id, DiveChanges{Position: &Position{}}); err != nil {
		t.Fatal(err)
	}
	d, _ = s.GetDive(ctx, user, id)
	if d.Position != nil || derefString(d.Location) != fileLocation {
		t.Errorf("after clearing: got %s, %v; want no position, %q", positionText(d.Position), derefString(d.Location), fileLocation)
	}

	// A location typed by the user stays when the point moves or goes, and one sent with a position wins over its area
	typed := "Palancar"
	if err := update(user, id, DiveChanges{Location: &typed}); err != nil {
		t.Fatal(err)
	}
	update(user, id, DiveChanges{Position: &Position{Latitude: &latitude, Longitude: &longitude}})
	update(user, id, DiveChanges{Position: &Position{}})
	if d, _ = s.GetDive(ctx, user, id); derefString(d.Location) != typed {
		t.Errorf("typed location: got %v, want it kept", derefString(d.Location))
	}

	sent := "Columbia Wall"
	update(user, id, DiveChanges{Location: &sent, Position: &Position{Latitude: &latitude, Longitude: &longitude}})
	if d, _ = s.GetDive(ctx, user, id); derefString(d.Location) != sent {
		t.Errorf("location sent with the position: got %v, want %q", derefString(d.Location), sent)
	}

	// From the point: moving it moves the location (Cozumel, then Bonaire)
	update(user, id, DiveChanges{Location: new(string)})
	update(user, id, DiveChanges{Position: &Position{Latitude: &latitude, Longitude: &longitude}})
	bonaireLatitude, bonaireLongitude := 12.15, -68.27
	bonaire := Position{Latitude: &bonaireLatitude, Longitude: &bonaireLongitude}
	update(user, id, DiveChanges{Position: &bonaire})
	if d, _ = s.GetDive(ctx, user, id); bonaire.area() == nil || derefString(d.Location) != *bonaire.area() {
		t.Errorf("after moving the point: got %v, want %v", derefString(d.Location), derefString(bonaire.area()))
	}

	// Typed now, the same as the file's location: re-processing keeps it
	update(user, id, DiveChanges{Location: &fileLocation})
	if _, err := s.UpdateDives(ctx, user, fileKey, dives); err != nil {
		t.Fatal(err)
	}
	if d, _ = s.GetDive(ctx, user, id); derefString(d.Location) != fileLocation {
		t.Errorf("typed location after re-processing: got %v, want %q kept", derefString(d.Location), fileLocation)
	}

	// Saved before location_file existed: the file's location sits in location, where it looks typed.
	// The first re-process moves it out, so the point wins again
	if _, err := s.pool.Exec(ctx, `UPDATE dives SET location_file = NULL WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateDives(ctx, user, fileKey, dives); err != nil {
		t.Fatal(err)
	}
	if d, _ = s.GetDive(ctx, user, id); derefString(d.Location) != *bonaire.area() {
		t.Errorf("old dive after re-processing: got %v, want the point's %v", derefString(d.Location), derefString(bonaire.area()))
	}

	// Another user's dive, or an ID that isn't a UUID: not found
	for _, c := range []struct{ user, dive string }{{other, id}, {user, "nope"}} {
		if err := update(c.user, c.dive, DiveChanges{Position: &Position{}}); !errors.Is(err, ErrDiveNotFound) {
			t.Errorf("user %s, dive %s: got %v, want ErrDiveNotFound", c.user, c.dive, err)
		}
	}
}
