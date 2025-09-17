package redis

import (
	"context"
	"log"
	"time"

	"github.com/Bluebirdsconsult/nerd-base-be/src/pkg/config"
	redisv9 "github.com/redis/go-redis/v9"
)

type RedisClientService interface {
	Set(key string, value string, ttlSeconds int) error
	Get(key string) (string, error)
	Delete(key string) error
	ScanKeys(pattern string) ([]string, error)
	TTL(key string) (time.Duration, error)

	ClearAll() error
}

type RedisClient struct {
	conf        *config.Config
	rdb         *redisv9.Client
	ctx         context.Context
	redisPrefix string
}

func NewRedisClient(conf *config.Config) RedisClientService {
	redisConfig := conf.RedisConfig
	redisPrefix := redisConfig.RedisAppPrefix
	if redisPrefix == "" {
		redisPrefix = "nerb"
	}

	rdb := redisv9.NewClient(&redisv9.Options{
		Addr: redisConfig.RedisHost,
	})

	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("[Redis] Failed to connect to Redis: %v. Fallback to NoopRedisClient.", err)
		return NewNoopRedisClient()
	}

	log.Printf("[Redis] Connected to Redis! Using prefix: %s", redisPrefix)

	return &RedisClient{
		conf:        conf,
		rdb:         rdb,
		ctx:         ctx,
		redisPrefix: redisPrefix,
	}
}
