// Dives entered by hand or read from a logbook page (POST /dive/dives/create)

package dive

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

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
