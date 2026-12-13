package dive

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Dives entered by hand in Postgres: saved with no file, the typed location winning over the position's area,
// and the same dive twice is two dives
func TestPostgresCreateDive(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)

	latitude, longitude := 20.42, -86.92
	position := &Position{Latitude: &latitude, Longitude: &longitude}
	area := position.area()
	if area == nil {
		t.Fatal("test point: no area for it")
	}

	typed, notes, salt := "Palancar", "Turtle", "salt"
	dive := Dive{
		WaterType:       &salt,
		Format:          FormatManual,
		StartTimeLocal:  LocalTime{time.Date(2026, 12, 11, 11, 49, 0, 0, time.UTC)},
		DurationSeconds: 56 * 60,
		MaxDepthM:       24.7,
		Location:        &typed,
		DiveNotes:       &notes,
		Position:        position,
	}

	id, err := s.CreateDive(ctx, user, dive)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDive(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Format != FormatManual || got.DurationSeconds != 56*60 || got.MaxDepthM != 24.7 || got.StartTimeLocal.Hour() != 11 {
		t.Errorf("got %+v", got)
	}
	if derefString(got.WaterType) != salt {
		t.Errorf("water type: got %v, want salt", derefString(got.WaterType))
	}
	if derefString(got.Location) != typed || derefString(got.DiveNotes) != notes || positionText(got.Position) != "20.42, -86.92" {
		t.Errorf("got location %v, notes %v, position %s", derefString(got.Location), derefString(got.DiveNotes), positionText(got.Position))
	}

	// No typed location: the area around the position shows. The same dive again is a second dive, not a duplicate
	dive.Location = nil
	second, err := s.CreateDive(ctx, user, dive)
	if err != nil {
		t.Fatal(err)
	}
	if second == id {
		t.Fatal("got the same ID twice")
	}
	if got, _ = s.GetDive(ctx, user, second); derefString(got.Location) != *area {
		t.Errorf("location: got %v, want the position's %q", derefString(got.Location), *area)
	}

	list, err := s.ListDives(ctx, user, "")
	if err != nil || len(list) != 2 {
		t.Errorf("got %d dives, %v; want 2", len(list), err)
	}
}

// Dives entered by hand in Postgres have no file: they're left out of the files to re-process,
// and deleting one removes it straight away, alongside dives from a file deleted in the same request
func TestPostgresManualDiveDelete(t *testing.T) {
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
	list, _ := s.ListDives(ctx, user, "")

	manual, err := s.CreateDive(ctx, user, Dive{Format: FormatManual, StartTimeLocal: LocalTime{time.Date(2026, 12, 11, 11, 49, 0, 0, time.UTC)}, DurationSeconds: 60, MaxDepthM: 10})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.GetDiveFile(ctx, user, manual); !errors.Is(err, ErrNoFile) {
		t.Errorf("GetDiveFile: got %v, want ErrNoFile", err)
	}
	if files, err := s.ListFiles(ctx, user); err != nil || len(files) != 1 || files[0].Key != fileKey {
		t.Errorf("ListFiles: got %+v, %v; want only %s", files, err, fileKey)
	}

	// The manual dive and one of the file's two: both count, the file stays (its other dive still shows)
	deleted, emptied, err := s.DeleteDives(ctx, user, []string{manual, list[0].ID})
	if err != nil || deleted != 2 || len(emptied) != 0 {
		t.Fatalf("got %d deleted, emptied %v, %v; want 2 and no files", deleted, emptied, err)
	}

	var rows int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM dives WHERE id = $1`, manual).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("manual dive rows: got %d, %v; want it removed", rows, err)
	}

	// Only a manual dive: still deleted, and no file to remove
	second, _ := s.CreateDive(ctx, user, Dive{Format: FormatManual, StartTimeLocal: LocalTime{time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)}, DurationSeconds: 60, MaxDepthM: 10})
	if deleted, emptied, err := s.DeleteDives(ctx, user, []string{second}); err != nil || deleted != 1 || len(emptied) != 0 {
		t.Errorf("got %d deleted, emptied %v, %v; want 1 and no files", deleted, emptied, err)
	}
}
