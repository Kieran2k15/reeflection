package db

import (
	"context"
	"os"
	"strings"
	"testing"
)

// Tests that need a real Postgres are skipped unless TEST_DATABASE_URL is set:
//
//	TEST_DATABASE_URL=postgres:///rktube_test go test ./...
func testURL(t *testing.T) string {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	return url
}

// schema.sql is built into the binary (fails if the //go:embed line goes missing)
func TestSchemaEmbedded(t *testing.T) {
	if !strings.Contains(schema, "CREATE TABLE IF NOT EXISTS users") {
		t.Fatal("schema is empty or missing the users table, check the //go:embed line in db.go")
	}
}

// Open creates both tables, and opening again (like a server restart) still works
func TestOpenCreatesTables(t *testing.T) {
	ctx := context.Background()
	url := testURL(t)

	for i := 1; i <= 2; i++ {
		pool, err := Open(ctx, url)
		if err != nil {
			t.Fatalf("open #%d: %v", i, err)
		}
		pool.Close()
	}

	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// to_regclass returns NULL if the table doesn't exist
	for _, table := range []string{"users", "identities"} {
		var exists bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("table %s was not created", table)
		}
	}
}

// A database that can't be reached is an error from Open, not later
func TestOpenUnreachable(t *testing.T) {
	_, err := Open(context.Background(), "postgres://nobody@127.0.0.1:1/none?connect_timeout=2")
	if err == nil {
		t.Fatal("expected an error for an unreachable database")
	}
}

// schema.sql creates the demo account (auth/demo.go has the same ID)
func TestOpenCreatesDemoAccount(t *testing.T) {
	ctx := context.Background()

	pool, err := Open(ctx, testURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var name string
	err = pool.QueryRow(ctx, "SELECT name FROM users WHERE id = '00000000-0000-0000-5afe-00000000dec0'").Scan(&name)
	if err != nil || name != "Barry Cuda" {
		t.Fatalf("got %q, %v, want the demo account Barry Cuda", name, err)
	}
}
