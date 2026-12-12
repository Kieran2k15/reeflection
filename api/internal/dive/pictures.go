package dive

// Pictures: what a trip can have as its cover

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// A picture a trip can have as its cover: one of the built-in drawings (schema.sql), or later a user's own photo.
// The web app has the drawings, named by ID
type Picture struct {
	ID string `json:"id"`
}

// ENDPOINT: GET /dive/pictures
// The pictures a user can pick for a trip: the built-in drawings, then their own
func (h *Handler) getPictures(c *gin.Context) {

	pictures, err := h.diveStore.GetPictures(c.Request.Context(), auth.Owner(c))

	if err != nil {
		log.Printf("ERROR dive pictures failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load pictures"})
		return
	}

	c.JSON(http.StatusOK, pictures)
}
