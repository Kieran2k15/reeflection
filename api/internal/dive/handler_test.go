package dive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/rktube/internal/auth"
)

var testUser = auth.User{RktubeID: "user-123", Email: "diver@example.com", Name: "Test Diver"}

// fakeStore stands in for both S3 (files) and Postgres (dives)
type fakeStore struct {
	saved map[string][]byte // files, by key
	dives []fakeDive        // dives, in the order they were saved
}

type fakeDive struct {
	userID, fileKey string
	index           int
	deleted         bool // soft-deleted, like deleted_at in Postgres
	Dive
}

func (f *fakeStore) SaveFile(ctx context.Context, key string, body []byte, contentType string) error {

	// Refuse to overwrite an existing key
	if _, exists := f.saved[key]; exists {
		return ErrFileExists
	}

	f.saved[key] = body
	return nil
}

func (f *fakeStore) SaveDives(ctx context.Context, userID, fileKey, filename string, format Format, dives []Dive) error {
	for i, d := range dives {

		// Same as the unique constraint in Postgres: a file's dive is only saved once
		if f.hasDive(userID, fileKey, i) {
			continue
		}

		d.ID = fmt.Sprintf("dive-%d", len(f.dives)+1)
		d.Format, d.Filename = format, filename
		f.dives = append(f.dives, fakeDive{userID: userID, fileKey: fileKey, index: i, Dive: d})
	}
	return nil
}

func (f *fakeStore) hasDive(userID, fileKey string, index int) bool {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.fileKey == fileKey && fd.index == index {
			return true
		}
	}
	return false
}

func (f *fakeStore) ListDives(ctx context.Context, userID string) ([]Dive, error) {
	dives := []Dive{}
	for _, fd := range f.dives {
		if fd.userID == userID && !fd.deleted {
			d := fd.Dive
			d.Samples = nil // the list doesn't include samples
			dives = append(dives, d)
		}
	}
	return dives, nil
}

func (f *fakeStore) GetDive(ctx context.Context, userID, diveID string) (Dive, error) {
	for _, fd := range f.dives {
		if fd.userID == userID && fd.ID == diveID && !fd.deleted {
			return fd.Dive, nil
		}
	}
	return Dive{}, ErrDiveNotFound
}

// Same rules as PostgresStore.DeleteDive: hide it if the file has other dives showing,
// otherwise remove all of the file's rows
func (f *fakeStore) DeleteDive(ctx context.Context, userID, diveID string) (string, bool, error) {
	for i, fd := range f.dives {
		if fd.userID != userID || fd.ID != diveID || fd.deleted {
			continue
		}

		for _, other := range f.dives {
			if other.userID == userID && other.fileKey == fd.fileKey && other.ID != diveID && !other.deleted {
				f.dives[i].deleted = true
				return fd.fileKey, false, nil
			}
		}

		kept := f.dives[:0]
		for _, d := range f.dives {
			if d.userID != userID || d.fileKey != fd.fileKey {
				kept = append(kept, d)
			}
		}
		f.dives = kept
		return fd.fileKey, true, nil
	}
	return "", false, ErrDiveNotFound
}

func (f *fakeStore) RestoreDives(ctx context.Context, userID, fileKey string) error {
	for i := range f.dives {
		if f.dives[i].userID == userID && f.dives[i].fileKey == fileKey {
			f.dives[i].deleted = false
		}
	}
	return nil
}

func (f *fakeStore) DeleteFile(ctx context.Context, key string) error {
	delete(f.saved, key)
	return nil
}

// testServer builds the dive routes with a fake store, and a fake
// "signed-in" middleware that sets the same user the auth package would.
func testServer(signedIn bool) (*fakeStore, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	store := &fakeStore{saved: map[string][]byte{}}

	fakeAuth := func(c *gin.Context) {
		if !signedIn {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not signed in"})
			return
		}
		auth.SetUser(c, testUser)
		c.Next()
	}

	r := gin.New()
	New(store, store).Register(r.Group("/dive"), fakeAuth)
	return store, r
}

// upload sends a multipart request with the given files
func testUpload(r *gin.Engine, files map[string][]byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, data := range files {
		fw, _ := mw.CreateFormFile("files", name)
		fw.Write(data)
	}
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/dive/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestUploadRequiresSignIn(t *testing.T) {
	_, r := testServer(false)
	if w := testUpload(r, map[string][]byte{"dive.fit": fitData}); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

func TestUploadStoresValidFilesAndRejectsOthers(t *testing.T) {
	store, r := testServer(true)
	w := testUpload(r, map[string][]byte{
		"dive.fit":  fitData,
		"dive.uddf": uddfData,
		"notes.txt": []byte("hello"),
	})

	if w.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", w.Code, w.Body.String())
	}

	var results []UploadResult
	if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil {
		t.Fatal(err)
	}

	stored := 0
	for _, res := range results {
		switch res.Filename {
		case "notes.txt":
			if res.Status != "rejected" {
				t.Errorf("notes.txt: got %q, want rejected", res.Status)
			}
		default:
			if res.Status != "stored" {
				t.Errorf("%s: got %q, want stored", res.Filename, res.Status)
			}
			// Stored under the user's ID
			if !strings.HasPrefix(res.Key, "uploads/"+testUser.RktubeID+"/") {
				t.Errorf("%s: key %q not under the user's folder", res.Filename, res.Key)
			}
			stored++
		}
	}
	if stored != 2 || len(store.saved) != 2 {
		t.Fatalf("stored %d results, %d in store; want 2 and 2", stored, len(store.saved))
	}
}

func TestSameFileTwiceIsDuplicate(t *testing.T) {
	store, r := testServer(true)

	first := uploadResults(t, testUpload(r, map[string][]byte{"a.fit": fitData}))
	second := uploadResults(t, testUpload(r, map[string][]byte{"b.fit": fitData}))

	if first[0].Status != "stored" || second[0].Status != "duplicate" {
		t.Fatalf("got statuses %q then %q, want stored then duplicate", first[0].Status, second[0].Status)
	}

	// The duplicate points at the file that's already there
	if second[0].Key != first[0].Key {
		t.Errorf("duplicate key %q, want %q", second[0].Key, first[0].Key)
	}

	if len(store.saved) != 1 {
		t.Fatalf("got %d stored objects, want 1", len(store.saved))
	}
}

// Decodes the JSON list of results from an upload response
func uploadResults(t *testing.T, w *httptest.ResponseRecorder) []UploadResult {
	t.Helper()

	var results []UploadResult
	if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil {
		t.Fatalf("bad response %q: %v", w.Body.String(), err)
	}

	return results
}

func TestUploadWithNoFilesIs400(t *testing.T) {
	_, r := testServer(true)
	if w := testUpload(r, map[string][]byte{}); w.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", w.Code)
	}
}

