package dive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// Sends POST /dive/dives/reprocess, returns the status and the result
func testReprocess(t *testing.T, r *gin.Engine) (int, ReprocessResult) {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/dive/dives/reprocess", nil))

	var result ReprocessResult
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, result
}

// Re-processing reads the stored file again and puts the parsed values back on the saved dives,
// and a deleted dive stays deleted
func TestReprocess(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	// Pretend the saved dives are out of date (e.g. saved by an older parser), and delete the second one
	store.dives[0].MaxDepthM = 99
	store.dives[1].deleted = true

	code, result := testReprocess(t, r)
	if code != http.StatusOK || result != (ReprocessResult{Files: 1, Dives: 2, Failed: 0}) {
		t.Fatalf("got %d %+v, want 200 with 1 file, 2 dives", code, result)
	}

	if store.dives[0].MaxDepthM != 12.5 {
		t.Errorf("max depth %v, want 12.5 from the file again", store.dives[0].MaxDepthM)
	}
	if !store.dives[1].deleted {
		t.Error("the deleted dive came back")
	}
}

// A file that's gone from S3 counts as failed, the rest carry on
func TestReprocessMissingFile(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	store.saved = map[string][]byte{}

	code, result := testReprocess(t, r)
	if code != http.StatusOK || result != (ReprocessResult{Files: 0, Dives: 0, Failed: 1}) {
		t.Fatalf("got %d %+v, want 200 with 1 failed", code, result)
	}
}

// Read-only sessions (the demo) can't re-process
func TestReprocessReadOnly(t *testing.T) {

	store := &fakeStore{saved: map[string][]byte{}}
	readOnly := testUser
	readOnly.ReadOnly = true

	code, _ := testReprocess(t, testRouter(store, true, readOnly))
	if code != http.StatusForbidden {
		t.Fatalf("got %d, want 403", code)
	}
}

// Sends POST /dive/dives/<id>/reprocess, returns the status and the result
func testReprocessDive(t *testing.T, r *gin.Engine, diveID string) (int, ReprocessResult) {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/dive/dives/"+diveID+"/reprocess", nil))

	var result ReprocessResult
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, result
}

// Re-processing one dive reads its file again: that dive, and the other dive from the same file, get the file's values
func TestReprocessDive(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	store.dives[0].MaxDepthM = 99

	code, result := testReprocessDive(t, r, store.dives[0].ID)
	if code != http.StatusOK || result != (ReprocessResult{Files: 1, Dives: 2, Failed: 0}) {
		t.Fatalf("got %d %+v, want 200 with 1 file, 2 dives", code, result)
	}
	if store.dives[0].MaxDepthM != 12.5 {
		t.Errorf("max depth %v, want 12.5 from the file again", store.dives[0].MaxDepthM)
	}
}

// Unknown, deleted and other users' dives are all just "not found"
func TestReprocessDiveNotFound(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	store.dives[1].deleted = true
	store.dives[0].userID = "someone-else"

	for _, id := range []string{"no-such-dive", store.dives[0].ID, store.dives[1].ID} {
		if code, _ := testReprocessDive(t, r, id); code != http.StatusNotFound {
			t.Errorf("dive %s: got %d, want 404", id, code)
		}
	}
}

// One dive's file gone from S3: an error, not a 200 with a failure count
func TestReprocessDiveMissingFile(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	store.saved = map[string][]byte{}

	if code, _ := testReprocessDive(t, r, store.dives[0].ID); code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", code)
	}
}

// Read-only sessions (the demo) can't re-process a dive either
func TestReprocessDiveReadOnly(t *testing.T) {

	store := &fakeStore{saved: map[string][]byte{}}
	readOnly := testUser
	readOnly.ReadOnly = true

	if code, _ := testReprocessDive(t, testRouter(store, true, readOnly), "any-dive"); code != http.StatusForbidden {
		t.Fatalf("got %d, want 403", code)
	}
}
