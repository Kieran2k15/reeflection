package dive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// fakeReflector stands in for Claude: returns a fixed reflection (or err) and remembers the dive it was given
type fakeReflector struct {
	err      error
	lastDive Dive
}

func (f *fakeReflector) Reflect(ctx context.Context, dive Dive) (Reflection, error) {
	f.lastDive = dive
	if f.err != nil {
		return Reflection{}, f.err
	}
	return Reflection{Text: "A nice dive.", Model: "fake-model", CreatedAt: time.Now().UTC()}, nil
}

// Like PostgresStore.GetReflection: only the owner's showing dives
func (f *fakeStore) GetReflection(ctx context.Context, userID, diveID string) (Reflection, error) {
	if _, err := f.GetDive(ctx, userID, diveID); err != nil {
		return Reflection{}, ErrReflectionNotFound
	}
	reflection, found := f.reflections[diveID]
	if !found {
		return Reflection{}, ErrReflectionNotFound
	}
	return reflection, nil
}

// Like PostgresStore.SaveReflection: replaces any older reflection
func (f *fakeStore) SaveReflection(ctx context.Context, userID, diveID string, reflection Reflection) error {
	if _, err := f.GetDive(ctx, userID, diveID); err != nil {
		return err
	}
	if f.reflections == nil {
		f.reflections = map[string]Reflection{}
	}
	f.reflections[diveID] = reflection
	return nil
}

// Sends a GET or POST to /dive/dives/<id>/reflection
func testReflectionRequest(r *gin.Engine, method, diveID string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(method, "/dive/dives/"+diveID+"/reflection", nil))
	return w
}

// A signed-in, writable router whose dive handler uses the given reflector (nil = not set up)
func testReflectionRouter(store *fakeStore, reflector ReflectionGenerator) *gin.Engine {
	return testRouterWithReflector(store, true, testUser, reflector)
}

// No reflection at first; POST makes one from the dive (with its samples), then GET reads it back
func TestReflectionCreateAndRead(t *testing.T) {
	store, _ := testServer(true)
	reflector := &fakeReflector{}
	r := testReflectionRouter(store, reflector)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	diveID := store.dives[0].ID

	if w := testReflectionRequest(r, http.MethodGet, diveID); w.Code != http.StatusNotFound {
		t.Fatalf("before: got %d, want 404", w.Code)
	}

	w := testReflectionRequest(r, http.MethodPost, diveID)
	if w.Code != http.StatusOK {
		t.Fatalf("POST: got %d: %s", w.Code, w.Body.String())
	}
	if reflector.lastDive.ID != diveID || len(reflector.lastDive.Samples) == 0 {
		t.Errorf("reflector got dive %q with %d samples", reflector.lastDive.ID, len(reflector.lastDive.Samples))
	}

	w = testReflectionRequest(r, http.MethodGet, diveID)
	var reflection Reflection
	if err := json.Unmarshal(w.Body.Bytes(), &reflection); err != nil || w.Code != http.StatusOK {
		t.Fatalf("GET: got %d: %s", w.Code, w.Body.String())
	}
	if reflection.Text != "A nice dive." || reflection.Model != "fake-model" {
		t.Errorf("got %+v", reflection)
	}
}

// Without an API key the endpoint says so, instead of failing on a nil reflector
func TestReflectionNotSetUp(t *testing.T) {
	store, _ := testServer(true)
	r := testReflectionRouter(store, nil)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	if w := testReflectionRequest(r, http.MethodPost, store.dives[0].ID); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", w.Code)
	}
}

// When Claude fails, nothing is saved
func TestReflectionClaudeFails(t *testing.T) {
	store, _ := testServer(true)
	r := testReflectionRouter(store, &fakeReflector{err: errors.New("overloaded")})
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	diveID := store.dives[0].ID

	if w := testReflectionRequest(r, http.MethodPost, diveID); w.Code != http.StatusBadGateway {
		t.Fatalf("got %d, want 502", w.Code)
	}
	if w := testReflectionRequest(r, http.MethodGet, diveID); w.Code != http.StatusNotFound {
		t.Errorf("after a failure: got %d, want 404", w.Code)
	}
}

// Another user's dive (or a made-up ID) is "not found", and Claude is never called
func TestReflectionUnknownDive(t *testing.T) {
	store, _ := testServer(true)
	reflector := &fakeReflector{}
	r := testReflectionRouter(store, reflector)

	if w := testReflectionRequest(r, http.MethodPost, "not-a-dive"); w.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", w.Code)
	}
	if reflector.lastDive.ID != "" {
		t.Errorf("Claude was called for a dive that doesn't exist")
	}
}

// A read-only session (the demo) can read reflections but not make them, so it can't spend API credits
func TestReflectionReadOnly(t *testing.T) {
	store, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})
	diveID := store.dives[0].ID
	store.reflections = map[string]Reflection{diveID: {Text: "Made earlier.", Model: "fake-model"}}

	readOnly := testUser
	readOnly.ReadOnly = true
	readOnlyRouter := testRouter(store, true, readOnly)

	if w := testReflectionRequest(readOnlyRouter, http.MethodPost, diveID); w.Code != http.StatusForbidden {
		t.Errorf("POST: got %d, want 403", w.Code)
	}

	w := testReflectionRequest(readOnlyRouter, http.MethodGet, diveID)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Made earlier.") {
		t.Errorf("GET: got %d: %s", w.Code, w.Body.String())
	}
}
