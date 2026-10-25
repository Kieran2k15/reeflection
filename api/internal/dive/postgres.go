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

		// samples is a jsonb column, pgx turns the Go slice into JSON
		_, err := tx.Exec(ctx,
			`INSERT INTO dives (user_id, file_key, file_dive_index, filename, format,
			                    start_time, duration_seconds, max_depth_m, min_temp_c, samples)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			 ON CONFLICT (user_id, file_key, file_dive_index) DO NOTHING`,
			userID, fileKey, i, filename, string(format),
			d.StartTime, d.DurationSeconds, d.MaxDepthM, d.MinTempC, d.Samples)

		if err != nil {
			return fmt.Errorf("insert dive %d: %w", i, err)
		}
	}

	return tx.Commit(ctx)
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
		`SELECT `+diveColumns+`, samples FROM dives WHERE id = $1 AND user_id = $2`,
		diveID, userID)

	var d Dive
	err := scanDive(row, &d, &d.Samples)

	// No such dive, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return Dive{}, ErrDiveNotFound
	}

	if err != nil {
		return Dive{}, fmt.Errorf("get dive: %w", err)
	}

	return d, nil
}

// Reads the diveColumns into d, plus any extra columns that follow them
func scanDive(row pgx.Row, d *Dive, extra ...any) error {

	var format string
	dest := append([]any{&d.ID, &d.StartTime, &d.DurationSeconds, &d.MaxDepthM, &d.MinTempC, &format, &d.Filename}, extra...)

	if err := row.Scan(dest...); err != nil {
		return err
	}

	// Postgres returns times in the server's time zone, always use UTC in the API
	d.StartTime = d.StartTime.UTC()
	d.Format = Format(format)
	return nil
}
