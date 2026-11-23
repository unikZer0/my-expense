package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"myexpense/backend/internal/models"
)

type AuthStore struct{ Client *redis.Client }

func (s *AuthStore) Put(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Client.Set(ctx, "myexpense:"+key, data, ttl).Err()
}
func (s *AuthStore) read(data string, err error, out any) error {
	if errors.Is(err, redis.Nil) {
		return models.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), out)
}
func (s *AuthStore) Take(ctx context.Context, key string, out any) error {
	value, err := s.Client.GetDel(ctx, "myexpense:"+key).Result()
	return s.read(value, err, out)
}
func (s *AuthStore) Get(ctx context.Context, key string, out any) error {
	value, err := s.Client.Get(ctx, "myexpense:"+key).Result()
	return s.read(value, err, out)
}
