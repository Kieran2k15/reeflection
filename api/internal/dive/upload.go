// Uploading dive computer files (POST /dive/dives/upload)

package dive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// UploadResult reports what happened to each uploaded file.
type UploadResult struct {
	Filename string `json:"filename"`
	Format   Format `json:"format"`
	Size     int64  `json:"size"`
	Key      string `json:"key,omitempty"` // where it was stored
	Status   string `json:"status"`        // "stored", "duplicate" or "rejected"
	Dives    int    `json:"dives"`         // how many dives were read from the file
	Error    string `json:"error,omitempty"`
}

// ENDPOINT: POST /dive/dives/upload
// Accepts one or more files in a multipart form field named "files"
// Each file is identified by its contents and stored unchanged.
func (h *Handler) upload(c *gin.Context) {

	// The dives go into the owner's account. Normally the signed in user, unless this is an admin
	ownerID := auth.Owner(c)

	// Reject oversized requests before reading them
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBytes)

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload: " + err.Error()})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": `no files: send them in a form field named "files"`})
		return
	}

	// Loop through each file in the request and store if it's an accepted format
	results := make([]UploadResult, 0, len(files))
	for _, fh := range files {

		res := UploadResult{Filename: fh.Filename, Size: fh.Size, Format: FormatUnknown}

		if fh.Size > maxFileBytes {
			res.Status, res.Error = "rejected", "file too large"
			results = append(results, res)
			continue
		}

		// Read in bytes
		data, err := readFile(fh)
		if err != nil {
			res.Status, res.Error = "rejected", "could not read file"
			results = append(results, res)
			continue
		}

		// Identify the file by its contents
		res.Format = DetectFormat(data)
		if res.Format == FormatUnknown {
			res.Status, res.Error = "rejected", "not a FIT or UDDF file"
			results = append(results, res)
			continue
		}

		// A FIT file has its own, smaller limit (see ParseFile). Checked here too, so it isn't stored
		if res.Format == FormatFIT && len(data) > maxFITBytes {
			res.Status, res.Error = "rejected", "too large for a FIT dive file (a dive is usually under 300 KB)"
			results = append(results, res)
			continue
		}

		// Name the file by a hash of its contents to avoid duplicates
		sum := sha256.Sum256(data)
		res.Key = "uploads/" + ownerID + "/" + hex.EncodeToString(sum[:]) + "." + string(res.Format)

		// Save to S3
		err = h.fileStore.SaveFile(c.Request.Context(), res.Key, data, res.Format.ContentType())

		// Avoids duplicate upload for the same file
		if errors.Is(err, ErrFileExists) {
			res.Status = "duplicate"
		} else if err != nil {
			log.Printf("ERROR dive store failed for %s: %v", res.Key, err)
			res.Key, res.Status, res.Error = "", "rejected", "could not store file"
			results = append(results, res)
			continue
		} else {
			res.Status = "stored"
		}

		// Read the dives out of the file and save them. Also done for duplicates,
		// so files uploaded before dives were saved get their dives too.
		res.Dives, res.Error = h.parseAndSaveDives(c.Request.Context(), ownerID, res, data)

		results = append(results, res)
	}

	c.JSON(http.StatusOK, results)
}

// Reads the dives in an uploaded file and parses/saves them, returns how many there were.
func (h *Handler) parseAndSaveDives(ctx context.Context, userID string, res UploadResult, data []byte) (int, string) {

	dives, err := ParseFile(res.Format, data)
	if err != nil {
		log.Printf("WARNING dive could not read dives from %s: %v", res.Key, err)
		return 0, "file saved, but no dives could be read from it"
	}

	if err := h.diveStore.SaveDives(ctx, userID, res.Key, res.Filename, res.Format, dives); err != nil {
		log.Printf("ERROR dive saving dives from %s failed: %v", res.Key, err)
		return 0, "file saved, but its dives could not be saved"
	}

	// Un-sets the deleted flag should it exist. This is safe to run for all dives in the file, since
	// clearing this flag is all this does.
	// Uses the file key (res.Key) to fetch all dives in this file from the table
	if err := h.diveStore.RestoreDives(ctx, userID, res.Key); err != nil {
		log.Printf("ERROR dive restoring dives from %s failed: %v", res.Key, err)
	}

	return len(dives), ""
}
