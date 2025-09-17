package redis

import "github.com/redis/go-redis/v9"

func (r *RedisClient) Get(key string) (string, error) {
	fullKey := r.prefixKey(key)

	val, err := r.rdb.Get(r.ctx, fullKey).Result()
	if err == redis.Nil {
		return "", nil
	} else if err != nil {
		return "", err
	}

	ttl, err := r.rdb.TTL(r.ctx, fullKey).Result()
	if err != nil {
		return val, err
	}

	if ttl <= 0 {
		_ = r.rdb.Del(r.ctx, fullKey).Err()
		return "", nil
	}

	return val, nil
}
