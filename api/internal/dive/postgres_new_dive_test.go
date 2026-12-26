package dive

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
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
		DiveDate:        testDate(2026, 12, 11),
		DiveTime:        testClock(11, 49),
		DurationSeconds: 56 * 60,
		MaxDepthM:       24.7,
		Location:        &typed,
		DiveNotes:       &notes,
		Position:        position,
	}

	id, err := s.CreateDive(ctx, user, dive, nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDive(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Format != FormatManual || got.DurationSeconds != 56*60 || got.MaxDepthM != 24.7 || testStart(got).Hour() != 11 {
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
	second, err := s.CreateDive(ctx, user, dive, nil)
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

	manual, err := s.CreateDive(ctx, user, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 11), DiveTime: testClock(11, 49), DurationSeconds: 60, MaxDepthM: 10}, nil)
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
	second, _ := s.CreateDive(ctx, user, Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 12), DiveTime: testClock(9, 0), DurationSeconds: 60, MaxDepthM: 10}, nil)
	if deleted, emptied, err := s.DeleteDives(ctx, user, []string{second}); err != nil || deleted != 1 || len(emptied) != 0 {
		t.Errorf("got %d deleted, emptied %v, %v; want 1 and no files", deleted, emptied, err)
	}
}

// Dives read from a logbook page in Postgres: the photo is their file, each dive on the page is saved once,
// and they're left out of re-processing
func TestPostgresScannedDive(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	photo := &LogbookScan{Key: "uploads/" + user + "/logbook/page.jpg", Index: 0}
	dive := Dive{Format: FormatManual, DiveDate: testDate(2026, 12, 11), DiveTime: testClock(11, 49), DurationSeconds: 60, MaxDepthM: 10}

	id, err := s.CreateDive(ctx, user, dive, photo)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetDive(ctx, user, id); err != nil || got.Format != FormatLogbook {
		t.Errorf("got %+v, %v; want a logbook dive", got, err)
	}

	// Saved without a time, and read back
	noTime := dive
	noTime.DiveTime = nil
	if id, err := s.CreateDive(ctx, user, noTime, &LogbookScan{Key: "uploads/" + user + "/logbook/other-page.jpg", Index: 0}); err != nil {
		t.Fatal(err)
	} else if got, err := s.GetDive(ctx, user, id); err != nil || got.DiveTime != nil {
		t.Errorf("no time: got %v, %v; want none", got.DiveTime, err)
	}

	// The same dive from the page again: already saved. The next one on the page is fine
	if _, err := s.CreateDive(ctx, user, dive, photo); !errors.Is(err, ErrDiveExists) {
		t.Errorf("same dive again: got %v, want ErrDiveExists", err)
	}
	second, err := s.CreateDive(ctx, user, dive, &LogbookScan{Key: photo.Key, Index: 1})
	if err != nil {
		t.Fatalf("second dive on the page: %v", err)
	}

	// Deleted while the page's other dive shows, it's kept hidden. Saved from the page again, it comes back with the new values
	if _, _, err := s.DeleteDives(ctx, user, []string{second}); err != nil {
		t.Fatal(err)
	}
	dive.MaxDepthM = 12
	if again, err := s.CreateDive(ctx, user, dive, &LogbookScan{Key: photo.Key, Index: 1}); err != nil || again != second {
		t.Errorf("deleted dive saved again: got %q, %v; want %q back", again, err, second)
	}
	if got, err := s.GetDive(ctx, user, second); err != nil || got.MaxDepthM != 12 {
		t.Errorf("got %+v, %v; want it showing with the new depth", got, err)
	}

	// The page's dives saved from the photo, by place on the page
	if saved, err := s.SavedFromLogbookScan(ctx, user, photo.Key); err != nil || len(saved) != 2 || saved[0] != id || saved[1] != second {
		t.Errorf("SavedFromLogbookScan: got %v, %v; want both", saved, err)
	}
	if saved, err := s.SavedFromLogbookScan(ctx, testPostgresUser(t, s), photo.Key); err != nil || len(saved) != 0 {
		t.Errorf("another user: got %v, %v; want none", saved, err)
	}

	// Its photo, for its page. A typed-in dive has none, and another user can't see it
	if key, err := s.GetLogbookScan(ctx, user, id); err != nil || key != photo.Key {
		t.Errorf("GetLogbookScan: got %q, %v; want %q", key, err, photo.Key)
	}
	typed, err := s.CreateDive(ctx, user, dive, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetLogbookScan(ctx, user, typed); !errors.Is(err, ErrNoFile) {
		t.Errorf("typed-in dive: got %v, want ErrNoFile", err)
	}
	if _, err := s.GetLogbookScan(ctx, testPostgresUser(t, s), id); !errors.Is(err, ErrDiveNotFound) {
		t.Errorf("another user: got %v, want ErrDiveNotFound", err)
	}

	// The photo isn't read again
	if _, err := s.GetDiveFile(ctx, user, id); !errors.Is(err, ErrNoFile) {
		t.Errorf("GetDiveFile: got %v, want ErrNoFile", err)
	}
	if files, err := s.ListFiles(ctx, user); err != nil || len(files) != 0 {
		t.Errorf("ListFiles: got %+v, %v; want none", files, err)
	}
}

// A dive's details are saved and read back, every one of them (a column out of order would show here)
func TestPostgresDiveDetails(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	text := func(value string) *string { return &value }
	number := func(value float64) *float64 { return &value }
	yes, no := true, false

	details := DiveDetails{
		Computer: text("Zoop Nova"), Boat: text("Spectre"), DiveCenter: text("Truth Aquatics"), Entry: text("boat"),
		Weather: text("sunny"), BodyOfWater: text("ocean"), AirTempC: number(22.8), SurfaceTempC: number(20.5),
		Visibility: text("high"), VisibilityM: number(24.4), Waves: text("small"), Current: text("light"), Surge: text("medium"),
		Suit: text("dry_suit"), Hood: &yes, Gloves: &yes, Boots: &no, Vest: &yes, WeightKg: number(17.2), Weighting: text("too_heavy"),
		CylinderMaterial: text("aluminium"), CylinderSize: number(80), CylinderSizeUnit: text("cuft"), Gas: text("nitrox"),
		OxygenPercent: number(32), HeliumPercent: number(0), StartPressureBar: number(227.5), EndPressureBar: number(69),
		DiveTypes: []string{"wreck", "night"},
	}
	dive := Dive{Format: FormatManual, DiveDate: testDate(2019, 10, 27), DiveTime: testClock(10, 0), DurationSeconds: 1340,
		MaxDepthM: 9.3, DiveDetails: details}

	id, err := s.CreateDive(ctx, user, dive, nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDive(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}

	// Compared as JSON: every field, by name
	want, _ := json.Marshal(details)
	have, _ := json.Marshal(got.DiveDetails)
	if string(want) != string(have) {
		t.Errorf("got  %s\nwant %s", have, want)
	}

	// The list has them too
	list, err := s.ListDives(ctx, user, "")
	if err != nil || len(list) != 1 || derefString(list[0].Boat) != "Spectre" {
		t.Errorf("list: got %+v, %v", list, err)
	}
}

// Changing the details: every one sent is saved, every one left out cleared, and other changes leave them alone
func TestPostgresUpdateDiveDetails(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	text := func(value string) *string { return &value }
	number := func(value float64) *float64 { return &value }
	yes := true

	dive := Dive{Format: FormatLogbook, DiveDate: testDate(2019, 10, 27), DiveTime: testClock(10, 0), DurationSeconds: 1340,
		MaxDepthM: 9.3, DiveDetails: DiveDetails{Boat: text("Spectre"), Suit: text("7mm")}}
	id, err := s.CreateDive(ctx, user, dive, nil)
	if err != nil {
		t.Fatal(err)
	}

	details := DiveDetails{Computer: text("Zoop Nova"), Current: text("strong"), Hood: &yes, CylinderSize: number(80),
		CylinderSizeUnit: text("cuft"), Gas: text("trimix"), OxygenPercent: number(21), HeliumPercent: number(35), DiveTypes: []string{"drift"}}
	if err := s.UpdateDive(ctx, user, id, DiveChanges{Details: &details}); err != nil {
		t.Fatal(err)
	}

	// Another change keeps them
	if err := s.UpdateDive(ctx, user, id, DiveChanges{SiteName: text("Pedro Point")}); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDive(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}

	// Compared as JSON: the boat and suit are gone, the rest as sent
	want, _ := json.Marshal(details)
	have, _ := json.Marshal(got.DiveDetails)
	if string(want) != string(have) {
		t.Errorf("got  %s\nwant %s", have, want)
	}
	if derefString(got.SiteName) != "Pedro Point" {
		t.Errorf("site name: got %v", got.SiteName)
	}
}
