package dive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Sends a POST request with a JSON body, returns the status code.
// A successful response is read into v
func testPost(t *testing.T, r *gin.Engine, path, body string, v any) int {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if v != nil && w.Code >= 200 && w.Code < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			t.Fatalf("bad response %q: %v", w.Body.String(), err)
		}
	}

	return w.Code
}

// Creating a trip returns it with a new ID, the name tidied up like site names.
// An ID sent by the client is ignored, and a missing or too long name is rejected
func TestCreateTrip(t *testing.T) {
	_, r := testServer(true)

	var created Trip
	if code := testPost(t, r, "/dive/trips", `{"name":"  Raja   Ampat "}`, &created); code != http.StatusCreated || created.ID == "" || created.Name != "Raja Ampat" {
		t.Fatalf("got %d with %+v, want 201 with an ID and the name Raja Ampat", code, created)
	}

	var trips []Trip
	if testGet(t, r, "/dive/trips", &trips); len(trips) != 1 || trips[0].ID != created.ID {
		t.Fatalf("list: got %+v", trips)
	}

	// The server picks the ID, not the client
	var second Trip
	testPost(t, r, "/dive/trips", `{"name":"Komodo","id":"my-own-id"}`, &second)
	if second.ID == "my-own-id" || second.ID == "" {
		t.Errorf("got ID %q, want one picked by the server", second.ID)
	}

	badRequests := []struct {
		name, body string
	}{
		{"no name", `{}`},
		{"empty name", `{"name":""}`},
		{"only spaces", `{"name":"   "}`},
		{"too long", `{"name":"` + strings.Repeat("a", maxDiveNameLength+1) + `"}`},
		{"not JSON", `{`},
		{"body over 64 KB", strings.Repeat(" ", maxUpdateBytes) + `{"name":"Big Reef"}`},
	}

	for _, tt := range badRequests {
		t.Run(tt.name, func(t *testing.T) {
			if code := testPost(t, r, "/dive/trips", tt.body, nil); code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", code)
			}
		})
	}

	// Nothing more was made
	if testGet(t, r, "/dive/trips", &trips); len(trips) != 2 {
		t.Errorf("got %d trips, want 2", len(trips))
	}
}

// Renaming a trip. The URL says which trip, not the body.
// An unknown trip or another user's is not found, a bad name is rejected
func TestUpdateTrip(t *testing.T) {
	store, r := testServer(true)

	var trip, other Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)
	testPost(t, r, "/dive/trips", `{"name":"Komodo"}`, &other)
	path := "/dive/trips/" + trip.ID

	// An ID in the body doesn't change which trip is renamed
	if code := testPatch(r, path, `{"name":"Misool","id":"`+other.ID+`"}`); code != http.StatusNoContent {
		t.Fatalf("rename: got %d, want 204", code)
	}

	var got Trip
	if testGet(t, r, path, &got); got.Name != "Misool" {
		t.Errorf("got %q, want Misool", got.Name)
	}
	if testGet(t, r, "/dive/trips/"+other.ID, &got); got.Name != "Komodo" {
		t.Errorf("other trip: got %q, want Komodo", got.Name)
	}

	// Another user's trip
	store.trips = append(store.trips, fakeTrip{userID: "user-456", Trip: Trip{ID: "theirs", Name: "Theirs"}})

	notFound := []string{"/dive/trips/nope", "/dive/trips/theirs"}
	for _, notFoundPath := range notFound {
		if code := testPatch(r, notFoundPath, `{"name":"Stolen"}`); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", notFoundPath, code)
		}
	}
	if store.trips[2].Name != "Theirs" {
		t.Errorf("another user's trip was renamed to %q", store.trips[2].Name)
	}

	// A bad name leaves the trip as it was
	if code := testPatch(r, path, `{"name":"  "}`); code != http.StatusBadRequest {
		t.Errorf("empty name: got %d, want 400", code)
	}
	if testGet(t, r, path, &got); got.Name != "Misool" {
		t.Errorf("after a bad name: got %q, want Misool", got.Name)
	}
}

