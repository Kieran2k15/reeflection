// Dive log functionality
package dive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

const (
	maxRequestBytes = 100 << 20 // 100 MB per upload request
	maxFileBytes    = 20 << 20  // 20 MB per file
	maxUpdateBytes  = 64 << 10  // 64 KB per edit (PATCH /dive/dives and /dive/dives/:id, POST /dive/dives/create, POST and PATCH /dive/trips)
)

const maxDeleteIDs = 1000

type FileStore interface {
	SaveFile(ctx context.Context, key string, body []byte, contentType string) error
	GetFile(ctx context.Context, key string) ([]byte, error)
	DeleteFile(ctx context.Context, key string) error
	FileExists(ctx context.Context, key string) (bool, error)
}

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

type NewDive struct {
	DiveDate        *LocalDate `json:"dive_date"`
	DiveTime        *ClockTime `json:"dive_time"` // nil if not logged
	DurationSeconds *int       `json:"duration_seconds"`
	MaxDepthM       *float64   `json:"max_depth_m"`
	MinTempC        *float64   `json:"min_temp_c"`
	WaterType       *string    `json:"water_type"` // "salt" or "fresh"
	SiteName        *string    `json:"site_name"`
	Location        *string    `json:"location"`
	DiveNotes       *string    `json:"dive_notes"`
	Position        *Position  `json:"position"`
	DiveDetails                // optional (details.go)

	// Scanned: the photo's key, and the dive's place on the page
	LogbookScanKey   *string `json:"logbook_scan_key"`
	LogbookScanIndex *int    `json:"logbook_scan_index"`
}

// Returned by FileStore.SaveFile when a file with that key is already saved
var ErrFileExists = errors.New("file already exists")

// DB interface for parsed dive data
type DiveStore interface {

	// Dives
	CreateDive(ctx context.Context, userID string, dive Dive, photo *LogbookScan) (string, error) // returns the new dive's ID. photo is nil if typed in
	SaveDives(ctx context.Context, userID, fileKey, filename string, format Format, dives []Dive) error
	ListDives(ctx context.Context, userID, tripID string) ([]Dive, error) // tripID "" for all dives
	GetDive(ctx context.Context, userID, diveID string) (Dive, error)
	DiveExists(ctx context.Context, userID, diveID string) (bool, error)
	UpdateDive(ctx context.Context, userID, diveID string, changes DiveChanges) error
	BatchUpdateDives(ctx context.Context, userID string, diveIDs []string, changes DiveChanges) (updated int, err error)
	GetLatestDive(ctx context.Context, userID string) (Dive, error)
	DeleteDives(ctx context.Context, userID string, diveIDs []string) (deletedCount int, emptiedFiles []string, err error)
	RestoreDives(ctx context.Context, userID, fileKey string) error
	GetDiveFile(ctx context.Context, userID, diveID string) (StoredFile, error)
	GetLogbookScan(ctx context.Context, userID, diveID string) (string, error)                // the logbook photo's key, ErrNoFile if not scanned
	SavedFromLogbookScan(ctx context.Context, userID, scanKey string) (map[int]string, error) // dive IDs by place on the page
	ListFiles(ctx context.Context, userID string) ([]StoredFile, error)
	UpdateDives(ctx context.Context, userID, fileKey string, dives []Dive) (updated int, err error)

	// Reflections
	GetReflection(ctx context.Context, userID, diveID string) (Reflection, error)
	SaveReflection(ctx context.Context, userID, diveID string, reflection Reflection) error

	// Summary
	GetSummary(ctx context.Context, userID string) (DiveSummary, error)

	// Trips
	GetTrips(ctx context.Context, userID string) ([]Trip, error)
	GetTrip(ctx context.Context, userID, tripID string) (Trip, error)
	TripExists(ctx context.Context, userID, tripID string) (bool, error)
	CreateTrip(ctx context.Context, userID, name string) (Trip, error)
	DeleteTrip(ctx context.Context, userID string, tripID string) error
	UpdateTrip(ctx context.Context, userID, tripID string, changes TripChanges) error

	// Drawings
	GetDrawings(ctx context.Context) ([]Drawing, error)

	// Pictures
	GetPictures(ctx context.Context, userID string, filter PictureFilter) ([]Picture, error)
	GetPicture(ctx context.Context, userID string, pictureID string) (Picture, error)
	DeletePicture(ctx context.Context, userID string, pictureID string) error
	UpdatePicture(ctx context.Context, userID, pictureID string, changes PictureChanges) error
	FindPictureByOriginalHash(ctx context.Context, userID, originalSHA256 string) (*Picture, error)
	CreatePicture(ctx context.Context, userID string, picture NewPicture) error
}

