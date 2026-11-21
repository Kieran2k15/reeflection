// Allows frontends (FRONTEND_URLS) to call the API from the browser.
//
// Browsers don't let JavaScript on one site read responses from another site
// (the same-origin policy). reeflection.ai and api.reeflection.ai are different origins,
// so the API has to say which sites are allowed, with Access-Control-* headers.
// The browser enforces this, curl ignores it. Sign-in (RequireUser) is still
// what protects the API, CORS only decides which web pages can use it.
package cors

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Returns Gin middleware that allows the given frontend URLS
// to access the API with cookies. Any other origin gets no CORS
// headers, so browser can't read the responses
func New(origins []string) gin.HandlerFunc {

	// To lowercase
	allowed := map[string]bool{}
	for _, o := range origins {
		allowed[strings.ToLower(o)] = true
	}

	return func(c *gin.Context) {

		// This forces caches (Cloudflare, browser) to keep a separate copy (of the response) per origin
		c.Writer.Header().Add("Vary", "Origin")

		// Origin == "" -> Most likely curl request or same-origin
		// !allowed -> Not in the approved frontend URL list
		// Nothing to do
		origin := c.GetHeader("Origin")
		if origin == "" || !allowed[strings.ToLower(origin)] {
			c.Next()
			return
		}

		// Update the header
		h := c.Writer.Header()

		// This origin is allowed
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")

		// Before sending non-simple requests, browser may send an OPTIONS request which is handled here
		// Example: request is a DELETE on dives/dive endpoint. This OPTIONS request is sent first to
		// check if the route is allowable.
		// Origin: https://reeflection.ai with header Access-Control-Request-Method: DELETE
		if c.Request.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Set("Access-Control-Max-Age", "600") // browser can reuse the answer for 10 minutes
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
