package dive

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

// Builds samples every step seconds, moving between depths at a steady rate.
// legs: {depth, seconds} pairs, starting from the surface: e.g. {20, 120} = down to 20 m over 2 minutes
func profile(step int, legs ...[2]float64) []Sample {

	samples := []Sample{{Seconds: 0, DepthM: 0}}
	t, depth := 0, 0.0

	for _, leg := range legs {
		target, duration := leg[0], int(leg[1])
		start := depth
		for elapsed := step; elapsed <= duration; elapsed += step {
			t += step
			depth = start + (target-start)*float64(elapsed)/float64(duration)
			samples = append(samples, Sample{Seconds: t, DepthM: depth})
		}
		depth = target
	}

	return samples
}

// Adds the computer's NDL to samples: 0 (in deco) from inDecoFrom seconds up to, not including, inDecoUntil, 10 minutes otherwise
func withNDL(samples []Sample, inDecoFrom, inDecoUntil int) []Sample {
	for i := range samples {
		ndl := 600.0
		if samples[i].Seconds >= inDecoFrom && samples[i].Seconds < inDecoUntil {
			ndl = 0
		}
		samples[i].NDLSeconds = &ndl
	}
	return samples
}

// Highlights of one kind
func ofKind(highlights []DiveHighlight, kind string) []DiveHighlight {
	var out []DiveHighlight
	for _, h := range highlights {
		if h.Kind == kind {
			out = append(out, h)
		}
	}
	return out
}

func TestSafetyStop(t *testing.T) {

	tests := []struct {
		name      string
		samples   []Sample
		wantLevel string // "" = no safety stop highlight
	}{
		// Down to 20 m, up to 5 m, 3 minutes there, then up
		{"done", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{5, 150}, [2]float64{5, 180}, [2]float64{0, 60}), LevelOK},
		{"short", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{5, 150}, [2]float64{5, 90}, [2]float64{0, 60}), LevelMinor},
		// Straight up from 20 m at 10 m/min: only about 22 s at stop depth
		{"missed", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{0, 120}), LevelWarn},
		// Straight up from 20 m in 10 s: no samples at stop depth at all, still skipped
		{"no samples at stop depth", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{0, 10}), LevelWarn},
		// Never below 11 m: no stop needed
		{"not required", profile(10, [2]float64{10, 60}, [2]float64{10, 600}, [2]float64{5, 60}, [2]float64{5, 30}, [2]float64{0, 60}), ""},
		// A stop, then back down below 11 m, then straight up: the first stop doesn't count, so the stop is missed
		{"reset by going deep again", profile(10, [2]float64{20, 120}, [2]float64{5, 150}, [2]float64{5, 180}, [2]float64{15, 60}, [2]float64{0, 120}), LevelWarn},
		// Stop at 5 m, dropped to 9 m for a minute, then back to 5 m to finish: the stop pauses and resumes like a dive computer.
		// About 4 minutes at stop depth in total, so done (starting over after the drop would leave under 2 minutes)
		{"paused and resumed", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{5, 150}, [2]float64{5, 100}, [2]float64{9, 20}, [2]float64{9, 60}, [2]float64{5, 20}, [2]float64{5, 100}, [2]float64{0, 60}), LevelOK},
		// Same, but only 40 s at 5 m either side of 2 minutes at 9 m: about 2.5 minutes at stop depth without the time at 9 m, so short
		{"time below stop depth doesn't count", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{5, 150}, [2]float64{5, 40}, [2]float64{9, 20}, [2]float64{9, 120}, [2]float64{5, 20}, [2]float64{5, 40}, [2]float64{0, 60}), LevelMinor},
		// 3 minutes at 6.5 m, near the deep edge of the stop band (stopDeepestM)
		{"stop at 6.5 m", profile(10, [2]float64{20, 120}, [2]float64{20, 600}, [2]float64{6.5, 135}, [2]float64{6.5, 180}, [2]float64{0, 60}), LevelOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stops := ofKind(analyzeSamples(tt.samples), HighlightSafetyStop)
			if tt.wantLevel == "" {
				if len(stops) != 0 {
					t.Fatalf("got %+v, want no safety stop", stops)
				}
				return
			}
			if len(stops) != 1 || stops[0].Level != tt.wantLevel {
				t.Fatalf("got %+v, want one %s safety stop", stops, tt.wantLevel)
			}
			// A skipped stop with no time at stop depth sits at the end of the dive instead
			if stops[0].EndSeconds > stops[0].StartSeconds && (stops[0].StartDepthM < stopShallowestM || stops[0].StartDepthM > stopDeepestM) {
				t.Errorf("stop starts at %.1f m, want %.1f to %.1f m", stops[0].StartDepthM, stopShallowestM, stopDeepestM)
			}
		})
	}
}

