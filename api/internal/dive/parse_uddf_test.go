package dive

import (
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

// Each dive gets the water setting of the profile it links to, and its own surface interval.
// The second dive has no profile link or interval, so neither is set
func TestParseUDDFWaterAndInterval(t *testing.T) {

	data := []byte(`<?xml version="1.0" encoding="utf-8"?>
<uddf version="3.2.0" xmlns="http://www.streit.cc/uddf/3.2/">
  <profiledata>
    <repetitiongroup>
      <dive id="salty">
        <informationbeforedive>
          <link ref="profile_salt" />
          <datetime>2026-06-22T10:00:00Z</datetime>
          <surfaceintervalbeforedive><passedtime>3600</passedtime></surfaceintervalbeforedive>
        </informationbeforedive>
        <samples><waypoint><depth>0</depth><divetime>0</divetime></waypoint><waypoint><depth>10</depth><divetime>60</divetime></waypoint></samples>
      </dive>
      <dive id="unknown">
        <informationbeforedive><datetime>2026-06-22T14:00:00Z</datetime></informationbeforedive>
        <samples><waypoint><depth>0</depth><divetime>0</divetime></waypoint><waypoint><depth>10</depth><divetime>60</divetime></waypoint></samples>
      </dive>
    </repetitiongroup>
  </profiledata>
  <tablegeneration>
    <calculateprofile>
      <profile id="profile_fresh"><density>1000</density></profile>
      <profile id="profile_salt"><density>1030</density></profile>
    </calculateprofile>
  </tablegeneration>
</uddf>`)

	dives, err := ParseFile(FormatUDDF, data)
	if err != nil {
		t.Fatal(err)
	}

	if got := derefString(dives[0].WaterType); got != "salt" || dives[0].WaterDensity == nil || *dives[0].WaterDensity != 1030 {
		t.Errorf("first dive water: got %v, %v kg/m³, want salt, 1030 (its own profile, not the first in the file)", got, deref(dives[0].WaterDensity))
	}
	if dives[0].SurfaceIntervalSeconds == nil || *dives[0].SurfaceIntervalSeconds != 3600 {
		t.Errorf("first dive interval: got %v, want 3600", dives[0].SurfaceIntervalSeconds)
	}
	if dives[1].WaterType != nil || dives[1].WaterDensity != nil || dives[1].SurfaceIntervalSeconds != nil {
		t.Errorf("second dive: got %v and %v, want neither", derefString(dives[1].WaterType), dives[1].SurfaceIntervalSeconds)
	}
}

// A real Shearwater export: set to salt water, 45 hours after the previous dive
func TestParseUDDFWaterAndIntervalRealFile(t *testing.T) {

	data, err := os.ReadFile(filepath.Join("testdata", "Peregrine TX[9FF9BEC7]#132 2026-6-22 10-28-23.uddf"))
	if err != nil {
		t.Skip("Shearwater test file not present")
	}

	dives, err := ParseFile(FormatUDDF, data)
	if err != nil {
		t.Fatal(err)
	}

	if got := derefString(dives[0].WaterType); got != "salt" {
		t.Errorf("water: got %v, want salt", got)
	}
	if dives[0].SurfaceIntervalSeconds == nil || *dives[0].SurfaceIntervalSeconds != 163740 {
		t.Errorf("interval: got %v, want 163740", dives[0].SurfaceIntervalSeconds)
	}
}

func TestUDDFWaterType(t *testing.T) {
	for density, want := range map[float64]string{1000: "fresh", 1020: "en13319", 1030: "salt", 1025: "custom"} {
		if got := uddfWaterType(density); got != want {
			t.Errorf("uddfWaterType(%v) = %q, want %q", density, got, want)
		}
	}
}
