package dive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// GET /dive/config sends the Google Maps key to signed-in users
func TestConfig(t *testing.T) {
	_, r := testServer(true)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/config", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", w.Code, w.Body.String())
	}

	var config DiveConfig
	if err := json.Unmarshal(w.Body.Bytes(), &config); err != nil {
		t.Fatal(err)
	}
	if config.GoogleMapsJavascriptKey != testMapsKey {
		t.Errorf("got key %q, want %q", config.GoogleMapsJavascriptKey, testMapsKey)
	}
}

// The key is only for signed-in users
func TestConfigRequiresSignIn(t *testing.T) {
	_, r := testServer(false)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dive/config", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}
