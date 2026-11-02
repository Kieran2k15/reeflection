package auth

// Alternative demo read-only sign-in method, it hands out a normal session for the demo account, marked read-only.
// After that the demo uses the same endpoints as everyone else, and RequireWritable (user.go) stops it

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (

	// The demo account user ID
	demoUserID = "00000000-0000-0000-5afe-00000000dec0"

	// Short session length
	demoAge = 24 * time.Hour
)

// ENDPOINT: POST /auth/demo
// Signs the browser in to the demo account
func (a *Auth) demo(c *gin.Context) {

	// Check that the origin is coming from rktube frontend
	// Prevents any other website from making this request and
	// replacing a valid user session cookie
	requestOrigin := strings.ToLower(c.GetHeader("Origin"))

	if !a.frontends[requestOrigin] {
		c.JSON(http.StatusForbidden, gin.H{"error": "demo sign-in is only available from the app"})
		return
	}

	// Get the demo account info from the pre-populated DB row
	email, name, found, err := a.users.GetUser(c.Request.Context(), demoUserID)
	if err != nil {
		log.Printf("ERROR auth demo account lookup failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not start the demo"})
		return
	}

	if !found {
		log.Printf("ERROR auth demo account %s is missing (db/schema.sql creates it)", demoUserID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not start the demo"})
		return
	}

	u := User{RktubeID: demoUserID, Email: email, Name: name, ReadOnly: true}
	a.writeCookie(c, sessionCookie, u, demoAge)

	c.JSON(http.StatusOK, u)
}