type Handler struct {
	fileStore           FileStore
	diveStore           DiveStore
	googleMapsApiKey    string
	reflectionGenerator ReflectionGenerator
	logbookScanner      LogbookScanner
}

func New(fileStore FileStore,
	diveStore DiveStore,
	reflectionGenerator ReflectionGenerator,
	logbookScanner LogbookScanner,
	googleMapsApiKey string) *Handler {

	return &Handler{
		fileStore:           fileStore,
		diveStore:           diveStore,
		reflectionGenerator: reflectionGenerator,
		logbookScanner:      logbookScanner,
		googleMapsApiKey:    googleMapsApiKey,
	}
}

// Register the dive routes
// requireUser: the request must be signed in
// resolveOwner: works out whose dives the request is about, and checks access
func (h *Handler) Register(rg *gin.RouterGroup, requireUser, resolveOwner gin.HandlerFunc) {

	// All of these require a user, and work on the owner's dives (auth.Owner): your own (/dive/dives),
	// or another user's (/dive/dives?user=<id>) for those allowed to see them, e.g. an admin loading the demo account
	rg.Use(requireUser, resolveOwner)

	// Config
	rg.GET("/config", h.config)

	// Dives
	rg.GET("/dives", h.listDives)
	rg.GET("/dives/latest", h.getLatestDive)
	rg.GET("/dives/:id", h.getDive)
	rg.GET("/dives/:id/logbook-scan", h.getLogbookScan)
	rg.PATCH("/dives", auth.RequireWritable(), h.batchUpdateDives)
	rg.PATCH("/dives/:id", auth.RequireWritable(), h.updateDive)
	rg.DELETE("/dives/:id", auth.RequireWritable(), h.deleteDive)
	rg.POST("/dives/delete", auth.RequireWritable(), h.deleteDives)
	rg.POST("/dives/reprocess", auth.RequireWritable(), h.reprocessDives)
	rg.POST("/dives/:id/reprocess", auth.RequireWritable(), h.reprocessDive)
	rg.POST("/dives/upload", auth.RequireWritable(), h.upload)
	rg.POST("/dives/create", auth.RequireWritable(), h.createDive)
	rg.POST("/dives/scan", auth.RequireWritable(), h.scanLogbook)

	// Reflection
	rg.GET("/dives/:id/reflection", h.getReflection)
	rg.POST("/dives/:id/reflection", auth.RequireWritable(), h.createReflection)

	// Trips
	rg.GET("/trips", h.getTrips)
	rg.POST("/trips", auth.RequireWritable(), h.createTrip)
	rg.PATCH("/trips/:id", auth.RequireWritable(), h.updateTrip)
	rg.DELETE("/trips/:id", auth.RequireWritable(), h.deleteTrip)
	rg.GET("/trips/:id", h.getTrip)

	// Drawings
	rg.GET("/drawings", h.getDrawings)

	// Pictures
	rg.GET("/pictures", h.getPictures)
	rg.GET("/pictures/:id", h.getPictureDetails)
	rg.GET("/pictures/:id/full", func(c *gin.Context) { h.getPicture(c, false) })
	rg.GET("/pictures/:id/thumb", func(c *gin.Context) { h.getPicture(c, true) })
	rg.DELETE("/pictures/:id", auth.RequireWritable(), h.deletePicture)
	rg.PATCH("/pictures/:id", auth.RequireWritable(), h.updatePicture)
	rg.POST("/pictures", auth.RequireWritable(), h.savePicture)

	// Summary
	rg.GET("/summary", h.getSummary)
}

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

