package dive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Stands in for Claude reading a logbook photo: returns the given dives (or error), and remembers what it was sent
type fakeScanner struct {
	dives     []ScannedDive
	err       error
	mediaType string
	calls     int
}

func (f *fakeScanner) ScanLogbook(ctx context.Context, image []byte, mediaType string) ([]ScannedDive, error) {
	f.calls++
	f.mediaType = mediaType
	return f.dives, f.err
}

// The start of a JPEG and a PNG, enough to be recognised by their contents
var (
	testJPEG = append([]byte("\xFF\xD8\xFF\xE0\x00\x10JFIF\x00"), bytes.Repeat([]byte{0}, 100)...)
	testPNG  = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 100)...)
)

// A dive server whose logbook photos are read by the given scanner (nil: scanning isn't set up)
func testScanRouter(scanner *fakeScanner) (*fakeStore, *gin.Engine) {
	store := &fakeStore{saved: map[string][]byte{}, scanner: scanner}
	return store, testRouter(store, true, testUser)
}

// Sends POST /dive/dives/scan with one photo in the "photo" field (or none when data is nil)
func testScanPhoto(r *gin.Engine, data []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if data != nil {
		part, _ := form.CreateFormFile("photo", "page.jpg")
		part.Write(data)
	}
	form.Close()

	req := httptest.NewRequest(http.MethodPost, "/dive/dives/scan", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// A photo is saved under the owner's logbook photos and read, and the dives come back with the photo's key
func TestScanLogbook(t *testing.T) {
	depth, site := 24.7, "Koh Bon"
	scanner := &fakeScanner{dives: []ScannedDive{{MaxDepthM: &depth, SiteName: &site}}}
	store, r := testScanRouter(scanner)

	w := testScanPhoto(r, testJPEG)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", w.Code, w.Body.String())
	}

	var result ScanResult
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.LogbookScanKey, "uploads/"+testUser.RktubeID+"/logbook/") || !strings.HasSuffix(result.LogbookScanKey, ".jpg") {
		t.Errorf("photo key: got %q", result.LogbookScanKey)
	}
	if !bytes.Equal(store.saved[result.LogbookScanKey], testJPEG) {
		t.Error("the photo wasn't saved under its key")
	}
	if scanner.mediaType != "image/jpeg" || len(result.Dives) != 1 || derefString(result.Dives[0].SiteName) != "Koh Bon" {
		t.Errorf("got %+v, read as %q", result, scanner.mediaType)
	}
	if len(result.SavedDiveIDs) != 1 || result.SavedDiveIDs[0] != nil {
		t.Errorf("saved dive IDs: got %v, want one, not saved", result.SavedDiveIDs)
	}

	// The same photo again: saved once, read again
	if w := testScanPhoto(r, testJPEG); w.Code != http.StatusOK || len(store.saved) != 1 || scanner.calls != 2 {
		t.Errorf("same photo again: got %d, %d files, %d reads", w.Code, len(store.saved), scanner.calls)
	}

	// A PNG is fine too
	if w := testScanPhoto(r, testPNG); w.Code != http.StatusOK || scanner.mediaType != "image/png" {
		t.Errorf("PNG: got %d, read as %q", w.Code, scanner.mediaType)
	}
}

// No photo, not a photo, or too big: refused before anything is saved or read
func TestScanLogbookBadPhotos(t *testing.T) {
	scanner := &fakeScanner{}
	store, r := testScanRouter(scanner)

	tooBig := append(append([]byte{}, testJPEG...), bytes.Repeat([]byte{0}, maxPhotoBytes)...)
	for name, data := range map[string][]byte{"no photo": nil, "a FIT file": fitData, "too big": tooBig} {
		if w := testScanPhoto(r, data); w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, w.Code)
		}
	}
	if len(store.saved) != 0 || scanner.calls != 0 {
		t.Errorf("got %d files saved and %d reads, want none", len(store.saved), scanner.calls)
	}
}

// Without an API key there's no scanner, and a failed read is reported. Either way the photo isn't kept
func TestScanLogbookUnavailable(t *testing.T) {
	_, r := testScanRouter(nil)
	if w := testScanPhoto(r, testJPEG); w.Code != http.StatusServiceUnavailable {
		t.Errorf("no scanner: got %d, want 503", w.Code)
	}

	store, r := testScanRouter(&fakeScanner{err: errors.New("overloaded")})
	if w := testScanPhoto(r, testJPEG); w.Code != http.StatusBadGateway || len(store.saved) != 0 {
		t.Errorf("failed read: got %d and %d files, want 502 and no photo kept", w.Code, len(store.saved))
	}
}

