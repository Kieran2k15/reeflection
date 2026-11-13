package dive

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A small UDDF file with two dives: the first has temperatures and a duration,
// the second has neither and a date without a time zone.
var twoDiveUDDF = []byte(`<?xml version="1.0" encoding="utf-8"?>
<uddf version="3.2.0" xmlns="http://www.streit.cc/uddf/3.2/">
  <profiledata>
    <repetitiongroup>
      <dive id="first">
        <informationbeforedive><datetime>2026-06-22T10:00:00Z</datetime></informationbeforedive>
        <samples>
          <waypoint><depth>0</depth><divetime>0</divetime><temperature>300.15</temperature></waypoint>
          <waypoint><depth>12.5</depth><divetime>60</divetime><temperature>298.15</temperature></waypoint>
          <waypoint><depth>0</depth><divetime>120</divetime></waypoint>
        </samples>
        <informationafterdive><diveduration>125</diveduration></informationafterdive>
      </dive>
      <dive id="second">
        <informationbeforedive><datetime>2026-06-22T14:00:00</datetime></informationbeforedive>
        <samples>
          <waypoint><depth>0</depth><divetime>0</divetime></waypoint>
          <waypoint><depth>5</depth><divetime>30</divetime></waypoint>
          <waypoint><depth>0</depth><divetime>90</divetime></waypoint>
        </samples>
      </dive>
    </repetitiongroup>
  </profiledata>
</uddf>`)

func TestParseUDDF(t *testing.T) {

	dives, err := ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}

	if len(dives) != 2 {
		t.Fatalf("got %d dives, want 2", len(dives))
	}

	// First dive: values from the file, Kelvin turned into °C
	first := dives[0]
	// UDDF only has local time
	if !first.StartTimeLocal.Equal(time.Date(2026, 6, 22, 10, 0, 0, 0, time.UTC)) || first.StartTimeUTC != nil || first.UTCOffsetS != nil {
		t.Errorf("start local %v, utc %v, offset %v", first.StartTimeLocal, first.StartTimeUTC, first.UTCOffsetS)
	}
	if first.DurationSeconds != 125 || first.MaxDepthM != 12.5 || len(first.Samples) != 3 {
		t.Errorf("got duration %d, max depth %v, %d samples", first.DurationSeconds, first.MaxDepthM, len(first.Samples))
	}
	if first.MinTempC == nil || *first.MinTempC != 25 {
		t.Errorf("min temp %v, want 25", first.MinTempC)
	}
	if first.Samples[0].TempC == nil || *first.Samples[0].TempC != 27 {
		t.Errorf("first sample temp %v, want 27", first.Samples[0].TempC)
	}

	// Second dive: no temperatures, duration taken from the last sample
	second := dives[1]
	if second.MinTempC != nil || second.DurationSeconds != 90 || second.MaxDepthM != 5 {
		t.Errorf("got min temp %v, duration %d, max depth %v", second.MinTempC, second.DurationSeconds, second.MaxDepthM)
	}
}

// Real dive files in testdata. Each case is skipped if its file isn't there.
func TestParseRealFiles(t *testing.T) {

	tests := []struct {
		file         string
		format       Format
		start        time.Time
		minMaxDepthM float64 // the deepest point should be at least this
	}{
		// Garmin
		// 20:44 UTC is 13:44 local time (California, UTC-7)
		{"24583342849_ACTIVITY.fit", FormatFIT,
			time.Date(2026, 10, 2, 13, 44, 38, 0, time.UTC), 1},

		// Shearwater Cloud UDDF export, 41.5 m max according to the dive computer
		{"Peregrine TX[9FF9BEC7]#132 2026-6-22 10-28-23.uddf", FormatUDDF,
			time.Date(2026, 6, 22, 10, 28, 23, 0, time.UTC), 41},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {

			data, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Skipf("testdata/%s not present", tt.file)
			}

			dives, err := ParseFile(tt.format, data)
			if err != nil {
				t.Fatal(err)
			}

			if len(dives) != 1 {
				t.Fatalf("got %d dives, want 1", len(dives))
			}

			d := dives[0]
			t.Logf("start %v, %d s, max %.1f m, min temp %v °C, %d samples",
				d.StartTimeLocal, d.DurationSeconds, d.MaxDepthM, deref(d.MinTempC), len(d.Samples))

			if !tt.start.IsZero() && !d.StartTimeLocal.Equal(tt.start) {
				t.Errorf("start %v, want %v", d.StartTimeLocal, tt.start)
			}
			if d.MaxDepthM < tt.minMaxDepthM || d.DurationSeconds <= 0 || len(d.Samples) < 10 {
				t.Errorf("unexpected dive: %+v", d)
			}
		})
	}
}

