package auth

// The signed-in user, and how other packages check for one.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Users looks up the rktube user for a login, creating one on first sign-in.
// users.Store does this with the database
type Users interface {
	FindOrCreate(ctx context.Context, provider, providerID, email, name string) (string, error)

	// A user's email and name by rktube ID
	GetUser(ctx context.Context, id string) (email, name string, found bool, err error)
}

// User struct - Will be stored in the signed cookie
type User struct {
	RktubeID string `json:"rktube_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	ReadOnly bool   `json:"read_only,omitempty"`
}

// Checks for valid session cookie (User struct), sets user key if signed in
// This is used by Gin to gatekeep for signed-in users on a per-request basis
func (a *Auth) RequireUser() gin.HandlerFunc {

	return func(c *gin.Context) {

		// Cookies from before RktubeID existed decode with it empty, treat them as signed out
		var u User
		if err := a.readCookie(c, sessionCookie, &u); err != nil || u.RktubeID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not signed in"})
			return
		}

		SetUser(c, u)
		c.Next()
	}
}

// Checks ReadOnly flag to block write access
func RequireWritable() gin.HandlerFunc {

	return func(c *gin.Context) {

		if CurrentUser(c).ReadOnly {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "this session is read-only"})
			return
		}

		c.Next()
	}
}

// Marks the request as signed in as u.
// Used by RequireUser, and by other packages' tests to fake a signed-in user.
func SetUser(c *gin.Context, u User) {
	c.Set(userKey, u)
}

// Rreturns the signed-in user, inside a handler behind RequireUser.
func CurrentUser(c *gin.Context) User {
	return c.MustGet(userKey).(User)
}