func TestAscentsAndDescents(t *testing.T) {

	tests := []struct {
		name      string
		samples   []Sample
		kind      string
		wantLevel string // "" = no highlight of this kind
		wantRate  float64
	}{
		// 20 m -> 14 m in a minute (6 m/min): fine
		{"slow ascent", profile(10, [2]float64{20, 120}, [2]float64{14, 60}), HighlightAscent, "", 0},
		// 20 m -> 8 m in a minute (12 m/min)
		{"slightly fast ascent", profile(10, [2]float64{20, 120}, [2]float64{8, 60}), HighlightAscent, LevelMinor, 12},
		// 20 m -> 6 m in a minute (14 m/min)
		{"fast ascent", profile(10, [2]float64{20, 120}, [2]float64{6, 60}), HighlightAscent, LevelWarn, 14},
		// 20 m -> 18 m in 10 s (12 m/min), but only 2 m: a burst, not an ascent
		{"short burst", profile(10, [2]float64{20, 120}, [2]float64{18, 10}, [2]float64{18, 120}), HighlightAscent, "", 0},
		// 22 m -> 8 m in 30 s (28 m/min)
		{"critical ascent", profile(10, [2]float64{22, 120}, [2]float64{8, 30}), HighlightAscent, LevelCritical, 28},
		// Same with a sample every second, like Garmin
		{"critical ascent, 1 s samples", profile(1, [2]float64{22, 120}, [2]float64{8, 30}), HighlightAscent, LevelCritical, 28},
		// 0 -> 20 m in 2 minutes (10 m/min): fine
		{"normal descent", profile(10, [2]float64{20, 120}), HighlightDescent, "", 0},
		// 0 -> 28 m in a minute (28 m/min)
		{"fast descent", profile(10, [2]float64{28, 60}), HighlightDescent, LevelWarn, 28},
		// 0 -> 30 m in 40 s (45 m/min)
		{"critical descent", profile(10, [2]float64{30, 40}), HighlightDescent, LevelCritical, 45},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ofKind(analyzeSamples(tt.samples), tt.kind)
			if tt.wantLevel == "" {
				if len(got) != 0 {
					t.Fatalf("got %+v, want none", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("got %d highlights %+v, want 1", len(got), got)
			}
			h := got[0]
			if h.Level != tt.wantLevel || h.MaxRateMMin == nil || *h.MaxRateMMin != tt.wantRate {
				t.Errorf("got level %s, rate %v; want %s, %v", h.Level, deref(h.MaxRateMMin), tt.wantLevel, tt.wantRate)
			}
			if h.EndSeconds <= h.StartSeconds {
				t.Errorf("got start %d, end %d", h.StartSeconds, h.EndSeconds)
			}
		})
	}
}

// Two separate fast ascents with a slow stretch between them stay two highlights
func TestSeparateAscents(t *testing.T) {
	samples := profile(10,
		[2]float64{25, 120},
		[2]float64{15, 40},  // 15 m/min
		[2]float64{15, 120}, // level
		[2]float64{5, 40},   // 15 m/min
	)
	got := ofKind(analyzeSamples(samples), HighlightAscent)
	if len(got) != 2 {
		t.Fatalf("got %d ascent highlights %+v, want 2", len(got), got)
	}
}

