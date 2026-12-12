package db

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The contents of schema.sql file.
// The //go:embed line is a compiler instruction, not a comment, it copies the file in at build time.
//
//go:embed schema.sql
var schema string

// Connects to the database and creates any missing tables.
//
// url examples:
//
//	postgres:///rktube                                     local database
//	postgres://rktube:<password>@<host>:5432/rktube        RDS
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {

	// A pool keeps a few connections open and shares them between requests
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	// Ping to check status
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	if err := applySchema(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return pool, nil
}

func applySchema(ctx context.Context, pool *pgxpool.Pool) error {

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	// Waits for any other connection holding the lock
	lockQuery := `SELECT pg_advisory_xact_lock(0x52454546)`

	if _, err := tx.Exec(ctx, lockQuery); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, schema); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