// Two built-in drawings and another user's photo, like the pictures table
const (
	testMantaID  = "1a2b3c4d-0000-4000-8000-000000000001"
	testCrabID   = "1a2b3c4d-0000-4000-8000-000000000002"
	testTheirsID = "1a2b3c4d-0000-4000-8000-000000000003"
)

func testPictures(store *fakeStore) {
	store.pictures = []fakePicture{
		{Picture: Picture{ID: testMantaID}},
		{userID: "user-456", Picture: Picture{ID: testTheirsID}},
		{Picture: Picture{ID: testCrabID}},
	}
}

// The pictures to pick from are the built-in drawings, not other users' photos
func TestGetPictures(t *testing.T) {
	store, r := testServer(true)
	testPictures(store)

	var pictures []Picture
	if code := testGet(t, r, "/dive/pictures", &pictures); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}

	var ids []string
	for _, picture := range pictures {
		ids = append(ids, picture.ID)
	}
	if strings.Join(ids, ",") != testMantaID+","+testCrabID {
		t.Errorf("got %v, want manta and crab", ids)
	}
}

// Picking a trip's cover picture by ID. Renaming keeps it, an empty cover goes back to the default,
// and a cover that isn't an ID is rejected. Another user's picture or an unknown one is not found
func TestTripCover(t *testing.T) {
	store, r := testServer(true)
	testPictures(store)

	var trip Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)
	path := "/dive/trips/" + trip.ID

	var got Trip
	if testGet(t, r, path, &got); got.CoverID != nil {
		t.Fatalf("new trip: got %+v, want no cover for the default", got)
	}

	if code := testPatch(r, path, `{"cover_id":"`+testMantaID+`"}`); code != http.StatusNoContent {
		t.Fatalf("pick cover: got %d, want 204", code)
	}
	if testGet(t, r, path, &got); got.CoverID == nil || *got.CoverID != testMantaID || got.Name != "Raja Ampat" {
		t.Fatalf("after picking: got %+v", got)
	}

	// Renaming leaves the cover alone
	testPatch(r, path, `{"name":"Misool"}`)
	if testGet(t, r, path, &got); got.CoverID == nil || *got.CoverID != testMantaID {
		t.Errorf("after rename: got %+v", got)
	}

	badRequests := []struct {
		name, body string
	}{
		{"nothing sent", `{}`},
		{"a name, not an ID", `{"cover_id":"manta"}`},
		{"capitals", `{"cover_id":"` + strings.ToUpper(testCrabID) + `"}`},
		{"a URL", `{"cover_id":"https://example.com/x.svg"}`},
		{"not a string", `{"cover_id":7}`},
	}

	for _, tt := range badRequests {
		t.Run(tt.name, func(t *testing.T) {
			if code := testPatch(r, path, tt.body); code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", code)
			}
		})
	}

	notFound := map[string]string{
		"another user's photo": testTheirsID,
		"no such picture":      "1a2b3c4d-0000-4000-8000-000000000099",
	}

	for name, id := range notFound {
		t.Run(name, func(t *testing.T) {
			if code := testPatch(r, path, `{"cover_id":"`+id+`"}`); code != http.StatusNotFound {
				t.Errorf("got %d, want 404", code)
			}
		})
	}

	// Still manta after the bad requests, then empty goes back to the default
	if testGet(t, r, path, &got); got.CoverID == nil || *got.CoverID != testMantaID {
		t.Errorf("after bad requests: got %+v", got)
	}
	if code := testPatch(r, path, `{"cover_id":""}`); code != http.StatusNoContent {
		t.Fatalf("default: got %d, want 204", code)
	}
	if testGet(t, r, path, &got); got.CoverID != nil || got.Name != "Misool" {
		t.Errorf("after default: got %+v", got)
	}
}