func TestParseFITNDLAndPPO2(t *testing.T) {

	data, err := os.ReadFile(filepath.Join("testdata", "24583342849_ACTIVITY.fit"))
	if err != nil {
		t.Skip("testdata/24583342849_ACTIVITY.fit not present")
	}

	dives, err := ParseFile(FormatFIT, data)
	if err != nil {
		t.Fatal(err)
	}

	var withNDL int
	var maxPPO2 float64
	for _, s := range dives[0].Samples {
		if s.NDLSeconds != nil {
			withNDL++
		}
		if s.PPO2Bar != nil {
			maxPPO2 = max(maxPPO2, *s.PPO2Bar)
		}
	}

	if withNDL == 0 {
		t.Error("no samples with NDL")
	}
	if maxPPO2 != 0.42 {
		t.Errorf("max PPO2 %v bar, want 0.42", maxPPO2)
	}
}

// Files that can't be read return an error instead of empty dives
func TestParseFileErrors(t *testing.T) {

	tests := []struct {
		name   string
		format Format
		data   []byte
	}{
		{"FIT header only", FormatFIT, fitData},
		{"UDDF without dives", FormatUDDF, uddfData},
		{"broken XML", FormatUDDF, []byte("<uddf><profiledata>")},
		{"unknown format", FormatUnknown, []byte("hello")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if dives, err := ParseFile(tt.format, tt.data); err == nil {
				t.Fatalf("expected an error, got %d dives", len(dives))
			}
		})
	}
}

// For logging optional values
func deref(v *float64) any {
	if v == nil {
		return "none"
	}
	return *v
}

// Dive locations: UDDF from the dive site the dive links to (start only),
// FIT from the session's start and end GPS fixes. No GPS in the file means nil
func TestParseLocation(t *testing.T) {

	// UDDF: a dive linking to a site with coordinates
	withSite := []byte(`<uddf>
  <divesite><site id="reef"><geography><latitude>27.8134</latitude><longitude>33.9206</longitude></geography></site></divesite>
  <profiledata><repetitiongroup><dive>
    <informationbeforedive><link ref="reef"/><datetime>2026-03-15T07:12:00Z</datetime></informationbeforedive>
    <samples><waypoint><depth>0</depth><divetime>0</divetime></waypoint><waypoint><depth>10</depth><divetime>60</divetime></waypoint></samples>
  </dive></repetitiongroup></profiledata>
</uddf>`)

	dives, err := ParseFile(FormatUDDF, withSite)
	if err != nil {
		t.Fatal(err)
	}
	if !isNear(dives[0].StartLatitude, 27.8134) || !isNear(dives[0].StartLongitude, 33.9206) {
		t.Errorf("UDDF with a site: got %v, %v", deref(dives[0].StartLatitude), deref(dives[0].StartLongitude))
	}
	if dives[0].EndLatitude != nil || dives[0].EndLongitude != nil {
		t.Errorf("UDDF end position: got %v, %v, want nil", deref(dives[0].EndLatitude), deref(dives[0].EndLongitude))
	}

	// UDDF without a site
	dives, err = ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if dives[0].StartLatitude != nil || dives[0].StartLongitude != nil {
		t.Errorf("UDDF without a site: got %v, %v, want nil", deref(dives[0].StartLatitude), deref(dives[0].StartLongitude))
	}

	// FIT: the Garmin test file starts and ends near the Channel Islands, California
	data, err := os.ReadFile(filepath.Join("testdata", "24583342849_ACTIVITY.fit"))
	if err != nil {
		t.Skip("testdata FIT file not present")
	}
	dives, err = ParseFile(FormatFIT, data)
	if err != nil {
		t.Fatal(err)
	}
	if !isNear(dives[0].StartLatitude, 34.03285) || !isNear(dives[0].StartLongitude, -119.52063) {
		t.Errorf("FIT start: got %v, %v", deref(dives[0].StartLatitude), deref(dives[0].StartLongitude))
	}
	if !isNear(dives[0].EndLatitude, 34.03297) || !isNear(dives[0].EndLongitude, -119.52057) {
		t.Errorf("FIT end: got %v, %v", deref(dives[0].EndLatitude), deref(dives[0].EndLongitude))
	}
}

// Whether a coordinate is set and within about 10 m of want
func isNear(got *float64, want float64) bool {
	return got != nil && math.Abs(*got-want) < 0.0001
}
