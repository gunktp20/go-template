package redis

func (r *RedisClient) ClearAll() error {
	keys, err := r.rdb.Keys(r.ctx, r.prefixKey("*")).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return r.rdb.Del(r.ctx, keys...).Err()
	}

	return nil
}
