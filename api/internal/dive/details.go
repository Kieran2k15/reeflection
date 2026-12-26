package dive

// Dive details a logbook has room for: conditions, suit, weight, cylinder and gas, boat. All optional, metric

import (
	"errors"
	"fmt"
	"slices"
)

// Part of Dive, NewDive and ScannedDive
type DiveDetails struct {
	Computer   *string `json:"computer"`    // ex. "Suunto Zoop Novo"
	Boat       *string `json:"boat"`        // ex. "Spectre"
	DiveCenter *string `json:"dive_center"` // ex. "Cozumel Dive School"

	Entry        *string  `json:"entry"`         // boat, shore or other
	Weather      *string  `json:"weather"`       // sunny, partly_cloudy, cloudy, rainy, windy or foggy
	BodyOfWater  *string  `json:"body_of_water"` // ocean, lake, quarry, river or other
	AirTempC     *float64 `json:"air_temp_c"`
	SurfaceTempC *float64 `json:"surface_temp_c"` // water at the surface

	Visibility  *string  `json:"visibility"`   // high, average or low
	VisibilityM *float64 `json:"visibility_m"` // an estimate, metres
	Waves       *string  `json:"waves"`        // none, small, medium or large
	Current     *string  `json:"current"`      // none, light, medium or strong
	Surge       *string  `json:"surge"`        // none, light, medium or strong

	Suit   *string `json:"suit"` // 3mm, 5mm, 7mm, shorty, semi_dry, dry_suit, rash_guard or none
	Hood   *bool   `json:"hood"`
	Gloves *bool   `json:"gloves"`
	Boots  *bool   `json:"boots"`
	Vest   *bool   `json:"vest"` // a vest under the suit, ex. sharkskin or neoprene

	WeightKg  *float64 `json:"weight_kg"` // lead carried
	Weighting *string  `json:"weighting"` // too_light, good or too_heavy

	CylinderMaterial *string  `json:"cylinder_material"`  // steel, aluminium or other
	CylinderSize     *float64 `json:"cylinder_size"`      // in cylinder_size_unit, ex. 11.1 (l) or 80 (cuft)
	CylinderSizeUnit *string  `json:"cylinder_size_unit"` // l or cuft
	Gas              *string  `json:"gas"`                // air, nitrox, trimix or rebreather
	OxygenPercent    *float64 `json:"oxygen_percent"`     // ex. 32 for EAN32. Nitrogen is the rest
	HeliumPercent    *float64 `json:"helium_percent"`     // trimix
	StartPressureBar *float64 `json:"start_pressure_bar"`
	EndPressureBar   *float64 `json:"end_pressure_bar"`

	DiveTypes []string `json:"dive_types"` // any of diveTypes
}

// Kinds of dive, in display order
var diveTypes = []string{
	"reef", "wall", "wreck", "cave", "cavern", "mine", "ice", "kelp", "muck", "blue_water", "altitude", "pool",
	"drift", "night", "deep", "deco", "technical", "sidemount", "training", "photo", "scientific", "search_recovery", "spearfishing",
}

// Allowed values for each choice (also checked in schema.sql)
var detailChoices = []struct {
	name    string
	field   func(*DiveDetails) **string
	allowed []string
}{
	{"entry", func(d *DiveDetails) **string { return &d.Entry }, []string{"boat", "shore", "other"}},
	{"weather", func(d *DiveDetails) **string { return &d.Weather }, []string{"sunny", "partly_cloudy", "cloudy", "rainy", "windy", "foggy"}},
	{"body_of_water", func(d *DiveDetails) **string { return &d.BodyOfWater }, []string{"ocean", "lake", "quarry", "river", "other"}},
	{"visibility", func(d *DiveDetails) **string { return &d.Visibility }, []string{"high", "average", "low"}},
	{"waves", func(d *DiveDetails) **string { return &d.Waves }, []string{"none", "small", "medium", "large"}},
	{"current", func(d *DiveDetails) **string { return &d.Current }, []string{"none", "light", "medium", "strong"}},
	{"surge", func(d *DiveDetails) **string { return &d.Surge }, []string{"none", "light", "medium", "strong"}},
	{"suit", func(d *DiveDetails) **string { return &d.Suit }, []string{"3mm", "5mm", "7mm", "shorty", "semi_dry", "dry_suit", "rash_guard", "none"}},
	{"weighting", func(d *DiveDetails) **string { return &d.Weighting }, []string{"too_light", "good", "too_heavy"}},
	{"cylinder_material", func(d *DiveDetails) **string { return &d.CylinderMaterial }, []string{"steel", "aluminium", "other"}},
	{"cylinder_size_unit", func(d *DiveDetails) **string { return &d.CylinderSizeUnit }, []string{"l", "cuft"}},
	{"gas", func(d *DiveDetails) **string { return &d.Gas }, []string{"air", "nitrox", "trimix", "rebreather"}},
}

