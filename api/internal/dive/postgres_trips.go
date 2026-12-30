package dive

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Reads a trip row into trip
func scanTrip(row pgx.Row, trip *Trip) error {

	// Postgres gives NULL dates for a trip with no dives
	var firstDive, lastDive *time.Time
	if err := row.Scan(
		&trip.ID,
		&trip.Name,
		&trip.CoverID,
		&firstDive,
		&lastDive,
		&trip.DiveCount,
		&trip.PhotoCount); err != nil {
		return err
	}

	if firstDive != nil {
		trip.FirstDive = &LocalDate{*firstDive}
	}

	if lastDive != nil {
		trip.LastDive = &LocalDate{*lastDive}
	}

	return nil
}

// How many photos a trip has, as a column of a query on trips t: its own and its dives' (not a deleted dive's), the
// same photos as GET /dive/pictures?trip_id=
const tripPhotoCount = `(SELECT count(*) FROM pictures p
	                   LEFT JOIN dives pd ON pd.id = p.dive_id AND pd.deleted_at IS NULL
	                   WHERE p.user_id = t.user_id AND (p.trip_id = t.id OR pd.trip_id = t.id))`

// Returns the user's trips, newest first by their first dive
// Trips with no dives yet come first, newest made first
func (s *PostgresStore) GetTrips(ctx context.Context, userID string) ([]Trip, error) {

	query := `SELECT t.id, t.name, t.cover_id, min(d.dive_date), max(d.dive_date), count(d.id), ` + tripPhotoCount + `
	          FROM trips t
	          LEFT JOIN dives d ON d.trip_id = t.id AND d.deleted_at IS NULL
	          WHERE t.user_id = $1
	          GROUP BY t.id
	          ORDER BY min(d.dive_date) DESC NULLS FIRST, t.created_at DESC`

	rows, err := s.pool.Query(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("get trips: %w", err)
	}

	// Empty list rather than nil, so the API returns [] instead of null
	trips := []Trip{}

	defer rows.Close()

	for rows.Next() {

		var trip Trip
		if err := scanTrip(rows, &trip); err != nil {
			return nil, fmt.Errorf("scan trip: %w", err)
		}

		trips = append(trips, trip)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get trips: %w", err)
	}

	return trips, nil
}

func (s *PostgresStore) TripExists(ctx context.Context, userID, tripID string) (bool, error) {

	query := `SELECT EXISTS(SELECT 1 FROM trips WHERE id = $1 AND user_id = $2)`

	var exists bool
	err := s.pool.QueryRow(ctx, query, tripID, userID).Scan(&exists)

	// The ID isn't even a valid UUID (Postgres error 22P02): no such trip
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("trip exists: %w", err)
	}

	return exists, nil
}

// Returns one of the user's trips.
// Another user's trip is "not found" too, like GetDive
func (s *PostgresStore) GetTrip(ctx context.Context, userID, tripID string) (Trip, error) {

	var trip Trip

	query := `SELECT t.id, t.name, t.cover_id, min(d.dive_date), max(d.dive_date), count(d.id), ` + tripPhotoCount + `
	          FROM trips t
	          LEFT JOIN dives d ON d.trip_id = t.id AND d.deleted_at IS NULL
	          WHERE t.id = $1 AND t.user_id = $2
	          GROUP BY t.id`

	err := scanTrip(s.pool.QueryRow(ctx, query, tripID, userID), &trip)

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

// Update a trip with any included changes (name, cover, etc.)
func (s *PostgresStore) UpdateTrip(ctx context.Context, userID, tripID string, changes TripChanges) error {

	if changes.CoverID != nil && *changes.CoverID != "" {

		usable, err := s.canUsePicture(ctx, userID, *changes.CoverID)
		if err != nil {
			return err
		}

		if !usable {
			return ErrPictureNotFound
		}
	}

	query := `UPDATE trips
	          SET name = coalesce($1, name),
	              cover_id = CASE WHEN $2::text IS NULL THEN cover_id ELSE nullif($2::text, '')::uuid END
	          WHERE id = $3 AND user_id = $4`

	tag, err := s.pool.Exec(ctx, query, changes.Name, changes.CoverID, tripID, userID)

	// No such trip, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return ErrTripNotFound
	}

	if err != nil {
		return fmt.Errorf("update trip: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrTripNotFound
	}

	return nil
}

func (s *PostgresStore) DeleteTrip(ctx context.Context, userID string, tripID string) error {

	query := `DELETE FROM trips WHERE id = $1 AND user_id = $2`

	tag, err := s.pool.Exec(ctx, query, tripID, userID)

	// No such trip, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return ErrTripNotFound
	}

	if err != nil {
		return fmt.Errorf("delete trip: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrTripNotFound
	}

	return nil
}

func (s *PostgresStore) CreateTrip(ctx context.Context, userID string, name string) (Trip, error) {

	trip := Trip{Name: name}
	query := `INSERT INTO trips (user_id, name) VALUES ($1, $2) RETURNING id`

	err := s.pool.QueryRow(ctx, query, userID, name).Scan(&trip.ID)

	if err != nil {
		return Trip{}, fmt.Errorf("create trip: %w", err)
	}

	return trip, nil
}
