package queue

import (
	"context"
	"github.com/redis/go-redis/v9"
)

type Redis struct{
	redis *redis.Client
	ctx *context.Context
}
func NewRedis(rds *redis.Client,ctx *context.Context)*Redis{
	return &Redis{
		redis: rds,
		ctx:ctx,
	}
}