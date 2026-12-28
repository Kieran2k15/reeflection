package dive

// Saving and reading dives in Postgres (the dives table in internal/db/schema.sql)

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Returned by DiveStore.GetDive when the user has no dive with that ID
var ErrDiveNotFound = errors.New("dive not found")

// Returned by DiveStore.GetDiveFile for a dive with no dive computer file (manual or scanned)
var ErrNoFile = errors.New("dive has no file")

// Returned by DiveStore.CreateDive when that dive from a logbook page is already saved
var ErrDiveExists = errors.New("dive already saved")

// The same photo (by its uploaded file's SHA-256) is already one of the user's pictures. CreatePicture returns this
var ErrPictureExists = errors.New("picture already uploaded")

// Returned by DiveStore.GetTrip when the user has no trip with that ID
var ErrTripNotFound = errors.New("trip not found")

// Returned by DiveStore.UpdateTrip when the cover isn't a built-in drawing or one of the user's own pictures
var ErrPictureNotFound = errors.New("picture not found")

// Derived location of a dive
const shownLocation = `COALESCE(location, CASE WHEN manual_latitude IS NULL THEN location_file ELSE location_manual END)`

// Columns returned for a dive, shared by the list and single dive queries
// Newest first. A dive with no time logged comes last on its day
const newestFirst = `dive_date DESC, dive_time DESC NULLS LAST`

const diveColumns = `id, start_time_utc, utc_offset_seconds, dive_date, dive_time, duration_seconds, max_depth_m, min_temp_c, format, filename, start_latitude, start_longitude, end_latitude, end_longitude, site_name, ` + shownLocation + `, dive_notes, exclude_from_stats, water_type, water_density, surface_interval_seconds, trip_id, manual_latitude, manual_longitude, ` + detailColumns

// The details' columns (details.go), in the order of detailTargets and detailValues
const detailColumns = `computer, boat, dive_center, entry, weather, body_of_water, air_temp_c, surface_temp_c, visibility, visibility_m, waves, current, surge, suit, hood, gloves, boots, vest, weight_kg, weighting, cylinder_material, cylinder_size, cylinder_size_unit, gas, oxygen_percent, helium_percent, start_pressure_bar, end_pressure_bar, dive_types`

type PostgresStore struct {
	pool *pgxpool.Pool
}

// Returns a PostgresStore that uses an open database pool (from db.Open)
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// Reads the diveColumns into d
func scanDive(row pgx.Row, d *Dive) error {

	var format string
	var manualLatitude, manualLongitude *float64

	targets := []any{
		&d.ID,
		&d.StartTimeUTC,
		&d.UTCOffsetS,
		&d.DiveDate.Time,
		&d.DiveTime,
		&d.DurationSeconds,
		&d.MaxDepthM,
		&d.MinTempC,
		&format,
		&d.Filename,
		&d.StartLatitude,
		&d.StartLongitude,
		&d.EndLatitude,
		&d.EndLongitude,
		&d.SiteName,
		&d.Location,
		&d.DiveNotes,
		&d.ExcludeFromStats,
		&d.WaterType,
		&d.WaterDensity,
		&d.SurfaceIntervalSeconds,
		&d.TripID,
		&manualLatitude,
		&manualLongitude}

	if err := row.Scan(append(targets, detailTargets(&d.DiveDetails)...)...); err != nil {

		return err
	}

	// An empty list, not null, in the JSON
	if d.DiveTypes == nil {
		d.DiveTypes = []string{}
	}

	// The position the diver set manually, as one value: both or neither
	if manualLatitude != nil && manualLongitude != nil {
		d.Position = &Position{Latitude: manualLatitude, Longitude: manualLongitude}
	}

	// Postgres returns times in the server's time zone, always use UTC in the API
	if d.StartTimeUTC != nil {
		utc := d.StartTimeUTC.UTC()
		d.StartTimeUTC = &utc
	}
	d.Format = Format(format)

	return nil
}

// Where scanDive reads the details' columns (detailColumns), in their order
func detailTargets(d *DiveDetails) []any {
	return []any{&d.Computer, &d.Boat, &d.DiveCenter, &d.Entry, &d.Weather, &d.BodyOfWater, &d.AirTempC, &d.SurfaceTempC, &d.Visibility, &d.VisibilityM, &d.Waves, &d.Current, &d.Surge, &d.Suit, &d.Hood, &d.Gloves, &d.Boots, &d.Vest, &d.WeightKg, &d.Weighting, &d.CylinderMaterial, &d.CylinderSize, &d.CylinderSizeUnit, &d.Gas, &d.OxygenPercent, &d.HeliumPercent, &d.StartPressureBar, &d.EndPressureBar, &d.DiveTypes}
}

// The details' columns, one by one
var detailColumnList = strings.Split(detailColumns, ", ")

// SET clauses for an UPDATE: each column when $flag is true, from $flag+1 on in the columns' order.
// ex. ", computer = CASE WHEN $16 THEN $17 ELSE computer END, ..."
func caseSets(flag int, columns []string) string {
	var sets strings.Builder
	for i, column := range columns {
		fmt.Fprintf(&sets, ",\n\t              %s = CASE WHEN $%d THEN $%d ELSE %s END", column, flag, flag+1+i, column)
	}
	return sets.String()
}

// The SET clauses of an upsert that take every detail from the new row: "computer = EXCLUDED.computer, ..."
func detailExcluded() string {
	sets := make([]string, len(detailColumnList))
	for i, column := range detailColumnList {
		sets[i] = column + " = EXCLUDED." + column
	}
	return strings.Join(sets, ", ")
}

// Query parameters from $from, count of them: "$16, $17, $18"
func placeholders(from, count int) string {
	params := make([]string, count)
	for i := range params {
		params[i] = fmt.Sprintf("$%d", from+i)
	}
	return strings.Join(params, ", ")
}

// The details' values for an INSERT, in detailColumns' order
func detailValues(d *DiveDetails) []any {
	return []any{d.Computer, d.Boat, d.DiveCenter, d.Entry, d.Weather, d.BodyOfWater, d.AirTempC, d.SurfaceTempC, d.Visibility, d.VisibilityM, d.Waves, d.Current, d.Surge, d.Suit, d.Hood, d.Gloves, d.Boots, d.Vest, d.WeightKg, d.Weighting, d.CylinderMaterial, d.CylinderSize, d.CylinderSizeUnit, d.Gas, d.OxygenPercent, d.HeliumPercent, d.StartPressureBar, d.EndPressureBar, orderedDiveTypes(d.DiveTypes)}
}
