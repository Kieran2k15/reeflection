package dive

import "testing"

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
