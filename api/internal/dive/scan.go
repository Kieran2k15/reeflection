package dive

// Scanning a photo of a logbook page into dives to check, before they're saved

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// The browser shrinks photos to about 2000 px first
const maxPhotoBytes = 5 << 20

// The photo types Claude reads, and the extension each is saved with
var photoExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

// Reads the dives on a logbook photo (ClaudeClient, or a fake in tests)
type LogbookScanner interface {
	ScanLogbook(ctx context.Context, image []byte, mediaType string) ([]ScannedDive, error)
}

// The logbook page a dive was read from: the photo's S3 key, and which dive on the page (from 0)
type LogbookScan struct {
	Key   string
	Index int
}

// POST /dive/dives/scan's answer. SavedDiveIDs lines up with Dives: an ID if already saved from this photo
type ScanResult struct {
	LogbookScanKey string        `json:"logbook_scan_key"`
	Dives          []ScannedDive `json:"dives"`
	SavedDiveIDs   []*string     `json:"saved_dive_ids"`
}

// ENDPOINT: POST /dive/dives/scan
// Reads the dives on a logbook page photo (form field "photo") for the diver to check and save.
// The photo is kept when it has dives. One whose dives are never saved stays behind (TODO: clean up)
func (h *Handler) scanLogbook(c *gin.Context) {

	ownerID := auth.Owner(c)

	// One photo, at most maxPhotoBytes
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxPhotoBytes+(1<<20))
	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": `no photo: send it in a form field named "photo", at most 5 MB`})
		return
	}

	if file.Size > maxPhotoBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the photo is too big, at most 5 MB"})
		return
	}

	data, err := readFile(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read the photo"})
		return
	}

	// What it is, from its contents rather than its name
	mediaType := http.DetectContentType(data)
	extension, ok := photoExtensions[mediaType]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send a JPEG, PNG or WebP photo"})
		return
	}

	// Checked after reading the photo: answering mid-upload shows as a bare 502 behind a proxy
	if h.logbookScanner == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "logbook scanning isn't set up"})
		return
	}

	// Named by its contents, like dive files
	sum := sha256.Sum256(data)
	key := logbookPrefix(ownerID) + hex.EncodeToString(sum[:]) + "." + extension

	// Rate limiter for claude API requests
	release, err := h.claudeLimits.start(c.Request.Context(), "scan", ownerID, scansPerUserPerDay)
	if err != nil {
		claudeLimitResponse(c, err, fmt.Sprintf("You've reached today's limit of %d logbook pages. Try again tomorrow", scansPerUserPerDay))
		return
	}
	defer release()

	dives, err := h.logbookScanner.ScanLogbook(c.Request.Context(), data, mediaType)
	if err != nil {
		log.Printf("ERROR dive scanning logbook photo %s failed: %v", key, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not read the page, try again"})
		return
	}

	// For the log: dives read, and how many have a position
	placed := 0
	for _, dive := range dives {
		if dive.Latitude != nil {
			placed++
		}
	}
	log.Printf("INFO dive user %s scanned logbook photo %s: %d dives, %d with a position", ownerID, key, len(dives), placed)

	// Kept only when it has dives
	if len(dives) > 0 {
		if err := h.fileStore.SaveFile(c.Request.Context(), key, data, mediaType); err != nil && !errors.Is(err, ErrFileExists) {
			log.Printf("ERROR dive saving logbook photo %s failed: %v", key, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save the photo"})
			return
		}
	}

	c.JSON(http.StatusOK, ScanResult{LogbookScanKey: key, Dives: dives, SavedDiveIDs: h.savedDiveIDs(c.Request.Context(), ownerID, key, len(dives))})
}

// IDs of dives already saved from this photo, by place on the page. A failed lookup shows none saved
func (h *Handler) savedDiveIDs(ctx context.Context, ownerID, scanKey string, count int) []*string {

	ids := make([]*string, count)

	saved, err := h.diveStore.SavedFromLogbookScan(ctx, ownerID, scanKey)
	if err != nil {
		log.Printf("WARNING dive finding dives saved from logbook photo %s failed: %v", scanKey, err)
		return ids
	}

	for index, id := range saved {
		if index >= 0 && index < count {
			ids[index] = &id
		}
	}

	return ids
}

// Where a user's logbook photos are saved in S3
func logbookPrefix(ownerID string) string {
	return "uploads/" + ownerID + "/logbook/"
}

// The photo a new dive was scanned from, or nil if typed in
func logbookScanForNewDive(newDive NewDive, ownerID string) (*LogbookScan, error) {

	if newDive.LogbookScanKey == nil && newDive.LogbookScanIndex == nil {
		return nil, nil
	}

	if newDive.LogbookScanKey == nil || newDive.LogbookScanIndex == nil {
		return nil, errors.New("send both logbook_scan_key and logbook_scan_index, or neither")
	}

	// Only the owner's own photos
	key := *newDive.LogbookScanKey
	if !strings.HasPrefix(key, logbookPrefix(ownerID)) || strings.Contains(key, "..") {
		return nil, errors.New("logbook_scan_key isn't one of your logbook photos")
	}

	if *newDive.LogbookScanIndex < 0 || *newDive.LogbookScanIndex >= maxDivesPerPage {
		return nil, fmt.Errorf("logbook_scan_index must be from 0 to %d", maxDivesPerPage-1)
	}

	return &LogbookScan{Key: key, Index: *newDive.LogbookScanIndex}, nil
}

// More than any logbook page holds
const maxDivesPerPage = 20

// ENDPOINT: GET /dive/dives/:id/logbook-scan
// The logbook photo a dive was scanned from
func (h *Handler) getLogbookScan(c *gin.Context) {

	key, err := h.diveStore.GetLogbookScan(c.Request.Context(), auth.Owner(c), c.Param("id"))

	if errors.Is(err, ErrDiveNotFound) || errors.Is(err, ErrNoFile) {
		c.JSON(http.StatusNotFound, gin.H{"error": "no logbook photo for this dive"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive finding the logbook photo failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not find the photo"})
		return
	}

	data, err := h.fileStore.GetFile(c.Request.Context(), key)
	if err != nil {
		log.Printf("ERROR dive reading logbook photo %s failed: %v", key, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read the photo"})
		return
	}

	// Named by its contents, so it never changes
	c.Header("Cache-Control", "private, max-age=86400")
	c.Data(http.StatusOK, http.DetectContentType(data), data)
}
