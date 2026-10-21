// Auth package, handles "Sign in with Google" and keeps maintains user sign-in state
//
//	Endpoints:
//
//		GET  /auth/google/login     send the browser to Google's sign-in page
//		GET  /auth/google/callback  Google sends the browser back here
//		GET  /auth/me               who is signed in (401 if nobody)
//		POST /auth/logout           sign out
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/securecookie"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const (
	sessionCookie = "rktube_session"
	stateCookie   = "rktube_state"
	sessionAge    = 30 * 24 * time.Hour // 30 days
	stateAge      = 10 * time.Minute    // 10 minutes
	userKey       = "user"

	googleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

type Config struct {
	BaseURL            string // https://api.rktube.io
	GoogleClientID     string // Stored in rktube.service, passed in
	GoogleClientSecret string // Sekrit, stored in paramaemeter store, passed in
	SessionKey         []byte // for signing, generated in scripts/setup.sh and passed in
}

// User struct - Will be stored in the signed cookie
type User struct {
	ID    string `json:"id"` // This is the Google ID for this user
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Auth struct {
	googleAuthConfig *oauth2.Config
	cookies          *securecookie.SecureCookie
	secure           bool
}

func New(cfg Config) (*Auth, error) {

	// Basic validation of session key
	if len(cfg.SessionKey) < 32 {
		return nil, errors.New("session key must be at least 32 bytes")
	}

	/*
		For reference, Google endpoints:
			https://accounts.google.com/o/oauth2/auth
			https://oauth2.googleapis.com/token
			https://oauth2.googleapis.com/device/code
	*/

	return &Auth{
		googleAuthConfig: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			Endpoint:     endpoints.Google,
			RedirectURL:  cfg.BaseURL + "/auth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
		},
		cookies: securecookie.New(cfg.SessionKey, nil),
		secure:  len(cfg.BaseURL) >= 8 && cfg.BaseURL[:8] == "https://",
	}, nil
}

// Adds the rktube/auth routes to a router group
func (a *Auth) Register(rg *gin.RouterGroup) {
	rg.GET("/google/login", a.login)
	rg.GET("/google/callback", a.callback)
	rg.GET("/me", a.RequireUser(), a.me)
	rg.POST("/logout", a.logout)
}

// Checks for valid session cookie (User struct), sets user key if signed in
// This is used by Gin to gatekeep for signed-in users on a per-request basis
func (a *Auth) RequireUser() gin.HandlerFunc {

	return func(c *gin.Context) {

		var u User
		if err := a.readCookie(c, sessionCookie, &u); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not signed in"})
			return
		}
		c.Set(userKey, u)
		c.Next()
	}
}

// CurrentUser returns the signed-in user, inside a handler behind RequireUser.
func CurrentUser(c *gin.Context) User {
	return c.MustGet(userKey).(User)
}

// Generates a random 32-byte string
func randomString() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Endpoint Handlers

// ENDPOINT: /auth/google/login
// Kicks off login process.
func (a *Auth) login(c *gin.Context) {

	// Generate a random state value and store
	state := randomString()
	a.writeCookie(c, stateCookie, state, stateAge)

	// Redirect to Google
	c.Redirect(http.StatusFound, a.googleAuthConfig.AuthCodeURL(state))
}

// ENDPOINT: /auth/google/callback
// Handler for callback API
func (a *Auth) callback(c *gin.Context) {

	// Read-back the state,must match the one saved previously (in login above)
	var state string
	err := a.readCookie(c, stateCookie, &state)

	// Clear it
	a.clearCookie(c, stateCookie)

	if err != nil || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "login expired or invalid, try again"})
		return
	}

	// Swap the one-time code for an access token (consumes google/rktube client secret)
	token, err := a.googleAuthConfig.Exchange(c.Request.Context(), c.Query("code"))
	if err != nil {
		log.Printf("ERROR auth code exchange failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not complete sign-in"})
		return
	}

	// Fetch Google user info so we can enter logged in state
	u, err := a.fetchGoogleUser(c, token)
	if err != nil {
		log.Printf("ERROR auth userinfo failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not read profile"})
		return
	}

	// Write back the signed-in cookie
	a.writeCookie(c, sessionCookie, u, sessionAge)
	c.Redirect(http.StatusFound, "/auth/me")
}

// ENDPOINT: /auth/me
func (a *Auth) me(c *gin.Context) {
	c.JSON(http.StatusOK, CurrentUser(c))
}

// ENDPOINT: /auth/logout
func (a *Auth) logout(c *gin.Context) {
	a.clearCookie(c, sessionCookie)
	c.Status(http.StatusNoContent)
}

func (a *Auth) fetchGoogleUser(c *gin.Context, token *oauth2.Token) (User, error) {

	// Add the token to requests
	client := a.googleAuthConfig.Client(c.Request.Context(), token)

	resp, err := client.Get(googleUserInfoURL)
	if err != nil {
		return User{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return User{}, errors.New("userinfo returned " + resp.Status)
	}

	var info struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return User{}, err
	}

	u := User{ID: info.Sub, Name: info.Name}
	if info.EmailVerified {
		u.Email = info.Email
	}

	return u, nil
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
