package dive

// Saving and reading dive samples in Postgres (the samples and sample_tank_pressures tables in internal/db/schema.sql)

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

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

// Reads a dive's samples in time order, with their tank pressures
func (s *PostgresStore) getSamples(ctx context.Context, diveID string) ([]Sample, error) {

	samplesQuery := `SELECT seconds, depth_m, temp_c, ppo2_bar, ndl_seconds
	                 FROM samples WHERE dive_id = $1 ORDER BY seconds`

	rows, err := s.pool.Query(ctx, samplesQuery, diveID)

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
	tanksQuery := `SELECT seconds, ref, pressure_bar
	               FROM sample_tank_pressures WHERE dive_id = $1 ORDER BY seconds, ref`

	rows, err = s.pool.Query(ctx, tanksQuery, diveID)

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
