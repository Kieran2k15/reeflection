package dive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Sends PATCH /dive/dives, returns the status code and how many dives were changed
func testBatchUpdate(t *testing.T, r *gin.Engine, body string) (int, int) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPatch, "/dive/dives", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var result struct{ Updated int }
	json.Unmarshal(w.Body.Bytes(), &result)
	return w.Code, result.Updated
}

// Changing several dives at once: into a trip and out again, and excluding them from stats.
// Unknown dive IDs are skipped, another user's trip or an unknown one is not found
func TestBatchUpdateDives(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	ids := `"ids":["` + list[0].ID + `","` + list[1].ID + `","nope"]`

	var trip Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)

	// Into the trip
	if code, updated := testBatchUpdate(t, r, `{`+ids+`,"changes":{"trip_id":"`+trip.ID+`"}}`); code != http.StatusOK || updated != 2 {
		t.Fatalf("move: got %d with %d updated, want 200 and 2", code, updated)
	}

	var inTrip []Dive
	if testGet(t, r, "/dive/dives?trip="+trip.ID, &inTrip); len(inTrip) != 2 {
		t.Fatalf("trip's dives: got %d, want 2", len(inTrip))
	}

	// Another user's trip, or one that doesn't exist: nothing moves
	store.trips = append(store.trips, fakeTrip{userID: "user-456", Trip: Trip{ID: "theirs", Name: "Theirs"}})

	for _, tripID := range []string{"theirs", "nope"} {
		if code, _ := testBatchUpdate(t, r, `{`+ids+`,"changes":{"trip_id":"`+tripID+`"}}`); code != http.StatusNotFound {
			t.Errorf("trip %s: got %d, want 404", tripID, code)
		}
	}
	if testGet(t, r, "/dive/dives?trip="+trip.ID, &inTrip); len(inTrip) != 2 {
		t.Errorf("after the 404s: got %d dives in the trip, want 2", len(inTrip))
	}

	// "" takes them out of the trip
	if code, updated := testBatchUpdate(t, r, `{`+ids+`,"changes":{"trip_id":""}}`); code != http.StatusOK || updated != 2 {
		t.Fatalf("take out: got %d with %d updated, want 200 and 2", code, updated)
	}
	if testGet(t, r, "/dive/dives?trip="+trip.ID, &inTrip); len(inTrip) != 0 {
		t.Errorf("after taking out: got %d dives in the trip, want 0", len(inTrip))
	}

	// Any other change works on several dives too
	if code, updated := testBatchUpdate(t, r, `{`+ids+`,"changes":{"exclude_from_stats":true}}`); code != http.StatusOK || updated != 2 {
		t.Fatalf("exclude: got %d with %d updated, want 200 and 2", code, updated)
	}
	testGet(t, r, "/dive/dives", &list)
	for _, dive := range list {
		if !dive.ExcludeFromStats {
			t.Errorf("dive %s: not excluded from stats", dive.ID)
		}
	}

	tooMany := `"` + strings.Repeat(`x","`, maxDeleteIDs) + `x"`
	badRequests := []struct {
		name, body string
	}{
		{"no dive ids", `{"ids":[],"changes":{"exclude_from_stats":true}}`},
		{"no changes", `{` + ids + `}`},
		{"empty changes", `{` + ids + `,"changes":{}}`},
		{"unknown change", `{` + ids + `,"changes":{"depth":40}}`},
		{"site name too long", `{` + ids + `,"changes":{"site_name":"` + strings.Repeat("a", maxDiveNameLength+1) + `"}}`},
		{"too many dive ids", `{"ids":[` + tooMany + `],"changes":{"exclude_from_stats":true}}`},
		{"not JSON", `{`},
	}

	for _, tt := range badRequests {
		t.Run(tt.name, func(t *testing.T) {
			if code, _ := testBatchUpdate(t, r, tt.body); code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", code)
			}
		})
	}
}
