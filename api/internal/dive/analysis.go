package dive

// Dive analysis beyond log data.
// Finds the parts of a dive worth highlighting (safety stop, fast ascents and descents, deco)

import (
	"cmp"
	"math"
	"slices"
	"sort"
)

// Highlight kinds and levels. Must match the CHECK constraints on dive_highlights (schema.sql)
const (
	HighlightSafetyStop = "safety_stop"
	HighlightAscent     = "ascent"
	HighlightDescent    = "descent"
	HighlightDeco       = "deco"
)

const (
	LevelOK       = "ok"
	LevelMinor    = "minor"
	LevelWarn     = "warn"
	LevelCritical = "critical"
)

// Depths: 2.4m minimum to be considered a stop, 7m maximum to keep counting (like Shearwater and Garmin). 11m triggers SS need
// Time: Below 60s considered a skip, 60-180s considered short, 180s+ considered complete
const (
	stopShallowestM = 2.4
	stopDeepestM    = 7.0
	stopNeededBelow = 11.0
	stopTargetS     = 180
	stopMinS        = 60
)

// Ascent rate: 9 m/min is the usual maximum, 9-12 m/min is minor, 12-18 m/min is a warning, over 18 m/min is critical
const (
	ascentMinorMMin    = 9.0
	ascentWarnMMin     = 12.0
	ascentCriticalMMin = 18.0
)

// Descent rate : over 25 m/min is too fast, over 40 m/min is critical
const (
	descentWarnMMin     = 25.0
	descentCriticalMMin = 40.0
)

// Rates are worked out over the last 15 seconds, and never over less than 10.
// A fast stretch has to cover at least 3 m, so short bursts (ex. the last metre or two to the surface) don't count
const (
	rateWindowS    = 15
	rateMinSpanS   = 10
	rateMinTravelM = 3.0

	// The most highlights of one kind a dive keeps
	maxHighlightsPerKind = 50
)

// Deco is the computer's no-deco limit at 0 underwater. Deeper than 1 m, so a 0 at the surface (ex. Shearwater's first sample) doesn't count
const decoMinDepthM = 1.0

// A highlight window, can be various types and alert levels
type DiveHighlight struct {
	Kind         string   `json:"kind"`
	Level        string   `json:"level"`
	StartSeconds int      `json:"start_s"`
	EndSeconds   int      `json:"end_s"`
	StartDepthM  float64  `json:"start_depth_m"`
	EndDepthM    float64  `json:"end_depth_m"`
	MaxRateMMin  *float64 `json:"max_rate_m_min,omitempty"` // ascents and descents only
}

type DiveFlag struct {
	Kind         string `json:"kind"`
	Level        string `json:"level"`
	StartSeconds int    `json:"start_s"`
}

// Parse the samples and generate highlights
func analyzeSamples(samples []Sample) []DiveHighlight {

	// The checks rely on samples in time order (travelled looks a stretch up by time). The parsers and the database
	// give them in order; a copy is sorted just in case
	if !slices.IsSortedFunc(samples, bySeconds) {
		samples = slices.Clone(samples)
		slices.SortStableFunc(samples, bySeconds)
	}

	var highlights []DiveHighlight

	if stop := analyzeSamplesForSafetyStop(samples); stop != nil {
		highlights = append(highlights, *stop)
	}

	highlights = append(highlights, mostSevere(analyzeSamplesForAscents(samples))...)
	highlights = append(highlights, mostSevere(analyzeSamplesForDescents(samples))...)
	highlights = append(highlights, mostSevere(analyzeSamplesForDeco(samples))...)

	return highlights
}

func bySeconds(a, b Sample) int {
	return cmp.Compare(a.Seconds, b.Seconds)
}

