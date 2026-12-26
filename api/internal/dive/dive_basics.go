package dive

// Basics of a dive entered by hand or scanned: when, how long, how deep, temperature and water

import (
	"errors"
	"fmt"
	"time"
)

// PATCH /dive/dives/:id {"basics": {...}}, all at once: a missing min_temp_c or water_type is cleared
type DiveBasics struct {
	DiveDate        *LocalDate `json:"dive_date"`
	DiveTime        *ClockTime `json:"dive_time"` // nil if not logged
	DurationSeconds *int       `json:"duration_seconds"`
	MaxDepthM       *float64   `json:"max_depth_m"`
	MinTempC        *float64   `json:"min_temp_c"`
	WaterType       *string    `json:"water_type"` // "salt" or "fresh"
}

// Checks the basics
func checkBasics(basics DiveBasics) error {

	// Check for nil required fields
	if basics.DiveDate == nil || basics.DurationSeconds == nil || basics.MaxDepthM == nil {
		return errors.New("send dive_date, duration_seconds and max_depth_m")
	}

	// Date and time
	start := joinLocal(*basics.DiveDate, basics.DiveTime)
	if start.After(time.Now().UTC().Add(24 * time.Hour)) {
		return errors.New("dive_date is in the future")
	}

	if start.Before(minNewDiveStart) {
		return errors.New("dive_date is before 1940")
	}

	// Duration
	if *basics.DurationSeconds <= 0 || *basics.DurationSeconds > maxNewDiveSeconds {
		return errors.New("duration_seconds must be more than 0 and at most a day")
	}

	// Max Depth
	if *basics.MaxDepthM <= 0 || *basics.MaxDepthM > maxNewDiveDepthM {
		return fmt.Errorf("max_depth_m must be more than 0 and at most %.0f", maxNewDiveDepthM)
	}

	// Min Temperature
	if basics.MinTempC != nil && (*basics.MinTempC < minNewDiveTempC || *basics.MinTempC > maxNewDiveTempC) {
		return fmt.Errorf("min_temp_c must be between %.0f and %.0f", minNewDiveTempC, maxNewDiveTempC)
	}

	// The water, as a diver would pick it. Dive computers also have en13319 and custom, set from their density
	if basics.WaterType != nil && *basics.WaterType != "salt" && *basics.WaterType != "fresh" {
		return errors.New(`water_type must be "salt" or "fresh"`)
	}

	return nil
}

// Typed in or scanned, not from a dive computer file
func basicsEditable(format Format) bool {
	return format == FormatManual || format == FormatLogbook
}
