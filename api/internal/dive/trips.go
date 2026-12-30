package dive

// Trips: retrieves a list of dive trips for the user

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// Returned when a trip name is empty or too long
var tripNameError = fmt.Sprintf("a trip needs a name of at most %d characters", maxDiveNameLength)

type Trip struct {
	Name    string  `json:"name"`
	ID      string  `json:"id"`
	CoverID *string `json:"cover_id"`

	// Generated on read, not stored in DB
	FirstDive  *LocalDate `json:"first_dive"`
	LastDive   *LocalDate `json:"last_dive"`
	DiveCount  int        `json:"dive_count"`
	PhotoCount int        `json:"photo_count"`
}

// The settings a user can change on a trip.
type TripChanges struct {
	Name    *string `json:"name"`
	CoverID *string `json:"cover_id"`
}

// A picture ID
var coverID = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})?$`)

// Sanitize the changes a user sent
func checkTripChanges(changes *TripChanges) string {

	// Reject requests with nothing sent
	if changes.Name == nil && changes.CoverID == nil {
		return "send at least one of name, cover_id"
	}

	if changes.Name != nil && !cleanTripName(changes.Name) {
		return tripNameError
	}

	if changes.CoverID != nil && !coverID.MatchString(*changes.CoverID) {
		return "cover_id is a picture's ID, or empty"
	}

	return ""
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

// ENDPOINT: POST /dive/trips
// Creates a new trip for a user
func (h *Handler) createTrip(c *gin.Context) {

	// Bodies over 64kB are rejected
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes)

	var request Trip
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Check trip name for validity
	if !cleanTripName(&request.Name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": tripNameError})
		return
	}

	trip, err := h.diveStore.CreateTrip(c.Request.Context(), auth.Owner(c), request.Name)
	if err != nil {
		log.Printf("ERROR dive create trip failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create trip"})
		return
	}

	// 201 and return trip
	c.JSON(http.StatusCreated, trip)
}

// ENDPOINT: DELETE /dive/trips/:id
func (h *Handler) deleteTrip(c *gin.Context) {

	err := h.diveStore.DeleteTrip(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrTripNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive delete trip failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete trip"})
		return
	}

	c.Status(http.StatusNoContent)
}

// ENDPOINT: PATCH /dive/trips/:id
// Renames a trip or changes its cover picture. All fields are optional
func (h *Handler) updateTrip(c *gin.Context) {

	var changes TripChanges

	// Bodies over 64kB are rejected
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes)

	if err := c.ShouldBindJSON(&changes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Nothing sent, a bad name or a bad cover
	if problem := checkTripChanges(&changes); problem != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": problem})
		return
	}

	err := h.diveStore.UpdateTrip(c.Request.Context(), auth.Owner(c), c.Param("id"), changes)

	if errors.Is(err, ErrTripNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}

	// Another user's picture, or no such picture
	if errors.Is(err, ErrPictureNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "picture not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive update trip failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update trip"})
		return
	}

	c.Status(http.StatusNoContent)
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
