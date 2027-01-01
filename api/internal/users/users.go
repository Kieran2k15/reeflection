// Package users stores rktube users and the login methods (aka identities) that belong to them
package users

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reads and writes the users and identities tables
type Store struct {
	pool *pgxpool.Pool
}

// Returns a Store, a wrapper around the db, that uses an open database pool (db.Open)
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Returns the rktube user ID for a login, or "" if the login isn't known yet
func (s *Store) FindUser(ctx context.Context, provider, providerID string) (string, error) {

	// Query db for the provided ID.
	// If it's a known login, return the user
	var id string
	query := `SELECT user_id FROM identities WHERE provider = $1 AND provider_id = $2`

	err := s.pool.QueryRow(ctx, query, provider, providerID).Scan(&id)

	if err == nil {
		log.Printf("INFO users found user %s (%s login)", id, provider)
		return id, nil
	}

	// No rows means a new login, not a failure
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}

	return "", fmt.Errorf("find identity: %w", err)
}

// Creates a new user with this login, returns the new rktube user ID
func (s *Store) CreateUser(ctx context.Context, provider, providerID, email, name string) (string, error) {

	// Create the user and the identity together in a transaction,
	// so a failure halfway can't leave a user with no way to sign in.

	var id string

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin: %w", err)
	}

	// Undoes everything if we return before Commit. Does nothing after Commit.
	defer tx.Rollback(ctx)

	// Postgres generates the new user's ID (gen_random_uuid in schema.sql)
	userQuery := `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`

	err = tx.QueryRow(ctx, userQuery, email, name).Scan(&id)

	if err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}

	// Attempt to insert
	identityQuery := `INSERT INTO identities (provider, provider_id, user_id) VALUES ($1, $2, $3)`

	_, err = tx.Exec(ctx, identityQuery, provider, providerID, id)

	if err != nil {
		return "", fmt.Errorf("create identity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	log.Printf("INFO users created user %s (%s login)", id, provider)
	return id, nil
}

// Returns a user's email and name
func (s *Store) GetUser(ctx context.Context, id string) (email, name string, found bool, err error) {

	query := `SELECT email, name FROM users WHERE id = $1`

	err = s.pool.QueryRow(ctx, query, id).Scan(&email, &name)

	// No such user, or the ID isn't even a valid UUID (Postgres error 22P02)
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
		return "", "", false, nil
	}

	if err != nil {
		return "", "", false, fmt.Errorf("get user: %w", err)
	}

	return email, name, true, nil
}

// Returns the rktube user ID for a login, creating a new user on first sign-in (created is true then).
//
// provider is the login method ("google") and providerID is that provider's ID for the user.
// email and name are only used when creating a new user.
func (s *Store) FindOrCreate(ctx context.Context, provider, providerID, email, name string) (id string, created bool, err error) {

	// Check if user exists
	id, err = s.FindUser(ctx, provider, providerID)
	if err != nil {
		log.Printf("ERROR while finding user %v", err)
		return "", false, err
	}

	if id != "" {
		log.Printf("INFO user found: %s", id)
		return id, false, nil
	}

	// Create new user
	id, err = s.CreateUser(ctx, provider, providerID, email, name)
	return id, err == nil, err
}
