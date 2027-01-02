package dive

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Adds a picture for userID in place, with its three files: "hd <id>", "sd <id>" and "thumb <id>", to tell them apart
func testAddPicture(store *fakeStore, userID, id string, place PicturePlace) {
	store.pictures = append(store.pictures, fakePicture{userID: userID, Picture: Picture{ID: id, DiveID: place.DiveID, TripID: place.TripID}})
	store.saved[pictureFilePrefix(userID)+id+"_hd.jpg"] = []byte("hd " + id)
	store.saved[pictureFilePrefix(userID)+id+"_sd.jpg"] = []byte("sd " + id)
	store.saved[pictureFilePrefix(userID)+id+"_thumb.jpg"] = []byte("thumb " + id)
}

// The fake store's picture with this ID, or nil
func testFindPicture(store *fakeStore, id string) *fakePicture {
	for i := range store.pictures {
		if store.pictures[i].ID == id {
			return &store.pictures[i]
		}
	}
	return nil
}

// A picture's HD copy, SD copy and thumbnail are JPEGs the browser can keep, since they never change.
// Another user's picture, or an unknown one, is not found. Signed out is 401
func TestGetPictureFiles(t *testing.T) {
	store, r := testServer(true)
	testAddPicture(store, testUser.RktubeID, "pic-1", PicturePlace{})
	testAddPicture(store, "someone-else", "theirs", PicturePlace{})

	for path, want := range map[string]string{"/dive/pictures/pic-1/hd": "hd pic-1", "/dive/pictures/pic-1/sd": "sd pic-1", "/dive/pictures/pic-1/thumb": "thumb pic-1"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		if w.Code != http.StatusOK || w.Body.String() != want {
			t.Errorf("%s: got %d %q, want 200 %q", path, w.Code, w.Body, want)
		}
		if got := w.Header().Get("Content-Type"); got != "image/jpeg" {
			t.Errorf("%s: Content-Type %q, want image/jpeg", path, got)
		}
		if cache := w.Header().Get("Cache-Control"); !strings.Contains(cache, "private") || !strings.Contains(cache, "immutable") {
			t.Errorf("%s: Cache-Control %q, want private and immutable", path, cache)
		}
	}

	for _, path := range []string{"/dive/pictures/theirs/hd", "/dive/pictures/theirs/sd", "/dive/pictures/theirs/thumb", "/dive/pictures/pic-9/thumb"} {
		if code := testGet(t, r, path, nil); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, code)
		}
	}

	// A row whose file has gone missing is a server problem, not "not found"
	delete(store.saved, pictureFilePrefix(testUser.RktubeID)+"pic-1_thumb.jpg")
	if code := testGet(t, r, "/dive/pictures/pic-1/thumb", nil); code != http.StatusInternalServerError {
		t.Errorf("missing file: got %d, want 500", code)
	}

	_, signedOut := testServer(false)
	if code := testGet(t, signedOut, "/dive/pictures/pic-1/sd", nil); code != http.StatusUnauthorized {
		t.Errorf("signed out: got %d, want 401", code)
	}
}

