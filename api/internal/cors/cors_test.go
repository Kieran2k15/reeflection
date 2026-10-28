package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// A router with the middleware and one route, like main.go sets it up
func testRouter() *gin.Engine {

	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(New([]string{"https://dive.example.com", "http://localhost:5173"}))
	r.GET("/dive/dives", func(c *gin.Context) { c.JSON(http.StatusOK, []string{}) })

	return r
}

func TestCORS(t *testing.T) {

	tests := []struct {
		name        string
		method      string
		origin      string
		wantStatus  int
		wantAllowed bool // Access-Control-Allow-Origin echoes the origin
	}{
		{"frontend", "GET", "https://dive.example.com", 200, true},
		{"local frontend", "GET", "http://localhost:5173", 200, true},
		{"upper case origin", "GET", "https://DIVE.example.com", 200, true},
		{"other site", "GET", "https://evil.example", 200, false},
		{"no origin, like curl", "GET", "", 200, false},
		{"preflight from frontend", "OPTIONS", "https://dive.example.com", 204, true},
		{"preflight from other site", "OPTIONS", "https://evil.example", 404, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(tt.method, "/dive/dives", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			w := httptest.NewRecorder()
			testRouter().ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status %d, want %d", w.Code, tt.wantStatus)
			}

			got := w.Header().Get("Access-Control-Allow-Origin")
			if tt.wantAllowed && (got != tt.origin || w.Header().Get("Access-Control-Allow-Credentials") != "true") {
				t.Errorf("got Allow-Origin %q, want %q with credentials", got, tt.origin)
			}
			if !tt.wantAllowed && got != "" {
				t.Errorf("got Allow-Origin %q, want none", got)
			}

			// Every response says it depends on Origin, so caches keep them apart
			if w.Header().Get("Vary") != "Origin" {
				t.Errorf("Vary %q, want Origin", w.Header().Get("Vary"))
			}
		})
	}
}