// At most maxHighlightsPerKind of one kind's highlights: the most severe (by level, then the fastest rate), back in
// time order
func mostSevere(highlights []DiveHighlight) []DiveHighlight {

	if len(highlights) <= maxHighlightsPerKind {
		return highlights
	}

	rank := map[string]int{LevelOK: 0, LevelMinor: 1, LevelWarn: 2, LevelCritical: 3}
	rate := func(h DiveHighlight) float64 {
		if h.MaxRateMMin == nil {
			return 0
		}
		return *h.MaxRateMMin
	}

	kept := slices.Clone(highlights)
	slices.SortStableFunc(kept, func(a, b DiveHighlight) int {
		return cmp.Or(cmp.Compare(rank[b.Level], rank[a.Level]), cmp.Compare(rate(b), rate(a)))
	})
	kept = kept[:maxHighlightsPerKind]

	slices.SortFunc(kept, func(a, b DiveHighlight) int { return cmp.Compare(a.StartSeconds, b.StartSeconds) })
	return kept
}

// Stretches the dive computer had the diver in deco. A warning, since recreational dives stay out of deco.
// Critical when the diver surfaced (or the log ended) still in deco: a missed deco stop
func analyzeSamplesForDeco(samples []Sample) []DiveHighlight {

	var highlights []DiveHighlight
	var current *DiveHighlight

	finish := func(surfaced bool) {
		current.Level = LevelWarn
		if surfaced {
			current.Level = LevelCritical
		}
		highlights = append(highlights, *current)
		current = nil
	}

	for _, sample := range samples {

		underwater := sample.DepthM > decoMinDepthM

		// The computer didn't record its NDL this time
		if underwater && sample.NDLSeconds == nil {
			continue
		}

		if underwater && *sample.NDLSeconds == 0 {
			if current == nil {
				current = &DiveHighlight{Kind: HighlightDeco, StartSeconds: sample.Seconds, StartDepthM: sample.DepthM}
			}
			current.EndSeconds = sample.Seconds
			current.EndDepthM = sample.DepthM
			continue
		}

		// Out of deco: cleared underwater, or surfaced with it
		if current != nil {
			finish(!underwater)
		}
	}

	if current != nil {
		finish(true)
	}

	return highlights
}

func analyzeSamplesForSafetyStop(samples []Sample) *DiveHighlight {

	stopRequired := false
	found := false
	var start, end, duration int
	var previous *Sample

	for i := range samples {

		sample := &samples[i]

		// Below 11 m: a stop is needed, and any stop so far doesn't count (the diver went back down)
		if sample.DepthM > stopNeededBelow {
			stopRequired = true
			found = false
		}

		if stopRequired && atStopDepth(*sample) {

			// First sample of this stop
			if !found {
				found = true
				start = sample.Seconds
				end = sample.Seconds
				duration = 0
			}

			// Count the time since the previous sample, if that was at stop depth too
			if previous != nil && atStopDepth(*previous) {
				duration += sample.Seconds - previous.Seconds
			}

			end = sample.Seconds
		}

		previous = sample
	}

	// Not required: nothing to highlight
	if !stopRequired {
		return nil
	}

	// Required, but never at stop depth (computer died, or straight to the surface): skipped, at the end of the dive
	if !found {
		last := samples[len(samples)-1]
		return &DiveHighlight{
			Kind:         HighlightSafetyStop,
			Level:        LevelWarn,
			StartSeconds: last.Seconds,
			EndSeconds:   last.Seconds,
			StartDepthM:  last.DepthM,
			EndDepthM:    last.DepthM,
		}
	}

	// Under a minute is missed, under 3 minutes is short
	level := LevelOK
	if duration < stopMinS {
		level = LevelWarn
	} else if duration < stopTargetS {
		level = LevelMinor
	}

	return &DiveHighlight{
		Kind:         HighlightSafetyStop,
		Level:        level,
		StartSeconds: start,
		EndSeconds:   end,
		StartDepthM:  depthAt(samples, start),
		EndDepthM:    depthAt(samples, end),
	}
}

func analyzeSamplesForAscents(samples []Sample) []DiveHighlight {
	return rateHighlights(samples, HighlightAscent, 1, ascentMinorMMin, ascentWarnMMin, ascentCriticalMMin)
}

func analyzeSamplesForDescents(samples []Sample) []DiveHighlight {
	return rateHighlights(samples, HighlightDescent, -1, descentWarnMMin, descentWarnMMin, descentCriticalMMin)
}

