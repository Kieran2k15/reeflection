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

	// Run schema.sql
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return pool, nil
}
