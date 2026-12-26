package dive

// Batch changes for several dives at once

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// ENDPOINT: PATCH /dive/dives
// PATCH for several dives at once
// Response is how many were changed
func (h *Handler) batchUpdateDives(c *gin.Context) {

	var request struct {
		IDs     []string    `json:"ids"`
		Changes DiveChanges `json:"changes"`
	}

	// Reject requests with unknown fields, and bodies over 64 KB
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes))
	decoder.DisallowUnknownFields()

	// Same dive ID limit as batch delete
	if err := decoder.Decode(&request); err != nil || len(request.IDs) == 0 || len(request.IDs) > maxDeleteIDs {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("send 1 to %d dive ids and the changes", maxDeleteIDs)})
		return
	}

	// Details and basics replace every value, which would make all the dives the same
	if request.Changes.Details != nil || request.Changes.Basics != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "details and basics can only be changed one dive at a time"})
		return
	}

	// Nothing to change, names or notes too long (checkDiveChanges)
	if problem := checkDiveChanges(&request.Changes); problem != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": problem})
		return
	}

	updated, err := h.diveStore.BatchUpdateDives(c.Request.Context(), auth.Owner(c), request.IDs, request.Changes)

	if errors.Is(err, ErrTripNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive batch update failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update dives"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"updated": updated})
}
