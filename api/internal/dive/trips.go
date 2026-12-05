package dive

// Trips: retrieves a list of dive trips for the user

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

type Trip struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// ENDPOINT: GET /dive/trips
// Gets list of trips for a user
func (h *Handler) getTrips(c *gin.Context) {

	trips, err := h.diveStore.GetTrips(c.Request.Context(), auth.Owner(c))

	if err != nil {
		log.Printf("ERROR dive trips failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load trips"})
		return
	}

	c.JSON(http.StatusOK, trips)
}

// ENDPOINT: GET /dive/trips/:id
// Gets a specific trip by ID for a user
func (h *Handler) getTrip(c *gin.Context) {

	trip, err := h.diveStore.GetTrip(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrTripNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive trip failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load trip"})
		return
	}

	c.JSON(http.StatusOK, trip)
}
