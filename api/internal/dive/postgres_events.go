package dive

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func saveEvents(ctx context.Context, tx pgx.Tx, diveID string, events []DiveEvent) error {

	query := `INSERT INTO dive_events (dive_id, seconds, kind) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`

	for _, event := range events {

		_, err := tx.Exec(ctx, query, diveID, event.Seconds, event.Kind)

		if err != nil {
			return fmt.Errorf("insert event: %w", err)
		}
	}

	return nil
}

func (s *PostgresStore) getEvents(ctx context.Context, diveID string) ([]DiveEvent, error) {

	query := `SELECT kind, seconds FROM dive_events WHERE dive_id = $1 ORDER BY seconds, kind`

	rows, err := s.pool.Query(ctx, query, diveID)

	if err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}

	var events []DiveEvent

	defer rows.Close()
	for rows.Next() {

		var event DiveEvent
		if err := rows.Scan(&event.Kind, &event.Seconds); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}

	return events, nil
}
