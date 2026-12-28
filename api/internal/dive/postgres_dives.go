package dive

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Manipulate dive store

// Saves a dive entered by hand or scanned, and returns its new ID. Typed in, file_key and file_dive_index stay NULL.
// Scanned, the photo is its file (deleted with its last dive)
// A location sent with it was typed, so it goes in location, and the area around its position in location_manual
func (s *PostgresStore) CreateDive(ctx context.Context, userID string, dive Dive, photo *LogbookScan) (string, error) {

	// The logbook page it was read from: the photo is its file
	format := dive.Format

	var fileKey *string
	var fileIndex *int
	if photo != nil {
		format, fileKey, fileIndex = FormatLogbook, &photo.Key, &photo.Index
	}

	// The diver's position and the area around it, if they set one
	var latitude, longitude *float64
	var area *string
	if dive.Position != nil {
		latitude, longitude, area = dive.Position.Latitude, dive.Position.Longitude, dive.Position.area()
	}

	// Once per page and place: a showing one returns no row (ErrDiveExists), a deleted one comes back
	query := `INSERT INTO dives (user_id, format, dive_date, dive_time, duration_seconds, max_depth_m, min_temp_c, water_type,
	                             site_name, location, dive_notes, manual_latitude, manual_longitude, location_manual,
	                             file_key, file_dive_index, ` + detailColumns + `)
	          VALUES (` + placeholders(1, 16+len(detailColumnList)) + `)
	          ON CONFLICT (user_id, file_key, file_dive_index) DO UPDATE
	          SET dive_date = EXCLUDED.dive_date, dive_time = EXCLUDED.dive_time, duration_seconds = EXCLUDED.duration_seconds,
	              max_depth_m = EXCLUDED.max_depth_m, min_temp_c = EXCLUDED.min_temp_c, water_type = EXCLUDED.water_type,
	              site_name = EXCLUDED.site_name, location = EXCLUDED.location, dive_notes = EXCLUDED.dive_notes,
	              manual_latitude = EXCLUDED.manual_latitude, manual_longitude = EXCLUDED.manual_longitude,
	              location_manual = EXCLUDED.location_manual,
	              ` + detailExcluded() + `, deleted_at = NULL
	          WHERE dives.deleted_at IS NOT NULL
	          RETURNING id`

	// The dive's columns, then its details'
	args := []any{userID, string(format), dive.DiveDate.Time, dive.DiveTime, dive.DurationSeconds,
		dive.MaxDepthM, dive.MinTempC, dive.WaterType, dive.SiteName, dive.Location, dive.DiveNotes,
		latitude, longitude, area, fileKey, fileIndex}

	args = append(args, detailValues(&dive.DiveDetails)...)

	var id string
	err := s.pool.QueryRow(ctx, query, args...).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrDiveExists
	}

	if err != nil {
		return "", fmt.Errorf("insert dive: %w", err)
	}

	return id, nil
}

// Saves the dives read from one file. Dives already saved from that file are skipped,
// so uploading the same file again doesn't create copies.
func (s *PostgresStore) SaveDives(ctx context.Context, userID, fileKey, filename string, format Format, dives []Dive) error {

	// All the dives in a file are saved, or none are
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	// Undoes everything if we return before Commit. Does nothing after Commit.
	defer tx.Rollback(ctx)

	// The same insert runs for every dive in the file
	insertQuery := `INSERT INTO dives (user_id, file_key, file_dive_index, filename, format,
	                    start_time_utc, utc_offset_seconds, dive_date, dive_time, duration_seconds,
	                    max_depth_m, min_temp_c, start_latitude, start_longitude, end_latitude, 
						end_longitude, site_name, location_file,
	                    water_type, water_density, surface_interval_seconds)
	                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
	                ON CONFLICT (user_id, file_key, file_dive_index) DO NOTHING
	                RETURNING id`

	for i, d := range dives {

		// RETURNING gives back the new dive's ID. If the dive was already saved,
		// DO NOTHING inserts no row, so nothing comes back (pgx.ErrNoRows)
		var diveID string
		err := tx.QueryRow(ctx, insertQuery,
			userID, fileKey, i, filename, string(format),
			d.StartTimeUTC, d.UTCOffsetS, d.DiveDate.Time, d.DiveTime,
			d.DurationSeconds, d.MaxDepthM, d.MinTempC, d.StartLatitude,
			d.StartLongitude, d.EndLatitude, d.EndLongitude, d.SiteName, d.Location,
			d.WaterType, d.WaterDensity, d.SurfaceIntervalSeconds).Scan(&diveID)

		// Already saved, its samples are too
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}

		if err != nil {
			return fmt.Errorf("insert dive %d: %w", i, err)
		}

		if err := saveSamples(ctx, tx, diveID, d.Samples); err != nil {
			return fmt.Errorf("dive %d: %w", i, err)
		}

		if err := saveHighlights(ctx, tx, diveID, d.Highlights); err != nil {
			return fmt.Errorf("dive %d: %w", i, err)
		}

		if err := saveEvents(ctx, tx, diveID, d.Events); err != nil {
			return fmt.Errorf("dive %d: %w", i, err)
		}
	}

	return tx.Commit(ctx)
}

