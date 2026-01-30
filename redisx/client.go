package redisx

import (
	"context"
	"log"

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
