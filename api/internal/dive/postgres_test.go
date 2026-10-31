package dive

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Kieran2k15/rktube/internal/db"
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

// Dives saved from a file come back from the list (newest first) and one by one with samples
func TestPostgresSaveAndRead(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.SaveDives(ctx, user, "uploads/test/two.uddf", "two.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListDives(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	// The 14:00 dive is newer than the 10:00 one, so it comes first
	if len(list) != 2 || list[0].StartTime.Hour() != 14 || list[1].StartTime.Hour() != 10 || list[0].StartTime.Location() != time.UTC {
		t.Fatalf("got %+v", list)
	}
	if list[0].Samples != nil || list[0].Format != FormatUDDF || list[0].Filename != "two.uddf" {
		t.Errorf("list entry: %+v", list[0])
	}

	// One dive comes back with its samples, temperatures included
	one, err := s.GetDive(ctx, user, list[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Samples) != 3 || one.Samples[1].DepthM != 12.5 || one.MinTempC == nil || *one.MinTempC != 25 {
		t.Errorf("got %+v", one)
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

	if list, _ := s.ListDives(ctx, user); len(list) != 2 {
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
	list, _ := s.ListDives(ctx, owner)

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
	if list, err := s.ListDives(ctx, other); err != nil || list == nil || len(list) != 0 {
		t.Fatalf("got %v, %v", list, err)
	}
}

// Deleting one of a file's dives only hides it, and re-processing the file leaves it hidden.
// Restoring shows it again. Deleting the last one showing removes all of the file's rows.
// Another user's dive, an unknown ID or a bad ID is "not found"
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
	list, _ := s.ListDives(ctx, owner)
	first, second := list[0].ID, list[1].ID

	for _, tt := range []struct{ name, user, id string }{
		{"other user's dive", other, first},
		{"unknown ID", owner, "00000000-0000-0000-0000-000000000000"},
		{"not a UUID", owner, "nope"},
	} {
		if _, _, err := s.DeleteDive(ctx, tt.user, tt.id); !errors.Is(err, ErrDiveNotFound) {
			t.Errorf("%s: got %v, want ErrDiveNotFound", tt.name, err)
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
	if got, last, err := s.DeleteDive(ctx, owner, first); err != nil || got != key || last {
		t.Fatalf("got key %q last %t err %v, want the file's key and not last", got, last, err)
	}
	if _, err := s.GetDive(ctx, owner, first); !errors.Is(err, ErrDiveNotFound) {
		t.Fatalf("after delete: got %v, want ErrDiveNotFound", err)
	}
	if _, _, err := s.DeleteDive(ctx, owner, first); !errors.Is(err, ErrDiveNotFound) {
		t.Fatalf("deleting it again: got %v, want ErrDiveNotFound", err)
	}
	if n := countRows(); n != 2 {
		t.Fatalf("got %d rows, want 2 (one hidden)", n)
	}

	// Re-processing the file (saving its dives again) doesn't bring it back
	if err := s.SaveDives(ctx, owner, key, "del.uddf", FormatUDDF, dives); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDives(ctx, owner); len(l) != 1 {
		t.Fatalf("after re-processing: got %d dives, want 1", len(l))
	}

	// Restoring (uploading the file again) shows it again
	if err := s.RestoreDives(ctx, owner, key); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListDives(ctx, owner); len(l) != 2 {
		t.Fatalf("after restore: got %d dives, want 2", len(l))
	}

	// Delete one, then the last one showing: all of the file's rows go, samples too
	if _, last, err := s.DeleteDive(ctx, owner, first); err != nil || last {
		t.Fatalf("got last %t err %v, want not last", last, err)
	}
	if _, last, err := s.DeleteDive(ctx, owner, second); err != nil || !last {
		t.Fatalf("got last %t err %v, want last", last, err)
	}
	if n := countRows(); n != 0 {
		t.Fatalf("got %d rows left, want 0", n)
	}
	var samples int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM samples WHERE dive_id IN ($1, $2)`, first, second).Scan(&samples); err != nil || samples != 0 {
		t.Fatalf("got %d samples left (err %v), want 0", samples, err)
	}
}
