package repositories

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
)

func TestIntegrationRedisGrantConsumptionAndExpiration(t *testing.T) {
	connection := os.Getenv("AUTH_INTEGRATION_REDIS_URL")
	if connection == "" {
		t.Skip("set AUTH_INTEGRATION_REDIS_URL to test real Redis one-time codes")
	}
	options, err := redis.ParseURL(connection)
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(options)
	defer client.Close()
	store := &AuthStore{Client: client}
	ctx := context.Background()
	key := "test:" + services.RandomToken()
	defer client.Del(ctx, "myexpense:"+key)
	if err := store.Put(ctx, key, map[string]string{"grant": "test"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out map[string]string
			err := store.Take(ctx, key, &out)
			if err == nil {
				accepted.Add(1)
			} else if !errors.Is(err, models.ErrUnauthorized) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatal("one-time code consumed more than once")
	}
	if err := store.Put(ctx, key, map[string]string{"grant": "expired"}, time.Millisecond*10); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	var out map[string]string
	if err := store.Take(ctx, key, &out); !errors.Is(err, models.ErrUnauthorized) {
		t.Fatal("expired grant accepted")
	}
}
