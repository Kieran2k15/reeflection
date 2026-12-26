package dive

// The logbook photo a scanned dive was read from

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// The S3 key of the logbook page photo a dive was read from. ErrDiveNotFound if it isn't one of the user's showing dives,
// ErrNoFile if it wasn't scanned from a photo
func (s *PostgresStore) GetLogbookScan(ctx context.Context, userID, diveID string) (string, error) {

	query := `SELECT file_key, format FROM dives WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	var key *string
	var format string
	err := s.pool.QueryRow(ctx, query, diveID, userID).Scan(&key, &format)

	// No such dive, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return "", ErrDiveNotFound
	}

	if err != nil {
		return "", fmt.Errorf("get dive photo: %w", err)
	}

	if key == nil || Format(format) != FormatLogbook {
		return "", ErrNoFile
	}

	return *key, nil
}

// The user's showing dives saved from a logbook photo, their IDs by their place on the page (from 0)
func (s *PostgresStore) SavedFromLogbookScan(ctx context.Context, userID, scanKey string) (map[int]string, error) {

	query := `SELECT file_dive_index, id FROM dives
	          WHERE user_id = $1 AND file_key = $2 AND format = 'logbook' AND deleted_at IS NULL`

	rows, err := s.pool.Query(ctx, query, userID, scanKey)
	if err != nil {
		return nil, fmt.Errorf("dives saved from photo: %w", err)
	}
	defer rows.Close()

	saved := map[int]string{}
	for rows.Next() {
		var index int
		var id string
		if err := rows.Scan(&index, &id); err != nil {
			return nil, fmt.Errorf("dives saved from photo: %w", err)
		}
		saved[index] = id
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("dives saved from photo: %w", err)
	}

	return saved, nil
}
