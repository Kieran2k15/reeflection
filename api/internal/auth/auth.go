// Auth package, handles sign-in (Google, in google.go) and keeps maintains user sign-in state
//
//	Endpoints:
//
//		GET  /auth/google/login     send the browser to Google's sign-in page
//		GET  /auth/google/callback  Google sends the browser back here
//		GET  /auth/me               who is signed in (401 if nobody)
//		POST /auth/logout           sign out
//		POST /auth/demo             sign in to the read-only demo account
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/securecookie"
	"golang.org/x/oauth2"
)

const (
	sessionCookie = "rktube_session"
	stateCookie   = "rktube_state"
	sessionAge    = 30 * 24 * time.Hour // 30 days
	stateAge      = 10 * time.Minute    // 10 minutes
	userKey       = "user"
)

type Config struct {
	BaseURL            string // https://api.reeflection.ai
	GoogleClientID     string // Stored in rktube.service, passed in
	GoogleClientSecret string // Sekrit, stored in paramaemeter store, passed in
	SessionKey         []byte // for signing, generated in scripts/setup.sh and passed in
	Users              Users  // finds or creates the rktube user at sign-in (users.Store)
	Frontends          []string
	Admins             []string // list of admin user IDs

	// Called when someone signs in for the first time (ex. the sign-up alert)
	OnSignUp func(u User, provider string)
}

type Auth struct {
	googleAuthConfig *oauth2.Config
	cookies          *securecookie.SecureCookie
	secure           bool
	users            Users
	frontends        map[string]bool
	admins           map[string]bool
	onSignUp         func(u User, provider string)
}

func New(cfg Config) (*Auth, error) {

	// Basic validation of session key
	if len(cfg.SessionKey) < 32 {
		return nil, errors.New("session key must be at least 32 bytes")
	}

	if cfg.Users == nil {
		return nil, errors.New("users store is required")
	}

	frontends := map[string]bool{}
	for _, f := range cfg.Frontends {
		frontends[strings.ToLower(f)] = true
	}

	admins := map[string]bool{}
	for _, id := range cfg.Admins {
		admins[id] = true
	}

	return &Auth{
		googleAuthConfig: newGoogleConfig(cfg),
		cookies:          securecookie.New(cfg.SessionKey, nil),
		secure:           len(cfg.BaseURL) >= 8 && cfg.BaseURL[:8] == "https://",
		users:            cfg.Users,
		frontends:        frontends,
		admins:           admins,
		onSignUp:         cfg.OnSignUp,
	}, nil
}

// Checks a sign-in return_to address against the list of valid frontends.
func (a *Auth) allowedReturnTo(returnTo string) bool {

	u, err := url.Parse(returnTo)

	// Must be a full address, http(s), without a user part
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}

	return a.frontends[strings.ToLower(u.Scheme+"://"+u.Host)]
}

// Adds the rktube/auth routes to a router group
func (a *Auth) Register(rg *gin.RouterGroup) {
	rg.GET("/google/login", a.googleLogin)
	rg.GET("/google/callback", a.googleCallback)
	rg.GET("/me", a.RequireUser(), a.me)
	rg.POST("/logout", a.logout)
	rg.POST("/demo", a.demo)
}

// Generates a random 32-byte string
func randomString() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Endpoint Handlers

// ENDPOINT: /auth/me
func (a *Auth) me(c *gin.Context) {
	c.JSON(http.StatusOK, CurrentUser(c))
}

// ENDPOINT: /auth/logout
func (a *Auth) logout(c *gin.Context) {
	a.clearCookie(c, sessionCookie)
	c.Status(http.StatusNoContent)
}

// Cookie helpers.
// Values are signed with the session key
// Any edit to a cookie makes it fail to decode.

func (a *Auth) writeCookie(c *gin.Context, name string, value any, maxAge time.Duration) {

	encoded, err := a.cookies.Encode(name, value)
	if err != nil {
		log.Printf("ERROR auth encode cookie failed: %v", err)
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    encoded,
		Path:     "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,                 // JavaScript can't read it
		Secure:   a.secure,             // only sent over HTTPS
		SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs
	})
}

func (a *Auth) readCookie(c *gin.Context, name string, dst any) error {

	ck, err := c.Request.Cookie(name)
	if err != nil {
		return err
	}

	return a.cookies.Decode(name, ck.Value, dst)
}

func (a *Auth) clearCookie(c *gin.Context, name string) {

	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode,
	})
}