// A page with no dives on it: an empty list, and the photo isn't kept since nothing can point at it
func TestScanLogbookNoDives(t *testing.T) {
	store, r := testScanRouter(&fakeScanner{dives: []ScannedDive{}})
	w := testScanPhoto(r, testJPEG)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"dives":[]`) || len(store.saved) != 0 {
		t.Errorf("got %d %s and %d files, want 200, no dives and no photo kept", w.Code, w.Body.String(), len(store.saved))
	}
}

// Dives saved from a scanned page point at its photo: each dive on the page once, only the owner's own photos,
// not re-processed or reflected on, and the photo is deleted with the last of its dives
func TestScannedDives(t *testing.T) {
	depth := 24.7
	store, r := testScanRouter(&fakeScanner{dives: []ScannedDive{{MaxDepthM: &depth}, {MaxDepthM: &depth}}})

	w := testScanPhoto(r, testJPEG)
	var result ScanResult
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	save := func(key string, index string) *httptest.ResponseRecorder {
		return testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7,
			"logbook_scan_key":"`+key+`","logbook_scan_index":`+index+`}`)
	}

	w = save(result.LogbookScanKey, "0")
	if w.Code != http.StatusCreated {
		t.Fatalf("save: got %d, want 201: %s", w.Code, w.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	dive, err := store.GetDive(t.Context(), testUser.RktubeID, created.ID)
	if err != nil || dive.Format != FormatLogbook {
		t.Fatalf("got %+v, %v; want a logbook dive", dive, err)
	}

	// Scanning the page again (ex. after leaving it) says which of its dives are already saved
	var again ScanResult
	if err := json.Unmarshal(testScanPhoto(r, testJPEG).Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if len(again.SavedDiveIDs) != 2 || derefString(again.SavedDiveIDs[0]) != created.ID || again.SavedDiveIDs[1] != nil {
		t.Errorf("saved dive IDs: got %v, want the first saved and the second not", again.SavedDiveIDs)
	}

	// The same dive from the page again, someone else's photo, half a photo, a dive number off the page
	for name, c := range map[string]struct {
		code int
		body *httptest.ResponseRecorder
	}{
		"same dive again":  {http.StatusConflict, save(result.LogbookScanKey, "0")},
		"another's photo":  {http.StatusBadRequest, save("uploads/someone-else/logbook/abc.jpg", "0")},
		"outside logbook":  {http.StatusBadRequest, save("uploads/"+testUser.RktubeID+"/abc.fit", "0")},
		"dive off the end": {http.StatusBadRequest, save(result.LogbookScanKey, "99")},
		"key, no index": {http.StatusBadRequest, testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7,
			"logbook_scan_key":"`+result.LogbookScanKey+`"}`)},
	} {
		if c.body.Code != c.code {
			t.Errorf("%s: got %d, want %d", name, c.body.Code, c.code)
		}
	}

	// Its page shows the photo
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/dives/"+created.ID+"/logbook-scan", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(w.Body.Bytes(), testJPEG) {
		t.Errorf("photo: got %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	// No reflection: there's no profile to reflect on
	if w := testReflectionRequest(r, http.MethodPost, created.ID); w.Code != http.StatusBadRequest {
		t.Errorf("reflection: got %d, want 400", w.Code)
	}

	// Its photo isn't read again
	if code, _ := testReprocessDive(t, r, created.ID); code != http.StatusBadRequest {
		t.Errorf("re-process: got %d, want 400", code)
	}
	if code, result := testReprocess(t, r); code != http.StatusOK || result.Files != 0 {
		t.Errorf("re-process all: got %d, %+v; want no files", code, result)
	}

	// The page's only saved dive goes, and its photo with it. A scan still open can't save the page's
	// other dive until the page is scanned again
	if code := testDelete(r, "/dive/dives/"+created.ID); code != http.StatusNoContent {
		t.Fatalf("delete: got %d", code)
	}
	if _, kept := store.saved[result.LogbookScanKey]; kept {
		t.Error("the photo is still saved after its only dive was deleted")
	}
	if w := save(result.LogbookScanKey, "1"); w.Code != http.StatusConflict {
		t.Errorf("save after the photo was deleted: got %d, want 409", w.Code)
	}

	testScanPhoto(r, testJPEG)
	w = save(result.LogbookScanKey, "1")
	var second struct {
		ID string `json:"id"`
	}
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &second) != nil {
		t.Fatalf("save after scanning the page again: got %d: %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/dives/"+second.ID+"/logbook-scan", nil))
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), testJPEG) {
		t.Errorf("its photo: got %d", w.Code)
	}
}

// Only a scanned dive has a photo: a typed-in dive, a dive that doesn't exist, or another user's has none
func TestDivePhotoNotFound(t *testing.T) {
	store, r := testScanRouter(&fakeScanner{})

	w := testCreateDive(r, `{"dive_date":"2026-12-11","dive_time":"11:49:00","duration_seconds":3360,"max_depth_m":24.7}`)
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	// A scanned dive of someone else's
	store.dives = append(store.dives, fakeDive{userID: "someone-else", fileKey: "uploads/someone-else/logbook/p.jpg", Dive: Dive{ID: "theirs", Format: FormatLogbook}})

	for name, id := range map[string]string{"typed in": created.ID, "no such dive": "nope", "another user's": "theirs"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/dives/"+id+"/logbook-scan", nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", name, w.Code)
		}
	}
}