// Sends a GET request and decodes the JSON response into v
func testGet(t *testing.T, r *gin.Engine, path string, v any) int {
	t.Helper()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	if v != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			t.Fatalf("bad response %q: %v", w.Body.String(), err)
		}
	}

	return w.Code
}

// Uploading a file saves its dives, which then show up in the list and by ID
func TestUploadSavesDives(t *testing.T) {
	_, r := testServer(true)

	results := uploadResults(t, testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF}))
	if results[0].Status != "stored" || results[0].Dives != 2 {
		t.Fatalf("got %+v, want stored with 2 dives", results[0])
	}

	// The list has both dives, without samples
	var list []Dive
	if code := testGet(t, r, "/dive/dives", &list); code != http.StatusOK || len(list) != 2 {
		t.Fatalf("list: got %d with %d dives", code, len(list))
	}
	if list[0].Samples != nil || list[0].Filename != "two.uddf" {
		t.Errorf("list entry: %+v", list[0])
	}

	// One dive has its samples
	var one Dive
	if code := testGet(t, r, "/dive/dives/"+list[0].ID, &one); code != http.StatusOK || len(one.Samples) != 3 {
		t.Fatalf("get: got %d with %d samples", code, len(one.Samples))
	}
}

// Uploading the same file again doesn't save its dives twice
func TestDuplicateUploadDoesNotDuplicateDives(t *testing.T) {
	_, r := testServer(true)

	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	results := uploadResults(t, testUpload(r, map[string][]byte{"again.uddf": twoDiveUDDF}))

	if results[0].Status != "duplicate" || results[0].Dives != 2 {
		t.Fatalf("got %+v, want duplicate with 2 dives", results[0])
	}

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	if len(list) != 2 {
		t.Fatalf("got %d dives, want 2", len(list))
	}
}

// A file in a known format that can't be read is still saved, with an error explaining why
func TestUploadUnreadableFile(t *testing.T) {
	_, r := testServer(true)

	results := uploadResults(t, testUpload(r, map[string][]byte{"broken.fit": fitData}))
	if results[0].Status != "stored" || results[0].Dives != 0 || results[0].Error == "" {
		t.Fatalf("got %+v, want stored, 0 dives and an error", results[0])
	}
}

func TestGetUnknownDiveIs404(t *testing.T) {
	_, r := testServer(true)

	if code := testGet(t, r, "/dive/dives/nope", nil); code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", code)
	}
}

// Sends a DELETE request, returns the status code
func testDelete(r *gin.Engine, path string) int {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, path, nil))
	return w.Code
}

func TestDeleteDive(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)

	// One of the file's two dives: hidden, and the file stays for the other one
	if code := testDelete(r, "/dive/dives/"+list[0].ID); code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", code)
	}
	if code := testGet(t, r, "/dive/dives/"+list[0].ID, nil); code != http.StatusNotFound {
		t.Errorf("get after delete: got %d, want 404", code)
	}
	var after []Dive
	testGet(t, r, "/dive/dives", &after)
	if len(after) != 1 || len(store.saved) != 1 {
		t.Fatalf("got %d dives and %d files, want 1 and 1", len(after), len(store.saved))
	}

	// Deleting it again is a 404
	if code := testDelete(r, "/dive/dives/"+list[0].ID); code != http.StatusNotFound {
		t.Errorf("second delete: got %d, want 404", code)
	}

	// Uploading the file again shows the deleted dive again
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	testGet(t, r, "/dive/dives", &after)
	if len(after) != 2 {
		t.Fatalf("after uploading again: got %d dives, want 2", len(after))
	}

	// Deleting both: the last one takes the file with it, so uploading again starts fresh
	for _, d := range after {
		if code := testDelete(r, "/dive/dives/"+d.ID); code != http.StatusNoContent {
			t.Fatalf("delete %s: got %d, want 204", d.ID, code)
		}
	}
	if len(store.saved) != 0 || len(store.dives) != 0 {
		t.Fatalf("got %d files and %d dive rows after deleting both, want none", len(store.saved), len(store.dives))
	}
	results := uploadResults(t, testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF}))
	if results[0].Status != "stored" || results[0].Dives != 2 {
		t.Errorf("upload again: got %+v, want stored with 2 dives", results[0])
	}
}
