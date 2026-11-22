package dive

import (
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
