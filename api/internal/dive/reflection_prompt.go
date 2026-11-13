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
	fmt.Fprintf(&text, "Start (dive computer's local time): %s\n", dive.StartTimeLocal.Format("2006-01-02 15:04"))
	fmt.Fprintf(&text, "Duration: %d min\n", dive.DurationSeconds/60)
	fmt.Fprintf(&text, "Max depth: %.1f m\n", dive.MaxDepthM)

	// Temperature
	if dive.MinTempC != nil {
		fmt.Fprintf(&text, "Coldest water: %.1f °C\n", *dive.MinTempC)
	}

	// GPS coordinates
	if dive.StartLatitude != nil && dive.StartLongitude != nil {
		fmt.Fprintf(&text, "Start Location: %.4f, %.4f\n", *dive.StartLatitude, *dive.StartLongitude)
	}

	if dive.EndLatitude != nil && dive.EndLongitude != nil {
		fmt.Fprintf(&text, "End Location: %.4f, %.4f\n", *dive.EndLatitude, *dive.EndLongitude)
	}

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
