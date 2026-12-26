package dive

// Reads a photo of a logbook page with Claude: the dives written on it, for the diver to check before saving
// https://platform.claude.com/docs/en/build-with-claude/vision
// https://platform.claude.com/docs/en/build-with-claude/structured-outputs

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// What Claude is told about the page
//
//go:embed scan_prompt.md
var scanInstructions string

// The shape its answer must have: {"dives": [ScannedDive, ...]}
//
//go:embed scan_schema.json
var scanSchema []byte

// Room for a page of dives, about 500 tokens each
const scanMaxTokens = 4000

// One dive read from a logbook page. nil where it can't be read
type ScannedDive struct {
	Date            *string  `json:"date"`    // "2026-12-11"
	TimeIn          *string  `json:"time_in"` // "11:49", 24-hour
	MaxDepthM       *float64 `json:"max_depth_m"`
	DiveTimeMinutes *float64 `json:"dive_time_minutes"`
	MinTempC        *float64 `json:"min_temp_c"`
	WaterType       *string  `json:"water_type"` // "salt" or "fresh"
	SiteName        *string  `json:"site_name"`
	Notes           *string  `json:"notes"`

	// Where the site roughly is, Claude's guess from the names on the page. Both or neither
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`

	// The details (details.go), in metric
	DiveDetails
}

// The request: the photo, the instructions and the answer's schema
type scanRequest struct {
	Model        string           `json:"model"`
	MaxTokens    int              `json:"max_tokens"`
	Messages     []scanMessage    `json:"messages"`
	OutputConfig scanOutputConfig `json:"output_config"`
}

type scanMessage struct {
	Role    string      `json:"role"`
	Content []scanBlock `json:"content"`
}

// A text block, or an image block with its source
type scanBlock struct {
	Type   string     `json:"type"`
	Text   string     `json:"text,omitempty"`
	Source *scanImage `json:"source,omitempty"`
}

type scanImage struct {
	Type      string `json:"type"`       // "base64"
	MediaType string `json:"media_type"` // ex. "image/jpeg"
	Data      string `json:"data"`
}

type scanOutputConfig struct {
	Format scanFormat `json:"format"`
}

type scanFormat struct {
	Type   string          `json:"type"` // "json_schema"
	Schema json.RawMessage `json:"schema"`
}

// Returns the dives on the page, in metric. An empty list when there are none
func (r *ClaudeClient) ScanLogbook(ctx context.Context, image []byte, mediaType string) ([]ScannedDive, error) {

	body, err := json.Marshal(scanRequest{
		Model:     claudeModel,
		MaxTokens: scanMaxTokens,
		Messages: []scanMessage{{Role: "user", Content: []scanBlock{
			{Type: "image", Source: &scanImage{Type: "base64", MediaType: mediaType, Data: base64.StdEncoding.EncodeToString(image)}},
			{Type: "text", Text: scanInstructions},
		}}},
		OutputConfig: scanOutputConfig{Format: scanFormat{Type: "json_schema", Schema: json.RawMessage(scanSchema)}},
	})

	if err != nil {
		return nil, err
	}

	answer, err := r.send(ctx, body)
	if err != nil {
		return nil, err
	}

	// Cut off part way through, the JSON would be incomplete
	if answer.StopReason == "max_tokens" {
		return nil, fmt.Errorf("claude's reading was cut off at %d tokens", scanMaxTokens)
	}

	// The JSON comes back as the text
	var text strings.Builder
	for _, block := range answer.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}

	var page struct {
		Dives []ScannedDive `json:"dives"`
	}

	if err := json.Unmarshal([]byte(text.String()), &page); err != nil {
		return nil, fmt.Errorf("claude's reading isn't the expected JSON: %w", err)
	}

	// Keep only what the form can show, the rest is left blank
	for i := range page.Dives {
		dive := &page.Dives[i]
		dive.Date = scannedDate(dive.Date)
		dive.TimeIn = scannedTime(dive.TimeIn)
		if dive.WaterType != nil && *dive.WaterType != "salt" && *dive.WaterType != "fresh" {
			dive.WaterType = nil
		}
		dive.Latitude, dive.Longitude = scannedPosition(dive.Latitude, dive.Longitude)
		dropBadChoices(&dive.DiveDetails)
		dropUnwritten(&dive.DiveDetails)
	}

	if page.Dives == nil {
		page.Dives = []ScannedDive{}
	}

	return page.Dives, nil
}

// Date formats Claude sometimes uses instead of YYYY-MM-DD. Not 03/04/2019, which could be March or April
var scannedDateLayouts = []string{"2006-01-02", "2006/01/02", "Jan 2/2006", "Jan 2 2006", "Jan 2, 2006", "January 2, 2006", "2 Jan 2006"}

// The date as YYYY-MM-DD, or nil if it can't be read
func scannedDate(date *string) *string {
	if date == nil {
		return nil
	}
	for _, layout := range scannedDateLayouts {
		if parsed, err := time.Parse(layout, strings.TrimSpace(*date)); err == nil {
			formatted := parsed.Format("2006-01-02")
			return &formatted
		}
	}
	return nil
}

// The time as 24-hour HH:MM, or nil if it can't be read
func scannedTime(clock *string) *string {
	if clock == nil {
		return nil
	}
	for _, layout := range []string{"15:04", "3:04 PM", "3:04PM", "3:04 pm", "3:04pm"} {
		if parsed, err := time.Parse(layout, strings.TrimSpace(*clock)); err == nil {
			formatted := parsed.Format("15:04")
			return &formatted
		}
	}
	return nil
}

// Every scan field is required (optional ones make the schema too complex), so "", 0 and false mean not written.
// A real 0 °C air temperature is lost, which is rare
func dropUnwritten(details *DiveDetails) {
	for _, text := range []**string{&details.Computer, &details.Boat, &details.DiveCenter} {
		if *text != nil && strings.TrimSpace(**text) == "" {
			*text = nil
		}
	}

	numbers := []**float64{&details.AirTempC, &details.SurfaceTempC, &details.VisibilityM, &details.WeightKg,
		&details.CylinderSize, &details.OxygenPercent, &details.HeliumPercent, &details.StartPressureBar, &details.EndPressureBar}
	for _, number := range numbers {
		if *number != nil && **number == 0 {
			*number = nil
		}
	}

	for _, worn := range []**bool{&details.Hood, &details.Gloves, &details.Boots, &details.Vest} {
		if *worn != nil && !**worn {
			*worn = nil
		}
	}
}

// Both halves, on the map, and not 0, 0. Otherwise neither
func scannedPosition(latitude, longitude *float64) (*float64, *float64) {
	if latitude == nil || longitude == nil {
		return nil, nil
	}
	if *latitude < -90 || *latitude > 90 || *longitude < -180 || *longitude > 180 || (*latitude == 0 && *longitude == 0) {
		return nil, nil
	}
	return latitude, longitude
}
