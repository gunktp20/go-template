package redis

func (r *RedisClient) Delete(key string) error {

	return r.rdb.Del(r.ctx, key).Err()
}
