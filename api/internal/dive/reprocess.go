package dive

// Re-processing: reading the uploaded files again with the current parser and updating the saved dives.
// Used after the parser learns to read something new (e.g. dive locations), so old dives get it too

import (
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

// ENDPOINT: POST /dive/dives/reprocess
// Reads each of the owner's uploaded files from S3 again, parses it with the current parser,
// and updates the dives saved from it. Deleted dives stay deleted
func (h *Handler) reprocess(c *gin.Context) {

	ownerID := auth.Owner(c)
	ctx := c.Request.Context()

	// Get the files list from the divestore
	files, err := h.diveStore.ListFiles(ctx, ownerID)
	if err != nil {
		log.Printf("ERROR dive listing files to reprocess failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list your files"})
		return
	}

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

	c.JSON(http.StatusOK, result)
}
