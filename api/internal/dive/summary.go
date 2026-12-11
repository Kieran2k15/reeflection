package dive

// Summary: totals and records across all of the user's dives, for the Summary page

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// Dives longer than this count as "real" dives in the totals (20 minutes)
const countedDiveSeconds = 20 * 60

// Dives at least this deep count as deep dives (past the 18 m Open Water limit)
const deepDiveM = 30.0

type DiveSummary struct {
	TotalDives        int          `json:"total_dives"`
	TotalYearDives    int          `json:"total_year_dives"`
	TotalCountedDives int          `json:"total_counted_dives"` // longer than 20 minutes
	TotalDecoDives    int          `json:"total_deco_dives"`
	TotalSeconds      int          `json:"total_seconds"`
	Deepest           *DiveRecord  `json:"deepest"`
	Longest           *DiveRecord  `json:"longest"`
	Coldest           *DiveRecord  `json:"coldest"`
	Warmest           *DiveRecord  `json:"warmest"`
	DeepDivesCount    int          `json:"deep_dives_count"`
	AverageMaxDepth   float64      `json:"average_max_depth_m"`
	AverageDuration   float64      `json:"average_duration_s"`
	DivesByMonth      []MonthCount `json:"dives_by_month"`

	// From the dive computer's settings and summary
	SaltWaterDives          int         `json:"salt_water_dives"`
	FreshWaterDives         int         `json:"fresh_water_dives"`
	EN13319WaterDives       int         `json:"en13319_water_dives"`
	ShortestSurfaceInterval *DiveRecord `json:"shortest_surface_interval"`
	LongestSurfaceInterval  *DiveRecord `json:"longest_surface_interval"`

	// Safety metrics
	CleanDives      int `json:"clean_dives"` // no warn or critical flags
	StopNeededDives int `json:"stop_needed_dives"`
	MissedStopDives int `json:"missed_stop_dives"`
	ShortStopDives  int `json:"short_stop_dives"`
	FastAscentDives int `json:"fast_ascent_dives"` // fast or critical, not slightly fast

	Countries int `json:"countries"`
	Regions   int `json:"regions"`
	Trips     int `json:"trips"`
}

type DiveRecord struct {
	DiveID string  `json:"dive_id"`
	Value  float64 `json:"value"`
}

// ENDPOINT: GET /dive/summary
// Summary data across all dives
func (h *Handler) getSummary(c *gin.Context) {

	summary, err := h.diveStore.GetSummary(c.Request.Context(), auth.Owner(c))

	if err != nil {
		log.Printf("ERROR dive summary failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load summary"})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// Number of dives in one month, for the dives by month chart
type MonthCount struct {
	Month     string `json:"month"` // "2026-03"
	DiveCount int    `json:"dive_count"`
}

func lastTwelveMonths(now time.Time) []string {

	// Day 1 avoids AddDate skipping a month (ex. Jan 31 + 1 month is Mar 3)
	first := time.Date(now.Year(), now.Month()-11, 1, 0, 0, 0, 0, time.UTC)

	months := make([]string, 12)
	for i := range months {
		months[i] = first.AddDate(0, i, 0).Format("2006-01")
	}

	return months
}
