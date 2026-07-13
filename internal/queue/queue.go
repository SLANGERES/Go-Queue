package queue

import (
	"errors"
	"time"
	"github.com/SLANGERES/sqs-go/internal/util/util"
)

func (rds *RedisQueue) QueueExists(key string)(bool,error){
	exists, err := rds.redis.Exists(rds.ctx, key).Result()
	if err != nil {
		return false, err
	}
	if exists == 1 {
		return true, nil
	}
	return false,errors.New("redis queue not exists")
}

func (rds *RedisQueue) CreateRedisQueue(name, email string) (bool, error) {
	if name == "" {
		return false, errors.New("queue name is required")
	}

	if email == "" {
		return false, errors.New("email is required")
	}

	key := util.GenerateQueueMetaKey(name,email)

	ok, err := rds.QueueExists(key)
	if ok {
		return false, errors.New("Queue Already Exists")
	}

	metadata := map[string]interface{}{
		"name":               name,
		"visibility_timeout": 30,
		"retention":          86400,
		"created_at":         time.Now().Unix(),
	}

	err = rds.redis.HSet(rds.ctx, key,metadata).Err()
	if err != nil {
		return false, err
	}

	return true, nil
}