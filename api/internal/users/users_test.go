package users

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Kieran2k15/reeflection/internal/db"
)

// These tests need a real Postgres and are skipped unless TEST_DATABASE_URL is set:
//
//	TEST_DATABASE_URL=postgres:///rktube_test go test ./...
//
// Each test uses login IDs unique to the run, so tests never see each other's users.
// Never point this at a database you care about, test users are left behind.
func testStore(t *testing.T) *Store {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	return NewStore(pool)
}

// A login ID nobody has used before, e.g. "g-111-1792820000123456789"
func uniqueID(id string) string {
	return fmt.Sprintf("%s-%d", id, time.Now().UnixNano())
}

// First sign-in creates a user, the next sign-in finds the same one
func TestFindOrCreateSameLogin(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)

	googleID := uniqueID("g-111")

	first, created, err := s.FindOrCreate(ctx, "google", googleID, "kieran@example.com", "Kieran")
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("first sign-in: created is false, want true")
	}

	second, created, err := s.FindOrCreate(ctx, "google", googleID, "kieran@example.com", "Kieran")
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Error("second sign-in: created is true, want false")
	}

	if first != second {
		t.Errorf("same login gave two users: %s and %s", first, second)
	}

	// The new user row has the email and name
	var email, name string
	err = s.pool.QueryRow(ctx, "SELECT email, name FROM users WHERE id = $1", first).Scan(&email, &name)
	if err != nil {
		t.Fatal(err)
	}
	if email != "kieran@example.com" || name != "Kieran" {
		t.Errorf("got email %q name %q", email, name)
	}
}

// Different people get different users, even if a provider ID matches another provider's
func TestFindOrCreateDifferentLogins(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)

	// Same ID number at two providers: still two different logins
	id123, id456 := uniqueID("123"), uniqueID("456")

	a, _, err := s.FindOrCreate(ctx, "google", id123, "a@example.com", "A")
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := s.FindOrCreate(ctx, "google", id456, "b@example.com", "B")
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := s.FindOrCreate(ctx, "github", id123, "c@example.com", "C")
	if err != nil {
		t.Fatal(err)
	}

	if a == b || a == c || b == c {
		t.Errorf("expected three different users, got %s %s %s", a, b, c)
	}
}

// GetUser finds a user by ID. Unknown IDs and IDs that aren't UUIDs are "not found", not errors
func TestGetUser(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)

	id, _, err := s.FindOrCreate(ctx, "google", uniqueID("g-333"), "get@example.com", "Getter")
	if err != nil {
		t.Fatal(err)
	}

	email, name, found, err := s.GetUser(ctx, id)
	if err != nil || !found || email != "get@example.com" || name != "Getter" {
		t.Errorf("got %q %q found=%v err=%v", email, name, found, err)
	}

	for _, missing := range []string{"00000000-0000-0000-0000-000000000000", "not-a-uuid"} {
		if _, _, found, err := s.GetUser(ctx, missing); found || err != nil {
			t.Errorf("%s: got found=%v err=%v, want not found", missing, found, err)
		}
	}
}
