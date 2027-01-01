package dive

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
				testStart(d), d.DurationSeconds, d.MaxDepthM, deref(d.MinTempC), len(d.Samples))

			if !tt.start.IsZero() && !testStart(d).Equal(tt.start) {
				t.Errorf("start %v, want %v", testStart(d), tt.start)
			}
			if d.MaxDepthM < tt.minMaxDepthM || d.DurationSeconds <= 0 || len(d.Samples) < 10 {
				t.Errorf("unexpected dive: %+v", d)
			}
		})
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

// One file is parsed at a time (diveParseSlots): a second waits while the slot is taken, then goes ahead, and the
// slot is always given back, even when parsing fails. Not parallel: the slot is shared by every test
func TestParseFileOneAtATime(t *testing.T) {

	parsed := func() chan error {
		done := make(chan error, 1)
		go func() {
			_, err := ParseFile(FormatUDDF, twoDiveUDDF)
			done <- err
		}()
		return done
	}

	// Another parse holds the slot: this one waits
	diveParseSlots <- struct{}{}
	done := parsed()
	select {
	case <-done:
		t.Fatal("parsed while the slot was taken")
	case <-time.After(50 * time.Millisecond):
	}

	// The slot frees: it goes ahead
	<-diveParseSlots
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting after the slot was freed")
	}

	// Given back after a success and after failures (unreadable data, a FIT file over the limit, an unknown format)
	ParseFile(FormatUDDF, twoDiveUDDF)
	ParseFile(FormatUDDF, []byte("<uddf><profiledata>"))
	ParseFile(FormatFIT, make([]byte, maxFITBytes+1))
	ParseFile(FormatUnknown, []byte("hello"))
	if n := len(diveParseSlots); n != 0 {
		t.Fatalf("%d slots still taken, want 0", n)
	}

	// A FIT file over the limit is turned away without waiting for the slot
	diveParseSlots <- struct{}{}
	defer func() { <-diveParseSlots }()
	refused := make(chan error, 1)
	go func() {
		_, err := ParseFile(FormatFIT, make([]byte, maxFITBytes+1))
		refused <- err
	}()
	select {
	case err := <-refused:
		if err == nil {
			t.Error("read a FIT file over the limit")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("an oversized FIT file waited for the slot")
	}
}

// For logging optional strings
func derefString(v *string) any {
	if v == nil {
		return "none"
	}
	return *v
}

// For logging optional values
// A date for tests
func testDate(year int, month time.Month, day int) LocalDate {
	return LocalDate{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// A time of day for tests
func testClock(hour, minute int) *ClockTime {
	c := ClockTime(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	return &c
}

// A dive's local start, midnight if it has no time
func testStart(d Dive) time.Time {
	return joinLocal(d.DiveDate, d.DiveTime)
}

func deref(v *float64) any {
	if v == nil {
		return "none"
	}
	return *v
}

// Dive locations: UDDF from the dive site the dive links to (start only),
// FIT from the session's start and end GPS fixes. No GPS in the file means nil
func TestParseLocation(t *testing.T) {

	// UDDF: a dive linking to a site with a name, an area and coordinates
	withSite := []byte(`<uddf>
  <divesite><site id="reef"><name> SS Thistlegorm </name><geography><location>Red Sea, Egypt</location><latitude>27.8134</latitude><longitude>33.9206</longitude></geography></site></divesite>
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
	if dives[0].SiteName == nil || *dives[0].SiteName != "SS Thistlegorm" || dives[0].Location == nil || *dives[0].Location != "Red Sea, Egypt" {
		t.Errorf("UDDF site: got name %v, location %v", derefString(dives[0].SiteName), derefString(dives[0].Location))
	}

	// UDDF without a site
	dives, err = ParseFile(FormatUDDF, twoDiveUDDF)
	if err != nil {
		t.Fatal(err)
	}
	if dives[0].StartLatitude != nil || dives[0].StartLongitude != nil || dives[0].SiteName != nil || dives[0].Location != nil {
		t.Errorf("UDDF without a site: got %v, %v, name %v, location %v; want nil",
			deref(dives[0].StartLatitude), deref(dives[0].StartLongitude), derefString(dives[0].SiteName), derefString(dives[0].Location))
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

	// FIT files have no place names: the area comes from the GPS position
	if derefString(dives[0].Location) != "California, United States" {
		t.Errorf("FIT area: got %v, want California, United States", derefString(dives[0].Location))
	}
}

// The area comes from GPS when the file doesn't name one, and the file's own name wins when it does
func TestParseArea(t *testing.T) {

	site := func(location string) []byte {
		return []byte(`<uddf>
  <divesite><site id="wreck"><geography>` + location + `<latitude>27.8134</latitude><longitude>33.9206</longitude></geography></site></divesite>
  <profiledata><repetitiongroup><dive>
    <informationbeforedive><link ref="wreck"/><datetime>2026-03-14T07:05:00Z</datetime></informationbeforedive>
    <samples><waypoint><depth>0</depth><divetime>0</divetime></waypoint><waypoint><depth>10</depth><divetime>60</divetime></waypoint></samples>
  </dive></repetitiongroup></profiledata>
</uddf>`)
	}

	// No location in the file: the Thistlegorm, out at sea, is still near enough to towns in South Sinai
	dives, err := ParseFile(FormatUDDF, site(""))
	if err != nil {
		t.Fatal(err)
	}
	if derefString(dives[0].Location) != "South Sinai, Egypt" {
		t.Errorf("from GPS: got %v, want South Sinai, Egypt", derefString(dives[0].Location))
	}

	// The file's own location is kept
	dives, err = ParseFile(FormatUDDF, site("<location>Red Sea, Egypt</location>"))
	if err != nil {
		t.Fatal(err)
	}
	if derefString(dives[0].Location) != "Red Sea, Egypt" {
		t.Errorf("from the file: got %v, want Red Sea, Egypt", derefString(dives[0].Location))
	}
}

// Whether a coordinate is set and within about 10 m of want
func isNear(got *float64, want float64) bool {
	return got != nil && math.Abs(*got-want) < 0.0001
}
