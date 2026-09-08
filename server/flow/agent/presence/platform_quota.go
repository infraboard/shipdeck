package presence

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"

	"github.com/infraboard/mcube/v2/ioc/config/redis"
)

func platformQuotaKey(runtimeNS string) string {
	return "agent:platform_quota:" + strings.TrimSpace(runtimeNS)
}

const luaTryIncrPlatformQuota = `
local key = KEYS[1]
local limit = tonumber(ARGV[1])
if not limit or limit <= 0 then
  return {1, 0}
end
local n = tonumber(redis.call('GET', key) or '0')
if n >= limit then
  return {-1, n}
end
n = redis.call('INCR', key)
return {1, n}
`

const luaDecrPlatformQuota = `
local key = KEYS[1]
local n = tonumber(redis.call('GET', key) or '0')
if n <= 0 then
  redis.call('DEL', key)
  return 0
end
n = redis.call('DECR', key)
if n <= 0 then
  redis.call('DEL', key)
  return 0
end
return n
`

// TryIncrPlatformQuota 每 runtime_ns 平台 Runner 并发配额（P1b）。
// limit<=0 视为不限制。超限返回 PLATFORM_QUOTA_EXCEEDED。
func (p *Service) TryIncrPlatformQuota(ctx context.Context, runtimeNS string, limit int) (int, error) {
	runtimeNS = strings.TrimSpace(runtimeNS)
	if runtimeNS == "" {
		return 0, agent.NewError(agent.CodeInvNotFound, "runtime namespace required")
	}
	if limit <= 0 {
		return 0, nil
	}
	res, err := redis.Client().Eval(ctx, luaTryIncrPlatformQuota, []string{platformQuotaKey(runtimeNS)}, limit).Result()
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	code, n, err := parseLuaPair(res)
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	if code < 0 {
		return int(n), agent.NewError(agent.CodePlatformQuotaExceeded,
			fmt.Sprintf("platform CI Runner quota exceeded for namespace %s (limit=%d)", runtimeNS, limit))
	}
	return int(n), nil
}

// DecrPlatformQuota 任务离开平台机占用时回退配额。
func (p *Service) DecrPlatformQuota(ctx context.Context, runtimeNS string) error {
	runtimeNS = strings.TrimSpace(runtimeNS)
	if runtimeNS == "" {
		return nil
	}
	_, err := redis.Client().Eval(ctx, luaDecrPlatformQuota, []string{platformQuotaKey(runtimeNS)}).Result()
	return wrapUnavailable(err)
}
