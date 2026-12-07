package dive

// Postgres side of reflections (reflection.go)

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// The dive's saved reflection. ErrReflectionNotFound if there isn't one,
// or the dive isn't the user's (so nobody can tell which IDs exist)
func (s *PostgresStore) GetReflection(ctx context.Context, userID, diveID string) (Reflection, error) {

	var reflection Reflection
	query := `SELECT r.text, r.model, r.created_at
	          FROM dive_reflections r JOIN dives d ON d.id = r.dive_id
	          WHERE r.dive_id = $1 AND d.user_id = $2 AND d.deleted_at IS NULL`

	err := s.pool.QueryRow(ctx, query, diveID, userID).Scan(&reflection.Text, &reflection.Model, &reflection.CreatedAt)

	// No reflection, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return Reflection{}, ErrReflectionNotFound
	}

	if err != nil {
		return Reflection{}, fmt.Errorf("get reflection: %w", err)
	}

	return reflection, nil
}

// Saves the dive's reflection, replacing an older one.
// ErrDiveNotFound if the dive isn't the user's
func (s *PostgresStore) SaveReflection(ctx context.Context, userID, diveID string, reflection Reflection) error {

	// Only inserts when the dive belongs to the user
	query := `INSERT INTO dive_reflections (dive_id, text, model, created_at)
	          SELECT id, $3, $4, $5 FROM dives WHERE id = $1 AND user_id = $2
	          ON CONFLICT (dive_id) DO UPDATE SET text = EXCLUDED.text, model = EXCLUDED.model, created_at = EXCLUDED.created_at`

	tag, err := s.pool.Exec(ctx, query, diveID, userID, reflection.Text, reflection.Model, reflection.CreatedAt)

	if err != nil {
		return fmt.Errorf("save reflection: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrDiveNotFound
	}

	return nil
}
