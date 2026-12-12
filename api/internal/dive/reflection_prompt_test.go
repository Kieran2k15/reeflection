package dive

import (
	"strings"
	"testing"
)

// A long dive is cut down to at most maxProfileRows (+ the last sample), keeping the start and end
func TestProfileSamples(t *testing.T) {

	// 50 minutes sampled every second
	var samples []Sample
	for second := 0; second <= 3000; second++ {
		samples = append(samples, Sample{Seconds: second, DepthM: 10})
	}

	picked := profileSamples(samples)

	if len(picked) > maxProfileRows+1 || picked[0].Seconds != 0 || picked[len(picked)-1].Seconds != 3000 {
		t.Errorf("got %d rows from %d to %d s", len(picked), picked[0].Seconds, picked[len(picked)-1].Seconds)
	}

	// A short dive is sent as it is
	if short := profileSamples(samples[:10]); len(short) != 10 {
		t.Errorf("short dive: got %d rows, want 10", len(short))
	}
}

// The dive site and the position the diver set are in the text Claude gets
func TestDescribeDivePlace(t *testing.T) {

	site, latitude, longitude := "Christmas Point", 8.6533, 97.6452
	text := describeDive(Dive{SiteName: &site, Position: &Position{Latitude: &latitude, Longitude: &longitude}})

	for _, want := range []string{"Dive site: Christmas Point\n", "Position (set by the diver, approximate): 8.6533, 97.6452\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}

	// Without them, no empty lines for them
	bare := describeDive(Dive{})
	for _, unwanted := range []string{"Dive site:", "Position"} {
		if strings.Contains(bare, unwanted) {
			t.Errorf("got %q for a dive without it:\n%s", unwanted, bare)
		}
	}
}
