package dive

// Reading UDDF files (Shearwater exports, and other computers that can write UDDF)

import (
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"time"
)

type uddfTankPressure struct {
	Ref             string  `xml:"ref,attr"`  // Tank ID (ex. T1)
	PressurePascals float64 `xml:",chardata"` // Pascals
}

type uddfFileSite struct {
	ID        string   `xml:"id,attr"`
	Name      string   `xml:"name"`
	Location  string   `xml:"geography>location"`
	Latitude  *float64 `xml:"geography>latitude"`
	Longitude *float64 `xml:"geography>longitude"`
}

type uddfLink struct {
	Ref string `xml:"ref,attr"`
}

type uddfProfile struct {
	ID      string   `xml:"id,attr"`
	Density *float64 `xml:"density"` // Water density in kg/m³. Shearwater: 1000 fresh, 1020 EN13319, 1030 salt
}

type uddfFile struct {
	Sites    []uddfFileSite `xml:"divesite>site"`
	Profiles []uddfProfile  `xml:"tablegeneration>calculateprofile>profile"`
	Dives    []struct {
		DateTime        string     `xml:"informationbeforedive>datetime"`
		Links           []uddfLink `xml:"informationbeforedive>link"`
		SurfaceInterval *float64   `xml:"informationbeforedive>surfaceintervalbeforedive>passedtime"` // seconds since the previous dive
		Waypoints       []struct {
			Depth          float64            `xml:"depth"`         // meters
			DiveTime       float64            `xml:"divetime"`      // seconds
			Temperature    *float64           `xml:"temperature"`   // Kelvin
			CalculatedPPO2 *float64           `xml:"calculatedpo2"` // PPO2 in bar (0.21 at suface for air)
			TankPressures  []uddfTankPressure `xml:"tankpressure"`
			NDL            *float64           `xml:"nodecotime"` // Seconds, capped at 99 minutes, 5940 seconds
		} `xml:"samples>waypoint"`
		Duration float64 `xml:"informationafterdive>diveduration"` // seconds
	} `xml:"profiledata>repetitiongroup>dive"`
}

func parseUDDF(data []byte) ([]Dive, error) {

	// UDDF is an XML file
	var f uddfFile
	if err := xml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode UDDF: %w", err)
	}

	sitesByID := map[string]uddfFileSite{}
	for _, site := range f.Sites {
		sitesByID[site.ID] = site
	}

	profilesByID := map[string]uddfProfile{}
	for _, profile := range f.Profiles {
		profilesByID[profile.ID] = profile
	}

	var dives []Dive
	for i, ud := range f.Dives {

		start, err := parseUDDFTime(ud.DateTime)
		if err != nil {
			return nil, fmt.Errorf("dive %d: %w", i+1, err)
		}

		// Local time only: no UTC or offset (they could come from GPS later)
		d := Dive{StartTimeLocal: start, DurationSeconds: int(ud.Duration)}

		// Dive location
		// UDDF just has a single coordinate, not a start and end like FIT does.
		// Assuming that this is the start of the dive, not the end
		for _, link := range ud.Links {
			site, siteFound := sitesByID[link.Ref]
			if siteFound {
				d.StartLatitude = site.Latitude
				d.StartLongitude = site.Longitude
				d.SiteName = nameFromFile(site.Name)
				d.Location = nameFromFile(site.Location)
			}

			// The water setting, from the density the dive was calculated with
			profile, profileFound := profilesByID[link.Ref]
			if profileFound && profile.Density != nil {
				waterType := uddfWaterType(*profile.Density)
				d.WaterType = &waterType
				d.WaterDensity = profile.Density
			}
		}

		// Parse the samples
		for _, wp := range ud.Waypoints {

			s := Sample{Seconds: int(wp.DiveTime), DepthM: wp.Depth, NDLSeconds: wp.NDL, PPO2Bar: wp.CalculatedPPO2}

			if wp.Temperature != nil {
				s.TempC = ptr(round2(*wp.Temperature - 273.15)) // Kelvin to celcius
			}

			// Log may or may not have tank pressures, and there could be more than one transmitter
			if len(wp.TankPressures) > 0 {

				pressures := make([]SampleTankPressure, 0, len(wp.TankPressures))
				for _, tank := range wp.TankPressures {

					// Handles case where transmitter is configured, but the transmitter isn't in use
					if tank.PressurePascals <= 0 {
						continue
					}

					pressures = append(pressures, SampleTankPressure{Ref: tank.Ref, Pressure: pascalsToBar(tank.PressurePascals)})
				}

				s.TankPressures = pressures
			}

			d.Samples = append(d.Samples, s)
		}

		// Get deco start and end times from samples
		// UDFF doesn't log events like Garmin FIT
		d.Events = ndlEvents(d.Samples)

		if len(d.Samples) == 0 {
			return nil, fmt.Errorf("dive %d: no samples", i+1)
		}

		if d.DurationSeconds == 0 {
			d.DurationSeconds = d.Samples[len(d.Samples)-1].Seconds
		}

		// Seconds since the previous dive
		if ud.SurfaceInterval != nil && *ud.SurfaceInterval > 0 {
			seconds := int(math.Round(*ud.SurfaceInterval))
			d.SurfaceIntervalSeconds = &seconds
		}

		summarize(&d)
		dives = append(dives, d)
	}

	if len(dives) == 0 {
		return nil, errors.New("no dives in UDDF file")
	}

	return dives, nil
}

// UDDF stores pressures in pascals
func pascalsToBar(pa float64) float64 {
	return round2(pa / 100000)
}

// Shearwater logs have an issue - they add a Z (UTC) that isn't true,
// the time logged is local time
func parseUDDFTime(s string) (LocalTime, error) {

	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			clock := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
			return LocalTime{clock}, nil
		}
	}

	return LocalTime{}, fmt.Errorf("bad dive date %q", s)
}

// Water density (kg/m³) to the same names Garmin uses: Shearwater's fresh, EN13319 and salt settings, or custom for anything else
func uddfWaterType(density float64) string {
	switch density {
	case 1000:
		return "fresh"
	case 1020:
		return "en13319"
	case 1030:
		return "salt"
	default:
		return "custom"
	}
}
