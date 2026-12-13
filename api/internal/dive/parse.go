package dive

// Reading dives out of uploaded files. Each format gets its own small parser,
// and they all produce the same Dive struct.

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/Kieran2k15/reeflection/internal/places"
)

type Dive struct {
	ID                     string          `json:"id"`
	StartTimeUTC           *time.Time      `json:"start_time_utc"`
	UTCOffsetS             *int            `json:"utc_offset_s"`
	StartTimeLocal         LocalTime       `json:"start_time_local"`
	DurationSeconds        int             `json:"duration_seconds"`
	MaxDepthM              float64         `json:"max_depth_m"`
	MinTempC               *float64        `json:"min_temp_c"`
	Format                 Format          `json:"format"`
	Filename               string          `json:"filename"`
	StartLatitude          *float64        `json:"start_latitude"`
	StartLongitude         *float64        `json:"start_longitude"`
	EndLatitude            *float64        `json:"end_latitude"`
	EndLongitude           *float64        `json:"end_longitude"`
	SiteName               *string         `json:"site_name"`
	Location               *string         `json:"location"`
	ExcludeFromStats       bool            `json:"exclude_from_stats"`
	DiveNotes              *string         `json:"dive_notes"`
	WaterType              *string         `json:"water_type"`         // fresh, salt, en13319 or custom
	WaterDensity           *float64        `json:"water_density"`      // kg/m³, the number behind the water type
	SurfaceIntervalSeconds *int            `json:"surface_interval_s"` // since the end of the previous dive
	TripID                 *string         `json:"trip_id"`            // nil if the dive isn't in a trip
	Position               *Position       `json:"position"`           // manual position set by user
	Samples                []Sample        `json:"samples,omitempty"`
	Highlights             []DiveHighlight `json:"highlights,omitempty"`
	Events                 []DiveEvent     `json:"events,omitempty"`
	Flags                  []DiveFlag      `json:"flags,omitempty"`
}

type LocalTime struct{ time.Time }

const localTimeLayout = "2006-01-02T15:04:05"

func (t LocalTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.Format(localTimeLayout))
}

func (t *LocalTime) UnmarshalJSON(b []byte) error {

	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	parsed, err := time.Parse(localTimeLayout, s)
	t.Time = parsed
	return err
}

// Converts UTC time to local time by applying the timezone offset
func localFromUTC(utc time.Time, offsetS *int) LocalTime {

	if offsetS == nil {
		return LocalTime{utc.UTC()}
	}

	return LocalTime{utc.UTC().Add(time.Duration(*offsetS) * time.Second)}
}

// Dive profile sample point
type Sample struct {
	Seconds       int                  `json:"t"`
	DepthM        float64              `json:"depth_m"`
	TempC         *float64             `json:"temp_c,omitempty"`
	PPO2Bar       *float64             `json:"ppo2_bar,omitempty"`
	NDLSeconds    *float64             `json:"ndl_s,omitempty"`
	TankPressures []SampleTankPressure `json:"tank_pressures,omitempty"`
}

type SampleTankPressure struct {
	Ref      string  `json:"ref"` // Tank ID, Shearwater is "T1"
	Pressure float64 `json:"pressure_bar"`
}

// Reads every dive in a file. FIT files hold one dive, UDDF files can hold many.
func ParseFile(format Format, data []byte) ([]Dive, error) {

	var dives []Dive
	var err error

	switch format {
	case FormatFIT:
		dives, err = parseFIT(data)
	case FormatUDDF:
		dives, err = parseUDDF(data)
	default:
		return nil, fmt.Errorf("can't parse %s files", format)
	}

	if err != nil {
		return nil, err
	}

	// Analyze the samples for highlights
	// Safety stop, ascent and descent rates, maybe more
	// in the future.
	for i := range dives {
		dives[i].Highlights = analyzeSamples(dives[i].Samples)

		// Use pre-generated location if the dive log itself doesn't provide one
		if dives[i].Location == nil {
			dives[i].Location = diveArea(dives[i])
		}
	}

	return dives, nil
}

// The region and country a dive was in
// Uses the entry position if possible, exit if not.
// If no GPS coordinates, returns nil
func diveArea(d Dive) *string {

	lat, lng := d.StartLatitude, d.StartLongitude

	if lat == nil || lng == nil {
		lat, lng = d.EndLatitude, d.EndLongitude
	}

	if lat == nil || lng == nil {
		return nil
	}

	area := places.Area(*lat, *lng)

	if area == "" {
		return nil
	}

	return &area
}

// Get the max depth and coldest temperature from the samples
func summarize(d *Dive) {

	for _, s := range d.Samples {

		d.MaxDepthM = math.Max(d.MaxDepthM, s.DepthM)

		if s.TempC != nil && (d.MinTempC == nil || *s.TempC < *d.MinTempC) {
			d.MinTempC = ptr(*s.TempC)
		}
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func ptr(v float64) *float64 {
	return &v
}
