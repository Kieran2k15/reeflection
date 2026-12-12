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

	averageMaxDepthQuery = `SELECT COALESCE(avg(max_depth_m), 0) FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`

	averageDurationQuery = `SELECT COALESCE(avg(duration_seconds), 0) FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`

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

	divesByMonthQuery = `SELECT to_char(start_time_local, 'YYYY-MM'), count(*)
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats
		AND start_time_local >= to_date($2, 'YYYY-MM')
		GROUP BY 1`

	// The water setting on the dive computer
	// Custom isn't counted currently
	waterTypeQuery = `SELECT count(*) FILTER (WHERE water_type = 'salt'),
		count(*) FILTER (WHERE water_type = 'fresh'),
		count(*) FILTER (WHERE water_type = 'en13319')
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats`

	shortestSurfaceIntervalQuery = `SELECT id, surface_interval_seconds FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats AND surface_interval_seconds > 0
		ORDER BY surface_interval_seconds ASC, start_time_local DESC LIMIT 1`

	longestSurfaceIntervalQuery = `SELECT id, surface_interval_seconds FROM dives
		WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats AND surface_interval_seconds > 0
		ORDER BY surface_interval_seconds DESC, start_time_local DESC LIMIT 1`

	// Counts of dives by their highlights.
	// A dive only has a safety stop highlight if it needed a stop
	safetyQuery = `SELECT
		count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.level IN ('warn', 'critical'))),
		count(*) FILTER (WHERE EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.kind = 'safety_stop')),
		count(*) FILTER (WHERE EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.kind = 'safety_stop' AND h.level IN ('warn', 'critical'))),
		count(*) FILTER (WHERE EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.kind = 'safety_stop' AND h.level = 'minor')),
		count(*) FILTER (WHERE EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.kind = 'ascent' AND h.level IN ('warn', 'critical')))
		FROM dives d WHERE d.user_id = $1 AND d.deleted_at IS NULL AND NOT d.exclude_from_stats`

	// The country is the part after the last comma ("Quintana Roo, Mexico"), or the whole text if there's none ("Egypt").
	// A region is a whole "Region, Country"
	placesQuery = `SELECT
		count(DISTINCT lower(trim(substring(location from '[^,]*$')))),
		count(DISTINCT lower(trim(location))) FILTER (WHERE location LIKE '%,%')
		FROM (SELECT ` + shownLocation + ` AS location FROM dives
		      WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats) shown
		WHERE location IS NOT NULL`

	// Fetch trips with at least one counted dive
	tripsQuery = `SELECT count(DISTINCT trip_id)
		FROM dives WHERE user_id = $1 AND deleted_at IS NULL AND NOT exclude_from_stats AND trip_id IS NOT NULL`

	totalDecoDivesQuery = `SELECT count(*)
		FROM dives d
		WHERE d.user_id = $1 AND d.deleted_at IS NULL AND NOT d.exclude_from_stats
		AND EXISTS (SELECT 1 FROM dive_highlights h WHERE h.dive_id = d.id AND h.kind = 'deco')`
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

	// Total number of deco dives
	err = s.pool.QueryRow(ctx,
		totalDecoDivesQuery,
		userID).Scan(&summary.TotalDecoDives)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("deco dives totals: %w", err)
	}

	// Clean dives, safety stops and fast ascents
	err = s.pool.QueryRow(ctx,
		safetyQuery,
		userID).Scan(&summary.CleanDives, &summary.StopNeededDives, &summary.MissedStopDives, &summary.ShortStopDives, &summary.FastAscentDives)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("safety totals: %w", err)
	}

	// Countries and regions
	err = s.pool.QueryRow(ctx,
		placesQuery,
		userID).Scan(&summary.Countries, &summary.Regions)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("places totals: %w", err)
	}

	// Trip count
	err = s.pool.QueryRow(ctx,
		tripsQuery,
		userID).Scan(&summary.Trips)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("trips total: %w", err)
	}

	// Dives by the computer's water setting
	err = s.pool.QueryRow(ctx,
		waterTypeQuery,
		userID).Scan(&summary.SaltWaterDives, &summary.FreshWaterDives, &summary.EN13319WaterDives)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("water type totals: %w", err)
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

	// Dives per month
	if summary.DivesByMonth, err = s.divesByMonth(ctx, userID, time.Now()); err != nil {
		return DiveSummary{}, fmt.Errorf("dives by month: %w", err)
	}

	// Average Max Depth
	err = s.pool.QueryRow(ctx,
		averageMaxDepthQuery,
		userID).Scan(&summary.AverageMaxDepth)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("average max depth: %w", err)
	}

	// Average Dive Duration
	err = s.pool.QueryRow(ctx,
		averageDurationQuery,
		userID).Scan(&summary.AverageDuration)

	if err != nil {
		return DiveSummary{}, fmt.Errorf("average dive duration: %w", err)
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

	// Shortest surface interval before a dive
	if summary.ShortestSurfaceInterval, err = s.getRecord(ctx, shortestSurfaceIntervalQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("shortest surface interval: %w", err)
	}

	// Longest surface interval before a dive
	if summary.LongestSurfaceInterval, err = s.getRecord(ctx, longestSurfaceIntervalQuery, userID); err != nil {
		return DiveSummary{}, fmt.Errorf("longest surface interval: %w", err)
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

// Dives per month for this month and the 11 before it, oldest first, with 0 for months without dives.
func (s *PostgresStore) divesByMonth(ctx context.Context, userID string, now time.Time) ([]MonthCount, error) {

	months := lastTwelveMonths(now)

	rows, err := s.pool.Query(ctx, divesByMonthQuery, userID, months[0])
	if err != nil {
		return nil, err
	}

	// One MonthCount per row, in column order (month, dives)
	counts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[MonthCount])
	if err != nil {
		return nil, err
	}

	found := map[string]int{}
	for _, c := range counts {
		found[c.Month] = c.DiveCount
	}

	result := make([]MonthCount, len(months))
	for i, month := range months {
		result[i] = MonthCount{Month: month, DiveCount: found[month]}
	}

	return result, nil
}
