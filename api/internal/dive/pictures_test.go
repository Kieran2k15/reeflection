package dive

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// A real photo of w×h as a JPEG or PNG, which can be decoded. testJPEG and testPNG are only the start of one
func testPhotoJPEG(w, h int) []byte {
	var out bytes.Buffer
	jpeg.Encode(&out, image.NewRGBA(image.Rect(0, 0, w, h)), nil)
	return out.Bytes()
}

func testPhotoPNG(w, h int) []byte {
	var out bytes.Buffer
	png.Encode(&out, image.NewRGBA(image.Rect(0, 0, w, h)))
	return out.Bytes()
}

// The size of a stored JPEG, or an error if it isn't one
func testJPEGSize(data []byte) (int, int, error) {
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	return config.Width, config.Height, err
}

// Sends POST /dive/pictures with the metadata field (left out when empty) and the photo (left out when nil)
func testPostPicture(r *gin.Engine, metadata string, photo []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if metadata != "" {
		form.WriteField("metadata", metadata)
	}
	if photo != nil {
		part, _ := form.CreateFormFile("photo", "photo.jpg")
		part.Write(photo)
	}
	form.Close()

	req := httptest.NewRequest(http.MethodPost, "/dive/pictures", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// A dive's photo is saved for its owner with the dive and the time it was taken, and stored in S3 under its ID
func TestCreatePicture(t *testing.T) {
	store, r := testServer(true)
	store.dives = append(store.dives, fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-1"}})

	w := testPostPicture(r, `{"dive_id": "dive-1", "taken_at": "2026-12-16T19:01:12"}`, testPhotoJPEG(2100, 1400))
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.ID == "" {
		t.Fatalf("got %s, want the new picture's ID", w.Body)
	}
	if location := w.Header().Get("Location"); location != "/dive/pictures/"+result.ID {
		t.Errorf("Location %q, want /dive/pictures/%s", location, result.ID)
	}

	if len(store.pictures) != 1 {
		t.Fatalf("got %d pictures, want 1", len(store.pictures))
	}
	saved := store.pictures[0]
	if saved.userID != testUser.RktubeID || saved.ID != result.ID {
		t.Errorf("saved for %q as %q, want %q as %q", saved.userID, saved.ID, testUser.RktubeID, result.ID)
	}
	if derefString(saved.DiveID) != "dive-1" || saved.TripID != nil || derefString(saved.TakenAt) != "2026-12-16T19:01:12" {
		t.Errorf("got dive %q, trip %q, taken %q", derefString(saved.DiveID), derefString(saved.TripID), derefString(saved.TakenAt))
	}
	// The size of the SD copy saved, not the original's
	if saved.Width == nil || saved.Height == nil || *saved.Width != 2048 || *saved.Height != 1365 {
		t.Errorf("got size %v x %v, want 2048 x 1365", saved.Width, saved.Height)
	}

	// The HD copy, SD copy and thumbnail are in a folder named after the picture's ID, so the row finds its files. All are JPEGs:
	// the HD copy at its own size (under 4096), the SD copy made smaller to fit 2048, the thumbnail 480
	prefix := "uploads/" + testUser.RktubeID + "/pictures/" + result.ID + "/"
	for key, want := range map[string][2]int{prefix + "hd.jpg": {2100, 1400}, prefix + "sd.jpg": {2048, 1365}, prefix + "thumb.jpg": {480, 320}} {
		w, h, err := testJPEGSize(store.saved[key])
		if err != nil || w != want[0] || h != want[1] {
			t.Errorf("%s: got %dx%d (%v), want %dx%d. Stored: %v", key, w, h, err, want[0], want[1], keysOf(store.saved))
		}
	}
	if len(store.saved) != 3 {
		t.Errorf("got %d files, want the HD copy, photo and thumbnail: %v", len(store.saved), keysOf(store.saved))
	}
}

// A photo from a trip but not a dive (ex. the boat) is saved with the trip
func TestCreateTripPicture(t *testing.T) {
	store, r := testServer(true)
	store.trips = append(store.trips, fakeTrip{userID: testUser.RktubeID, Trip: Trip{ID: "trip-1"}})

	if w := testPostPicture(r, `{"trip_id": "trip-1"}`, testPhotoJPEG(40, 30)); w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body)
	}
	if len(store.pictures) != 1 || derefString(store.pictures[0].TripID) != "trip-1" || store.pictures[0].DiveID != nil {
		t.Errorf("got %+v, want one picture with trip-1 and no dive", store.pictures)
	}
}

// Another user's dive or trip, an unknown one or a deleted dive is not found, as for any other dive or trip.
// Nothing is saved
func TestCreatePictureDiveOrTripNotFound(t *testing.T) {
	cases := map[string]string{
		"another user's dive": `{"dive_id": "their-dive"}`,
		"another user's trip": `{"trip_id": "their-trip"}`,
		"unknown dive":        `{"dive_id": "no-such-dive"}`,
		"unknown trip":        `{"trip_id": "no-such-trip"}`,
		"deleted dive":        `{"dive_id": "deleted-dive"}`,
	}
	for name, metadata := range cases {
		t.Run(name, func(t *testing.T) {
			store, r := testServer(true)
			store.dives = append(store.dives,
				fakeDive{userID: "user-456", Dive: Dive{ID: "their-dive"}},
				fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "deleted-dive"}, deleted: true})
			store.trips = append(store.trips, fakeTrip{userID: "user-456", Trip: Trip{ID: "their-trip"}})

			if w := testPostPicture(r, metadata, testPhotoJPEG(40, 30)); w.Code != http.StatusNotFound {
				t.Errorf("got %d, want 404: %s", w.Code, w.Body)
			}
			if len(store.pictures) != 0 || len(store.saved) != 0 {
				t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
			}
		})
	}
}

