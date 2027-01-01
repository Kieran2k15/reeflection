package dive

// AI reflections: a short write-up of one dive by Claude

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

type Reflection struct {
	Text      string    `json:"text"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
}

// Writes a reflection for a dive. ClaudeClient in production, a fake in tests
type ReflectionGenerator interface {
	Reflect(ctx context.Context, dive Dive) (Reflection, error)
}

// Returned by DiveStore.GetReflection when the dive has no reflection yet
var ErrReflectionNotFound = errors.New("reflection not found")

// ENDPOINT: GET /dive/dives/:id/reflection
// The dive's saved reflection for a particular dive
// // Returns 404 if there isn't one yet
func (h *Handler) getReflection(c *gin.Context) {

	reflection, err := h.diveStore.GetReflection(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrReflectionNotFound) || errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "no reflection"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive get reflection failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load reflection"})
		return
	}

	c.JSON(http.StatusOK, reflection)
}

// ENDPOINT: POST /dive/dives/:id/reflection
// Sends the dive to LLM, saves the reflection (replacing any older one) and returns it.
// Requires write access
func (h *Handler) createReflection(c *gin.Context) {

	if h.reflectionGenerator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI reflections aren't set up"})
		return
	}

	ownerID := auth.Owner(c)
	ctx := c.Request.Context()

	// Fetch the dive
	dive, err := h.diveStore.GetDive(ctx, ownerID, c.Param("id"))

	if errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive loading dive for reflection failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dive"})
		return
	}

	// Manual and scanned dives have no profile to reflect on
	if dive.Format == FormatManual || dive.Format == FormatLogbook {
		c.JSON(http.StatusBadRequest, gin.H{"error": "this dive was entered by hand or scanned, so there's no dive profile to reflect on"})
		return
	}

	// Rate limiter for claude API requests
	release, err := h.claudeLimits.start(ctx, "reflection", ownerID, reflectionsPerUserPerDay)
	if err != nil {
		claudeLimitResponse(c, err, fmt.Sprintf("You've reached today's limit of %d reflections. Try again tomorrow", reflectionsPerUserPerDay))
		return
	}
	defer release()

	// Generate a reflection for this dive
	reflection, err := h.reflectionGenerator.Reflect(ctx, dive)
	if err != nil {
		log.Printf("ERROR dive reflection for dive %s failed: %v", dive.ID, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "couldn't get a reflection from Claude"})
		return
	}

	// Save the reflection to DB
	if err := h.diveStore.SaveReflection(ctx, ownerID, dive.ID, reflection); err != nil {
		log.Printf("ERROR dive saving reflection for dive %s failed: %v", dive.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save reflection"})
		return
	}

	log.Printf("INFO dive user %s reflection for dive %s (%s)", ownerID, dive.ID, reflection.Model)
	c.JSON(http.StatusOK, reflection)
}

// Error messages once claude limits are hit
func claudeLimitResponse(c *gin.Context, err error, userMessage string) {
	switch {
	case errors.Is(err, errUserDailyLimit):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": userMessage})
	case errors.Is(err, errDailyLimit):
		log.Printf("WARNING dive the daily limit of %d Claude calls for everyone is reached", claudeCallsPerDay)
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "REEFlection's AI is resting until tomorrow. Try again then"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "busy, try again"})
	}
}
