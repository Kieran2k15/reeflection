package dive

// Postgres side of the summary (summary.go)

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Postgres queries for summary data
const (
	deepestDiveQuery = `SELECT id, max_depth_m FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats
		ORDER BY max_depth_m DESC, start_time_local DESC LIMIT 1`

	longestDiveQuery = `SELECT id, duration_seconds FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats
		ORDER BY duration_seconds DESC, start_time_local DESC LIMIT 1`

	coldestDiveQuery = `SELECT id, min_temp_c FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats AND min_temp_c IS NOT NULL
		ORDER BY min_temp_c ASC, start_time_local DESC LIMIT 1`

	// Uses each dive's coldest sample
	warmestDiveQuery = `SELECT id, min_temp_c FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats AND min_temp_c IS NOT NULL
		ORDER BY min_temp_c DESC, start_time_local DESC LIMIT 1`

	deepDivesCountQuery = `SELECT count(*) FILTER (WHERE max_depth_m >= $2)
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`

	totalDivesQuery = `SELECT count(*),
		count(*) FILTER (WHERE duration_seconds > $2),
		COALESCE(sum(duration_seconds), 0)
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`

	totalDivesYearQuery = `SELECT count(*) FILTER (WHERE start_time_local >= $2)
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`
)

func (s *PostgresStore) GetSummary(ctx context.Context, userID string) (DiveSummary, error) {

	var summary DiveSummary

	// Total number of dives
	err := s.pool.QueryRow(ctx,
		totalDivesQuery,
		userID,
		countedDiveSeconds).Scan(&summary.TotalDives, &summary.TotalCountedDives, &summary.TotalSeconds)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("summary totals: %w", err)
	}

	// Total number of dives at or below 30m
	err = s.pool.QueryRow(ctx,
		deepDivesCountQuery,
		userID,
		deepDiveM).Scan(&summary.DeepDivesCount)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("deep dives totals: %w", err)
	}

	// 12 months ago
	yearStart := time.Now().AddDate(-1, 0, 0)

	// Count of all dives recorded in the last 12 months
	err = s.pool.QueryRow(ctx,
		totalDivesYearQuery,
		userID,
		yearStart).Scan(&summary.TotalYearDives)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("total dives year: %w", err)
	}

	// Deepest dive
	if summary.Deepest, err = s.getRecord(ctx, deepestDiveQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("deepest dive: %w", err)
	}

	// Longest dive
	if summary.Longest, err = s.getRecord(ctx, longestDiveQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("longest dive: %w", err)
	}

	// Coldest dive
	if summary.Coldest, err = s.getRecord(ctx, coldestDiveQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("coldest dive: %w", err)
	}

	// Warmest dive (of the coldest points)
	if summary.Warmest, err = s.getRecord(ctx, warmestDiveQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("warmest dive: %w", err)
	}

	return summary, nil
}

// Runs one of the queries specified
func (s *PostgresStore) getRecord(ctx context.Context, query, userID string) (*DiveRecord, error) {

	var record DiveRecord
	err := s.pool.QueryRow(ctx, query, userID).Scan(&record.DiveID, &record.Value)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &record, nil
}