func TestDeco(t *testing.T) {

	// 30 m for 25 minutes, then up to 5 m for a stop and to the surface. Samples every 10 s.
	// Down at 120 s, bottom until 1620 s, at 5 m from 1860 s to 2220 s, surface at 2280 s
	dive := func() []Sample {
		return profile(10, [2]float64{30, 120}, [2]float64{30, 1500}, [2]float64{5, 240}, [2]float64{5, 360}, [2]float64{0, 60})
	}

	tests := []struct {
		name    string
		samples []Sample
		want    []DiveHighlight // kind, level, start and end only
	}{
		{"never in deco", withNDL(dive(), -1, -1), nil},
		{"cleared on the way up", withNDL(dive(), 1300, 1700),
			[]DiveHighlight{{Kind: HighlightDeco, Level: LevelWarn, StartSeconds: 1300, EndSeconds: 1690}}},
		{"surfaced still in deco", withNDL(dive(), 1300, 99999),
			[]DiveHighlight{{Kind: HighlightDeco, Level: LevelCritical, StartSeconds: 1300, EndSeconds: 2260}}},
		// The first sample, at the surface, has NDL 0 like Shearwater's: not deco
		{"zero at the surface", withNDL(dive(), 0, 1), nil},
		{"no NDL logged", dive(), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ofKind(analyzeSamples(tt.samples), HighlightDeco)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			for i, h := range got {
				w := tt.want[i]
				if h.Level != w.Level || h.StartSeconds != w.StartSeconds || h.EndSeconds != w.EndSeconds {
					t.Errorf("highlight %d: got %s %d-%d s, want %s %d-%d s", i, h.Level, h.StartSeconds, h.EndSeconds, w.Level, w.StartSeconds, w.EndSeconds)
				}
			}
		})
	}
}

// Two separate stretches in deco: each its own highlight. The first cleared, the second was still owed at the surface
func TestDecoTwice(t *testing.T) {

	samples := withNDL(profile(10, [2]float64{30, 120}, [2]float64{30, 1500}, [2]float64{5, 240}, [2]float64{5, 360}, [2]float64{0, 60}), 1300, 1500)
	for i := range samples {
		if samples[i].Seconds >= 1800 {
			zero := 0.0
			samples[i].NDLSeconds = &zero
		}
	}

	got := ofKind(analyzeSamples(samples), HighlightDeco)
	if len(got) != 2 ||
		got[0].Level != LevelWarn || got[0].StartSeconds != 1300 || got[0].EndSeconds != 1490 ||
		got[1].Level != LevelCritical || got[1].StartSeconds != 1800 || got[1].EndSeconds != 2260 {
		t.Errorf("got %+v, want a warn at 1300-1490 s and a critical at 1800-2260 s", got)
	}
}

