package dive

// Saving and reading dives in Postgres (the dives table in internal/db/schema.sql)

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Returned by DiveStore.GetDive when the user has no dive with that ID
var ErrDiveNotFound = errors.New("dive not found")

// Returned by DiveStore.GetDiveFile for a dive entered by hand, which has no file
var ErrNoFile = errors.New("dive has no file")

// Returned by DiveStore.GetTrip when the user has no trip with that ID
var ErrTripNotFound = errors.New("trip not found")

// Returned by DiveStore.UpdateTrip when the cover isn't a built-in drawing or one of the user's own pictures
var ErrPictureNotFound = errors.New("picture not found")

// Derived location of a dive
const shownLocation = `COALESCE(location, CASE WHEN manual_latitude IS NULL THEN location_file ELSE location_manual END)`

// Columns returned for a dive, shared by the list and single dive queries
const diveColumns = `id, start_time_utc, utc_offset_seconds, start_time_local, duration_seconds, max_depth_m, min_temp_c, format, filename, start_latitude, start_longitude, end_latitude, end_longitude, site_name, ` + shownLocation + `, dive_notes, exclude_from_stats, water_type, water_density, surface_interval_seconds, trip_id, manual_latitude, manual_longitude`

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

	if err := row.Scan(
		&d.ID,
		&d.StartTimeUTC,
		&d.UTCOffsetS,
		&d.StartTimeLocal.Time,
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
		&manualLongitude); err != nil {

		return err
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
