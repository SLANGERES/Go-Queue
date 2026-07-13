package queue

import "github.com/SLANGERES/sqs-go/internal/util/util"



func (rds *RedisQueue) PushIntoQueue(message any,name string,email string)(bool,error){
	key:=util.GenerateQueueMetaKey(name,email)
	ok,err:=rds.QueueExists(key)
	if !ok{
		return false,err
	}
	result := rds.redis.RPush(rds.ctx, name, message)
	if result.Err() != nil {
		return false, result.Err()
	}
	return true, nil
}	
func (rds *RedisQueue) PopFromQueue(name string,email string)([]string,error){
	key:=util.GenerateQueueMetaKey(name,email)
	ok,err:=rds.QueueExists(key)
	if !ok{
		return nil,err
	}
	msg, err := rds.redis.BLPop(rds.ctx, 0, key).Result()
	if err!=nil{

	}
	return msg,nil
}