// The deco events match the highlight: one start and one end per stretch, nothing at the surface
func TestNDLEvents(t *testing.T) {

	// Same dive as TestDeco: 30 m, a stop at 5 m, surface at 2280 s
	dive := func() []Sample {
		return profile(10, [2]float64{30, 120}, [2]float64{30, 1500}, [2]float64{5, 240}, [2]float64{5, 360}, [2]float64{0, 60})
	}

	// In deco twice: cleared at 1500 s, then again from 1800 s to the surface
	twice := withNDL(dive(), 1300, 1500)
	for i := range twice {
		if twice[i].Seconds >= 1800 {
			zero := 0.0
			twice[i].NDLSeconds = &zero
		}
	}

	tests := []struct {
		name    string
		samples []Sample
		want    []DiveEvent
	}{
		{"never in deco", withNDL(dive(), -1, -1), nil},
		{"cleared on the way up", withNDL(dive(), 1300, 1700), []DiveEvent{{EventNDLReached, 1300}, {EventDecoComplete, 1700}}},
		{"surfaced still in deco", withNDL(dive(), 1300, 99999), []DiveEvent{{EventNDLReached, 1300}}},
		{"zero at the surface", withNDL(dive(), 0, 1), nil},
		{"no NDL logged", dive(), nil},
		{"twice", twice, []DiveEvent{{EventNDLReached, 1300}, {EventDecoComplete, 1500}, {EventNDLReached, 1800}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ndlEvents(tt.samples)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("event %d: got %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// A dive of many small ascents (a crafted file, or a very long one) is analysed quickly, and keeps at most
// maxHighlightsPerKind of them. Measuring each ascent across every sample took over a minute on such a file
func TestManyAscentsQuickAndCapped(t *testing.T) {

	legs := [][2]float64{{25, 120}}
	for range 2000 {
		legs = append(legs,
			[2]float64{15, 40}, // up 10 m at 15 m/min: a warning
			[2]float64{15, 30}, // level
			[2]float64{25, 60}, // back down at 10 m/min: fine
		)
	}
	samples := profile(1, legs...) // about 260,000 samples, 2000 fast ascents

	started := time.Now()
	got := ofKind(analyzeSamples(samples), HighlightAscent)
	if took := time.Since(started); took > 3*time.Second {
		t.Errorf("took %v, want well under a second", took)
	}

	if len(got) != maxHighlightsPerKind {
		t.Fatalf("got %d ascents, want %d", len(got), maxHighlightsPerKind)
	}
	if !slices.IsSortedFunc(got, func(a, b DiveHighlight) int { return a.StartSeconds - b.StartSeconds }) {
		t.Error("not in time order")
	}
}

// travelled gives the same answer as looking at every sample, as it did before
func TestTravelledMatchesEverySample(t *testing.T) {

	everySample := func(samples []Sample, h DiveHighlight, direction float64) float64 {
		furthest := 0.0
		for _, s := range samples {
			if s.Seconds >= h.StartSeconds && s.Seconds <= h.EndSeconds {
				furthest = max(furthest, (h.StartDepthM-s.DepthM)*direction)
			}
		}
		return furthest
	}

	random := rand.New(rand.NewSource(1))
	for range 500 {
		var samples []Sample
		for i := range 1 + random.Intn(200) {
			samples = append(samples, Sample{Seconds: i * (1 + random.Intn(3)), DepthM: random.Float64() * 40})
		}
		slices.SortStableFunc(samples, bySeconds)

		start := random.Intn(samples[len(samples)-1].Seconds + 5)
		h := DiveHighlight{StartSeconds: start, EndSeconds: start + random.Intn(60), StartDepthM: random.Float64() * 40}
		for _, direction := range []float64{1, -1} {
			if got, want := travelled(samples, h, direction), everySample(samples, h, direction); got != want {
				t.Fatalf("got %v, want %v (stretch %+v)", got, want, h)
			}
		}
	}
}

// Over the cap, the most severe are kept (by level, then rate), in time order
func TestMostSevere(t *testing.T) {

	rate := func(r float64) *float64 { return &r }
	var highlights []DiveHighlight
	for i := range 70 {
		h := DiveHighlight{Kind: HighlightAscent, Level: LevelMinor, StartSeconds: i * 100, MaxRateMMin: rate(10)}
		switch i % 10 {
		case 3:
			h.Level, h.MaxRateMMin = LevelCritical, rate(30)
		case 6:
			h.Level, h.MaxRateMMin = LevelWarn, rate(15)
		}
		highlights = append(highlights, h)
	}

	got := mostSevere(highlights)
	if len(got) != maxHighlightsPerKind {
		t.Fatalf("got %d, want %d", len(got), maxHighlightsPerKind)
	}
	levels := map[string]int{}
	for _, h := range got {
		levels[h.Level]++
	}
	if levels[LevelCritical] != 7 || levels[LevelWarn] != 7 {
		t.Errorf("kept %v, want all 7 critical and all 7 warn", levels)
	}
	if !slices.IsSortedFunc(got, func(a, b DiveHighlight) int { return a.StartSeconds - b.StartSeconds }) {
		t.Error("not in time order")
	}

	// At or under the cap: unchanged
	if few := highlights[:5]; len(mostSevere(few)) != 5 {
		t.Error("changed a short list")
	}
}

// Samples out of time order give the same highlights as in order
func TestAnalyzeSamplesOutOfOrder(t *testing.T) {
	samples := profile(10, [2]float64{22, 120}, [2]float64{8, 30}, [2]float64{8, 60})
	want := analyzeSamples(samples)

	shuffled := slices.Clone(samples)
	rand.New(rand.NewSource(2)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	if got := analyzeSamples(shuffled); len(got) != len(want) || (len(got) > 0 && got[0] != want[0]) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
