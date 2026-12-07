package dive

// Postgres side of highlights (analysis.go), the dive_highlights table in internal/db/schema.sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Saves a dive's highlights, inside the caller's transaction (like saveSamples)
func saveHighlights(ctx context.Context, tx pgx.Tx, diveID string, highlights []DiveHighlight) error {

	query := `INSERT INTO dive_highlights (dive_id, kind, level, start_s, end_s, start_depth_m, end_depth_m, max_rate_m_min)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	for _, highlight := range highlights {

		_, err := tx.Exec(ctx, query,
			diveID, highlight.Kind, highlight.Level, highlight.StartSeconds, highlight.EndSeconds,
			highlight.StartDepthM, highlight.EndDepthM, highlight.MaxRateMMin)

		if err != nil {
			return fmt.Errorf("insert highlight: %w", err)
		}
	}

	return nil
}

// The dive's saved highlights in time order, by dive ID alone.
// Callers check the dive is the user's first (like getSamples)
func (s *PostgresStore) getHighlights(ctx context.Context, diveID string) ([]DiveHighlight, error) {

	query := `SELECT kind, level, start_s, end_s, start_depth_m, end_depth_m, max_rate_m_min
	          FROM dive_highlights WHERE dive_id = $1 ORDER BY start_s, kind`

	rows, err := s.pool.Query(ctx, query, diveID)

	if err != nil {
		return nil, fmt.Errorf("get highlights: %w", err)
	}

	var highlights []DiveHighlight

	defer rows.Close()
	for rows.Next() {

		var highlight DiveHighlight
		if err := rows.Scan(
			&highlight.Kind, &highlight.Level, &highlight.StartSeconds,
			&highlight.EndSeconds, &highlight.StartDepthM, &highlight.EndDepthM,
			&highlight.MaxRateMMin); err != nil {

			return nil, fmt.Errorf("scan highlight: %w", err)
		}

		highlights = append(highlights, highlight)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get highlights: %w", err)
	}

	return highlights, nil
}
