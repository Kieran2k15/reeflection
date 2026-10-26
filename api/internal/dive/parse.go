package dive

// Reading dives out of uploaded files. Each format gets its own small parser,
// and they all produce the same Dive struct.

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
)

type Dive struct {
	ID              string    `json:"id"`
	StartTime       time.Time `json:"start_time"`
	DurationSeconds int       `json:"duration_seconds"`
	MaxDepthM       float64   `json:"max_depth_m"`
	MinTempC        *float64  `json:"min_temp_c"`
	Format          Format    `json:"format"`
	Filename        string    `json:"filename"`
	Samples         []Sample  `json:"samples,omitempty"`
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
	switch format {
	case FormatFIT:
		return parseFIT(data)
	case FormatUDDF:
		return parseUDDF(data)
	default:
		return nil, fmt.Errorf("can't parse %s files", format)
	}
}

func parseFIT(data []byte) ([]Dive, error) {

	// This is using muktihari/fit to decode the file
	fit, err := decoder.New(bytes.NewReader(data)).Decode()
	if err != nil {
		return nil, fmt.Errorf("decode FIT: %w", err)
	}

	// Groups the raw messages into an activity (sessions, laps, records...)
	activity := filedef.NewActivity(fit.Messages...)

	var d Dive
	for _, rec := range activity.Records {

		// Records without a depth aren't dive samples
		if rec.Timestamp.IsZero() || rec.Depth == basetype.Uint32Invalid {
			continue
		}

		// The first sample's time is the start of the dive
		if d.StartTime.IsZero() {
			d.StartTime = rec.Timestamp
		}

		s := Sample{
			Seconds: int(rec.Timestamp.Sub(d.StartTime).Seconds()),
			DepthM:  float64(rec.Depth) / 1000, // stored in millimeters
		}

		if rec.Temperature != basetype.Sint8Invalid {
			s.TempC = ptr(float64(rec.Temperature))
		}

		if rec.NdlTime != basetype.Uint32Invalid {
			s.NDLSeconds = ptr(float64(rec.NdlTime))
		}

		if rec.Po2 != basetype.Uint8Invalid {
			s.PPO2Bar = ptr(float64(rec.Po2) / 100) // stored in hundredths of a bar
		}

		d.Samples = append(d.Samples, s)
	}

	if len(d.Samples) == 0 {
		return nil, errors.New("no depth samples in FIT file")
	}

	d.DurationSeconds = d.Samples[len(d.Samples)-1].Seconds
	summarize(&d)

	return []Dive{d}, nil
}

func pascalsToBar(pa float64) float64 {
	return round2(pa / 100000)
}

type uddfTankPressure struct {
	Ref             string  `xml:"ref,attr"`  // Tank ID (ex. T1)
	PressurePascals float64 `xml:",chardata"` // Pascals
}

type uddfFile struct {
	Dives []struct {
		DateTime  string `xml:"informationbeforedive>datetime"`
		Waypoints []struct {
			Depth          float64            `xml:"depth"`         // meters
			DiveTime       float64            `xml:"divetime"`      // seconds
			Temperature    *float64           `xml:"temperature"`   // Kelvin
			CalculatedPPO2 *float64           `xml:"calculatedpo2"` // PPO2 in bar (0.21 at suface for air)
			TankPressures  []uddfTankPressure `xml:"tankpressure"`
			NDL            *float64           `xml:"nodecotime"` // Seconds, capped at 99 minutes, 5940 seconds
		} `xml:"samples>waypoint"`
		Duration float64 `xml:"informationafterdive>diveduration"` // seconds
	} `xml:"profiledata>repetitiongroup>dive"`
}

func parseUDDF(data []byte) ([]Dive, error) {

	// UDDF is an XML file
	var f uddfFile
	if err := xml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode UDDF: %w", err)
	}

	var dives []Dive
	for i, ud := range f.Dives {

		start, err := parseUDDFTime(ud.DateTime)
		if err != nil {
			return nil, fmt.Errorf("dive %d: %w", i+1, err)
		}

		d := Dive{StartTime: start, DurationSeconds: int(ud.Duration)}

		// Parse the samples
		for _, wp := range ud.Waypoints {

			s := Sample{Seconds: int(wp.DiveTime), DepthM: wp.Depth, NDLSeconds: wp.NDL, PPO2Bar: wp.CalculatedPPO2}

			if wp.Temperature != nil {
				s.TempC = ptr(round2(*wp.Temperature - 273.15)) // Kelvin to celcius
			}

			// Log may or may not have tank pressures, and there could be more than one transmitter
			if len(wp.TankPressures) > 0 {

				pressures := make([]SampleTankPressure, 0, len(wp.TankPressures))
				for _, tank := range wp.TankPressures {

					// Handles case where transmitter is configured, but the transmitter isn't in use
					if tank.PressurePascals <= 0 {
						continue
					}

					pressures = append(pressures, SampleTankPressure{Ref: tank.Ref, Pressure: pascalsToBar(tank.PressurePascals)})
				}

				s.TankPressures = pressures
			}

			d.Samples = append(d.Samples, s)
		}

		if len(d.Samples) == 0 {
			return nil, fmt.Errorf("dive %d: no samples", i+1)
		}

		if d.DurationSeconds == 0 {
			d.DurationSeconds = d.Samples[len(d.Samples)-1].Seconds
		}

		summarize(&d)
		dives = append(dives, d)
	}

	if len(dives) == 0 {
		return nil, errors.New("no dives in UDDF file")
	}

	return dives, nil
}

func parseUDDFTime(s string) (time.Time, error) {

	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("bad dive date %q", s)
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