// With no dive, trip or time, the photo is saved on its own (to be placed later). A PNG is stored as a JPEG, like every photo
func TestCreatePictureUnassigned(t *testing.T) {
	store, r := testServer(true)

	w := testPostPicture(r, `{}`, testPhotoPNG(40, 30))
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body)
	}
	if len(store.pictures) != 1 {
		t.Fatalf("got %d pictures, want 1", len(store.pictures))
	}
	saved := store.pictures[0]
	if saved.DiveID != nil || saved.TripID != nil || saved.TakenAt != nil {
		t.Errorf("got dive %v, trip %v, taken %v, want none", saved.DiveID, saved.TripID, saved.TakenAt)
	}
	key := "uploads/" + testUser.RktubeID + "/pictures/" + saved.ID + "/sd.jpg"
	if _, _, err := testJPEGSize(store.saved[key]); err != nil {
		t.Errorf("no JPEG at %s (%v), stored: %v", key, err, keysOf(store.saved))
	}
}

// With no metadata field at all, the photo is saved as with {}: no dive, trip or time
func TestCreatePictureNoMetadata(t *testing.T) {
	store, r := testServer(true)

	if w := testPostPicture(r, "", testPhotoJPEG(40, 30)); w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body)
	}
	if len(store.pictures) != 1 || store.pictures[0].DiveID != nil || store.pictures[0].TripID != nil || store.pictures[0].TakenAt != nil {
		t.Errorf("got %+v, want one picture with no dive, trip or time", store.pictures)
	}
}

// taken_at is the camera's local clock, as EXIF has it. Anything else is a 400 and nothing is saved:
// a time zone would be dropped without a word, and a bad date would only fail in the database
func TestCreatePictureBadTakenAt(t *testing.T) {
	for _, takenAt := range []string{"yesterday", "2026-12-16T19:01:12Z", "2026-12-16T19:01:12+07:00", "2026-12-16 19:01:12", "2026-13-01T00:00:00", ""} {
		t.Run(takenAt, func(t *testing.T) {
			store, r := testServer(true)
			if w := testPostPicture(r, `{"taken_at": "`+takenAt+`"}`, testPhotoJPEG(40, 30)); w.Code != http.StatusBadRequest {
				t.Errorf("got %d, want 400: %s", w.Code, w.Body)
			}
			if len(store.pictures) != 0 || len(store.saved) != 0 {
				t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
			}
		})
	}
}

