package dive

import "github.com/Kieran2k15/reeflection/internal/places"

// A point on the map in degrees
type Position struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// Returns true if both values are nil
func (p Position) clears() bool {
	return p.Latitude == nil && p.Longitude == nil
}

// Describes the problem with the point
func (p Position) problem() string {

	if p.clears() {
		return ""
	}

	if p.Latitude == nil || p.Longitude == nil {
		return "send both latitude and longitude, or neither to clear the position"
	}

	if *p.Latitude < -90 || *p.Latitude > 90 {
		return "latitude must be between -90 and 90"
	}

	if *p.Longitude < -180 || *p.Longitude > 180 {
		return "longitude must be between -180 and 180"
	}

	return ""
}

// Gets the geographic name for the area around the point
func (p Position) area() *string {

	if p.clears() {
		return nil
	}

	area := places.Area(*p.Latitude, *p.Longitude)
	if area == "" {
		return nil
	}

	return &area
}
