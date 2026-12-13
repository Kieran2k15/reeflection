package dive

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/places"
)

// Sends PATCH /dive/dives/<id> with a position, ex. `{"latitude":8.6,"longitude":97.6}`, or `{}` to clear it.
// Returns the status code
func testPosition(r *gin.Engine, diveID, position string) int {
	body := `{"position":` + position + `}`
	req := httptest.NewRequest(http.MethodPatch, "/dive/dives/"+diveID, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

// A position as text for checks and messages, ex. "20.42, -86.92", or "none"
func positionText(p *Position) string {
	if p == nil {
		return "none"
	}
	return fmt.Sprintf("%v, %v", *p.Latitude, *p.Longitude)
}

// Setting a position keeps the file's GPS as it was, and fills in a missing location from the point.
// Clearing it goes back to the file's GPS, and the location stays
func TestSetAndClearPosition(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	dive := &store.dives[0]
	fileLatitude := dive.StartLatitude

	// Cozumel, which the places data knows
	if code := testPosition(r, dive.ID, `{"latitude":20.42,"longitude":-86.92}`); code != http.StatusNoContent {
		t.Fatalf("set: got %d, want 204", code)
	}
	if got := positionText(dive.Position); got != "20.42, -86.92" {
		t.Errorf("got %s, want 20.42, -86.92", got)
	}
	if dive.StartLatitude != fileLatitude {
		t.Error("the file's GPS changed")
	}
	area := places.Area(20.42, -86.92)
	if area == "" || dive.Location == nil || *dive.Location != area {
		t.Errorf("location: got %v, want %q", derefString(dive.Location), area)
	}

	// A location the user typed is kept
	req := httptest.NewRequest(http.MethodPatch, "/dive/dives/"+dive.ID, strings.NewReader(`{"location":"Palancar"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req)
	testPosition(r, dive.ID, `{"latitude":12.15,"longitude":-68.27}`)
	if *dive.Location != "Palancar" {
		t.Errorf("location: got %q, want it kept", *dive.Location)
	}

	if code := testPosition(r, dive.ID, `{}`); code != http.StatusNoContent {
		t.Fatalf("clear: got %d, want 204", code)
	}
	if dive.Position != nil {
		t.Errorf("after clearing: got %s, want none", positionText(dive.Position))
	}
	if *dive.Location != "Palancar" {
		t.Errorf("location after clearing: got %q, want it kept", *dive.Location)
	}
}

func TestSetPositionBadRequests(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	id := store.dives[0].ID

	for _, body := range []string{`{"latitude":8.6}`, `{"longitude":97.6}`, `{"latitude":91,"longitude":0}`, `{"latitude":0,"longitude":-181}`, `{"latitude":"north","longitude":0}`, `"Similan"`} {
		if code := testPosition(r, id, body); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", body, code)
		}
	}
	if store.dives[0].Position != nil {
		t.Error("a bad request saved a position")
	}
}

// Unknown, deleted and other users' dives are all "not found", for setting and clearing
func TestPositionNotFound(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	store.dives[0].userID = "someone-else"
	store.dives[1].deleted = true

	for _, id := range []string{"no-such-dive", store.dives[0].ID, store.dives[1].ID} {
		if code := testPosition(r, id, `{"latitude":8.6,"longitude":97.6}`); code != http.StatusNotFound {
			t.Errorf("set %s: got %d, want 404", id, code)
		}
		if code := testPosition(r, id, `{}`); code != http.StatusNotFound {
			t.Errorf("clear %s: got %d, want 404", id, code)
		}
	}
}

// Read-only sessions (the demo) can't set or clear positions
func TestPositionReadOnly(t *testing.T) {

	store := &fakeStore{saved: map[string][]byte{}}
	readOnly := testUser
	readOnly.ReadOnly = true
	r := testRouter(store, true, readOnly)

	if code := testPosition(r, "any-dive", `{"latitude":8.6,"longitude":97.6}`); code != http.StatusForbidden {
		t.Errorf("set: got %d, want 403", code)
	}
	if code := testPosition(r, "any-dive", `{}`); code != http.StatusForbidden {
		t.Errorf("clear: got %d, want 403", code)
	}
}

// The same position for several dives at once, through the batch change
func TestBatchPosition(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	body := `{"ids":["` + store.dives[0].ID + `","` + store.dives[1].ID + `"],"changes":{"position":{"latitude":8.6533,"longitude":97.6452}}}`
	if code, updated := testBatchUpdate(t, r, body); code != http.StatusOK || updated != 2 {
		t.Fatalf("got %d, %d updated; want 200, 2", code, updated)
	}
	for _, fd := range store.dives {
		if got := positionText(fd.Position); got != "8.6533, 97.6452" {
			t.Errorf("dive %s: got %s, want 8.6533, 97.6452", fd.ID, got)
		}
	}
}

// The location follows the diver's position when they haven't typed one: it wins over the file's,
// moves with the point, and goes back to the file's when the point is cleared. A typed location always wins
func TestLocationFollowsPosition(t *testing.T) {

	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	dive := &store.dives[0]

	// The file's location, ex. from its GPS
	fileLocation := "Phang Nga, Thailand"
	dive.fileLocation = &fileLocation
	dive.showLocation()

	// Cozumel, then Bonaire: places knows both
	cozumel, bonaire := places.Area(20.42, -86.92), places.Area(12.15, -68.27)
	if cozumel == "" || bonaire == "" || cozumel == bonaire {
		t.Fatalf("test points: got %q and %q, want two different areas", cozumel, bonaire)
	}

	testPosition(r, dive.ID, `{"latitude":20.42,"longitude":-86.92}`)
	if derefString(dive.Location) != cozumel {
		t.Errorf("after setting the point: got %v, want %q", derefString(dive.Location), cozumel)
	}

	testPosition(r, dive.ID, `{"latitude":12.15,"longitude":-68.27}`)
	if derefString(dive.Location) != bonaire {
		t.Errorf("after moving the point: got %v, want %q", derefString(dive.Location), bonaire)
	}

	testPosition(r, dive.ID, `{}`)
	if derefString(dive.Location) != fileLocation {
		t.Errorf("after clearing the point: got %v, want the file's %q", derefString(dive.Location), fileLocation)
	}

	// Typed by the user: the point doesn't change it
	testLocation := func(location string) {
		req := httptest.NewRequest(http.MethodPatch, "/dive/dives/"+dive.ID, strings.NewReader(`{"location":"`+location+`"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(httptest.NewRecorder(), req)
	}
	testLocation("Palancar")
	testPosition(r, dive.ID, `{"latitude":20.42,"longitude":-86.92}`)
	if derefString(dive.Location) != "Palancar" {
		t.Errorf("typed location with a point: got %v, want it kept", derefString(dive.Location))
	}

	// Typed location cleared: back to the point's
	testLocation("")
	if derefString(dive.Location) != cozumel {
		t.Errorf("typed location cleared: got %v, want %q", derefString(dive.Location), cozumel)
	}

	// Sent with the position: that location wins
	req := httptest.NewRequest(http.MethodPatch, "/dive/dives/"+dive.ID, strings.NewReader(`{"location":"Columbia Wall","position":{"latitude":12.15,"longitude":-68.27}}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if derefString(dive.Location) != "Columbia Wall" {
		t.Errorf("location sent with the position: got %v", derefString(dive.Location))
	}
}