// When a file can't be saved, there's no picture: no row (it's saved last), and every file already in S3 is removed
func TestCreatePictureSaveFails(t *testing.T) {
	failing := map[string]func(key string) bool{
		"the HD copy":   func(key string) bool { return strings.HasSuffix(key, "/hd.jpg") },
		"the SD copy":   func(key string) bool { return strings.HasSuffix(key, "/sd.jpg") },
		"the thumbnail": func(key string) bool { return strings.HasSuffix(key, "/thumb.jpg") },
	}
	for name, fails := range failing {
		t.Run(name, func(t *testing.T) {
			store, r := testServer(true)
			store.failSaving = fails

			if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusInternalServerError {
				t.Fatalf("got %d, want 500: %s", w.Code, w.Body)
			}
			if len(store.pictures) != 0 {
				t.Errorf("left the picture's row: %+v", store.pictures)
			}
			if len(store.saved) != 0 {
				t.Errorf("left files: %v", keysOf(store.saved))
			}
		})
	}
}

// Too big is 413, with nothing saved: a file over 20 MB, a request too big to read, or a photo over 50 megapixels.
// The last is found from its header alone
func TestCreatePictureTooBig(t *testing.T) {
	cases := map[string][]byte{
		"file over 20 MB":    bytes.Repeat([]byte{0}, maxPictureBytes+1),
		"request over limit": bytes.Repeat([]byte{0}, maxPictureBytes+(2<<20)),
		"over 50 megapixels": testPNGHeader(8000, 7000),
	}
	for name, photo := range cases {
		t.Run(name, func(t *testing.T) {
			store, r := testServer(true)
			if w := testPostPicture(r, `{}`, photo); w.Code != http.StatusRequestEntityTooLarge {
				t.Errorf("got %d, want 413: %s", w.Code, w.Body)
			}
			if len(store.pictures) != 0 || len(store.saved) != 0 {
				t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
			}
		})
	}
}

// Bad requests are 400 and leave nothing behind: no picture row and no file.
// A dive's photo is already in its trip, so both a dive and a trip is refused, even when both are the user's
func TestCreatePictureBadRequests(t *testing.T) {
	cases := map[string]struct {
		metadata string
		photo    []byte
	}{
		"no photo":           {`{}`, nil},
		"not a photo":        {`{}`, []byte("just some text, not an image")},
		"only a JPEG header": {`{}`, testJPEG},
		"metadata not JSON":  {`{"dive_id": `, testPhotoJPEG(40, 30)},
		"dive and trip":      {`{"dive_id": "dive-1", "trip_id": "trip-1"}`, testPhotoJPEG(40, 30)},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			store, r := testServer(true)
			store.dives = append(store.dives, fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-1"}})
			store.trips = append(store.trips, fakeTrip{userID: testUser.RktubeID, Trip: Trip{ID: "trip-1"}})
			if w := testPostPicture(r, tc.metadata, tc.photo); w.Code != http.StatusBadRequest {
				t.Errorf("got %d, want 400: %s", w.Code, w.Body)
			}
			if len(store.pictures) != 0 || len(store.saved) != 0 {
				t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
			}
		})
	}
}