// Finds stretches where depth changes faster than minorRate, for ascents (direction 1) or descents (direction -1).
// Descents have no minor level
//
// For each sample, the rate is the change since the deepest (ascent) or shallowest (descent) point in the
// last 15 seconds. That extreme point is kept in a monotonic queue, so each sample is only looked at a few times.
// Overlapping fast stretches join into one highlight, with the highest rate seen
func rateHighlights(samples []Sample, kind string, direction float64, minorRate, warnRate, criticalRate float64) []DiveHighlight {

	// For ascents, a deeper sample is "more extreme". For descents, a shallower one is
	score := func(s Sample) float64 { return s.DepthM * direction }

	var highlights []DiveHighlight
	var current *DiveHighlight // the highlight being built while the rate is too fast, nil when it isn't
	var recent []Sample        // samples in the window, most extreme first

	for _, sample := range samples {

		// Drop samples that can never be the most extreme again
		for len(recent) > 0 && score(recent[len(recent)-1]) <= score(sample) {
			recent = recent[:len(recent)-1]
		}
		recent = append(recent, sample)

		// Drop samples older than the window
		for sample.Seconds-recent[0].Seconds > rateWindowS {
			recent = recent[1:]
		}

		// Metres per minute since the most extreme point in the window, to 1 decimal place
		extreme := recent[0]
		change := score(extreme) - score(sample)
		seconds := max(sample.Seconds-extreme.Seconds, rateMinSpanS)
		rate := math.Round(change/(float64(seconds)/60)*10) / 10

		if rate <= minorRate {
			current = nil
			continue
		}

		// Carry on the last highlight if this climb (or drop) started inside it
		if current == nil && len(highlights) > 0 && extreme.Seconds <= highlights[len(highlights)-1].EndSeconds {
			current = &highlights[len(highlights)-1]
		}

		// Otherwise start a new one from where it began
		if current == nil {
			highlights = append(highlights, DiveHighlight{
				Kind:         kind,
				StartSeconds: extreme.Seconds,
				StartDepthM:  extreme.DepthM,
				MaxRateMMin:  new(float64),
			})
			current = &highlights[len(highlights)-1]
		}

		current.EndSeconds = sample.Seconds
		current.EndDepthM = sample.DepthM
		*current.MaxRateMMin = max(*current.MaxRateMMin, rate)
	}

	// Filter out higlights less than rateMinTravelM
	var kept []DiveHighlight
	for _, highlight := range highlights {

		if travelled(samples, highlight, direction) < rateMinTravelM {
			continue
		}

		switch rate := *highlight.MaxRateMMin; {
		case rate > criticalRate:
			highlight.Level = LevelCritical
		case rate > warnRate:
			highlight.Level = LevelWarn
		default:
			highlight.Level = LevelMinor
		}

		kept = append(kept, highlight)
	}

	return kept
}

// How far a stretch went up (direction 1) or down (direction -1) from where it started, in metres.
// Samples are in time order (analyzeSamples), so it looks at the stretch's own samples only: from the first at its
// start (a binary search) to the last before its end. Looking at every sample, for every stretch, took over a minute
// on a file of many small up-and-downs
func travelled(samples []Sample, highlight DiveHighlight, direction float64) float64 {

	first := sort.Search(len(samples), func(i int) bool { return samples[i].Seconds >= highlight.StartSeconds })

	furthest := 0.0
	for _, s := range samples[first:] {
		if s.Seconds > highlight.EndSeconds {
			break
		}
		furthest = max(furthest, (highlight.StartDepthM-s.DepthM)*direction)
	}

	return furthest
}

// Whether a sample is in the safety stop depth range (2.4m to 7 m)
func atStopDepth(s Sample) bool {
	return s.DepthM >= stopShallowestM && s.DepthM <= stopDeepestM
}

// Depth of the sample at a time, 0 if there's none (it's always one of the samples' own times here)
func depthAt(samples []Sample, seconds int) float64 {

	for _, s := range samples {
		if s.Seconds == seconds {
			return s.DepthM
		}
	}

	return 0
}
