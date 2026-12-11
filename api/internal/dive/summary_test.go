package dive

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// Same rules as PostgresStore.GetSummary (the SQL is tested in postgres_test.go)
func (f *fakeStore) GetSummary(ctx context.Context, userID string) (DiveSummary, error) {

	var summary DiveSummary
	yearStart := time.Now().AddDate(-1, 0, 0) // 12 months ago, like PostgresStore.GetSummary
	countries, regions := map[string]bool{}, map[string]bool{}
	trips := map[string]bool{}
	depthSum := 0.0
	months := lastTwelveMonths(time.Now())
	byMonth := map[string]int{}

	for _, fd := range f.dives {

		if fd.userID != userID || fd.deleted || fd.ExcludeFromStats {
			continue
		}

		summary.TotalDives++
		summary.TotalSeconds += fd.DurationSeconds
		depthSum += fd.MaxDepthM
		byMonth[fd.StartTimeLocal.Format("2006-01")]++
		if fd.DurationSeconds > countedDiveSeconds {
			summary.TotalCountedDives++
		}
		if !fd.StartTimeLocal.Before(yearStart) {
			summary.TotalYearDives++
		}
		if fd.MaxDepthM >= deepDiveM {
			summary.DeepDivesCount++
		}
		if fd.WaterType != nil && *fd.WaterType == "salt" {
			summary.SaltWaterDives++
		}
		if fd.WaterType != nil && *fd.WaterType == "fresh" {
			summary.FreshWaterDives++
		}
		if fd.WaterType != nil && *fd.WaterType == "en13319" {
			summary.EN13319WaterDives++
		}
		if fd.SurfaceIntervalSeconds != nil && *fd.SurfaceIntervalSeconds > 0 && (summary.ShortestSurfaceInterval == nil || float64(*fd.SurfaceIntervalSeconds) < summary.ShortestSurfaceInterval.Value) {
			summary.ShortestSurfaceInterval = &DiveRecord{DiveID: fd.ID, Value: float64(*fd.SurfaceIntervalSeconds)}
		}
		if fd.SurfaceIntervalSeconds != nil && *fd.SurfaceIntervalSeconds > 0 && (summary.LongestSurfaceInterval == nil || float64(*fd.SurfaceIntervalSeconds) > summary.LongestSurfaceInterval.Value) {
			summary.LongestSurfaceInterval = &DiveRecord{DiveID: fd.ID, Value: float64(*fd.SurfaceIntervalSeconds)}
		}

		if summary.Deepest == nil || fd.MaxDepthM > summary.Deepest.Value {
			summary.Deepest = &DiveRecord{DiveID: fd.ID, Value: fd.MaxDepthM}
		}
		if summary.Longest == nil || float64(fd.DurationSeconds) > summary.Longest.Value {
			summary.Longest = &DiveRecord{DiveID: fd.ID, Value: float64(fd.DurationSeconds)}
		}
		if fd.MinTempC != nil && (summary.Coldest == nil || *fd.MinTempC < summary.Coldest.Value) {
			summary.Coldest = &DiveRecord{DiveID: fd.ID, Value: *fd.MinTempC}
		}
		if fd.MinTempC != nil && (summary.Warmest == nil || *fd.MinTempC > summary.Warmest.Value) {
			summary.Warmest = &DiveRecord{DiveID: fd.ID, Value: *fd.MinTempC}
		}

		// Safety, from the highlights
		clean, stopNeeded, missedStop, shortStop, fastAscent, deco := true, false, false, false, false, false
		for _, h := range fd.Highlights {
			bad := h.Level == LevelWarn || h.Level == LevelCritical
			clean = clean && !bad
			stopNeeded = stopNeeded || h.Kind == HighlightSafetyStop
			missedStop = missedStop || (h.Kind == HighlightSafetyStop && bad)
			shortStop = shortStop || (h.Kind == HighlightSafetyStop && h.Level == LevelMinor)
			fastAscent = fastAscent || (h.Kind == HighlightAscent && bad)
			deco = deco || h.Kind == HighlightDeco
		}
		if clean {
			summary.CleanDives++
		}
		if stopNeeded {
			summary.StopNeededDives++
		}
		if missedStop {
			summary.MissedStopDives++
		}
		if shortStop {
			summary.ShortStopDives++
		}
		if fastAscent {
			summary.FastAscentDives++
		}
		if deco {
			summary.TotalDecoDives++
		}

		// Trips with a counted dive
		if fd.TripID != nil {
			trips[*fd.TripID] = true
		}

		// Places: the country after the last comma, or the whole text
		if fd.Location != nil {
			location := strings.ToLower(strings.TrimSpace(*fd.Location))
			countries[strings.TrimSpace(location[strings.LastIndex(location, ",")+1:])] = true
			if strings.Contains(location, ",") {
				regions[location] = true
			}
		}
	}

	summary.Countries, summary.Regions = len(countries), len(regions)
	summary.Trips = len(trips)

	for _, month := range months {
		summary.DivesByMonth = append(summary.DivesByMonth, MonthCount{Month: month, DiveCount: byMonth[month]})
	}

	// Averages, like avg() in SQL (0 with no dives)
	if summary.TotalDives > 0 {
		summary.AverageMaxDepth = depthSum / float64(summary.TotalDives)
		summary.AverageDuration = float64(summary.TotalSeconds) / float64(summary.TotalDives)
	}

	return summary, nil
}