// Signed out is 401, and a read-only session (ex. the demo) can't upload: 403. Nothing is saved
func TestCreatePictureNeedsWritableSession(t *testing.T) {
	store, r := testServer(false)
	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: got %d, want 401", w.Code)
	}

	readOnly := testUser
	readOnly.ReadOnly = true
	if w := testPostPicture(testRouter(store, true, readOnly), `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusForbidden {
		t.Errorf("read-only: got %d, want 403", w.Code)
	}

	if len(store.pictures) != 0 || len(store.saved) != 0 {
		t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
	}
}

// The keys in a map of files, for error messages
func keysOf(files map[string][]byte) []string {
	keys := []string{}
	for key := range files {
		keys = append(keys, key)
	}
	return keys
}

// GET ?dive_id= lists the dive's photos, ?trip_id= the trip's own and its dives', and neither all the user's photos,
// never the drawings (GET /dive/drawings). Both at once is 400, and another user's dive or trip, or an unknown one, is 404
func TestGetPicturesByDiveAndTrip(t *testing.T) {
	store, r := testServer(true)
	tripID, diveID := "trip-1", "dive-1"
	store.trips = append(store.trips,
		fakeTrip{userID: testUser.RktubeID, Trip: Trip{ID: tripID}},
		fakeTrip{userID: "user-456", Trip: Trip{ID: "their-trip"}})
	store.dives = append(store.dives,
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: diveID, TripID: &tripID}},
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-2"}},
		fakeDive{userID: "user-456", Dive: Dive{ID: "their-dive"}})
	other := "dive-2"
	store.pictures = append(store.pictures,
		fakePicture{userID: testUser.RktubeID, Picture: Picture{ID: "manta", DiveID: &diveID}},
		fakePicture{userID: testUser.RktubeID, Picture: Picture{ID: "jetty", TripID: &tripID}},
		fakePicture{userID: testUser.RktubeID, Picture: Picture{ID: "elsewhere", DiveID: &other}},
		fakePicture{Picture: Picture{ID: "drawing"}})

	list := func(query string) (int, []string) {
		var pictures []Picture
		code := testGet(t, r, "/dive/pictures"+query, &pictures)
		ids := []string{}
		for _, p := range pictures {
			ids = append(ids, p.ID)
		}
		return code, ids
	}

	if code, ids := list("?dive_id=dive-1"); code != http.StatusOK || strings.Join(ids, ",") != "manta" {
		t.Errorf("dive: got %d %v, want 200 [manta]", code, ids)
	}
	if code, ids := list("?trip_id=trip-1"); code != http.StatusOK || strings.Join(ids, ",") != "manta,jetty" {
		t.Errorf("trip: got %d %v, want 200 [manta jetty]", code, ids)
	}
	if code, ids := list(""); code != http.StatusOK || strings.Join(ids, ",") != "manta,jetty,elsewhere" {
		t.Errorf("neither: got %d %v, want 200 [manta jetty elsewhere]", code, ids)
	}

	for query, want := range map[string]int{
		"?dive_id=dive-1&trip_id=trip-1": http.StatusBadRequest,
		"?dive_id=their-dive":            http.StatusNotFound,
		"?trip_id=their-trip":            http.StatusNotFound,
		"?dive_id=no-such-dive":          http.StatusNotFound,
		"?trip_id=no-such-trip":          http.StatusNotFound,
	} {
		if code, _ := list(query); code != want {
			t.Errorf("%s: got %d, want %d", query, code, want)
		}
	}
}

// With no taken_at sent, the time comes from the photo's EXIF. One that's sent wins (ex. a camera clock put right)
func TestCreatePictureTakenAtFromEXIF(t *testing.T) {
	photo := testJPEGWithEXIF(40, 30, "2026:12:16 19:01:12", binary.LittleEndian)

	for metadata, want := range map[string]string{
		`{}`:                                  "2026-12-16T19:01:12",
		`{"taken_at": "2026-12-16T18:55:00"}`: "2026-12-16T18:55:00",
	} {
		store, r := testServer(true)
		if w := testPostPicture(r, metadata, photo); w.Code != http.StatusCreated {
			t.Fatalf("%s: got %d, want 201: %s", metadata, w.Code, w.Body)
		}
		if got := derefString(store.pictures[0].TakenAt); got != want {
			t.Errorf("%s: got %v, want %s", metadata, got, want)
		}
	}
}

// The same photo sent again is the one already saved: 303 to it, so the browser gets that picture and where it is (it
// stays there, even when sent to another dive), and no new picture or files. Another user sending it gets their own
func TestCreatePictureDuplicate(t *testing.T) {
	store, r := testServer(true)
	store.dives = append(store.dives,
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-1"}},
		fakeDive{userID: testUser.RktubeID, Dive: Dive{ID: "dive-2"}})
	photo := testPhotoJPEG(40, 30)

	first := testPostPicture(r, `{"dive_id": "dive-1"}`, photo)
	if first.Code != http.StatusCreated {
		t.Fatalf("first: got %d, want 201: %s", first.Code, first.Body)
	}
	again := testPostPicture(r, `{"dive_id": "dive-2"}`, photo)
	if again.Code != http.StatusSeeOther {
		t.Fatalf("again: got %d, want 303: %s", again.Code, again.Body)
	}

	var firstResult struct {
		ID string `json:"id"`
	}
	json.Unmarshal(first.Body.Bytes(), &firstResult)
	location := again.Header().Get("Location")
	if location != "/dive/pictures/"+firstResult.ID {
		t.Fatalf("again: Location %q, want the first picture, /dive/pictures/%s", location, firstResult.ID)
	}

	// Followed, like a browser does: the picture already saved, still on dive-1
	var followed Picture
	if code := testGet(t, r, location, &followed); code != http.StatusOK || followed.ID != firstResult.ID {
		t.Fatalf("following it: got %d %+v, want the first picture", code, followed)
	}
	if derefString(followed.DiveID) != "dive-1" || followed.TripID != nil {
		t.Errorf("duplicate: got dive %v, trip %v; want where it already is, dive-1", derefString(followed.DiveID), derefString(followed.TripID))
	}
	if len(store.pictures) != 1 || len(store.saved) != 3 || derefString(store.pictures[0].DiveID) != "dive-1" {
		t.Errorf("got %d pictures (%+v) and %d files, want 1 still on dive-1, and 3", len(store.pictures), store.pictures, len(store.saved))
	}

	// A different photo is new
	if w := testPostPicture(r, `{}`, testPhotoJPEG(41, 30)); w.Code != http.StatusCreated {
		t.Errorf("a different photo: got %d, want 201", w.Code)
	}

	// Another user's copy is theirs
	other := testUser
	other.RktubeID = "user-456"
	if w := testPostPicture(testRouter(store, true, other), `{}`, photo); w.Code != http.StatusCreated {
		t.Errorf("another user: got %d, want 201: %s", w.Code, w.Body)
	}
}

// The row is saved last. If it fails, the files already saved are removed: no picture, nothing left behind
func TestCreatePictureRowFails(t *testing.T) {
	store, r := testServer(true)
	store.createPictureErr = errors.New("database is down")

	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500: %s", w.Code, w.Body)
	}
	if len(store.pictures) != 0 || len(store.saved) != 0 {
		t.Errorf("left %d pictures and files %v", len(store.pictures), keysOf(store.saved))
	}
}

// Another upload of the same photo saving its row first, between this one's check and its row: this one is a duplicate
// of that picture, and the files it saved are removed
func TestCreatePictureDuplicateAtOnce(t *testing.T) {
	store, r := testServer(true)
	otherTrip := "trip-9"
	store.beforeCreatePicture = func(f *fakeStore, picture NewPicture) {
		f.beforeCreatePicture = nil
		f.pictures = append(f.pictures, fakePicture{userID: testUser.RktubeID, originalSHA256: picture.OriginalSHA256,
			Picture: Picture{ID: "other-upload", TripID: &otherTrip}})
	}

	w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/dive/pictures/other-upload" {
		t.Fatalf("got %d, Location %q; want 303 to the other upload's picture", w.Code, w.Header().Get("Location"))
	}
	var followed Picture
	if code := testGet(t, r, w.Header().Get("Location"), &followed); code != http.StatusOK || derefString(followed.TripID) != "trip-9" {
		t.Errorf("following it: got %d %+v, want the other upload's picture, in trip-9", code, followed)
	}
	if len(store.pictures) != 1 || len(store.saved) != 0 {
		t.Errorf("got %d pictures and files %v, want only the other upload's picture", len(store.pictures), keysOf(store.saved))
	}
}

// A picture's ID is made before its row (a version 4 UUID), so its files can be saved under it first
func TestNewPictureID(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := newPictureID()
		if !uuid.MatchString(id) || seen[id] {
			t.Fatalf("got %q (seen before: %v), want a new version 4 UUID", id, seen[id])
		}
		seen[id] = true
	}
}

// A HEIC photo (an iPhone's usual format) can't be read: 415, saying to send a JPEG, and nothing saved
func TestCreatePictureHEIC(t *testing.T) {
	store, r := testServer(true)

	w := testPostPicture(r, `{}`, testHEIC("heic"))
	if w.Code != http.StatusUnsupportedMediaType || !strings.Contains(w.Body.String(), "HEIC") {
		t.Errorf("got %d %s, want 415 about HEIC", w.Code, w.Body)
	}
	if len(store.pictures) != 0 || len(store.saved) != 0 {
		t.Errorf("left %d pictures and %d files", len(store.pictures), len(store.saved))
	}
}

// Records whether a request body was read
type testReadTracker struct {
	io.Reader
	read bool
}

func (r *testReadTracker) Read(p []byte) (int, error) {
	r.read = true
	return r.Reader.Read(p)
}

// With uploadsAtOnce already being handled, another gets 503 to try again, without its photo being read or saved.
// Once one finishes, uploads go through again, and give their slots back
func TestCreatePictureBusy(t *testing.T) {
	store, r := testServer(true)

	for range uploadsAtOnce {
		uploadSlots <- struct{}{}
	}
	drained := false
	drain := func() {
		if !drained {
			for range uploadsAtOnce {
				<-uploadSlots
			}
			drained = true
		}
	}
	defer drain() // even if the test fails, so other tests aren't left busy

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("photo", "photo.jpg")
	part.Write(testPhotoJPEG(40, 30))
	form.Close()
	tracker := &testReadTracker{Reader: &body}
	req := httptest.NewRequest(http.MethodPost, "/dive/pictures", tracker)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") != "2" {
		t.Errorf("busy: got %d, Retry-After %q; want 503, 2", w.Code, w.Header().Get("Retry-After"))
	}
	if tracker.read || len(store.pictures) != 0 || len(store.saved) != 0 {
		t.Errorf("busy: read the photo %v, left %d pictures and %d files; want none", tracker.read, len(store.pictures), len(store.saved))
	}

	drain()
	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusCreated {
		t.Errorf("after: got %d, want 201: %s", w.Code, w.Body)
	}
	if len(uploadSlots) != 0 || len(photoSlots) != 0 {
		t.Errorf("slots still taken: %d uploads, %d photos", len(uploadSlots), len(photoSlots))
	}
}

// Saving the row fails, but it was saved anyway (ex. the reply was lost): the row is removed too, then the files, so
// nothing is left that would show as broken or catch re-uploads of the photo
func TestCreatePictureRowFailsButSaved(t *testing.T) {
	store, r := testServer(true)
	store.beforeCreatePicture = func(f *fakeStore, picture NewPicture) {
		f.pictures = append(f.pictures, fakePicture{userID: testUser.RktubeID, originalSHA256: picture.OriginalSHA256, Picture: Picture{ID: picture.ID}})
	}
	store.createPictureErr = errors.New("connection lost after the commit")

	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500: %s", w.Code, w.Body)
	}
	if len(store.pictures) != 0 || len(store.saved) != 0 {
		t.Errorf("left %d pictures and files %v, want neither", len(store.pictures), keysOf(store.saved))
	}

	// Sent again, it's a new picture, not a duplicate of the broken one
	store.beforeCreatePicture, store.createPictureErr = nil, nil
	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusCreated {
		t.Errorf("again: got %d, want 201: %s", w.Code, w.Body)
	}
}

// When the row can't be removed either (ex. the database is down), its files are kept: the row may be there, and a
// row with no files would be worse than files with no row
func TestCreatePictureRowFailsKeepsFiles(t *testing.T) {
	store, r := testServer(true)
	store.createPictureErr = errors.New("database is down")
	store.deletePictureErr = errors.New("database is down")

	if w := testPostPicture(r, `{}`, testPhotoJPEG(40, 30)); w.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500: %s", w.Code, w.Body)
	}
	if len(store.saved) != 3 {
		t.Errorf("got files %v, want the HD copy, photo and thumbnail kept", keysOf(store.saved))
	}
}