// PATCH changes only what's sent: an ID sets the dive or trip (and clears the other), "" clears it, left out is unchanged
func TestUpdatePicture(t *testing.T) {
	store, r := testServer(true)
	store.dives = append(store.dives,
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-1"}},
		fakeDive{userID: "someone-else", Dive: Dive{ID: "their-dive"}})
	store.trips = append(store.trips, fakeTrip{userID: testUser.RktubeID, Trip: Trip{ID: "trip-1"}})
	dive1 := "dive-1"
	testAddPicture(store, testUser.RktubeID, "pic-1", PicturePlace{DiveID: &dive1})

	// Where pic-1 is now: its dive and trip, "none" when not set
	place := func() (any, any) {
		p := testFindPicture(store, "pic-1")
		return derefString(p.DiveID), derefString(p.TripID)
	}

	changes := []struct {
		body       string
		dive, trip string
	}{
		{`{"trip_id": "trip-1"}`, "none", "trip-1"}, // from a dive into a trip: only the trip is needed
		{`{"dive_id": "dive-1"}`, "dive-1", "none"}, // and back
		{`{}`, "dive-1", "none"},                    // nothing sent, nothing changed
		{`{"dive_id": ""}`, "none", "none"},         // off its dive
		{`{"trip_id": "trip-1"}`, "none", "trip-1"},
		{`{"trip_id": ""}`, "none", "none"}, // out of its trip
	}
	for _, change := range changes {
		if code := testPatch(r, "/dive/pictures/pic-1", change.body); code != http.StatusNoContent {
			t.Fatalf("%s: got %d, want 204", change.body, code)
		}
		if dive, trip := place(); dive != change.dive || trip != change.trip {
			t.Errorf("%s: on dive %v, trip %v; want %s, %s", change.body, dive, trip, change.dive, change.trip)
		}
	}

	// Refused, and the picture stays unassigned
	refused := []struct {
		body string
		want int
	}{
		{`{"dive_id": "dive-1", "trip_id": "trip-1"}`, http.StatusBadRequest}, // a dive's photos are already in its trip
		{`{"dive_id": "their-dive"}`, http.StatusNotFound},                    // another user's dive
		{`{"trip_id": "trip-9"}`, http.StatusNotFound},                        // an unknown trip
		{`{"dive": "dive-1"}`, http.StatusBadRequest},                         // not a field
		{`not json`, http.StatusBadRequest},
	}
	for _, try := range refused {
		if code := testPatch(r, "/dive/pictures/pic-1", try.body); code != try.want {
			t.Errorf("%s: got %d, want %d", try.body, code, try.want)
		}
		if dive, trip := place(); dive != "none" || trip != "none" {
			t.Errorf("%s: moved it to dive %v, trip %v", try.body, dive, trip)
		}
	}

	// Another user's picture, or an unknown one, is not found, and isn't changed
	testAddPicture(store, "someone-else", "theirs", PicturePlace{})
	for _, id := range []string{"theirs", "pic-9"} {
		if code := testPatch(r, "/dive/pictures/"+id, `{"trip_id": "trip-1"}`); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", id, code)
		}
	}
	if theirs := testFindPicture(store, "theirs"); theirs.TripID != nil {
		t.Errorf("moved another user's picture into trip %v", derefString(theirs.TripID))
	}

	// When it was taken: set, then cleared, a bad time refused. Its place stays as it was
	for _, step := range []struct {
		body string
		code int
		want string
	}{
		{`{"taken_at": "2026-12-16T19:01:00"}`, http.StatusNoContent, "2026-12-16T19:01:00"},
		{`{"taken_at": "2026-12-16 19:01"}`, http.StatusBadRequest, "2026-12-16T19:01:00"},
		{`{"taken_at": "2026-12-16T19:01:00Z"}`, http.StatusBadRequest, "2026-12-16T19:01:00"}, // no time zone
		{`{"taken_at": ""}`, http.StatusNoContent, "none"},
	} {
		if code := testPatch(r, "/dive/pictures/pic-1", step.body); code != step.code {
			t.Errorf("%s: got %d, want %d", step.body, code, step.code)
		}
		p := testFindPicture(store, "pic-1")
		if derefString(p.TakenAt) != step.want || p.DiveID != nil || p.TripID != nil {
			t.Errorf("%s: taken at %v on dive %v, trip %v; want %s, unassigned", step.body, derefString(p.TakenAt), derefString(p.DiveID), derefString(p.TripID), step.want)
		}
	}

	// A read-only session (ex. the demo) can't move pictures
	readOnly := testUser
	readOnly.ReadOnly = true
	if code := testPatch(testRouter(store, true, readOnly), "/dive/pictures/pic-1", `{"trip_id": "trip-1"}`); code != http.StatusForbidden {
		t.Errorf("read-only: got %d, want 403", code)
	}
}

