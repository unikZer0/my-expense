package database

import (
	"context"
	"github.com/redis/go-redis/v9"
)

// OpenRedis creates a Redis client and verifies connectivity before returning it.
func OpenRedis(ctx context.Context, connectionString string) (*redis.Client, error) {
	options, err := redis.ParseURL(connectionString)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}
