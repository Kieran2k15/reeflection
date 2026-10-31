package dive

// Saving and reading dives in Postgres (the dives table in internal/db/schema.sql)

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Returned by DiveStore.GetDive when the user has no dive with that ID
var ErrDiveNotFound = errors.New("dive not found")

// Columns returned for a dive, shared by the list and single dive queries
const diveColumns = `id, start_time, duration_seconds, max_depth_m, min_temp_c, format, filename`

type PostgresStore struct {
	pool *pgxpool.Pool
}

// Returns a PostgresStore that uses an open database pool (from db.Open)
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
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

	for i, d := range dives {

		// RETURNING gives back the new dive's ID. If the dive was already saved,
		// DO NOTHING inserts no row, so nothing comes back (pgx.ErrNoRows)
		var diveID string
		err := tx.QueryRow(ctx,
			`INSERT INTO dives (user_id, file_key, file_dive_index, filename, format,
			                    start_time, duration_seconds, max_depth_m, min_temp_c)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 ON CONFLICT (user_id, file_key, file_dive_index) DO NOTHING
			 RETURNING id`,
			userID, fileKey, i, filename, string(format),
			d.StartTime, d.DurationSeconds, d.MaxDepthM, d.MinTempC).Scan(&diveID)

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
	}

	return tx.Commit(ctx)
}

// Saves a dive's samples and tank pressures with COPY, faster than INSERT
func saveSamples(ctx context.Context, tx pgx.Tx, diveID string, samples []Sample) error {

	// One row per sample, columns in the same order as the list below
	_, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"samples"},
		[]string{"dive_id", "seconds", "depth_m", "temp_c", "ppo2_bar", "ndl_seconds"},
		pgx.CopyFromSlice(len(samples), func(i int) ([]any, error) {
			s := samples[i]
			return []any{diveID, s.Seconds, s.DepthM, s.TempC, s.PPO2Bar, s.NDLSeconds}, nil
		}))

	if err != nil {
		return fmt.Errorf("copy samples: %w", err)
	}

	// One row per tank per sample
	var tanks [][]any
	for _, s := range samples {
		for _, tp := range s.TankPressures {
			tanks = append(tanks, []any{diveID, s.Seconds, tp.Ref, tp.Pressure})
		}
	}

	_, err = tx.CopyFrom(ctx,
		pgx.Identifier{"sample_tank_pressures"},
		[]string{"dive_id", "seconds", "ref", "pressure_bar"},
		pgx.CopyFromRows(tanks))

	if err != nil {
		return fmt.Errorf("copy tank pressures: %w", err)
	}

	return nil
}

// Returns the user's dives, newest first, without samples
func (s *PostgresStore) ListDives(ctx context.Context, userID string) ([]Dive, error) {

	// Fetch dives, ignore entries that have deleted_at set
	rows, err := s.pool.Query(ctx,
		`SELECT `+diveColumns+` FROM dives WHERE user_id = $1 AND deleted_at IS NULL ORDER BY start_time DESC`,
		userID)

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

	return dives, rows.Err()
}

