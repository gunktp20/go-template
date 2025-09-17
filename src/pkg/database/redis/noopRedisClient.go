package redis

import "time"

type NoopRedisClient struct{}

func NewNoopRedisClient() RedisClientService {
	return &NoopRedisClient{}
}

func (r *NoopRedisClient) Set(key string, value string, ttlSeconds int) error { return nil }
func (r *NoopRedisClient) Get(key string) (string, error)                     { return "", nil }
func (r *NoopRedisClient) Delete(key string) error                            { return nil }
func (r *NoopRedisClient) ScanKeys(pattern string) ([]string, error)          { return []string{}, nil }
func (r *NoopRedisClient) TTL(key string) (time.Duration, error)              { return -1, nil }
func (r *NoopRedisClient) ClearAll() error                                    { return nil }
func (r *NoopRedisClient) ClearByPrefix(prefix string) error                  { return nil }

func (r *NoopRedisClient) ClearAppCache()                                {}
func (r *NoopRedisClient) ClearBenefitCache()                            {}
func (r *NoopRedisClient) ClearTier1Cache()                              {}
func (r *NoopRedisClient) ClearSolutionCache()                           {}
func (r *NoopRedisClient) ClearTier2Cache()                              {}
func (r *NoopRedisClient) ClearTier3Cache()                              {}
func (r *NoopRedisClient) ClearHighlightActivityCache()                  {}
func (r *NoopRedisClient) ClearNewsCache()                               {}
func (r *NoopRedisClient) ClearAcademyProgramCache()                     {}
func (r *NoopRedisClient) ClearIncubationCache()                         {}
func (r *NoopRedisClient) ClearXAcademyAnnouncementCache()               {}
func (r *NoopRedisClient) ClearXAcademyHighlightCache()                  {}
func (r *NoopRedisClient) ClearInActionAnnouncementCache()               {}
func (r *NoopRedisClient) ClearInActionHighlightCache()                  {}
func (r *NoopRedisClient) ClearPortalsCache()                            {}
func (r *NoopRedisClient) ClearAllUserAppFavoritesCache()                {}
func (r *NoopRedisClient) ClearAllTopPickFeaturesCache()                 {}
func (r *NoopRedisClient) ClearAppMandatoryCache()                       {}
func (r *NoopRedisClient) ClearEventTypeCache()                          {}
func (r *NoopRedisClient) ClearLiveBroadcastReplayCache()                {}
func (r *NoopRedisClient) ClearUserAppCache(userEmail string)            {}
func (r *NoopRedisClient) ClearUserTopPickFeatureCache(userEmail string) {}
func (r *NoopRedisClient) ClearUserAppFavoritesCache(userEmail string)   {}
func (r *NoopRedisClient) ClearQuickAccessCache()                        {}
func (r *NoopRedisClient) ClearUnderlyingTechnologyCache()               {}
