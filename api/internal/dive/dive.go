// Dive log functionality
package dive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/rktube/internal/auth"
)

const (
	maxRequestBytes = 100 << 20 // 100 MB per upload request
	maxFileBytes    = 20 << 20  // 20 MB per file
)

type Store interface {
	SaveFile(ctx context.Context, key string, body []byte, contentType string) error
}

// Returned by Store.SaveFile when a file with that key is already saved
var ErrFileExists = errors.New("file already exists")

type Handler struct {
	store Store
}

func New(store Store) *Handler {
	return &Handler{store: store}
}

// Register the dive routes
func (h *Handler) Register(rg *gin.RouterGroup, requireUser gin.HandlerFunc) {
	rg.Use(requireUser)
	rg.POST("/upload", h.upload)
}

// UploadResult reports what happened to each uploaded file.
type UploadResult struct {
	Filename string `json:"filename"`
	Format   Format `json:"format"`
	Size     int64  `json:"size"`
	Key      string `json:"key,omitempty"` // where it was stored
	Status   string `json:"status"`        // "stored", "duplicate" or "rejected"
	Error    string `json:"error,omitempty"`
}

// ENDPOINT: POST /dive/upload
// Accepts one or more files in a multipart form field named "files"
// Each file is identified by its contents and stored unchanged.
func (h *Handler) upload(c *gin.Context) {

	user := auth.CurrentUser(c)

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

		// Name the file by a hash of its contents to avoid duplicates
		sum := sha256.Sum256(data)
		res.Key = "uploads/" + user.RktubeID + "/" + hex.EncodeToString(sum[:]) + "." + string(res.Format)

		err = h.store.SaveFile(c.Request.Context(), res.Key, data, res.Format.ContentType())

		// Avoids duplicate upload for the same file
		if errors.Is(err, ErrFileExists) {
			res.Status = "duplicate"
			results = append(results, res)
			continue
		}

		if err != nil {
			log.Printf("ERROR dive store failed for %s: %v", res.Key, err)
			res.Key, res.Status, res.Error = "", "rejected", "could not store file"
			results = append(results, res)
			continue
		}

		res.Status = "stored"
		results = append(results, res)
	}

	c.JSON(http.StatusOK, results)
}

func readFile(fh *multipart.FileHeader) ([]byte, error) {

	f, err := fh.Open()
	if err != nil {
		return nil, err
	}

	defer f.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, io.LimitReader(f, maxFileBytes+1))

	return buf.Bytes(), err
}
