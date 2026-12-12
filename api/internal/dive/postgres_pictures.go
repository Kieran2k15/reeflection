package dive

import (
	"context"
	"fmt"
)

// Returns the pictures a user can pick: the built-in drawings, then the user's own, oldest first
func (s *PostgresStore) GetPictures(ctx context.Context, userID string) ([]Picture, error) {

	query := `SELECT id
	          FROM pictures
	          WHERE user_id IS NULL OR user_id = $1
	          ORDER BY user_id NULLS FIRST, created_at, id`

	rows, err := s.pool.Query(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("get pictures: %w", err)
	}

	// Empty list rather than nil, so the API returns [] instead of null
	pictures := []Picture{}

	defer rows.Close()

	for rows.Next() {

		var picture Picture
		if err := rows.Scan(&picture.ID); err != nil {
			return nil, fmt.Errorf("scan picture: %w", err)
		}

		pictures = append(pictures, picture)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get pictures: %w", err)
	}

	return pictures, nil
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