// ENDPOINT: POST /dive/dives/create
// Adds a dive entered by hand, or read from a logbook page (logbook_scan_key and logbook_scan_index from POST /dive/dives/scan).
// dive_date, duration_seconds and max_depth_m are required, the rest optional. Returns the new dive's ID
func (h *Handler) createDive(c *gin.Context) {

	var newDive NewDive

	// Reject requests with unknown fields, and bodies over 64 KB (plenty for a dive and its notes)
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxUpdateBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&newDive); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	dive, err := h.diveForNewDive(newDive)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid dive: %s", err.Error())})
		return
	}

	// The logbook page it was read from, if any
	photo, err := logbookScanForNewDive(newDive, auth.Owner(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid dive: %s", err.Error())})
		return
	}

	// The photo goes with the page's last saved dive, so a scan still open can be left with none
	if photo != nil {

		exists, err := h.fileStore.FileExists(c.Request.Context(), photo.Key)

		if err != nil {
			log.Printf("ERROR dive checking logbook photo %s failed: %v", photo.Key, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create dive"})
			return
		}

		if !exists {
			c.JSON(http.StatusConflict, gin.H{"error": "this page's photo was removed when its last saved dive was deleted. Scan the page again to save this dive"})
			return
		}
	}

	id, err := h.diveStore.CreateDive(c.Request.Context(), auth.Owner(c), dive, photo)

	if errors.Is(err, ErrDiveExists) {
		c.JSON(http.StatusConflict, gin.H{"error": "that dive from the page is already saved"})
		return
	}

	if err != nil {
		log.Printf("ERROR dive creating a dive failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create dive"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// Limits on a dive entered by hand, wide enough for any real dive
const (
	maxNewDiveSeconds = 24 * 60 * 60 // a day
	maxNewDiveDepthM  = 350.0        // deeper than the scuba depth record (332 m)
	minNewDiveTempC   = -5.0         // salt water freezes around -2 °C
	maxNewDiveTempC   = 45.0         // hot springs
)

// The earliest a dive entered by hand can be, to catch typos like the year 0201. Scuba as we know it started in the 1940s
var minNewDiveStart = time.Date(1940, 1, 1, 0, 0, 0, 0, time.UTC)

// Checks a dive entered by hand and makes a Dive from it. Names and notes are cleaned, and empty ones left out
func (h *Handler) diveForNewDive(newDive NewDive) (Dive, error) {

	// The basics (dive_basics.go)
	basics := DiveBasics{
		DiveDate:        newDive.DiveDate,
		DiveTime:        newDive.DiveTime,
		DurationSeconds: newDive.DurationSeconds,
		MaxDepthM:       newDive.MaxDepthM,
		MinTempC:        newDive.MinTempC,
		WaterType:       newDive.WaterType}

	if err := checkBasics(basics); err != nil {
		return Dive{}, err
	}

	// Names and notes, cleaned the same way as when they're changed
	if !cleanSentName(newDive.SiteName) || !cleanSentName(newDive.Location) {
		return Dive{}, fmt.Errorf("names can be at most %d characters", maxDiveNameLength)
	}

	if !cleanDiveNotes(newDive.DiveNotes) {
		return Dive{}, fmt.Errorf("dive notes can be at most %d characters", maxDiveNotesLength)
	}

	if err := checkDetails(&newDive.DiveDetails); err != nil {
		return Dive{}, err
	}

	// Position
	if newDive.Position != nil {

		if problem := newDive.Position.problem(); problem != "" {
			return Dive{}, errors.New(problem)
		}

		if newDive.Position.clears() {
			newDive.Position = nil
		}
	}

	return Dive{
		DiveDate:        *newDive.DiveDate,
		DiveTime:        newDive.DiveTime,
		DurationSeconds: *newDive.DurationSeconds,
		MaxDepthM:       *newDive.MaxDepthM,
		MinTempC:        newDive.MinTempC,
		WaterType:       newDive.WaterType,
		SiteName:        nilIfEmpty(newDive.SiteName),
		Location:        nilIfEmpty(newDive.Location),
		DiveNotes:       nilIfEmpty(newDive.DiveNotes),
		Position:        newDive.Position,
		DiveDetails:     newDive.DiveDetails,
		Format:          FormatManual,
	}, nil
}

// nil for a missing or empty string, so an empty name is stored as no name
func nilIfEmpty(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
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

	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 || len(req.IDs) > maxDeleteIDs {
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
