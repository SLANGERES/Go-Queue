package queue

import (
	"context"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct{
	redis *redis.Client
	ctx *context.Context
}
func NewRedis(rds *redis.Client,ctx *context.Context)*RedisQueue{
	return &RedisQueue{
		redis: rds,
		ctx:ctx,
	}
}