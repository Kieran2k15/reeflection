package dive

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/rktube/internal/auth"
)

var testUser = auth.User{RktubeID: "user-123", Email: "diver@example.com", Name: "Test Diver"}

// A minimal FIT header (".FIT" at bytes 8-11) and a minimal UDDF document
var (
	fitData  = []byte{14, 0x20, 0, 0, 0, 0, 0, 0, '.', 'F', 'I', 'T', 0, 0, 1, 2, 3}
	uddfData = []byte(`<?xml version="1.0"?><uddf version="3.2.0"></uddf>`)
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want Format
	}{
		{"fit", fitData, FormatFIT},
		{"uddf", uddfData, FormatUDDF},
		{"other xml", []byte(`<?xml version="1.0"?><gpx></gpx>`), FormatUnknown},
		{"text", []byte("hello"), FormatUnknown},
		{"empty", nil, FormatUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectFormat(tt.data); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Real dive files in testdata. Each case is skipped if its file isn't there.
func TestDetectFormatRealFiles(t *testing.T) {

	tests := []struct {
		file string
		want Format
	}{
		// Garmin
		{"24583342849_ACTIVITY.fit", FormatFIT},

		// Shearwater Cloud UDDF export
		{"Peregrine TX[9FF9BEC7]#132 2026-6-22 10-28-23.uddf", FormatUDDF},

		// Shearwater's own XML export, not supported yet so it should be rejected
		{"Peregrine TX[9FF9BEC7]#141 2026-6-26 9-38-50.xml", FormatUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {

			data, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Skipf("testdata/%s not present", tt.file)
			}

			if got := DetectFormat(data); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// fakeStore records what would have been saved to S3
type fakeStore struct {
	saved map[string][]byte
}

func (f *fakeStore) SaveFile(ctx context.Context, key string, body []byte, contentType string) error {

	// Refuse to overwrite an existing key
	if _, exists := f.saved[key]; exists {
		return ErrFileExists
	}

	f.saved[key] = body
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
	New(store).Register(r.Group("/dive"), fakeAuth)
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
