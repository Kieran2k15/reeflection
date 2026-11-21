package dive

// Summary: totals and records across all of the user's dives, for the Summary page

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// Dives longer than this count as "real" dives in the totals (20 minutes)
const countedDiveSeconds = 20 * 60

// Dives at least this deep count as deep dives (past the 18 m Open Water limit)
const deepDiveM = 30.0

type DiveSummary struct {
	TotalDives        int         `json:"total_dives"`
	TotalYearDives    int         `json:"total_year_dives"`
	TotalCountedDives int         `json:"total_counted_dives"` // longer than 20 minutes
	TotalSeconds      int         `json:"total_seconds"`
	Deepest           *DiveRecord `json:"deepest"`
	Longest           *DiveRecord `json:"longest"`
	Coldest           *DiveRecord `json:"coldest"`
	Warmest           *DiveRecord `json:"warmest"`
	DeepDivesCount    int         `json:"deep_dives_count"`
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
