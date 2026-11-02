package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/securecookie"
)

// fakeUsers stands in for the database, every login gets the user ID "rktube-<providerID>"
type fakeUsers struct{}

func (fakeUsers) FindOrCreate(ctx context.Context, provider, providerID, email, name string) (string, error) {
	return "rktube-" + providerID, nil
}

// Users that exist, for GetUser: "diver" and the demo account
func (fakeUsers) GetUser(ctx context.Context, id string) (string, string, bool, error) {
	switch id {
	case "diver":
		return "diver@example.com", "Diver", true, nil
	case demoUserID:
		return "", "Barry Cuda", true, nil
	}
	return "", "", false, nil
}

// Setup - Returns a test struct with dummy URL
func testServer(t *testing.T) (*Auth, *gin.Engine) {

	gin.SetMode(gin.TestMode)

	a, err := New(Config{
		BaseURL:        "https://api.example.com",
		GoogleClientID: "test-client",
		SessionKey:     []byte("0123456789abcdef0123456789abcdef"),
		Users:          fakeUsers{},
		Frontends:      []string{"https://dive.example.com", "http://localhost:5173"},
	})

	if err != nil {
		t.Fatal(err)
	}

	r := gin.New()

	a.Register(r.Group("/auth"))

	return a, r
}

// Sends fake request to auth
func get(r *gin.Engine, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {

	req := httptest.NewRequest(http.MethodGet, path, nil)

	for _, c := range cookies {
		req.AddCookie(c)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

func TestShortSessionKeyIsRejected(t *testing.T) {

	// Use an invalid key
	if _, err := New(Config{SessionKey: []byte("too_short")}); err == nil {
		t.Fatal("expected an error for a short session key")
	}
}

func TestMissingUsersIsRejected(t *testing.T) {

	// Valid key but no Users, sign-in couldn't create users
	if _, err := New(Config{SessionKey: []byte("0123456789abcdef0123456789abcdef")}); err == nil {
		t.Fatal("expected an error when Users is missing")
	}
}

func TestLoginRedirectsToGoogleWithState(t *testing.T) {

	a, r := testServer(t)

	// Request
	w := get(r, "/auth/google/login")

	// This should return status 302
	if w.Code != http.StatusFound {
		t.Fatalf("got %d, want 302", w.Code)
	}

	// Check if the redirect is correct, and has state
	loc, err := url.Parse(w.Header().Get("Location"))
	if err != nil || loc.Host != "accounts.google.com" {
		t.Fatalf("unexpected redirect: %s", w.Header().Get("Location"))
	}

	// State cookie should be set
	urlState := loc.Query().Get("state")
	if urlState == "" {
		t.Fatal("no state in redirect URL")
	}

	// Cookie should decode correctly
	ls := loginStateCookie(t, a, w)
	if ls.State != urlState {
		t.Fatalf("state cookie %q does not match URL state %q", ls.State, urlState)
	}

	// No return_to, so the callback will go to /auth/me
	if ls.ReturnTo != "" {
		t.Fatalf("got return_to %q, want none", ls.ReturnTo)
	}
}

// Reads the state cookie set by a login response
func loginStateCookie(t *testing.T, a *Auth, w *httptest.ResponseRecorder) loginState {

	var ls loginState
	for _, ck := range w.Result().Cookies() {
		if ck.Name == stateCookie {
			if err := a.cookies.Decode(stateCookie, ck.Value, &ls); err != nil {
				t.Fatalf("state cookie did not decode: %v", err)
			}
		}
	}
	return ls
}

// return_to is kept for the callback only when it's one of the frontends.
// Anything else is refused before going to Google, so sign-in can't end on another site.
func TestLoginReturnTo(t *testing.T) {

	a, r := testServer(t)

	tests := []struct {
		name     string
		returnTo string
		allowed  bool
	}{
		{"frontend", "https://dive.example.com/", true},
		{"frontend page", "https://dive.example.com/dives/123?x=1", true},
		{"local frontend", "http://localhost:5173/", true},
		{"upper case host", "https://DIVE.example.com/", true},
		{"other site", "https://evil.example/", false},
		{"http instead of https", "http://dive.example.com/", false},
		{"other port", "http://localhost:5174/", false},
		{"user part hides the host", "https://dive.example.com@evil.example/", false},
		{"no scheme", "//evil.example/", false},
		{"relative path", "/somewhere", false},
		{"javascript", "javascript:alert(1)", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			w := get(r, "/auth/google/login?return_to="+url.QueryEscape(tt.returnTo))

			if !tt.allowed {
				if w.Code != http.StatusBadRequest {
					t.Fatalf("got %d, want 400", w.Code)
				}
				return
			}

			if w.Code != http.StatusFound {
				t.Fatalf("got %d, want 302", w.Code)
			}
			if ls := loginStateCookie(t, a, w); ls.ReturnTo != tt.returnTo {
				t.Fatalf("saved return_to %q, want %q", ls.ReturnTo, tt.returnTo)
			}
		})
	}
}

func TestCallbackWithWrongStateIsRejected(t *testing.T) {

	a, r := testServer(t)

	// Different stored state vs callback should fail
	saved, _ := a.cookies.Encode(stateCookie, loginState{State: "state_one"})
	w := get(r, "/auth/google/callback?state=state_two&code=x",
		&http.Cookie{Name: stateCookie, Value: saved})

	if w.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", w.Code)
	}
}

func TestMeWithoutCookieIs401(t *testing.T) {

	_, r := testServer(t)

	if w := get(r, "/auth/me"); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

func TestMeWithValidCookie(t *testing.T) {

	a, r := testServer(t)

	// Encode a cookie with dummy info
	value, _ := a.cookies.Encode(sessionCookie, User{RktubeID: "123", Name: "Kieran"})

	// Make request
	w := get(r, "/auth/me", &http.Cookie{Name: sessionCookie, Value: value})

	// Everything should be valid
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Kieran") {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestCookieWithoutRktubeIDIsRejected(t *testing.T) {

	a, r := testServer(t)

	// Validly signed, but no user ID
	value, _ := a.cookies.Encode(sessionCookie, User{Name: "Kieran"})

	if w := get(r, "/auth/me", &http.Cookie{Name: sessionCookie, Value: value}); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

func TestEditedCookieIsRejected(t *testing.T) {

	a, r := testServer(t)

	value, _ := a.cookies.Encode(sessionCookie, User{RktubeID: "123"})

	// Modify the cookie
	edited := value[:len(value)-2] + "xx"

	// Endpoint requiring auth should fail
	if w := get(r, "/auth/me", &http.Cookie{Name: sessionCookie, Value: edited}); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

func TestCookieSignedWithAnotherKeyIsRejected(t *testing.T) {

	_, r := testServer(t)

	// Dummy key
	dummyKey := securecookie.New([]byte("ffffffffffffffffffffffffffffffff"), nil)

	value, _ := dummyKey.Encode(sessionCookie, User{RktubeID: "invalid"})

	// Try endpoint that requires auth, should fail
	if w := get(r, "/auth/me", &http.Cookie{Name: sessionCookie, Value: value}); w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}

// Sends a POST, returns the response
func post(r *gin.Engine, path string) *httptest.ResponseRecorder {
	return postFrom(r, path, "")
}

// Sends a POST from a web page at origin (the Origin header browsers add), or none if origin is empty
func postFrom(r *gin.Engine, path, origin string) *httptest.ResponseRecorder {

	req := httptest.NewRequest(http.MethodPost, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequireWritable(t *testing.T) {

	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		user User
		want int
	}{
		{"normal session can change things", User{RktubeID: "123"}, http.StatusOK},
		{"read-only session can't", User{RktubeID: "123", ReadOnly: true}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			r := gin.New()
			setUser := func(c *gin.Context) { SetUser(c, tt.user) }
			r.POST("/change", setUser, RequireWritable(), func(c *gin.Context) { c.Status(http.StatusOK) })

			if w := post(r, "/change"); w.Code != tt.want {
				t.Fatalf("got %d, want %d", w.Code, tt.want)
			}
		})
	}
}

// The demo signs in as the demo account, read-only, with the name from the database
func TestDemoSignsInReadOnly(t *testing.T) {

	a, r := testServer(t)

	w := postFrom(r, "/auth/demo", "https://dive.example.com")
	if w.Code != http.StatusOK {
		t.Fatalf("got %d %s, want 200", w.Code, w.Body.String())
	}

	// The session cookie is the demo user, marked read-only
	var session *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie {
			session = c
		}
	}
	if session == nil {
		t.Fatal("no session cookie")
	}

	var u User
	if err := a.cookies.Decode(sessionCookie, session.Value, &u); err != nil {
		t.Fatal(err)
	}
	if u.RktubeID != demoUserID || u.Name != "Barry Cuda" || !u.ReadOnly {
		t.Fatalf("got %+v, want the demo user (Barry Cuda), read-only", u)
	}

	// /auth/me tells the frontend it's read-only
	if w := get(r, "/auth/me", session); !strings.Contains(w.Body.String(), `"read_only":true`) {
		t.Fatalf("got %s, want read_only:true", w.Body.String())
	}
}

// Other websites can't start a demo session (it would replace the visitor's real one)
func TestDemoFromOtherSitesIsRejected(t *testing.T) {

	_, r := testServer(t)

	for _, origin := range []string{"", "https://evil.example.com", "https://dive.example.com.evil.com", "null"} {
		if w := postFrom(r, "/auth/demo", origin); w.Code != http.StatusForbidden {
			t.Errorf("origin %q: got %d, want 403", origin, w.Code)
		}
	}
}
