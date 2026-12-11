package db

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

// The built-in pictures in schema.sql are the drawings in the web app's scenes folder (named by ID),
// so every picture can be drawn and every drawing can be picked
func TestBuiltInPicturesMatchDrawings(t *testing.T) {

	// The IDs in the INSERT INTO pictures (id) VALUES list
	list := regexp.MustCompile(`(?s)INSERT INTO pictures \(id\) VALUES(.*?)ON CONFLICT`).FindStringSubmatch(schema)
	if list == nil {
		t.Fatal("no INSERT INTO pictures (id) VALUES ... in schema.sql")
	}
	var ids []string
	for _, quoted := range regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(list[1], -1) {
		ids = append(ids, quoted[1])
	}

	files, err := filepath.Glob("../../../web/dive/src/assets/trip-covers/scenes/*.svg")
	if err != nil || len(files) == 0 {
		t.Fatalf("no drawings found: %v", err)
	}
	var drawings []string
	for _, file := range files {
		drawings = append(drawings, strings.TrimSuffix(filepath.Base(file), ".svg"))
	}

	slices.Sort(ids)
	slices.Sort(drawings)
	if !slices.Equal(ids, drawings) {
		t.Errorf("schema.sql has %v\nthe scenes folder has %v", ids, drawings)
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
