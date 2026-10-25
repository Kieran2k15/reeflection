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