// Limits that catch typos, ex. psi typed as bar
const (
	maxVisibilityM  = 100.0
	minAirTempC     = -40.0
	maxAirTempC     = 60.0
	maxWeightKg     = 50.0
	maxPressureBar  = 350.0
	maxCylinderL    = 30.0  // a big twinset is about 24 l
	maxCylinderCuft = 150.0 // a big steel tank is about 130 cuft
)

// Checks the details, and trims their text
func checkDetails(details *DiveDetails) error {

	// Text: trimmed, single spaces, not too long
	for _, text := range []**string{&details.Computer, &details.Boat, &details.DiveCenter} {
		if !cleanSentName(*text) {
			return fmt.Errorf("computer, boat and dive_center can be at most %d characters", maxDiveNameLength)
		}
		*text = nilIfEmpty(*text)
	}

	// Choices: one of their values
	for _, choice := range detailChoices {
		if value := *choice.field(details); value != nil && !slices.Contains(choice.allowed, *value) {
			return fmt.Errorf("%s must be one of %v", choice.name, choice.allowed)
		}
	}

	// Kinds of dive: each one of diveTypes, in diveTypes' order, once
	for _, kind := range details.DiveTypes {
		if !slices.Contains(diveTypes, kind) {
			return fmt.Errorf("dive_types must each be one of %v", diveTypes)
		}
	}
	details.DiveTypes = orderedDiveTypes(details.DiveTypes)

	// Numbers: each in its range when sent
	ranges := []struct {
		name     string
		value    *float64
		min, max float64
	}{
		{"visibility_m", details.VisibilityM, 0, maxVisibilityM},
		{"air_temp_c", details.AirTempC, minAirTempC, maxAirTempC},
		{"surface_temp_c", details.SurfaceTempC, minNewDiveTempC, maxNewDiveTempC},
		{"weight_kg", details.WeightKg, 0, maxWeightKg},
		{"oxygen_percent", details.OxygenPercent, 1, 100},
		{"helium_percent", details.HeliumPercent, 0, 99},
		{"start_pressure_bar", details.StartPressureBar, 0, maxPressureBar},
		{"end_pressure_bar", details.EndPressureBar, 0, maxPressureBar},
	}
	for _, check := range ranges {
		if check.value != nil && (*check.value < check.min || *check.value > check.max) {
			return fmt.Errorf("%s must be between %.0f and %.0f", check.name, check.min, check.max)
		}
	}

	// A size needs its unit, and fits it
	if (details.CylinderSize == nil) != (details.CylinderSizeUnit == nil) {
		return errors.New("send cylinder_size and cylinder_size_unit together")
	}
	if details.CylinderSize != nil {
		limit := maxCylinderL
		if *details.CylinderSizeUnit == "cuft" {
			limit = maxCylinderCuft
		}
		if *details.CylinderSize <= 0 || *details.CylinderSize > limit {
			return fmt.Errorf("cylinder_size must be more than 0 and at most %.0f %s", limit, *details.CylinderSizeUnit)
		}
	}

	if details.OxygenPercent != nil && details.HeliumPercent != nil && *details.OxygenPercent+*details.HeliumPercent > 100 {
		return errors.New("oxygen_percent and helium_percent add up to more than 100")
	}

	if details.StartPressureBar != nil && details.EndPressureBar != nil && *details.EndPressureBar > *details.StartPressureBar {
		return errors.New("end_pressure_bar can't be more than start_pressure_bar")
	}

	return nil
}

// Clears choices and dive types that aren't allowed, ex. misread from a page
func dropBadChoices(details *DiveDetails) {
	for _, choice := range detailChoices {
		if field := choice.field(details); *field != nil && !slices.Contains(choice.allowed, **field) {
			*field = nil
		}
	}
	details.DiveTypes = orderedDiveTypes(details.DiveTypes)
}

// Known dive types, once each, in display order
func orderedDiveTypes(kinds []string) []string {
	ordered := []string{}
	for _, kind := range diveTypes {
		if slices.Contains(kinds, kind) {
			ordered = append(ordered, kind)
		}
	}
	return ordered
}