// Returns one of the user's dives, with its samples.
// Another user's dive is "not found" too, so nobody can tell which IDs exist.
func (s *PostgresStore) GetDive(ctx context.Context, userID, diveID string) (Dive, error) {

	row := s.pool.QueryRow(ctx,
		`SELECT `+diveColumns+` FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		diveID, userID)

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

	return d, nil
}

// 'Deletes' one of the user's dives.
//
// CASE 1: All db entries for the source file have been marked deleted.
//
//	All db entries for this source file will be removed now
//
// CASE 2: The source file has other associated db entries that have NOT been marked deleted.
//
//	This dive will be marked 'deleted' but not actually removed.
//
// Returns fileKey and lastInFile, which tells the caller that this is the last undeleted db entry
// that was sourced from 'fileKey'. This lets the caller delete the associated file, since it's no longer needed.
func (s *PostgresStore) DeleteDive(ctx context.Context, userID, diveID string) (fileKey string, lastInFile bool, err error) {

	// The check and the delete happen together, so two deletes at once can't both think they're "not last"
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("begin: %w", err)
	}

	// Roll back transaction on error
	defer tx.Rollback(ctx)

	// It's importiant to lock ALL rows from the same file key to avoid concurrency issues
	// when multiple dives are deleted from the same file concurrently
	// Ex DELETE(d1, f1) + DELETE(d2, f1) -> both may return lastInFile = false
	_, err = tx.Exec(ctx,
		`SELECT id, deleted_at IS NOT NULL FROM dives
		WHERE user_id = $1 AND file_key = (SELECT file_key FROM dives WHERE id = $2 AND user_id = $1)
		ORDER BY id FOR UPDATE`,
		userID, diveID)

	// 22P02 - not a valid UUID (22P02)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return "", false, ErrDiveNotFound
	}
	if err != nil {
		return "", false, fmt.Errorf("lock file's dives: %w", err)
	}

	// Find the specific row for this dive
	// Populate fileKey with the associated file from FileStore
	// FOR UPDATE locks the row until the transaction ends
	err = tx.QueryRow(ctx,
		`SELECT file_key FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL FOR UPDATE`,
		diveID, userID).Scan(&fileKey)

	// Couldn't find dive, or otherwise invalid request

	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return "", false, ErrDiveNotFound
	}

	if err != nil {
		return "", false, fmt.Errorf("couldn't find dive: %w", err)
	}

	// Check if the file has other associated dives
	var otherFileDivesExist bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM dives
		                WHERE user_id = $1 AND file_key = $2 AND id <> $3 AND deleted_at IS NULL)`,
		userID, fileKey, diveID).Scan(&otherFileDivesExist)

	if err != nil {
		return "", false, fmt.Errorf("check file's other dives: %w", err)
	}

	if otherFileDivesExist {
		// Just set deleted_at column, don't remove the row
		_, err = tx.Exec(ctx, `UPDATE dives SET deleted_at = now() WHERE id = $1`, diveID)
	} else {
		// Remove the rows for ALL associated rows for the file 'fileKey'
		_, err = tx.Exec(ctx, `DELETE FROM dives WHERE user_id = $1 AND file_key = $2`, userID, fileKey)
	}

	if err != nil {
		return "", false, fmt.Errorf("delete dive: %w", err)
	}

	// Commit the db changes
	if err := tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("commit: %w", err)
	}

	return fileKey, !otherFileDivesExist, nil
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

	_, err := s.pool.Exec(ctx,
		`UPDATE dives SET deleted_at = NULL WHERE user_id = $1 AND file_key = $2 AND deleted_at IS NOT NULL`,
		userID, fileKey)

	if err != nil {
		return fmt.Errorf("restore dives: %w", err)
	}

	return nil
}

// Reads a dive's samples in time order, with their tank pressures
func (s *PostgresStore) getSamples(ctx context.Context, diveID string) ([]Sample, error) {

	rows, err := s.pool.Query(ctx,
		`SELECT seconds, depth_m, temp_c, ppo2_bar, ndl_seconds
		 FROM samples WHERE dive_id = $1 ORDER BY seconds`,
		diveID)

	if err != nil {
		return nil, fmt.Errorf("get samples: %w", err)
	}

	// Remembers where each second's sample is, to attach tank pressures below
	var samples []Sample
	index := map[int]int{}

	defer rows.Close()
	for rows.Next() {

		var smp Sample
		if err := rows.Scan(&smp.Seconds, &smp.DepthM, &smp.TempC, &smp.PPO2Bar, &smp.NDLSeconds); err != nil {
			return nil, fmt.Errorf("scan sample: %w", err)
		}

		index[smp.Seconds] = len(samples)
		samples = append(samples, smp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get samples: %w", err)
	}

	// Tank pressures, attached to their sample by time
	rows, err = s.pool.Query(ctx,
		`SELECT seconds, ref, pressure_bar
		 FROM sample_tank_pressures WHERE dive_id = $1 ORDER BY seconds, ref`,
		diveID)

	if err != nil {
		return nil, fmt.Errorf("get tank pressures: %w", err)
	}

	defer rows.Close()
	for rows.Next() {

		var seconds int
		var tp SampleTankPressure
		if err := rows.Scan(&seconds, &tp.Ref, &tp.Pressure); err != nil {
			return nil, fmt.Errorf("scan tank pressure: %w", err)
		}

		// The foreign key guarantees the sample exists
		i := index[seconds]
		samples[i].TankPressures = append(samples[i].TankPressures, tp)
	}

	return samples, rows.Err()
}

// Reads the diveColumns into d
func scanDive(row pgx.Row, d *Dive) error {

	var format string
	if err := row.Scan(&d.ID, &d.StartTime, &d.DurationSeconds, &d.MaxDepthM, &d.MinTempC, &format, &d.Filename); err != nil {
		return err
	}

	// Postgres returns times in the server's time zone, always use UTC in the API
	d.StartTime = d.StartTime.UTC()
	d.Format = Format(format)
	return nil
}
