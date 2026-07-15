package queue

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	redis *redis.Client
	ctx   context.Context
}

func NewRedis(addr, password string) *RedisQueue {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}

	return &RedisQueue{
		redis: rdb,
		ctx:   ctx,
	}
}