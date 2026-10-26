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

	rows, err := s.pool.Query(ctx,
		`SELECT `+diveColumns+` FROM dives WHERE user_id = $1 ORDER BY start_time DESC`,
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
		`SELECT `+diveColumns+` FROM dives WHERE id = $1 AND user_id = $2`,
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