// The summary covers the user's dives, and is empty (no records) before there are any
func TestGetSummary(t *testing.T) {
	_, r := testServer(true)

	var empty DiveSummary
	if code := testGet(t, r, "/dive/summary", &empty); code != http.StatusOK {
		t.Fatalf("no dives: got %d, want 200", code)
	}
	if empty.TotalDives != 0 || empty.AverageMaxDepth != 0 || empty.AverageDuration != 0 ||
		empty.Deepest != nil || empty.Longest != nil || empty.Coldest != nil || empty.Warmest != nil {
		t.Errorf("no dives: got %+v", empty)
	}

	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var summary DiveSummary
	if code := testGet(t, r, "/dive/summary", &summary); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
	if summary.TotalDives != 2 || summary.Deepest == nil || summary.Deepest.Value != 12.5 {
		t.Errorf("got %+v, want 2 dives with the deepest at 12.5 m", summary)
	}

	// (12.5 + 5) / 2 m and (125 + 90) / 2 s
	if summary.AverageMaxDepth != 8.75 || summary.AverageDuration != 107.5 {
		t.Errorf("averages: got %v m, %v s; want 8.75, 107.5", summary.AverageMaxDepth, summary.AverageDuration)
	}
}

// Sends a PATCH request with a JSON body, returns the status code
func testPatch(r *gin.Engine, path, body string) int {
	req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

// A dive excluded from stats still shows, with the flag set, but leaves the summary until it's included again
func TestExcludeFromStats(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	path := "/dive/dives/" + list[0].ID

	if code := testPatch(r, path, `{"exclude_from_stats":true}`); code != http.StatusNoContent {
		t.Fatalf("exclude: got %d, want 204", code)
	}

	var summary DiveSummary
	testGet(t, r, "/dive/summary", &summary)
	if summary.TotalDives != 1 {
		t.Errorf("summary after exclude: got %d dives, want 1", summary.TotalDives)
	}

	var d Dive
	if code := testGet(t, r, path, &d); code != http.StatusOK || !d.ExcludeFromStats {
		t.Errorf("get after exclude: got %d with exclude_from_stats %v, want 200 and true", code, d.ExcludeFromStats)
	}

	if code := testPatch(r, path, `{"exclude_from_stats":false}`); code != http.StatusNoContent {
		t.Fatalf("include: got %d, want 204", code)
	}
	testGet(t, r, "/dive/summary", &summary)
	if summary.TotalDives != 2 {
		t.Errorf("summary after including again: got %d dives, want 2", summary.TotalDives)
	}

	// A body without the setting, and a dive that isn't there
	if code := testPatch(r, path, `{}`); code != http.StatusBadRequest {
		t.Errorf("empty body: got %d, want 400", code)
	}
	if code := testPatch(r, "/dive/dives/not-a-dive", `{"exclude_from_stats":true}`); code != http.StatusNotFound {
		t.Errorf("unknown dive: got %d, want 404", code)
	}
}

// Site names over HTTP: trimmed, read back, too long refused
func TestUpdateDiveNames(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	path := "/dive/dives/" + list[0].ID

	if code := testPatch(r, path, `{"site_name": "  Palancar Reef ", "location": "Cozumel, Mexico"}`); code != http.StatusNoContent {
		t.Fatalf("set names: got %d, want 204", code)
	}

	var d Dive
	testGet(t, r, path, &d)
	if derefString(d.SiteName) != "Palancar Reef" || derefString(d.Location) != "Cozumel, Mexico" {
		t.Errorf("got %v, %v; want Palancar Reef, Cozumel, Mexico", derefString(d.SiteName), derefString(d.Location))
	}

	// A NUL and a newline are cleaned up rather than reaching the database (Postgres refuses NUL)
	if code := testPatch(r, path, `{"site_name": "Palancar\u0000Reef\nNorth"}`); code != http.StatusNoContent {
		t.Fatalf("control characters: got %d, want 204", code)
	}
	testGet(t, r, path, &d)
	if derefString(d.SiteName) != "Palancar Reef North" {
		t.Errorf("control characters: got %v, want Palancar Reef North", derefString(d.SiteName))
	}

	// A body over the limit is refused before it's read in full
	huge := strings.Repeat(" ", maxUpdateBytes) + `{"site_name": "Big Reef"}`
	if code := testPatch(r, path, huge); code != http.StatusBadRequest {
		t.Errorf("huge body: got %d, want 400", code)
	}

	long := strings.Repeat("a", maxDiveNameLength+1)
	if code := testPatch(r, path, `{"site_name": "`+long+`"}`); code != http.StatusBadRequest {
		t.Errorf("too long: got %d, want 400", code)
	}

	// A key that isn't a field is refused, even next to a good one, and nothing changes
	if code := testPatch(r, path, `{"sitename": "Typo Reef", "location": "Elsewhere"}`); code != http.StatusBadRequest {
		t.Errorf("unknown key: got %d, want 400", code)
	}
	testGet(t, r, path, &d)
	if derefString(d.Location) != "Cozumel, Mexico" {
		t.Errorf("after an unknown key: location %v, want it unchanged", derefString(d.Location))
	}
}

// Notes over HTTP: cleaned but keep their line breaks, too long refused, empty clears them
func TestUpdateDiveNotes(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	path := "/dive/dives/" + list[0].ID

	if code := testPatch(r, path, `{"dive_notes": " Turtle\r\nMask\u0000fogged "}`); code != http.StatusNoContent {
		t.Fatalf("set notes: got %d, want 204", code)
	}

	var d Dive
	testGet(t, r, path, &d)
	if got := derefString(d.DiveNotes); got != "Turtle\nMask fogged" {
		t.Errorf("notes: got %q, want %q", got, "Turtle\nMask fogged")
	}

	// Counted in characters, not bytes: the limit in turtles is fine, one more isn't
	turtles := strings.Repeat("🐢", maxDiveNotesLength)
	if code := testPatch(r, path, `{"dive_notes": "`+turtles+`"}`); code != http.StatusNoContent {
		t.Errorf("at the limit: got %d, want 204", code)
	}
	if code := testPatch(r, path, `{"dive_notes": "`+turtles+`🐢"}`); code != http.StatusBadRequest {
		t.Errorf("too long: got %d, want 400", code)
	}

	if code := testPatch(r, path, `{"dive_notes": ""}`); code != http.StatusNoContent {
		t.Fatalf("clear notes: got %d, want 204", code)
	}
	testGet(t, r, path, &d)
	if d.DiveNotes != nil {
		t.Errorf("cleared: got %q, want none", *d.DiveNotes)
	}
}

// Twelve months ending with this one, oldest first, across a year boundary and from the end of a month
func TestLastTwelveMonths(t *testing.T) {
	for _, c := range []struct {
		now         time.Time
		first, last string
	}{
		{time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC), "2026-01", "2026-12"},
		{time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC), "2025-04", "2026-03"},
		{time.Date(2026, 1, 31, 23, 0, 0, 0, time.UTC), "2025-02", "2026-01"},
	} {
		months := lastTwelveMonths(c.now)
		if len(months) != 12 || months[0] != c.first || months[11] != c.last {
			t.Errorf("%s: got %v, want %s to %s", c.now.Format("2006-01-02"), months, c.first, c.last)
		}
		for i := 1; i < len(months); i++ {
			if months[i] <= months[i-1] {
				t.Errorf("%s: months out of order: %v", c.now.Format("2006-01-02"), months)
				break
			}
		}
	}
}
