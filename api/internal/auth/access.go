package auth

// Manage access to requests.
//
// Routes that can work on another user's data take an optional ?user parameter
//
//	/dive/dives              dives for the signed-in user
//	/dive/dives?user=<id>    read/write another users data, if the current user has access
//

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	OwnerParam = "user"
	accessKey  = "access"
)

type access struct {
	ownerID  string
	canWrite bool
}

// Returns true if u is on the admin list, and isn't a read-only session
func (a *Auth) isAdmin(u User) bool {
	isListed := a.admins[u.RktubeID]
	return isListed && !u.ReadOnly
}

// Returns true if the user is the owner or an admin
func (a *Auth) canRead(viewer User, ownerID string) bool {
	isOwner := viewer.RktubeID == ownerID
	return isOwner || a.isAdmin(viewer)
}

// Returns write ability, handles read-only case
func (a *Auth) canWrite(viewer User, ownerID string) bool {

	// Read only user (currently only the demo user) - return false
	if viewer.ReadOnly {
		return false
	}

	// Owners can write to their own account
	isOwner := viewer.RktubeID == ownerID

	// Can write if you're the owner OR an admin
	return isOwner || a.isAdmin(viewer)
}

// Returns a handler function that works out whose data the request is about,
// and checks if the signed-in user can see it.
//
// This is called after RequireUser.
func (a *Auth) ResolveOwner() gin.HandlerFunc {

	return func(c *gin.Context) {

		currentUser := CurrentUser(c)

		// Query parameter from the request (?user=<rid>)
		ownerID := c.Query(OwnerParam)

		// CASE: your own data
		if ownerID == "" || ownerID == currentUser.RktubeID {
			SetAccess(c, currentUser.RktubeID, a.canWrite(currentUser, currentUser.RktubeID))
			c.Next()
			return
		}

		// CASE: someone else's data. Not found (rather than forbidden), so nobody can tell which user IDs exist
		if !a.canRead(currentUser, ownerID) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		// Check if owner ID exists
		_, _, found, err := a.users.GetUser(c.Request.Context(), ownerID)
		if err != nil {
			log.Printf("ERROR auth owner lookup failed: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "could not look up user"})
			return
		}

		if !found {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		log.Printf("INFO auth user %s using user %s's data", currentUser.RktubeID, ownerID)

		// Determine if the current user can write to the owner ID
		canWrite := a.canWrite(currentUser, ownerID)

		SetAccess(c, ownerID, canWrite)

		c.Next()
	}
}

// Blocks changes from anyone who can't write to the owner's data.
// Goes after ResolveOwner, on every route that changes data
func RequireWritable() gin.HandlerFunc {

	return func(c *gin.Context) {

		// No ResolveOwner before this (a mistake in the routes): refuse rather than allow
		acc, resolved := c.Get(accessKey)
		canWrite := resolved && acc.(access).canWrite

		if !canWrite {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you can't make changes here"})
			return
		}

		c.Next()
	}
}

// Sets whose data the request is about.
// Exported so other packages' tests can fake ResolveOwner
func SetAccess(c *gin.Context, ownerID string, canWrite bool) {
	c.Set(accessKey, access{ownerID: ownerID, canWrite: canWrite})
}

// Returns the user ID whose data the request is about, inside a handler behind ResolveOwner
func Owner(c *gin.Context) string {
	return c.MustGet(accessKey).(access).ownerID
}
