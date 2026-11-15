package dive

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// Same rules as PostgresStore.GetSummary (the SQL is tested in postgres_test.go)
func (f *fakeStore) GetSummary(ctx context.Context, userID string) (DiveSummary, error) {

	var summary DiveSummary
	yearStart := time.Now().AddDate(-1, 0, 0) // 12 months ago, like PostgresStore.GetSummary

	for _, fd := range f.dives {

		if fd.userID != userID || fd.deleted {
			continue
		}

		summary.TotalDives++
		summary.TotalSeconds += fd.DurationSeconds
		if fd.DurationSeconds > countedDiveSeconds {
			summary.TotalCountedDives++
		}
		if !fd.StartTimeLocal.Before(yearStart) {
			summary.TotalYearDives++
		}
		if fd.MaxDepthM >= deepDiveM {
			summary.DeepDivesCount++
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
	if empty.TotalDives != 0 || empty.Deepest != nil || empty.Longest != nil || empty.Coldest != nil || empty.Warmest != nil {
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
}
