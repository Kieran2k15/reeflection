package places

import "testing"

// Known dive sites get the region and country they're in. Positions with no town within 100 km get nothing
func TestArea(t *testing.T) {

	tests := []struct {
		name     string
		lat, lng float64
		want     string
	}{
		{"Breakwater, Monterey", 36.6094, -121.8945, "California, United States"},
		{"Blue Hole, Dahab", 28.5718, 34.5373, "South Sinai, Egypt"},
		{"Palancar Reef, Cozumel", 20.306, -87.0285, "Quintana Roo, Mexico"},
		{"SS Thistlegorm, out at sea", 27.8134, 33.9206, "South Sinai, Egypt"},
		{"Barracuda Point, Sipadan", 4.1146, 118.6296, "Sabah, Malaysia"},
		{"Tulamben, Bali", -8.2747, 115.5933, "Bali, Indonesia"},
		{"Cape Kri, Raja Ampat", -0.556, 130.69, "Southwest Papua, Indonesia"},
		{"Wayag, Raja Ampat, 70 km from a town", 0.17, 130.03, "Southwest Papua, Indonesia"},
		{"Boo Windows, Misool, 63 km from a town", -2.10, 130.33, "Southwest Papua, Indonesia"},
		{"Tubbataha, 148 km from a town", 8.95, 119.85, ""},
		{"Osprey Reef, 230 km offshore", -13.817, 146.556, ""},
		{"Middle of the Pacific", 0, -150, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Area(tt.lat, tt.lng); got != tt.want {
				t.Errorf("Area(%v, %v) = %q, want %q", tt.lat, tt.lng, got, tt.want)
			}
		})
	}
}

// The whole list made it into the binary (fails if places.tsv.gz is missing or broken)
func TestTownListLoaded(t *testing.T) {
	loadOnce.Do(load)
	if len(towns) < 100000 {
		t.Errorf("got %d towns, want the full GeoNames list (100,000+)", len(towns))
	}
}
