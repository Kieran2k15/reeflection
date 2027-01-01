package auth

// Sign in with Google

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

// Google's endpoint for reading the signed-in person's profile
const googleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"

// User info from google
type googleUser struct {
	GoogleID string // Google's ID for this person, never changes
	Email    string // empty if Google hasn't verified it
	Name     string
}

// Builds the OAuth settings for Google from our config
func newGoogleConfig(cfg Config) *oauth2.Config {

	/*
		For reference, Google endpoints:
			https://accounts.google.com/o/oauth2/auth
			https://oauth2.googleapis.com/token
			https://oauth2.googleapis.com/device/code
	*/

	return &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		Endpoint:     endpoints.Google,
		RedirectURL:  cfg.BaseURL + "/auth/google/callback",
		Scopes:       []string{"openid", "email", "profile"},
	}
}

// Kept in the state cookie between login and callback
type loginState struct {
	State    string // random, Google sends it back unchanged, proves the callback is for this browser's login
	ReturnTo string // the frontend page to go back to afterwards, "" means /auth/me
}

// ENDPOINT: /auth/google/login?return_to=https://reeflection.ai/
// Kicks off login process. Return address is specified, must match endpoint list
func (a *Auth) googleLogin(c *gin.Context) {

	returnTo := c.Query("return_to")
	if returnTo != "" && !a.allowedReturnTo(returnTo) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "return_to is not an allowed frontend"})
		return
	}

	// Generate a random state value and store it, with where to go afterwards
	ls := loginState{State: randomString(), ReturnTo: returnTo}
	a.writeCookie(c, stateCookie, ls, stateAge)

	// Redirect to Google
	c.Redirect(http.StatusFound, a.googleAuthConfig.AuthCodeURL(ls.State))
}

// ENDPOINT: /auth/google/callback
// Handler for callback API
func (a *Auth) googleCallback(c *gin.Context) {

	// Read-back the state,must match the one saved previously (in googleLogin above)
	var ls loginState
	err := a.readCookie(c, stateCookie, &ls)

	// Clear it
	a.clearCookie(c, stateCookie)

	if err != nil || ls.State == "" || c.Query("state") != ls.State {
		c.JSON(http.StatusBadRequest, gin.H{"error": "login expired or invalid, try again"})
		return
	}

	// Swap the one-time code for an access token (consumes google/rktube client secret from parameter store)
	token, err := a.googleAuthConfig.Exchange(c.Request.Context(), c.Query("code"))
	if err != nil {
		log.Printf("ERROR auth code exchange failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not complete sign-in"})
		return
	}

	// Fetch Google user info so we can enter logged in state
	g, err := a.fetchGoogleUser(c, token)
	if err != nil {
		log.Printf("ERROR auth userinfo failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not read profile"})
		return
	}

	// Find this person's rktube user ID, if it doesn't exist yet, make one
	// This is the db access bit
	rktubeID, created, err := a.users.FindOrCreate(c.Request.Context(), "google", g.GoogleID, g.Email, g.Name)
	if err != nil {
		log.Printf("ERROR auth find or create user failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not complete sign-in"})
		return
	}

	// Create User struct with the rktube ID/email/name
	u := User{RktubeID: rktubeID, Email: g.Email, Name: g.Name}

	// Someone new: the sign-up alert, if there is one
	if created && a.onSignUp != nil {
		a.onSignUp(u, "google")
	}

	// Write back the signed-in cookie
	a.writeCookie(c, sessionCookie, u, sessionAge)

	// Back to the frontend
	if ls.ReturnTo == "" {
		ls.ReturnTo = "/auth/me"
	}

	c.Redirect(http.StatusFound, ls.ReturnTo)
}

func (a *Auth) fetchGoogleUser(c *gin.Context, token *oauth2.Token) (googleUser, error) {

	// Add the token to requests
	client := a.googleAuthConfig.Client(c.Request.Context(), token)

	resp, err := client.Get(googleUserInfoURL)
	if err != nil {
		return googleUser{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return googleUser{}, errors.New("userinfo returned " + resp.Status)
	}

	var info struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return googleUser{}, err
	}

	g := googleUser{GoogleID: info.Sub, Name: info.Name}
	if info.EmailVerified {
		g.Email = info.Email
	}

	return g, nil
}
