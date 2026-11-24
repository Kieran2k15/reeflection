// Interface for GeoNames places list
// The list is built into the binary places.tsv.gz, see scripts/build_places.sh

package places

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Pre-generated region list with coordinates
//
//go:embed places.tsv.gz
var placesData []byte

// Max distance for hit
const maxDistanceKm = 100.0

// Kilometres per degree of latitude (about the same everywhere, unlike longitude)
const kmPerDegreeLatitude = 111.0

// Slack on the band of latitudes searched, about 1 km, so it never cuts off a town that is within maxDistanceKm:
// a degree is really 110.6 km at the equator to 111.7 km at the poles, and towns are rounded to 0.001 degrees
const bandSlackDegrees = 0.01

type town struct {
	lat, lng        float64
	region, country string
}

var (
	loadOnce sync.Once
	towns    []town
)

// Area returns the region and country around a position, ex. "Quintana Roo, Mexico", from the nearest town
// within maxDistanceKm. Just the country when GeoNames has no region for that town, "" when no town is near
func Area(lat, lng float64) string {

	t, ok := nearest(lat, lng)

	if !ok {
		return ""
	}

	if t.region == "" {
		return t.country
	}

	return t.region + ", " + t.country
}

// The nearest town within max distance
func nearest(lat, lng float64) (town, bool) {

	loadOnce.Do(load)

	// Filter out towns that are too far based on latitude
	// The town list is sorted by latitude
	band := maxDistanceKm/kmPerDegreeLatitude + bandSlackDegrees

	start := sort.Search(len(towns), func(i int) bool { return towns[i].lat >= lat-band })

	var best town
	bestKm := math.Inf(1)

	// Use the distance formula to figure out the closes town from the short list
	for i := start; i < len(towns) && towns[i].lat <= lat+band; i++ {
		if km := distanceKm(lat, lng, towns[i].lat, towns[i].lng); km < bestKm {
			best, bestKm = towns[i], km
		}
	}

	return best, bestKm <= maxDistanceKm
}

// Reads the town list into memory
func load() {

	reader, err := gzip.NewReader(bytes.NewReader(placesData))

	if err != nil {
		log.Printf("ERROR places could not read the town list: %v", err)
		return
	}

	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {

		fields := strings.Split(scanner.Text(), "\t")

		if len(fields) != 4 {
			continue
		}

		lat, latErr := strconv.ParseFloat(fields[0], 64)
		lng, lngErr := strconv.ParseFloat(fields[1], 64)

		if latErr != nil || lngErr != nil {
			continue
		}

		towns = append(towns, town{lat: lat, lng: lng, region: fields[2], country: fields[3]})
	}

	if err := scanner.Err(); err != nil {
		log.Printf("ERROR places could not read the town list: %v", err)
	}

	// Sort the result
	sort.Slice(towns, func(i, j int) bool { return towns[i].lat < towns[j].lat })
}

// Haversine formula, distance between two points
func distanceKm(lat1, lng1, lat2, lng2 float64) float64 {

	toRad := func(deg float64) float64 { return deg * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)

	return 2 * 6371 * math.Asin(math.Sqrt(h))
}
