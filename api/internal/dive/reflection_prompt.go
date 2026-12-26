package dive

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
)

//go:embed reflection_prompt.md
var reflectionInstructions string

// Limit the sample rows to avoid excessive uploads
const maxProfileRows = 120

// Describes one dive as text, then the samples as CSV
// This is consumed by LLM to generate reflection
func describeDive(dive Dive) string {

	var text strings.Builder

	// Start time and max depth
	start := dive.DiveDate.Format("2006-01-02")
	if dive.DiveTime != nil {
		start = joinLocal(dive.DiveDate, dive.DiveTime).Format("2006-01-02 15:04")
	}

	fmt.Fprintf(&text, "Start (dive computer's local time): %s\n", start)
	fmt.Fprintf(&text, "Duration: %d min\n", dive.DurationSeconds/60)
	fmt.Fprintf(&text, "Max depth: %.1f m\n", dive.MaxDepthM)

	// Temperature
	if dive.MinTempC != nil {
		fmt.Fprintf(&text, "Coldest water: %.1f °C\n", *dive.MinTempC)
	}

	// The site's name, ex. "Palancar Reef"
	if dive.SiteName != nil {
		fmt.Fprintf(&text, "Dive site: %s\n", *dive.SiteName)
	}

	// Manual dive position set by the user
	if dive.Position != nil {
		fmt.Fprintf(&text, "Position (set by the diver, approximate): %.4f, %.4f\n", *dive.Position.Latitude, *dive.Position.Longitude)
	}

	// GPS coordinates
	if dive.StartLatitude != nil && dive.StartLongitude != nil {
		fmt.Fprintf(&text, "Start Location: %.4f, %.4f\n", *dive.StartLatitude, *dive.StartLongitude)
	}

	if dive.EndLatitude != nil && dive.EndLongitude != nil {
		fmt.Fprintf(&text, "End Location: %.4f, %.4f\n", *dive.EndLatitude, *dive.EndLongitude)
	}

	// The area, ex. "Quintana Roo, Mexico"
	if dive.Location != nil {
		fmt.Fprintf(&text, "Area: %s\n", *dive.Location)
	}

	// The computer's water setting, which its depths are worked out with
	if dive.WaterType != nil {
		fmt.Fprintf(&text, "Dive computer water setting: %s", *dive.WaterType)
		if dive.WaterDensity != nil {
			fmt.Fprintf(&text, " (%.0f kg/m³)", *dive.WaterDensity)
		}
		text.WriteString("\n")
	}

	// The diver's own notes, if any
	if dive.DiveNotes != nil {
		fmt.Fprintf(&text, "\nDiver's notes:\n%s\n", *dive.DiveNotes)
	}

	// Highlights
	text.WriteString(describeHighlights(dive))

	// Samples
	samples := profileSamples(dive.Samples)
	if len(samples) == 0 {
		text.WriteString("\nNo profile samples were recorded.\n")
		return text.String()
	}

	text.WriteString("\nProfile (time_min, depth_m, temp_c, ppo2_bar, tank_bar; empty = not recorded):\n")

	for _, sample := range samples {
		fmt.Fprintf(&text, "%.1f,%.1f,%s,%s,%s\n",
			float64(sample.Seconds)/60,
			sample.DepthM,
			optionalNumber(sample.TempC, 1),
			optionalNumber(sample.PPO2Bar, 2),
			firstTankPressure(sample))
	}

	return text.String()
}

// Describe the highlights (safety stop etc) for claude processing
func describeHighlights(dive Dive) string {

	var text strings.Builder
	text.WriteString("\nReeflection's dive analysis including checks for safety stop, ascent rate warnings, descent rate warnings, and deco\n")

	stops, ascents, descents, decos := 0, 0, 0, 0

	for _, highlight := range dive.Highlights {

		switch highlight.Kind {
		case HighlightSafetyStop:
			stops++
		case HighlightAscent:
			ascents++
		case HighlightDescent:
			descents++
		case HighlightDeco:
			decos++
		}

		// A skipped stop has no time at stop depth, so no times or depths worth showing
		if highlight.Kind == HighlightSafetyStop && highlight.StartSeconds == highlight.EndSeconds {
			fmt.Fprintf(&text, "- %s, %s: skipped, no time at safety stop depth\n", highlight.Kind, highlight.Level)
			continue
		}

		fmt.Fprintf(&text, "- %s, %s: %.1f to %.1f min, %.1f m to %.1f m",
			highlight.Kind,
			highlight.Level,
			float64(highlight.StartSeconds)/60,
			float64(highlight.EndSeconds)/60,
			highlight.StartDepthM,
			highlight.EndDepthM)

		if highlight.MaxRateMMin != nil {
			fmt.Fprintf(&text, ", up to %.1f m/min", *highlight.MaxRateMMin)
		}

		text.WriteString("\n")
	}

	// Nothing found for a check
	if stops == 0 {
		fmt.Fprintf(&text, "- safety_stop: not needed, never below %.0f m\n", stopNeededBelow)
	}
	if ascents == 0 {
		fmt.Fprintf(&text, "- ascent: none faster than %.0f m/min\n", ascentMinorMMin)
	}
	if descents == 0 {
		fmt.Fprintf(&text, "- descent: none faster than %.0f m/min\n", descentWarnMMin)
	}
	if decos == 0 && hasNDL(dive.Samples) {
		text.WriteString("- deco: never in deco\n")
	}

	return text.String()
}

// Whether the computer logged its no-deco limit, so "never in deco" is something we actually know
func hasNDL(samples []Sample) bool {
	for _, sample := range samples {
		if sample.NDLSeconds != nil {
			return true
		}
	}
	return false
}

// Returns a sample of the samples
func profileSamples(samples []Sample) []Sample {

	if len(samples) <= maxProfileRows {
		return samples
	}

	// Every nth sample is a step
	step := int(math.Ceil(float64(len(samples)) / maxProfileRows))

	var picked []Sample
	for i := 0; i < len(samples); i += step {
		picked = append(picked, samples[i])
	}

	lastSample := samples[len(samples)-1]
	if picked[len(picked)-1].Seconds != lastSample.Seconds {
		picked = append(picked, lastSample)
	}

	return picked
}

// A number with the given decimals, or "" when it's missing
func optionalNumber(value *float64, decimals int) string {

	if value == nil {
		return ""
	}

	return fmt.Sprintf("%.*f", decimals, *value)
}

// The first tank's pressure in bar, or "" when the sample has none
func firstTankPressure(sample Sample) string {

	if len(sample.TankPressures) == 0 {
		return ""
	}

	return fmt.Sprintf("%.0f", sample.TankPressures[0].Pressure)
}
