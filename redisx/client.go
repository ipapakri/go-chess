package redisx

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func NewClient() (*Client, error) {

	ctx := context.Background()
	// --- Redis client ---
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		// Password: "", TLSConfig: ...
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("redis:", err)
		return nil, err
	}

	return &Client{
		rdb: rdb,
	}, nil
}

func (c Client) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return c.rdb.SAdd(ctx, key, members).Err()
}

func (c Client) XAdd(ctx context.Context, a *redis.XAddArgs) (string, error) {
	return c.rdb.XAdd(ctx, a).Result()
}

func (c Client) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return c.rdb.Expire(ctx, key, expiration).Err()
}

func (c Client) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return c.rdb.Subscribe(ctx, channels...)
}

func (c Client) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.rdb.HGetAll(ctx, key).Result()
}

func (c Client) HSet(ctx context.Context, key string, values ...interface{}) error {
	return c.rdb.HSet(ctx, key, values...).Err()
}

func (c Client) Publish(ctx context.Context, channel string, message interface{}) error {
	return c.rdb.Publish(ctx, channel, message).Err()
}

func (c Client) HGet(ctx context.Context, key string, field string) (string, error) {
	return c.rdb.HGet(ctx, key, field).Result()
}
