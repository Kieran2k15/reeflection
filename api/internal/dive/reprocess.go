package dive

// Re-processing: reading the uploaded files again with the current parser and updating the saved dives.
// Used after the parser learns to read something new (e.g. dive locations), so old dives get it too

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// An uploaded file, as recorded on its dives
type StoredFile struct {
	Key      string // S3 key
	Filename string // the name it was uploaded with
	Format   Format
}

// ReprocessResult reports what re-processing did
type ReprocessResult struct {
	Files  int `json:"files"`  // files read again
	Dives  int `json:"dives"`  // dives updated
	Failed int `json:"failed"` // files that couldn't be read or parsed (details in the server log)
}

// ENDPOINT: POST /dive/dives/:id/reprocess
// Reads the file one dive came from again, with the current parser, and updates the dives saved from it
// (the whole file, so any other dives in it too). Deleted dives stay deleted
func (h *Handler) reprocessDive(c *gin.Context) {

	ownerID := auth.Owner(c)
	ctx := c.Request.Context()

	// The file the dive came from
	file, err := h.diveStore.GetDiveFile(ctx, ownerID, c.Param("id"))

	if errors.Is(err, ErrDiveNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "dive not found"})
		return
	}

	if errors.Is(err, ErrNoFile) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "this dive was entered by hand or scanned, so there's no dive computer file to re-process"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive finding the file to reprocess failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not find the dive's file"})
		return
	}

	result := h.reprocessFiles(ctx, ownerID, []StoredFile{file})

	if result.Failed > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not re-process this dive"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ENDPOINT: POST /dive/dives/reprocess
// Reads each of the owner's uploaded files from S3 again, parses it with the current parser,
// and updates the dives saved from it. Deleted dives stay deleted
func (h *Handler) reprocessDives(c *gin.Context) {

	ownerID := auth.Owner(c)
	ctx := c.Request.Context()

	// Get the files list from the divestore
	files, err := h.diveStore.ListFiles(ctx, ownerID)
	if err != nil {
		log.Printf("ERROR dive listing files to reprocess failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list your files"})
		return
	}

	result := h.reprocessFiles(ctx, ownerID, files)

	c.JSON(http.StatusOK, result)
}

// Reads each file again, parses it and updates its saved dives. Shared by both endpoints.
// A file that can't be read, parsed or saved counts as failed, and the rest carry on
func (h *Handler) reprocessFiles(ctx context.Context, ownerID string, files []StoredFile) ReprocessResult {

	var result ReprocessResult

	// For each file, get the full file data and then parse it
	for _, file := range files {

		data, err := h.fileStore.GetFile(ctx, file.Key)
		if err != nil {
			log.Printf("WARNING dive reprocess could not read %s: %v", file.Key, err)
			result.Failed++
			continue
		}

		dives, err := ParseFile(file.Format, data)
		if err != nil {
			log.Printf("WARNING dive reprocess could not parse %s: %v", file.Key, err)
			result.Failed++
			continue
		}

		updated, err := h.diveStore.UpdateDives(ctx, ownerID, file.Key, dives)
		if err != nil {
			log.Printf("ERROR dive reprocess could not update dives from %s: %v", file.Key, err)
			result.Failed++
			continue
		}

		result.Files++
		result.Dives += updated
	}

	log.Printf("INFO dive user %s reprocessed %d files, %d dives, %d failed", ownerID, result.Files, result.Dives, result.Failed)

	return result
}
