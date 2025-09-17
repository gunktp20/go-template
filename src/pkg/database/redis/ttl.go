package redis

import (
	"time"
)

func (r *RedisClient) TTL(key string) (time.Duration, error) {
	fullKey := r.prefixKey(key)

	ttl, err := r.rdb.TTL(r.ctx, fullKey).Result()
	if err != nil {
		return 0, err
	}

	return ttl, nil
}
