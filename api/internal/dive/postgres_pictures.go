package dive

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// The built-in drawings: the pictures with no owner, in the order schema.sql adds them
func (s *PostgresStore) GetDrawings(ctx context.Context) ([]Drawing, error) {

	query := `SELECT id FROM pictures WHERE user_id IS NULL ORDER BY created_at, id`

	rows, err := s.pool.Query(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("get drawings: %w", err)
	}

	defer rows.Close()

	// Empty list rather than nil, so the API returns [] instead of null
	drawings := []Drawing{}

	for rows.Next() {
		var drawing Drawing
		if err := rows.Scan(&drawing.ID); err != nil {
			return nil, fmt.Errorf("scan drawing: %w", err)
		}
		drawings = append(drawings, drawing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get drawings: %w", err)
	}

	return drawings, nil
}

func (s *PostgresStore) GetPictures(ctx context.Context, userID string, filter PictureFilter) ([]Picture, error) {

	var query string
	var args []any

	switch {
	case filter.DiveID != nil:
		query = `SELECT p.id, p.dive_id, p.trip_id, p.taken_at, p.width, p.height
		         FROM pictures p
		         WHERE p.user_id = $1 AND p.dive_id = $2
		         ORDER BY p.taken_at NULLS LAST, p.created_at, p.id`
		args = []any{userID, *filter.DiveID}

	case filter.TripID != nil:
		query = `SELECT p.id, p.dive_id, p.trip_id, p.taken_at, p.width, p.height
		         FROM pictures p
		         LEFT JOIN dives d ON d.id = p.dive_id AND d.deleted_at IS NULL
		         WHERE p.user_id = $1 AND (p.trip_id = $2 OR d.trip_id = $2)
		         ORDER BY p.taken_at NULLS LAST, p.created_at, p.id`
		args = []any{userID, *filter.TripID}

	// A photo on a deleted (hidden) dive shows with no dive, so nothing links to a dive that's gone.
	// It keeps its dive_id, so it's back on the dive if the dive comes back (ex. its file uploaded again)
	default:
		query = `SELECT p.id, d.id, p.trip_id, p.taken_at, p.width, p.height
		         FROM pictures p
		         LEFT JOIN dives d ON d.id = p.dive_id AND d.deleted_at IS NULL
		         WHERE p.user_id = $1
		         ORDER BY p.taken_at DESC NULLS LAST, p.created_at DESC, p.id`
		args = []any{userID}
	}

	rows, err := s.pool.Query(ctx, query, args...)

	if err != nil {
		return nil, fmt.Errorf("get pictures: %w", err)
	}

	// Empty list rather than nil, so the API returns [] instead of null
	pictures := []Picture{}

	defer rows.Close()

	for rows.Next() {

		var picture Picture
		var takenAt *time.Time

		if err := rows.Scan(&picture.ID, &picture.DiveID, &picture.TripID, &takenAt, &picture.Width, &picture.Height); err != nil {
			return nil, fmt.Errorf("scan picture: %w", err)
		}

		// Back in the form it was sent in
		if takenAt != nil {
			formatted := takenAt.Format(takenAtLayout)
			picture.TakenAt = &formatted
		}

		pictures = append(pictures, picture)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get pictures: %w", err)
	}

	return pictures, nil
}

// The user's picture made from the uploaded original with this SHA-256 (before resizing), or nil if there's none.
// Like GetPictures, a deleted dive shows as no dive
func (s *PostgresStore) FindPictureByOriginalHash(ctx context.Context, userID, originalSHA256 string) (*Picture, error) {

	query := `SELECT p.id, d.id, p.trip_id, p.taken_at, p.width, p.height
	          FROM pictures p
	          LEFT JOIN dives d ON d.id = p.dive_id AND d.deleted_at IS NULL
	          WHERE p.user_id = $1 AND p.original_sha256 = $2`

	var picture Picture
	var takenAt *time.Time

	err := s.pool.QueryRow(ctx, query, userID, originalSHA256).Scan(&picture.ID, &picture.DiveID, &picture.TripID, &takenAt, &picture.Width, &picture.Height)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("find picture: %w", err)
	}

	if takenAt != nil {
		formatted := takenAt.Format(takenAtLayout)
		picture.TakenAt = &formatted
	}

	return &picture, nil
}

// Save a picture for a user. If the same photo (its OriginalSHA256) is already theirs, nothing is saved and
// ErrPictureExists comes back: the unique index decides, so two uploads of it at once still make one picture.
// FindPictureByOriginalHash gives the one already there
func (s *PostgresStore) CreatePicture(ctx context.Context, userID string, picture NewPicture) error {

	var original any // NULL when there's no hash, so it never clashes
	if picture.OriginalSHA256 != "" {
		original = picture.OriginalSHA256
	}

	// Made by the caller, so its files can be saved under it before the row
	if picture.ID == "" {
		return errors.New("save picture: no ID")
	}

	query := `INSERT INTO pictures (id, user_id, trip_id, dive_id, taken_at, original_sha256, width, height)
	          VALUES ($6, $1, $2, $3, $4, $5, $7, $8)
	          ON CONFLICT (user_id, original_sha256) WHERE original_sha256 IS NOT NULL DO NOTHING`

	tag, err := s.pool.Exec(ctx, query, userID, picture.TripID, picture.DiveID, picture.TakenAt, original, picture.ID, picture.Width, picture.Height)
	if err != nil {
		return fmt.Errorf("save picture: %w", err)
	}

	// Nothing inserted: it's already there
	if tag.RowsAffected() == 0 {
		return ErrPictureExists
	}

	return nil
}

// Deletes one of the user's own pictures (its row; its files are the caller's). Another user's, or a built-in drawing, is left alone
func (s *PostgresStore) DeletePicture(ctx context.Context, userID, pictureID string) error {

	query := `DELETE FROM pictures WHERE id = $1 AND user_id = $2`

	if _, err := s.pool.Exec(ctx, query, pictureID, userID); err != nil {
		return fmt.Errorf("delete picture: %w", err)
	}

	return nil
}

// Whether a user can use a picture: a built-in drawing, or one of their own
func (s *PostgresStore) canUsePicture(ctx context.Context, userID, pictureID string) (bool, error) {

	query := `SELECT EXISTS (SELECT 1 FROM pictures WHERE id = $1 AND (user_id IS NULL OR user_id = $2))`

	var usable bool
	if err := s.pool.QueryRow(ctx, query, pictureID, userID).Scan(&usable); err != nil {
		return false, fmt.Errorf("check picture: %w", err)
	}

	return usable, nil
}
