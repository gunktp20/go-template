package redis

import "fmt"

func (r *RedisClient) prefixKey(key string) string {
	return fmt.Sprintf("%s:%s", r.conf.RedisConfig.RedisAppPrefix, key)
}
