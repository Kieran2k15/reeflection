package dive

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// A dive entered by hand gets its basics changed all at once: checked like a new dive's, the temperature and water
// cleared when left out. Not a dive computer's (its file's), and not several dives at once
func TestUpdateDiveBasics(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	w := testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7,"min_temp_c":28,"water_type":"salt"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: got %d", w.Code)
	}
	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	var manual, uploaded string
	for _, dive := range list {
		if dive.Format == FormatManual {
			manual = dive.ID
		} else {
			uploaded = dive.ID
		}
	}

	path := "/dive/dives/" + manual
	if code := testPatch(r, path, `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18.2}}`); code != http.StatusNoContent {
		t.Fatalf("change basics: got %d, want 204", code)
	}

	var dive Dive
	testGet(t, r, path, &dive)
	if !testStart(dive).Equal(time.Date(2026, 12, 10, 9, 5, 0, 0, time.UTC)) || dive.DurationSeconds != 2400 || dive.MaxDepthM != 18.2 ||
		dive.MinTempC != nil || dive.WaterType != nil {
		t.Errorf("after changing: got %+v", dive)
	}

	for name, body := range map[string]string{
		"no depth":  `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400}}`,
		"too deep":  `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":500}}`,
		"brackish":  `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18,"water_type":"brackish"}}`,
		"in future": `{"basics": {"dive_date":"2099-01-01","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18}}`,
	} {
		if code := testPatch(r, path, body); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, code)
		}
	}

	// A dive computer's basics are its file's
	if code := testPatch(r, "/dive/dives/"+uploaded, `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18}}`); code != http.StatusBadRequest {
		t.Errorf("uploaded dive: got %d, want 400", code)
	}
	if code := testPatch(r, "/dive/dives/nope", `{"basics": {"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18}}`); code != http.StatusNotFound {
		t.Errorf("unknown dive: got %d, want 404", code)
	}

	// No time logged
	if code := testPatch(r, path, `{"basics": {"dive_date":"2026-12-10","duration_seconds":2400,"max_depth_m":18.2}}`); code != http.StatusNoContent {
		t.Fatalf("no time: got %d, want 204", code)
	}
	testGet(t, r, path, &dive)
	if dive.DiveTime != nil {
		t.Errorf("no time: got %v", *dive.DiveTime)
	}
	if code := testPatch(r, path, `{"basics": {"dive_date":"2026-12-10","dive_time":"25:00:00","duration_seconds":2400,"max_depth_m":18.2}}`); code != http.StatusBadRequest {
		t.Errorf("bad time: got %d, want 400", code)
	}

	ids := `"ids":["` + manual + `"]`
	if code, _ := testBatchUpdate(t, r, `{`+ids+`,"changes":{"basics":{"dive_date":"2026-12-10","dive_time":"09:05:00","duration_seconds":2400,"max_depth_m":18}}}`); code != http.StatusBadRequest {
		t.Errorf("batch: got %d, want 400", code)
	}
}

// Changing a scanned dive's basics in Postgres: every value saved, the ones left out cleared, the rest left alone
func TestPostgresUpdateDiveBasics(t *testing.T) {
	ctx := context.Background()
	s := testPostgres(t)
	user := testPostgresUser(t, s)
	temp, salt, boat := 28.0, "salt", "Spectre"

	dive := Dive{Format: FormatManual, DiveDate: testDate(2019, 10, 27), DiveTime: testClock(10, 0), DurationSeconds: 1340,
		MaxDepthM: 9.3, MinTempC: &temp, WaterType: &salt, DiveDetails: DiveDetails{Boat: &boat}}
	id, err := s.CreateDive(ctx, user, dive, &LogbookScan{Key: "uploads/" + user + "/logbook/page.jpg", Index: 0})
	if err != nil {
		t.Fatal(err)
	}

	date, seconds, depth := testDate(2019, 10, 28), 1800, 15.5
	if err := s.UpdateDive(ctx, user, id, DiveChanges{Basics: &DiveBasics{DiveDate: &date, DurationSeconds: &seconds, MaxDepthM: &depth}}); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetDive(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	if !got.DiveDate.Equal(date.Time) || got.DiveTime != nil || got.DurationSeconds != 1800 || got.MaxDepthM != 15.5 || got.MinTempC != nil || got.WaterType != nil {
		t.Errorf("got %v %v, %d s, %v m, %v °C, %v", got.DiveDate, got.DiveTime, got.DurationSeconds, got.MaxDepthM, got.MinTempC, got.WaterType)
	}
	if derefString(got.Boat) != "Spectre" || got.Format != FormatLogbook {
		t.Errorf("the rest changed: boat %v, format %s", got.Boat, got.Format)
	}
}
