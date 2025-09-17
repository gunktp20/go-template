package redis

func (r *RedisClient) ScanKeys(pattern string) ([]string, error) {
	var keys []string
	prefixPattern := r.prefixKey(pattern + "*")

	iter := r.rdb.Scan(r.ctx, 0, prefixPattern, 0).Iterator()
	for iter.Next(r.ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}