// DELETE removes the picture and both its files. Another user's, or an unknown one, is not found and left alone
func TestDeletePicture(t *testing.T) {
	store, r := testServer(true)
	testAddPicture(store, testUser.RktubeID, "pic-1", PicturePlace{})
	testAddPicture(store, "someone-else", "theirs", PicturePlace{})

	if code := testDelete(r, "/dive/pictures/pic-1"); code != http.StatusNoContent {
		t.Fatalf("got %d, want 204", code)
	}
	if testFindPicture(store, "pic-1") != nil {
		t.Error("the picture is still there")
	}
	for _, key := range []string{"pic-1_hd.jpg", "pic-1_sd.jpg", "pic-1_thumb.jpg"} {
		if _, found := store.saved[pictureFilePrefix(testUser.RktubeID)+key]; found {
			t.Errorf("%s is still there", key)
		}
	}

	for _, id := range []string{"pic-1", "theirs", "pic-9"} {
		if code := testDelete(r, "/dive/pictures/"+id); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", id, code)
		}
	}
	if testFindPicture(store, "theirs") == nil || len(store.saved) != 3 {
		t.Errorf("deleted another user's picture or files: %v", keysOf(store.saved))
	}

	// A read-only session (ex. the demo) can't delete pictures
	testAddPicture(store, testUser.RktubeID, "pic-2", PicturePlace{})
	readOnly := testUser
	readOnly.ReadOnly = true
	if code := testDelete(testRouter(store, true, readOnly), "/dive/pictures/pic-2"); code != http.StatusForbidden {
		t.Errorf("read-only: got %d, want 403", code)
	}
	if testFindPicture(store, "pic-2") == nil {
		t.Error("read-only session deleted the picture")
	}
}

// Once the row is deleted the picture is gone, so S3 failing to delete its files still answers 204 (the files are
// only logged), rather than "could not delete" for a picture that a retry would find gone
func TestDeletePictureFilesFail(t *testing.T) {
	store, r := testServer(true)
	testAddPicture(store, testUser.RktubeID, "pic-1", PicturePlace{})
	store.failDeleting = func(key string) bool { return true }

	if code := testDelete(r, "/dive/pictures/pic-1"); code != http.StatusNoContent {
		t.Errorf("got %d, want 204", code)
	}
	if testFindPicture(store, "pic-1") != nil {
		t.Error("the picture is still there")
	}
}

// GET /dive/pictures/:id is the picture's details as JSON (where it is, when, its size). Another user's, or an unknown
// one, is not found
func TestGetPictureDetails(t *testing.T) {
	store, r := testServer(true)
	trip, taken, width, height := "trip-1", "2026-12-16T19:01:12", 2048, 1365
	store.pictures = append(store.pictures, fakePicture{userID: testUser.RktubeID,
		Picture: Picture{ID: "pic-1", TripID: &trip, TakenAt: &taken, Width: &width, Height: &height}})
	testAddPicture(store, "someone-else", "theirs", PicturePlace{})

	var got Picture
	if code := testGet(t, r, "/dive/pictures/pic-1", &got); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
	if got.ID != "pic-1" || got.DiveID != nil || derefString(got.TripID) != trip || derefString(got.TakenAt) != taken ||
		got.Width == nil || *got.Width != width || got.Height == nil || *got.Height != height {
		t.Errorf("got %+v, want pic-1 in %s, taken %s, %dx%d", got, trip, taken, width, height)
	}

	for _, id := range []string{"theirs", "pic-9"} {
		if code := testGet(t, r, "/dive/pictures/"+id, nil); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", id, code)
		}
	}
}

// A Location is this request's path plus the picture's ID, keeping the query: an admin's ?user= says whose picture it is
func TestPictureLocation(t *testing.T) {
	for url, want := range map[string]string{
		"/dive/pictures":            "/dive/pictures/pic-1",
		"/dive/pictures/":           "/dive/pictures/pic-1",
		"/dive/pictures?user=u-456": "/dive/pictures/pic-1?user=u-456",
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, url, nil)
		if got := pictureLocation(c, "pic-1"); got != want {
			t.Errorf("%s: got %q, want %q", url, got, want)
		}
	}
}

// The dives list says how many photos each dive has, and leaves it out for a dive with none
func TestListDivesPhotoCount(t *testing.T) {
	store, r := testServer(true)
	store.dives = append(store.dives,
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-1"}},
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-2"}})
	dive1 := "dive-1"
	testAddPicture(store, testUser.RktubeID, "pic-1", PicturePlace{DiveID: &dive1})
	testAddPicture(store, testUser.RktubeID, "pic-2", PicturePlace{DiveID: &dive1})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/dives", nil))
	body := w.Body.String()
	if w.Code != http.StatusOK || strings.Count(body, `"photo_count":2`) != 1 || strings.Count(body, `"photo_count"`) != 1 {
		t.Errorf("got %d %s, want photo_count 2 on dive-1 only", w.Code, body)
	}
}
