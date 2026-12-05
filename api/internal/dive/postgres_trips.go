package dive

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Returns the user's trips, newest first
func (s *PostgresStore) GetTrips(ctx context.Context, userID string) ([]Trip, error) {

	rows, err := s.pool.Query(ctx,
		`SELECT id, name FROM trips WHERE user_id = $1 ORDER BY created_at DESC`,
		userID)

	if err != nil {
		return nil, fmt.Errorf("get trips: %w", err)
	}

	// Empty list rather than nil, so the API returns [] instead of null
	trips := []Trip{}

	defer rows.Close()

	for rows.Next() {

		var trip Trip
		if err := rows.Scan(&trip.ID, &trip.Name); err != nil {
			return nil, fmt.Errorf("scan trip: %w", err)
		}

		trips = append(trips, trip)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get trips: %w", err)
	}

	return trips, nil
}

// Returns one of the user's trips.
// Another user's trip is "not found" too, like GetDive
func (s *PostgresStore) GetTrip(ctx context.Context, userID, tripID string) (Trip, error) {

	var trip Trip
	err := s.pool.QueryRow(ctx,
		`SELECT id, name FROM trips WHERE id = $1 AND user_id = $2`,
		tripID, userID).Scan(&trip.ID, &trip.Name)

	// No such trip, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return Trip{}, ErrTripNotFound
	}

	if err != nil {
		return Trip{}, fmt.Errorf("get trip: %w", err)
	}

	return trip, nil
}
