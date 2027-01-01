// A user's dives: listing, reading, changing and deleting them

package dive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// The settings a user can change on a dive
type DiveChanges struct {

	// Main dive data, can be changed individually
	ExcludeFromStats *bool     `json:"exclude_from_stats"`
	SiteName         *string   `json:"site_name"`
	Location         *string   `json:"location"`
	DiveNotes        *string   `json:"dive_notes"`
	TripID           *string   `json:"trip_id"`
	Position         *Position `json:"position"`

	// Main set of details for the dive
	Details *DiveDetails `json:"details"`

	// All basics at once
	Basics *DiveBasics `json:"basics"`

	// Filled in by checkDiveChanges. This isn't sent from client.
	positionArea *string
}

// ENDPOINT: GET /dive/dives, or GET /dive/dives?trip=<id> for one trip's dives
// The signed-in user's dives, newest first, without samples
func (h *Handler) listDives(c *gin.Context) {

	dives, err := h.diveStore.ListDives(c.Request.Context(), auth.Owner(c), c.Query("trip"))
	if err != nil {
		log.Printf("ERROR dive list dives failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dives"})
		return
	}

	c.JSON(http.StatusOK, dives)
}

// ENDPOINT: GET /dive/dives/:id
// One of the signed-in user's dives, with its samples (the depth profile)
func (h *Handler) getDive(c *gin.Context) {

	d, err := h.diveStore.GetDive(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive get dive failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dive"})
		return
	}

	c.JSON(http.StatusOK, d)
}

// ENDPOINT: GET /dive/dives/latest
// Get the latest dive, with its samples
func (h *Handler) getLatestDive(c *gin.Context) {

	// The store picks the latest dive (newest start time) and loads its samples
	d, err := h.diveStore.GetLatestDive(c.Request.Context(), auth.Owner(c))

	// No dives yet
	if errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive get latest dive failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load dive"})
		return
	}

	c.JSON(http.StatusOK, d)
}

// ENDPOINT: DELETE /dive/dives/:id
// Deletes one of the signed-in user's dives.
func (h *Handler) deleteDive(c *gin.Context) {

	deletedCount, err := h.deleteInternal(c.Request.Context(), auth.Owner(c), []string{c.Param("id")})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete dive"})
		return
	}

	// 0 means it wasn't one of this user's visible dives, or wasn't a valid ID
	if deletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	c.Status(http.StatusNoContent)
}

// Checks and cleans the changes a user sent
func checkDiveChanges(changes *DiveChanges) string {

	// Reject requests with nothing sent
	if *changes == (DiveChanges{}) {
		return "send at least one of exclude_from_stats, site_name, location, dive_notes, trip_id, position, details, basics"
	}

	// The basics, checked like a new dive
	if changes.Basics != nil {
		if err := checkBasics(*changes.Basics); err != nil {
			return err.Error()
		}
	}

	// The details, checked and cleaned like a new dive
	if changes.Details != nil {
		if err := checkDetails(changes.Details); err != nil {
			return err.Error()
		}
	}

	// User set a position manually, so get the area for it and append to the struct
	if changes.Position != nil {

		if problem := changes.Position.problem(); problem != "" {
			return problem
		}

		changes.positionArea = changes.Position.area()
	}

	// Input sanitation on the location strings
	if !cleanSentName(changes.SiteName) || !cleanSentName(changes.Location) {
		return fmt.Sprintf("names can be at most %d characters", maxDiveNameLength)
	}

	if !cleanDiveNotes(changes.DiveNotes) {
		return fmt.Sprintf("dive notes can be at most %d characters", maxDiveNotesLength)
	}

	return ""
}

// ENDPOINT: PATCH /dive/dives/:id
// Changes a dive's settings. All fields are optional
func (h *Handler) updateDive(c *gin.Context) {

	var changes DiveChanges

	// Reject requests with unknown fields, and bodies over 64 KB (plenty for a few names)
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&changes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Nothing sent, names or notes too long
	if problem := checkDiveChanges(&changes); problem != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": problem})
		return
	}

	// A dive computer dive's basics come from its file
	if changes.Basics != nil {

		dive, err := h.diveStore.GetDive(c.Request.Context(), auth.Owner(c), c.Param("id"))
		if errors.Is(err, ErrDiveNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
			return
		}

		if err != nil {
			log.Printf("ERROR dive reading a dive to change its basics failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update dive"})
			return
		}

		if !basicsEditable(dive.Format) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "only a dive entered by hand or scanned can have its date, time, depth, dive time, temperature or water changed"})
			return
		}
	}

	err := h.diveStore.UpdateDive(c.Request.Context(), auth.Owner(c), c.Param("id"), changes)

	if errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	if errors.Is(err, ErrTripNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update dive"})
		return
	}

	c.Status(http.StatusNoContent)
}

// ENDPOINT: POST /dive/dives/delete  {"ids": ["...", "..."]}
// Deletes multiple dives at once
// Responds with how many were deleted.
func (h *Handler) deleteDives(c *gin.Context) {

	var req struct {
		IDs []string `json:"ids"`
	}

	// Reject requests with unknown fields, and bodies over 64 KB
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if len(req.IDs) == 0 || len(req.IDs) > maxDeleteIDs {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("send 1 to %d dive ids", maxDeleteIDs)})
		return
	}

	deleted, err := h.deleteInternal(c.Request.Context(), auth.Owner(c), req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete dives"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

// Internal function used by both delete endpoints
// If this dive was the last one showing from its file, the
// file is deleted from S3 too. Otherwise the dive is only hidden
func (h *Handler) deleteInternal(ctx context.Context, userID string, diveIDs []string) (int, error) {

	// Update the DB (may or may not remove the rows from the table)
	deleted, emptiedFiles, err := h.diveStore.DeleteDives(ctx, userID, diveIDs)
	if err != nil {
		log.Printf("ERROR dive delete dives failed: %v", err)
		return 0, err
	}

	// makes a copy of the context that ignores cancellation
	// The DB change is already committed, so finish the S3 cleanup even if the client has gone
	ctx = context.WithoutCancel(ctx)

	// Remove the S3 file for each file that has no associated dives left in the db.
	// The dives are already gone from the database, so a failure here only leaves
	// an unused file behind in S3. Log it rather than fail the request
	for _, key := range emptiedFiles {
		if err := h.fileStore.DeleteFile(ctx, key); err != nil {
			log.Printf("ERROR dive deleting file %s failed: %v", key, err)
		}
	}

	return deleted, nil
}