// Returns the user's dives, newest first, without samples.
// tripID "" returns all of them, otherwise just that trip's dives
func (s *PostgresStore) ListDives(ctx context.Context, userID, tripID string) ([]Dive, error) {

	// The trip to filter by, compared as a UUID, so any way of writing it matches (ex. capitals) and the dives_trip index can be used.
	// NULL (not Valid) for every dive. A trip ID that isn't a valid UUID can't match a dive, so it finds none rather than an error
	var trip pgtype.UUID
	if tripID != "" && trip.Scan(tripID) != nil {
		return []Dive{}, nil
	}

	// Fetch dives, ignore entries that have deleted_at set
	query := `SELECT ` + diveColumns + ` FROM dives
	          WHERE user_id = $1 AND deleted_at IS NULL AND ($2::uuid IS NULL OR trip_id = $2)
	          ORDER BY ` + newestFirst

	rows, err := s.pool.Query(ctx, query, userID, trip)

	if err != nil {
		return nil, fmt.Errorf("list dives: %w", err)
	}

	// Empty list rather than nil, so the API returns [] instead of null
	dives := []Dive{}

	defer rows.Close()

	for rows.Next() {

		var d Dive
		if err := scanDive(rows, &d); err != nil {
			return nil, err
		}

		dives = append(dives, d)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// No dives: nothing to attach flags or photo counts to
	if len(dives) == 0 {
		return dives, nil
	}

	// Get a list of flags from the dives, just the trip's when it's one trip's list
	flags, err := s.listDiveFlags(ctx, userID, trip)
	if err != nil {
		return nil, err
	}

	// How many photos each dive has, also just the trip's dives when it's one trip's list
	photoCounts, err := s.countDivePhotos(ctx, userID, trip)
	if err != nil {
		return nil, err
	}

	// Attach dive flags and photo counts to each dive, if they exist
	for i := range dives {
		dives[i].Flags = flags[dives[i].ID]
		dives[i].PhotoCount = photoCounts[dives[i].ID]
	}

	return dives, nil
}

// How many photos each of the user's dives has, by dive ID. Dives with none aren't in it.
// trip: just that trip's dives, or NULL (not Valid) for every dive, as in ListDives, so only the dives listed are counted
func (s *PostgresStore) countDivePhotos(ctx context.Context, userID string, trip pgtype.UUID) (map[string]int, error) {

	query := `SELECT p.dive_id, count(*)
	          FROM pictures p JOIN dives d ON d.id = p.dive_id
	          WHERE p.user_id = $1 AND d.user_id = $1 AND d.deleted_at IS NULL AND ($2::uuid IS NULL OR d.trip_id = $2)
	          GROUP BY p.dive_id`

	rows, err := s.pool.Query(ctx, query, userID, trip)

	if err != nil {
		return nil, fmt.Errorf("count dive photos: %w", err)
	}

	defer rows.Close()

	counts := map[string]int{}

	for rows.Next() {

		var diveID string
		var count int

		if err := rows.Scan(&diveID, &count); err != nil {
			return nil, fmt.Errorf("count dive photos: %w", err)
		}

		counts[diveID] = count
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("count dive photos: %w", err)
	}

	return counts, nil
}

// Returnining bad highlights (ascent, descent, and skipped safety stops)
// trip: just that trip's dives, or NULL (not Valid) for every dive, as in ListDives
func (s *PostgresStore) listDiveFlags(ctx context.Context, userID string, trip pgtype.UUID) (map[string][]DiveFlag, error) {

	query := `SELECT h.dive_id, h.kind, h.level, h.start_s
	          FROM dive_highlights h JOIN dives d ON d.id = h.dive_id
	          WHERE d.user_id = $1 AND d.deleted_at IS NULL AND h.level <> 'ok' AND ($2::uuid IS NULL OR d.trip_id = $2)
	          ORDER BY h.start_s, h.kind`

	rows, err := s.pool.Query(ctx, query, userID, trip)

	if err != nil {
		return nil, fmt.Errorf("list flags: %w", err)
	}

	flags := map[string][]DiveFlag{}

	defer rows.Close()
	for rows.Next() {

		var diveID string
		var flag DiveFlag
		if err := rows.Scan(&diveID, &flag.Kind, &flag.Level, &flag.StartSeconds); err != nil {
			return nil, fmt.Errorf("scan flag: %w", err)
		}

		flags[diveID] = append(flags[diveID], flag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list flags: %w", err)
	}

	return flags, nil
}

// Returns one of the user's dives, with its samples and highlights.
// Another user's dive is "not found" too, so nobody can tell which IDs exist.
func (s *PostgresStore) GetDive(ctx context.Context, userID, diveID string) (Dive, error) {

	query := `SELECT ` + diveColumns + ` FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	row := s.pool.QueryRow(ctx, query, diveID, userID)

	var d Dive
	err := scanDive(row, &d)

	// No such dive, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return Dive{}, ErrDiveNotFound
	}

	if err != nil {
		return Dive{}, fmt.Errorf("get dive: %w", err)
	}

	// The dive belongs to the user, so its samples can be read by dive ID alone
	if d.Samples, err = s.getSamples(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	// Get the highlights and events too
	if d.Highlights, err = s.getHighlights(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	if d.Events, err = s.getEvents(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	return d, nil
}

func (s *PostgresStore) DiveExists(ctx context.Context, userID, diveID string) (bool, error) {

	query := `SELECT EXISTS(SELECT 1 FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL)`

	row := s.pool.QueryRow(ctx, query, diveID, userID)

	var exists bool
	err := row.Scan(&exists)

	// No such dive, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check dive exists: %w", err)
	}

	return exists, nil
}

// Returns the user's most recent dive
// ErrDiveNotFound if the user has no dives showing
func (s *PostgresStore) GetLatestDive(ctx context.Context, userID string) (Dive, error) {

	// Same as GetDive, but picks the newest dive instead of by ID
	query := `SELECT ` + diveColumns + ` FROM dives WHERE user_id = $1 AND deleted_at IS NULL
	          ORDER BY ` + newestFirst + ` LIMIT 1`

	row := s.pool.QueryRow(ctx, query, userID)

	var d Dive
	err := scanDive(row, &d)

	// No dives yet
	if errors.Is(err, pgx.ErrNoRows) {
		return Dive{}, ErrDiveNotFound
	}

	if err != nil {
		return Dive{}, fmt.Errorf("get latest dive: %w", err)
	}

	if d.Samples, err = s.getSamples(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	if d.Highlights, err = s.getHighlights(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	if d.Events, err = s.getEvents(ctx, d.ID); err != nil {
		return Dive{}, err
	}

	return d, nil
}

// Changes one of the user's dives with a DiveChanges object
// Returns ErrDiveNotFound if the user has no such dive
func (s *PostgresStore) UpdateDive(ctx context.Context, userID, diveID string, changes DiveChanges) error {

	// The same as changing several dives, with just this one
	updated, err := s.BatchUpdateDives(ctx, userID, []string{diveID}, changes)
	if err != nil {
		return err
	}

	// Nothing updated, error
	if updated == 0 {
		return ErrDiveNotFound
	}

	return nil
}

// Changes several of the user's dives with the same DiveChanges
// Returns how many dives were changed
func (s *PostgresStore) BatchUpdateDives(ctx context.Context, userID string, diveIDs []string, changes DiveChanges) (int, error) {

	if changes.TripID != nil && *changes.TripID != "" {
		if _, err := s.GetTrip(ctx, userID, *changes.TripID); err != nil {
			return 0, err
		}
	}

	// Filter by valid dive ID
	validIDs := make([]pgtype.UUID, 0, len(diveIDs))

	for _, raw := range diveIDs {
		var id pgtype.UUID
		if id.Scan(raw) == nil {
			validIDs = append(validIDs, id)
		}
	}

	if len(validIDs) == 0 {
		return 0, nil
	}

	// The details when sent ($16, then each), then the basics when sent (their flag, then each)
	basicsFlag := 17 + len(detailColumnList)
	basicsColumns := []string{"dive_date", "dive_time", "duration_seconds", "max_depth_m", "min_temp_c", "water_type"}

	query := `UPDATE dives SET
	              exclude_from_stats = COALESCE($3, exclude_from_stats),
	              site_name = CASE WHEN $4 THEN NULLIF($5, '') ELSE site_name END,
	              location = CASE WHEN $6 THEN NULLIF($7, '') ELSE location END,
	              dive_notes = CASE WHEN $8 THEN NULLIF($9, '') ELSE dive_notes END,
	              trip_id = CASE WHEN $10 THEN NULLIF($11, '')::uuid ELSE trip_id END,
	              trip_assigned = trip_assigned OR $10,
	              manual_latitude = CASE WHEN $12 THEN $13 ELSE manual_latitude END,
	              manual_longitude = CASE WHEN $12 THEN $14 ELSE manual_longitude END,
	              location_manual = CASE WHEN $12 THEN $15 ELSE location_manual END` +
		caseSets(16, detailColumnList) + caseSets(basicsFlag, basicsColumns) + `
	          WHERE id = ANY($1) AND user_id = $2 AND deleted_at IS NULL`

	// The diver's position: a point and its area, or nils to clear it
	var latitude, longitude *float64
	var area *string
	if changes.Position != nil {
		latitude, longitude, area = changes.Position.Latitude, changes.Position.Longitude, changes.positionArea
	}

	// The details: all of them when sent, none left out
	var details DiveDetails
	if changes.Details != nil {
		details = *changes.Details
	}

	args := []any{
		validIDs,
		userID,
		changes.ExcludeFromStats,
		changes.SiteName != nil, changes.SiteName, // $4
		changes.Location != nil, changes.Location, // $6
		changes.DiveNotes != nil, changes.DiveNotes, // $8
		changes.TripID != nil, changes.TripID, // $10
		changes.Position != nil, latitude, longitude, area, // $12
		changes.Details != nil, // $16, then each detail
	}

	args = append(args, detailValues(&details)...)

	// The basics: all of them when sent (basicsFlag), in basicsColumns' order
	var date *time.Time
	var basics DiveBasics
	if changes.Basics != nil {
		basics = *changes.Basics
		date = &basics.DiveDate.Time
	}

	args = append(args, changes.Basics != nil, date, basics.DiveTime, basics.DurationSeconds, basics.MaxDepthM, basics.MinTempC, basics.WaterType)

	tag, err := s.pool.Exec(ctx, query, args...)

	if err != nil {
		return 0, fmt.Errorf("update dives: %w", err)
	}

	return int(tag.RowsAffected()), nil
}

// 'Deletes' one or more of the user's dives, all in one transaction
//
// Each dive is first marked 'deleted' (deleted_at is set). Then, for each source file those dives came from:
//
// CASE 1: All db entries for the source file have been marked deleted.
//
//	All db entries for this source file will be removed now
//
// CASE 2: The source file has other associated db entries that have NOT been marked deleted.
//
//	The deleted dives will be marked 'deleted' but not actually removed.
//
// Returns how many dives were deleted, and emptiedFiles: the source files from CASE 1, which have no
// db entries left. This lets the caller delete those files, since they're no longer needed.
//
// IDs that aren't the user's, are already deleted, or aren't valid UUIDs are skipped.
func (s *PostgresStore) DeleteDives(ctx context.Context, userID string, diveIDs []string) (deleted int, emptiedFiles []string, err error) {

	// Keep only IDs that are valid UUIDs. Others can't match a dive, and would make the
	// whole query fail (Postgres error 22P02)
	toDeleteIDs := make([]pgtype.UUID, 0, len(diveIDs))

	for _, raw := range diveIDs {
		var id pgtype.UUID
		if id.Scan(raw) == nil {
			toDeleteIDs = append(toDeleteIDs, id)
		}
	}

	if len(toDeleteIDs) == 0 {
		return 0, nil, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("begin: %w", err)
	}

	// Roll back transaction on error
	defer tx.Rollback(ctx)

	// It's importiant to lock ALL rows from the same file key to avoid concurrency issues
	// when multiple dives are deleted from the same file concurrently
	// Ex DELETE(d1, f1) + DELETE(d2, f1) -> both may leave f1 behind
	// Another delete touching the same files is blocked here until the current transaction ends,
	// so the queries below always see its result.
	// ORDER BY id: everyone locks in the same order, so two deletes can't deadlock
	lockQuery := `SELECT 1 FROM dives
	              WHERE user_id = $1 AND file_key IN (SELECT file_key FROM dives WHERE user_id = $1 AND id = ANY($2))
	              ORDER BY id FOR UPDATE`

	_, err = tx.Exec(ctx, lockQuery, userID, toDeleteIDs)

	if err != nil {
		return 0, nil, fmt.Errorf("lock files' dives: %w", err)
	}

	// Dives entered by hand have no file to bring them back from, so they're removed straight away
	manualQuery := `DELETE FROM dives WHERE user_id = $1 AND id = ANY($2) AND file_key IS NULL AND deleted_at IS NULL`

	tag, err := tx.Exec(ctx, manualQuery, userID, toDeleteIDs)

	if err != nil {
		return 0, nil, fmt.Errorf("remove dives entered by hand: %w", err)
	}

	manualDeleted := int(tag.RowsAffected())

	// Just set deleted_at column, don't remove the rows
	// Only dives that are still showing. Returns the file each one came from
	hideQuery := `UPDATE dives SET deleted_at = now()
	              WHERE user_id = $1 AND id = ANY($2) AND deleted_at IS NULL AND file_key IS NOT NULL
	              RETURNING file_key`

	rows, err := tx.Query(ctx, hideQuery, userID, toDeleteIDs)

	if err != nil {
		return 0, nil, fmt.Errorf("hide dives: %w", err)
	}

	touchedFiles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, nil, fmt.Errorf("hide dives: %w", err)
	}

	// No dives from files: only dives entered by hand, if any
	if len(touchedFiles) == 0 {
		if err := tx.Commit(ctx); err != nil {
			return 0, nil, fmt.Errorf("commit: %w", err)
		}
		return manualDeleted, nil, nil
	}

	// CASE 1: Remove the rows for ALL associated rows of each file with no dives left showing
	// (samples go with them, ON DELETE CASCADE). Files with dives still showing are CASE 2, left as is.
	// Returns one row per removed dive, so a file can repeat
	removeQuery := `DELETE FROM dives d
	                WHERE d.user_id = $1 AND d.file_key = ANY($2)
	                  AND NOT EXISTS (SELECT 1 FROM dives o
	                                  WHERE o.user_id = $1 AND o.file_key = d.file_key AND o.deleted_at IS NULL)
	                RETURNING d.file_key`

	rows, err = tx.Query(ctx, removeQuery, userID, touchedFiles)

	if err != nil {
		return 0, nil, fmt.Errorf("remove emptied files' dives: %w", err)
	}

	// Read back the file key of each removed row
	removed, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, nil, fmt.Errorf("remove emptied files' dives: %w", err)
	}

	// Commit the db changes
	if err := tx.Commit(ctx); err != nil {
		return 0, nil, fmt.Errorf("commit: %w", err)
	}

	// One entry per file
	seen := map[string]bool{}
	for _, key := range removed {
		if !seen[key] {
			seen[key] = true
			emptiedFiles = append(emptiedFiles, key)
		}
	}

	return len(touchedFiles) + manualDeleted, emptiedFiles, nil
}

// Restores previously-deleted dives that weren't actually removed from the database because
// the source file (in S3) had other, non-deleted dives contained in it. The dives need to
// stay in the db, marked with a deleted flag, to avoid them being re-added to the db in a
// valid state should there ever be some kind of re-processing on the source files for
// whatever reason
//
// This function just un-sets the deleted flag in the DB column, useful only in the case
// where the original source file is re-uploaded. The intent of the user is assumed to be
// to restore the dive.
func (s *PostgresStore) RestoreDives(ctx context.Context, userID, fileKey string) error {

	query := `UPDATE dives SET deleted_at = NULL WHERE user_id = $1 AND file_key = $2 AND deleted_at IS NOT NULL`

	_, err := s.pool.Exec(ctx, query, userID, fileKey)

	if err != nil {
		return fmt.Errorf("restore dives: %w", err)
	}

	return nil
}
