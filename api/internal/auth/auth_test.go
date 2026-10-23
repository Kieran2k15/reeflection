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

// Setup - Returns a test struct with dummy URL
func testServer(t *testing.T) (*Auth, *gin.Engine) {

	gin.SetMode(gin.TestMode)

	a, err := New(Config{
		BaseURL:        "https://api.example.com",
		GoogleClientID: "test-client",
		SessionKey:     []byte("0123456789abcdef0123456789abcdef"),
		Users:          fakeUsers{},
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
	var cookieState string
	for _, ck := range w.Result().Cookies() {
		if ck.Name == stateCookie {
			if err := a.cookies.Decode(stateCookie, ck.Value, &cookieState); err != nil {
				t.Fatalf("state cookie did not decode: %v", err)
			}
		}
	}

	if cookieState != urlState {
		t.Fatalf("state cookie %q does not match URL state %q", cookieState, urlState)
	}
}

func TestCallbackWithWrongStateIsRejected(t *testing.T) {

	a, r := testServer(t)

	// Different stored state vs callback should fail
	saved, _ := a.cookies.Encode(stateCookie, "state_one")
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
