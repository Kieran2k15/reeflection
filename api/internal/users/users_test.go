package users

import (
	"context"
	"os"
	"testing"

	"github.com/Kieran2k15/rktube/internal/db"
)

// These tests need a real Postgres and are skipped unless TEST_DATABASE_URL is set:
//
//	TEST_DATABASE_URL=postgres:///rktube_test go test ./...
//
// They delete all users first, so never point this at a database you care about.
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

	// Start each test with empty tables. CASCADE also empties identities.
	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatal(err)
	}

	return NewStore(pool)
}

// First sign-in creates a user, the next sign-in finds the same one
func TestFindOrCreateSameLogin(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)

	first, err := s.FindOrCreate(ctx, "google", "g-111", "kieran@example.com", "Kieran")
	if err != nil {
		t.Fatal(err)
	}

	second, err := s.FindOrCreate(ctx, "google", "g-111", "kieran@example.com", "Kieran")
	if err != nil {
		t.Fatal(err)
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

	a, err := s.FindOrCreate(ctx, "google", "123", "a@example.com", "A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.FindOrCreate(ctx, "google", "456", "b@example.com", "B")
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.FindOrCreate(ctx, "github", "123", "c@example.com", "C")
	if err != nil {
		t.Fatal(err)
	}

	if a == b || a == c || b == c {
		t.Errorf("expected three different users, got %s %s %s", a, b, c)
	}
}
