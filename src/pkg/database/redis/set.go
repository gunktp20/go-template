package redis

import (
	"log"
	"time"
)

func (r *RedisClient) Set(key string, value string, ttlSeconds int) error {

	fullKey := r.prefixKey(key)
	exp := time.Duration(ttlSeconds) * time.Second

	err := r.rdb.Set(r.ctx, fullKey, value, exp).Err()
	if err != nil {
		log.Printf("Redis SET error for key %s: %v", fullKey, err)
	}
	return err
}
