package database

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OpenPostgres creates a pool and verifies connectivity before returning it.
func OpenPostgres(ctx context.Context, connectionString string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
