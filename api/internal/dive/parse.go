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
	Seconds int      `json:"t"`
	DepthM  float64  `json:"depth_m"`
	TempC   *float64 `json:"temp_c,omitempty"`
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

		d.Samples = append(d.Samples, s)
	}

	if len(d.Samples) == 0 {
		return nil, errors.New("no depth samples in FIT file")
	}

	d.DurationSeconds = d.Samples[len(d.Samples)-1].Seconds
	summarize(&d)

	return []Dive{d}, nil
}

type uddfFile struct {
	Dives []struct {
		DateTime  string `xml:"informationbeforedive>datetime"`
		Waypoints []struct {
			Depth       float64  `xml:"depth"`       // meters
			DiveTime    float64  `xml:"divetime"`    // seconds
			Temperature *float64 `xml:"temperature"` // Kelvin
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

		for _, wp := range ud.Waypoints {

			s := Sample{Seconds: int(wp.DiveTime), DepthM: wp.Depth}

			if wp.Temperature != nil {
				s.TempC = ptr(round2(*wp.Temperature - 273.15)) // Kelvin to celcius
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
