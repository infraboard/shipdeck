package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"

	"github.com/infraboard/mcube/v2/ioc/config/redis"
)

func (i *ServiceImpl) cacheTTL(r deploystats.DayRange) time.Duration {
	if r.ToDate >= r.Today {
		return time.Duration(i.HotTTLSeconds) * time.Second
	}
	return time.Duration(i.ColdTTLSeconds) * time.Second
}

func (i *ServiceImpl) cacheGet(ctx context.Context, key string, dest any) bool {
	client := redis.Client()
	if client == nil {
		return false
	}
	raw, err := client.Get(ctx, key).Bytes()
	if err != nil || len(raw) == 0 {
		return false
	}
	return json.Unmarshal(raw, dest) == nil
}

func (i *ServiceImpl) cacheSet(ctx context.Context, key string, val any, ttl time.Duration) {
	client := redis.Client()
	if client == nil || ttl <= 0 {
		return
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return
	}
	_ = client.Set(ctx, key, raw, ttl).Err()
}

func cacheKey(parts ...string) string {
	out := "deploy_stats:v1"
	for _, p := range parts {
		out += ":" + p
	}
	return out
}

func (i *ServiceImpl) Invalidate(ctx context.Context, environmentId, namespace string) {
	client := redis.Client()
	if client == nil {
		return
	}
	var patterns []string
	if envId := strings.TrimSpace(environmentId); envId != "" {
		patterns = append(patterns, cacheKey("env", envId)+":*")
	}
	if ns := strings.TrimSpace(namespace); ns != "" {
		patterns = append(patterns, cacheKey("ns", ns)+":*")
	}
	for _, pattern := range patterns {
		var cursor uint64
		for {
			keys, next, err := client.Scan(ctx, cursor, pattern, 200).Result()
			if err != nil {
				return
			}
			if len(keys) > 0 {
				_ = client.Del(ctx, keys...).Err()
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
	}
}

func (i *ServiceImpl) cachedJSON(ctx context.Context, key string, ttl time.Duration, load func() (any, error), dest any) error {
	if i.cacheGet(ctx, key, dest) {
		return nil
	}
	v, err, _ := i.sf.Do(key, func() (any, error) {
		var tmp json.RawMessage
		if i.cacheGet(ctx, key, &tmp) && json.Unmarshal(tmp, dest) == nil {
			return dest, nil
		}
		out, err := load()
		if err != nil {
			return nil, err
		}
		i.cacheSet(ctx, key, out, ttl)
		return out, nil
	})
	if err != nil {
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return fmt.Errorf("cache decode: %w", err)
	}
	return nil
}
