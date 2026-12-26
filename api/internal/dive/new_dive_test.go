package dive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A dive entered by hand: the required values, then the checks on each
func TestDiveForNewDive(t *testing.T) {

	h := &Handler{}
	date, clock := testDate(2026, 12, 11), testClock(11, 49)
	duration, depth := 56*60, 24.7
	text := func(s string) *string { return &s }
	number := func(f float64) *float64 { return &f }

	// A valid dive, changed by each case
	valid := func() NewDive {
		return NewDive{DiveDate: &date, DiveTime: clock, DurationSeconds: &duration, MaxDepthM: &depth}
	}

	dive, err := h.diveForNewDive(NewDive{
		DiveDate: &date, DiveTime: clock, DurationSeconds: &duration, MaxDepthM: &depth, MinTempC: number(28), WaterType: text("fresh"),
		SiteName: text("  Koh  Bon "), Location: text(""), DiveNotes: text("Manta!\r\nTwo of them"),
		Position: &Position{Latitude: number(8.6533), Longitude: number(97.6452)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dive.Format != FormatManual || dive.DurationSeconds != duration || dive.MaxDepthM != depth || !testStart(dive).Equal(time.Date(2026, 12, 11, 11, 49, 0, 0, time.UTC)) {
		t.Errorf("got %+v", dive)
	}
	if derefString(dive.SiteName) != "Koh Bon" || dive.Location != nil || derefString(dive.DiveNotes) != "Manta!\nTwo of them" {
		t.Errorf("names: got %q, %v, %q; want cleaned, an empty location left out", derefString(dive.SiteName), dive.Location, derefString(dive.DiveNotes))
	}
	if derefString(dive.WaterType) != "fresh" {
		t.Errorf("water type: got %v, want fresh", derefString(dive.WaterType))
	}
	if dive.Position == nil || *dive.Position.Latitude != 8.6533 {
		t.Errorf("position: got %v", dive.Position)
	}

	// An empty position is no position
	empty := valid()
	empty.Position = &Position{}
	if dive, err := h.diveForNewDive(empty); err != nil || dive.Position != nil {
		t.Errorf("empty position: got %v, %v", dive.Position, err)
	}

	// No time logged is fine
	noTime := valid()
	noTime.DiveTime = nil
	if dive, err := h.diveForNewDive(noTime); err != nil || dive.DiveTime != nil {
		t.Errorf("no time: got %v, %v", dive.DiveTime, err)
	}

	future := LocalDate{time.Now().UTC().AddDate(0, 0, 2).Truncate(24 * time.Hour)}
	typo := testDate(201, 12, 11)
	tooLong := maxNewDiveSeconds + 1
	zero := 0

	bad := map[string]func(*NewDive){
		"no date":         func(d *NewDive) { d.DiveDate = nil },
		"no duration":     func(d *NewDive) { d.DurationSeconds = nil },
		"no depth":        func(d *NewDive) { d.MaxDepthM = nil },
		"in the future":   func(d *NewDive) { d.DiveDate = &future },
		"before 1940":     func(d *NewDive) { d.DiveDate = &typo },
		"zero duration":   func(d *NewDive) { d.DurationSeconds = &zero },
		"over a day":      func(d *NewDive) { d.DurationSeconds = &tooLong },
		"zero depth":      func(d *NewDive) { d.MaxDepthM = number(0) },
		"too deep":        func(d *NewDive) { d.MaxDepthM = number(351) },
		"too cold":        func(d *NewDive) { d.MinTempC = number(-6) },
		"too hot":         func(d *NewDive) { d.MinTempC = number(46) },
		"unknown water":   func(d *NewDive) { d.WaterType = text("brackish") },
		"long site name":  func(d *NewDive) { d.SiteName = text(strings.Repeat("a", maxDiveNameLength+1)) },
		"long notes":      func(d *NewDive) { d.DiveNotes = text(strings.Repeat("a", maxDiveNotesLength+1)) },
		"half a position": func(d *NewDive) { d.Position = &Position{Latitude: number(8.6)} },
		"off the map":     func(d *NewDive) { d.Position = &Position{Latitude: number(91), Longitude: number(0)} },
	}
	for name, change := range bad {
		newDive := valid()
		change(&newDive)
		if _, err := h.diveForNewDive(newDive); err == nil {
			t.Errorf("%s: got no error", name)
		}
	}
}

// Sends POST /dive/dives/create with a JSON body. Returns the response
func testCreateDive(r http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/dive/dives/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// A dive entered by hand is saved, and its ID comes back, but can't be reflected on. Bad or unknown values are refused
func TestCreateDive(t *testing.T) {

	store, r := testServer(true)

	w := testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7,"location":"Phang Nga, Thailand"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("got %s, %v; want the new dive's ID", w.Body.String(), err)
	}

	dive, err := store.GetDive(t.Context(), testUser.RktubeID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dive.Format != FormatManual || dive.MaxDepthM != 24.7 || derefString(dive.Location) != "Phang Nga, Thailand" {
		t.Errorf("got %+v", dive)
	}

	// No reflection: there's no profile to reflect on
	if w := testReflectionRequest(r, http.MethodPost, created.ID); w.Code != http.StatusBadRequest {
		t.Errorf("reflection: got %d, want 400", w.Code)
	}

	for name, body := range map[string]string{
		"not JSON":      `nope`,
		"unknown field": `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7,"samples":[]}`,
		"no depth":      `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360}`,
		"bad date":      `{"dive_date":"yesterday","duration_seconds":3360,"max_depth_m":24.7}`,
		"bad time":      `{"dive_date":"2026-12-11","dive_time":"11:49","duration_seconds":3360,"max_depth_m":24.7}`,
	} {
		if w := testCreateDive(r, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, w.Code)
		}
	}
}

// A dive entered by hand: re-processing it says there's no file, "re-process all" leaves it out,
// and deleting it removes it straight away without touching any file
func TestManualDiveDeleteAndReprocess(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	w := testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7}`)
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("create: got %d %s", w.Code, w.Body.String())
	}

	if code, _ := testReprocessDive(t, r, created.ID); code != http.StatusBadRequest {
		t.Errorf("re-process one: got %d, want 400", code)
	}

	// Only the uploaded file is read again
	if code, result := testReprocess(t, r); code != http.StatusOK || result.Files != 1 || result.Failed != 0 {
		t.Errorf("re-process all: got %d, %+v; want the one uploaded file", code, result)
	}

	if code := testDelete(r, "/dive/dives/"+created.ID); code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", code)
	}
	for _, fd := range store.dives {
		if fd.ID == created.ID {
			t.Error("the dive entered by hand is still saved")
		}
	}
	if len(store.saved) != 1 || len(store.dives) != 2 {
		t.Errorf("got %d files and %d dives; want the upload's file and both its dives left alone", len(store.saved), len(store.dives))
	}
}
