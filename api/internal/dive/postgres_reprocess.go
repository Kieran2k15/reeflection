package dive

// Reprocess S3 files

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// The user's uploaded files, one per S3 key, including files whose dives are all deleted but still stored.
// Not logbook photos: they're read once, when scanned
func (s *PostgresStore) ListFiles(ctx context.Context, userID string) ([]StoredFile, error) {

	query := `SELECT DISTINCT ON (file_key) file_key, filename, format
	          FROM dives WHERE user_id = $1 AND file_key IS NOT NULL AND format <> 'logbook'
	          ORDER BY file_key`

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := []StoredFile{}
	for rows.Next() {
		var file StoredFile
		var format string
		if err := rows.Scan(&file.Key, &file.Filename, &format); err != nil {
			return nil, err
		}
		file.Format = Format(format)
		files = append(files, file)
	}

	return files, rows.Err()
}

// Updates the dives already saved from a file with freshly parsed values, and replaces their samples.
// Matched by their position in the file. Leaves deleted_at alone, so deleted dives stay deleted.
// A dive with no saved row (e.g. the parser now finds one more) is skipped. Returns how many were updated
func (s *PostgresStore) UpdateDives(ctx context.Context, userID, fileKey string, dives []Dive) (int, error) {

	// All the dives in a file are updated, or none are
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}

	// Undoes everything if we return before Commit. Does nothing after Commit.
	defer tx.Rollback(ctx)

	// The same queries run for every dive in the file.
	// A dive saved before location_file existed has the file's location in location, where it looks typed:
	// the first re-process moves it out. After that, a typed location is never touched
	updateQuery := `UPDATE dives SET start_time_utc = $4, utc_offset_seconds = $5, dive_date = $6, dive_time = $19, duration_seconds = $7,
	                    max_depth_m = $8, min_temp_c = $9, start_latitude = $10, start_longitude = $11, end_latitude = $12, end_longitude = $13,
	                    site_name = COALESCE(site_name, $14),
	                    location = CASE WHEN location_file IS NULL THEN NULLIF(location, $15) ELSE location END, location_file = $15,
	                    water_type = $16, water_density = $17, surface_interval_seconds = $18
	                WHERE user_id = $1 AND file_key = $2 AND file_dive_index = $3
	                RETURNING id`
	deleteSamplesQuery := `DELETE FROM samples WHERE dive_id = $1`
	deleteHighlightsQuery := `DELETE FROM dive_highlights WHERE dive_id = $1`
	deleteEventsQuery := `DELETE FROM dive_events WHERE dive_id = $1`

	updated := 0
	for index, dive := range dives {

		var diveID string
		err := tx.QueryRow(ctx, updateQuery,
			userID, fileKey, index,
			dive.StartTimeUTC, dive.UTCOffsetS,
			dive.DiveDate.Time, dive.DurationSeconds,
			dive.MaxDepthM, dive.MinTempC,
			dive.StartLatitude, dive.StartLongitude,
			dive.EndLatitude, dive.EndLongitude,
			dive.SiteName, dive.Location,
			dive.WaterType, dive.WaterDensity, dive.SurfaceIntervalSeconds, dive.DiveTime).Scan(&diveID)

		// No saved row for this dive
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("update dive %d: %w", index, err)
		}

		// Replace the samples (their tank pressures go too: ON DELETE CASCADE)
		if _, err := tx.Exec(ctx, deleteSamplesQuery, diveID); err != nil {
			return 0, fmt.Errorf("dive %d: delete samples: %w", index, err)
		}

		if err := saveSamples(ctx, tx, diveID, dive.Samples); err != nil {
			return 0, fmt.Errorf("dive %d: %w", index, err)
		}

		// Replace the highlights for this dive
		if _, err := tx.Exec(ctx, deleteHighlightsQuery, diveID); err != nil {
			return 0, fmt.Errorf("dive %d: delete highlights: %w", index, err)
		}

		if err := saveHighlights(ctx, tx, diveID, dive.Highlights); err != nil {
			return 0, fmt.Errorf("dive %d: %w", index, err)
		}

		// Events
		if _, err := tx.Exec(ctx, deleteEventsQuery, diveID); err != nil {
			return 0, fmt.Errorf("dive %d: delete events: %w", index, err)
		}

		if err := saveEvents(ctx, tx, diveID, dive.Events); err != nil {
			return 0, fmt.Errorf("dive %d: %w", index, err)
		}

		updated++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return updated, nil
}

// The file one of the user's dives came from
// ErrDiveNotFound if there's no such dive
func (s *PostgresStore) GetDiveFile(ctx context.Context, userID, diveID string) (StoredFile, error) {

	query := `SELECT file_key, filename, format FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	var file StoredFile
	var key *string // NULL for a dive entered by hand
	var format string

	err := s.pool.QueryRow(
		ctx,
		query,
		diveID,
		userID).Scan(&key, &file.Filename, &format)

	// No such dive, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return StoredFile{}, ErrDiveNotFound
	}

	if err != nil {
		return StoredFile{}, fmt.Errorf("get dive file: %w", err)
	}

	// Manual and scanned dives have no file to read again
	if key == nil || Format(format) == FormatLogbook {
		return StoredFile{}, ErrNoFile
	}

	file.Key = *key
	file.Format = Format(format)
	return file, nil
}
