package dive

// RKTube config endpoints

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type DiveConfig struct {
	GoogleMapsJavascriptKey string `json:"google_maps_javascript_api_key"`
}

// ENDPOINT: GET /dive/config
// Returns a configuration JSON payload for the dive project
func (h *Handler) config(c *gin.Context) {

	config := DiveConfig{GoogleMapsJavascriptKey: h.googleMapsApiKey}

	c.JSON(http.StatusOK, config)
}
