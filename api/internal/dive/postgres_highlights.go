package dive

// Postgres side of highlights (analysis.go), the dive_highlights table in internal/db/schema.sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Saves a dive's highlights, inside the caller's transaction, with COPY like saveSamples: one round trip, not one per
// highlight
func saveHighlights(ctx context.Context, tx pgx.Tx, diveID string, highlights []DiveHighlight) error {

	// One row per highlight, columns in the same order as the list below
	_, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"dive_highlights"},
		[]string{"dive_id", "kind", "level", "start_s", "end_s", "start_depth_m", "end_depth_m", "max_rate_m_min"},
		pgx.CopyFromSlice(len(highlights), func(i int) ([]any, error) {
			h := highlights[i]
			return []any{diveID, h.Kind, h.Level, h.StartSeconds, h.EndSeconds, h.StartDepthM, h.EndDepthM, h.MaxRateMMin}, nil
		}))

	if err != nil {
		return fmt.Errorf("copy highlights: %w", err)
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
