// Dive log functionality
package dive

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

const (
	maxRequestBytes = 100 << 20 // 100 MB per upload request
	maxFileBytes    = 20 << 20  // 20 MB per file
	maxFITBytes     = 2 << 20   // 2 MB per FIT file (see ParseFile)
	maxUpdateBytes  = 64 << 10  // 64 KB per edit (PATCH /dive/dives and /dive/dives/:id, POST /dive/dives/create, POST and PATCH /dive/trips)
)

const maxDeleteIDs = 1000

type FileStore interface {
	SaveFile(ctx context.Context, key string, body []byte, contentType string) error
	GetFile(ctx context.Context, key string) ([]byte, error)
	DeleteFile(ctx context.Context, key string) error
	FileExists(ctx context.Context, key string) (bool, error)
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
	claudeLimits        *claudeLimiter // reflections and scans: per user and overall each day, and at once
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
		claudeLimits:        newClaudeLimiter(),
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
	rg.GET("/pictures/:id/hd", func(c *gin.Context) { h.getPicture(c, "_hd") })
	rg.GET("/pictures/:id/sd", func(c *gin.Context) { h.getPicture(c, "_sd") })
	rg.GET("/pictures/:id/thumb", func(c *gin.Context) { h.getPicture(c, "_thumb") })
	rg.DELETE("/pictures/:id", auth.RequireWritable(), h.deletePicture)
	rg.PATCH("/pictures/:id", auth.RequireWritable(), h.updatePicture)
	rg.POST("/pictures", auth.RequireWritable(), h.savePicture)

	// Summary
	rg.GET("/summary", h.getSummary)
}

// nil for a missing or empty string, so an empty name is stored as no name
func nilIfEmpty(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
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