// Deleting a trip keeps its dives, just not in a trip.
// An unknown trip or another user's is not found
func TestDeleteTrip(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)

	var trip Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)
	testPatch(r, "/dive/dives/"+list[0].ID, `{"trip_id":"`+trip.ID+`"}`)

	if code := testDelete(r, "/dive/trips/"+trip.ID); code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", code)
	}
	if code := testGet(t, r, "/dive/trips/"+trip.ID, nil); code != http.StatusNotFound {
		t.Errorf("deleted trip: got %d, want 404", code)
	}

	// The dive is still there, in no trip
	var dive Dive
	if code := testGet(t, r, "/dive/dives/"+list[0].ID, &dive); code != http.StatusOK || dive.TripID != nil {
		t.Errorf("dive: got %d with trip %v, want 200 and no trip", code, dive.TripID)
	}

	// Already gone, unknown, or another user's
	store.trips = append(store.trips, fakeTrip{userID: "user-456", Trip: Trip{ID: "theirs", Name: "Theirs"}})

	for _, notFoundPath := range []string{"/dive/trips/" + trip.ID, "/dive/trips/nope", "/dive/trips/theirs"} {
		if code := testDelete(r, notFoundPath); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", notFoundPath, code)
		}
	}
	if len(store.trips) != 1 {
		t.Errorf("another user's trip was deleted")
	}
}

// Moving a dive into one of your trips and out again with "".
// Another user's trip or an unknown one is not found, and the dive stays where it was
func TestMoveDiveToTrip(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	path := "/dive/dives/" + list[0].ID

	var trip Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)

	if code := testPatch(r, path, `{"trip_id":"`+trip.ID+`"}`); code != http.StatusNoContent {
		t.Fatalf("move: got %d, want 204", code)
	}

	var inTrip []Dive
	if testGet(t, r, "/dive/dives?trip="+trip.ID, &inTrip); len(inTrip) != 1 || inTrip[0].ID != list[0].ID {
		t.Fatalf("trip's dives: got %+v", inTrip)
	}

	// Another user's trip, or one that doesn't exist
	store.trips = append(store.trips, fakeTrip{userID: "user-456", Trip: Trip{ID: "theirs", Name: "Theirs"}})

	for _, tripID := range []string{"theirs", "nope"} {
		if code := testPatch(r, path, `{"trip_id":"`+tripID+`"}`); code != http.StatusNotFound {
			t.Errorf("trip %s: got %d, want 404", tripID, code)
		}
	}

	var dive Dive
	if testGet(t, r, path, &dive); dive.TripID == nil || *dive.TripID != trip.ID {
		t.Errorf("after the 404s: got trip %v, want %s", dive.TripID, trip.ID)
	}

	// "" takes it out of the trip
	if code := testPatch(r, path, `{"trip_id":""}`); code != http.StatusNoContent {
		t.Fatalf("take out: got %d, want 204", code)
	}
	if testGet(t, r, path, &dive); dive.TripID != nil {
		t.Errorf("taken out: got trip %v, want none", dive.TripID)
	}
}

// A read-only session (the demo) can look at trips but not change them
func TestReadOnlySessionCantChangeTrips(t *testing.T) {
	store, r := testServer(true)

	var trip Trip
	testPost(t, r, "/dive/trips", `{"name":"Raja Ampat"}`, &trip)

	readOnly := testUser
	readOnly.ReadOnly = true
	ro := testRouter(store, true, readOnly)

	if code := testGet(t, ro, "/dive/trips", nil); code != http.StatusOK {
		t.Errorf("list: got %d, want 200", code)
	}
	if code := testPost(t, ro, "/dive/trips", `{"name":"Komodo"}`, nil); code != http.StatusForbidden {
		t.Errorf("create: got %d, want 403", code)
	}
	if code := testPatch(ro, "/dive/trips/"+trip.ID, `{"name":"Komodo"}`); code != http.StatusForbidden {
		t.Errorf("rename: got %d, want 403", code)
	}
	if code := testDelete(ro, "/dive/trips/"+trip.ID); code != http.StatusForbidden {
		t.Errorf("delete: got %d, want 403", code)
	}
	if code := testPatch(ro, "/dive/dives", `{"ids":["dive-1"],"changes":{"trip_id":"`+trip.ID+`"}}`); code != http.StatusForbidden {
		t.Errorf("move dives: got %d, want 403", code)
	}

	if len(store.trips) != 1 || store.trips[0].Name != "Raja Ampat" {
		t.Errorf("got %+v, want the one trip unchanged", store.trips)
	}
}
