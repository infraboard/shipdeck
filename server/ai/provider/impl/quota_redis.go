package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/ai/provider"
	mcuberedis "github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/redis/go-redis/v9"
)

func tryRedisClient() redis.UniversalClient {
	defer func() { _ = recover() }()
	return mcuberedis.Client()
}

// llmQuota 页内 LLM 限额后端。
type llmQuota interface {
	begin(ctx context.Context, namespace, subjectID string, estimateTokens int, pol provider.QuotaPolicy) (func(int), error)
}

const (
	quotaBackendMemory = "memory"
	quotaBackendRedis  = "redis"
)

func normalizeQuotaBackend(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case quotaBackendRedis:
		return quotaBackendRedis
	default:
		return quotaBackendMemory
	}
}

// --- Redis 多副本限额（键前缀 ai:llm:）---

type redisQuota struct {
	rdb redis.UniversalClient
	pol provider.QuotaPolicy
}

func newRedisQuota(rdb redis.UniversalClient, pol provider.QuotaPolicy) *redisQuota {
	return &redisQuota{rdb: rdb, pol: pol}
}

func aiLLMKeyRPM(ns, minKey string) string {
	return "ai:llm:rpm:" + ns + ":" + minKey
}
func aiLLMKeyDay(ns, dayKey string) string {
	return "ai:llm:day:" + ns + ":" + dayKey
}
func aiLLMKeySpaceInf(ns string) string {
	return "ai:llm:inf:space:" + ns
}
func aiLLMKeyUserInf(ns, subject string) string {
	return "ai:llm:inf:user:" + ns + "|" + subject
}

// begin Lua: 原子检查 rpm / 日 token / 空间与用户 inflight，通过则占位。
// 返回 {code, cur, lim}；code=1 成功；-1 rpm；-2 day；-3 space inf；-4 user inf。
const luaAIQuotaBegin = `
local rpm_lim = tonumber(ARGV[1]) or 0
local day_lim = tonumber(ARGV[2]) or 0
local est = tonumber(ARGV[3]) or 0
local space_lim = tonumber(ARGV[4]) or 0
local user_lim = tonumber(ARGV[5]) or 0
local rpm_ttl = tonumber(ARGV[6]) or 120
local day_ttl = tonumber(ARGV[7]) or 172800

if rpm_lim > 0 then
  local n = tonumber(redis.call('GET', KEYS[1]) or '0')
  if n >= rpm_lim then return {-1, n, rpm_lim} end
end
if day_lim > 0 then
  local d = tonumber(redis.call('GET', KEYS[2]) or '0')
  if d + est > day_lim then return {-2, d, day_lim} end
end
if space_lim > 0 then
  local s = tonumber(redis.call('GET', KEYS[3]) or '0')
  if s >= space_lim then return {-3, s, space_lim} end
end
if user_lim > 0 then
  local u = tonumber(redis.call('GET', KEYS[4]) or '0')
  if u >= user_lim then return {-4, u, user_lim} end
end

if rpm_lim > 0 then
  local n = redis.call('INCR', KEYS[1])
  if n == 1 then redis.call('EXPIRE', KEYS[1], rpm_ttl) end
end
redis.call('INCR', KEYS[3])
redis.call('EXPIRE', KEYS[3], 3600)
redis.call('INCR', KEYS[4])
redis.call('EXPIRE', KEYS[4], 3600)
return {1, 0, 0}
`

// release Lua: ARGV[1]=tokens（<0 仅释放 inflight；>=0 计入日 token，0 用 ARGV[2] 估算）；ARGV[3]=day_ttl
const luaAIQuotaRelease = `
local add = tonumber(ARGV[1]) or 0
local est = tonumber(ARGV[2]) or 0
local day_ttl = tonumber(ARGV[3]) or 172800
local s = tonumber(redis.call('GET', KEYS[2]) or '0')
if s > 0 then
  s = redis.call('DECR', KEYS[2])
  if s <= 0 then redis.call('DEL', KEYS[2]) end
else
  redis.call('DEL', KEYS[2])
end
local u = tonumber(redis.call('GET', KEYS[3]) or '0')
if u > 0 then
  u = redis.call('DECR', KEYS[3])
  if u <= 0 then redis.call('DEL', KEYS[3]) end
else
  redis.call('DEL', KEYS[3])
end
if add < 0 then
  return 0
end
local tok = add
if tok == 0 then tok = est end
if tok > 0 then
  local n = redis.call('INCRBY', KEYS[1], tok)
  if n == tok then redis.call('EXPIRE', KEYS[1], day_ttl) end
end
return tok
`

func (q *redisQuota) begin(ctx context.Context, namespace, subjectID string, estimateTokens int, pol provider.QuotaPolicy) (func(int), error) {
	if q == nil || q.rdb == nil {
		return func(int) {}, nil
	}
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		namespace = "_"
	}
	subjectID = strings.TrimSpace(subjectID)
	if subjectID == "" {
		subjectID = "_"
	}
	if estimateTokens <= 0 {
		estimateTokens = 1024
	}
	now := time.Now().UTC()
	minKey := now.Format("200601021504")
	dayKey := now.Format("20060102")
	keys := []string{
		aiLLMKeyRPM(namespace, minKey),
		aiLLMKeyDay(namespace, dayKey),
		aiLLMKeySpaceInf(namespace),
		aiLLMKeyUserInf(namespace, subjectID),
	}
	res, err := q.rdb.Eval(ctx, luaAIQuotaBegin, keys,
		pol.SpaceRPM, pol.SpaceDailyTokens, estimateTokens,
		pol.MaxInflightPerSpace, pol.MaxInflightPerUser,
		120, 48*3600,
	).Result()
	if err != nil {
		// Redis 不可用：放行不计配额（控制面可选；网关仍为主）
		return func(int) {}, nil
	}
	code, cur, lim, err := parseLuaTriple(res)
	if err != nil {
		return func(int) {}, fmt.Errorf("ai quota redis parse: %w", err)
	}
	if code < 0 {
		switch code {
		case -1:
			return nil, fmt.Errorf("%w: space rpm %d/%d", provider.ErrQuotaExceeded, cur, lim)
		case -2:
			return nil, fmt.Errorf("%w: space daily tokens %d+%d > %d", provider.ErrQuotaExceeded, cur, estimateTokens, lim)
		case -3:
			return nil, fmt.Errorf("%w: space inflight %d/%d", provider.ErrQuotaExceeded, cur, lim)
		case -4:
			return nil, fmt.Errorf("%w: user inflight %d/%d", provider.ErrQuotaExceeded, cur, lim)
		default:
			return nil, fmt.Errorf("%w: code=%d", provider.ErrQuotaExceeded, code)
		}
	}

	est := estimateTokens
	rdb := q.rdb
	dayK := keys[1]
	spaceK := keys[2]
	userK := keys[3]
	relCtx := context.WithoutCancel(ctx)
	return func(usedTokens int) {
		_, _ = rdb.Eval(relCtx, luaAIQuotaRelease, []string{dayK, spaceK, userK},
			usedTokens, est, 48*3600,
		).Result()
	}, nil
}

func parseLuaTriple(res any) (code, cur, lim int64, err error) {
	arr, ok := res.([]any)
	if !ok || len(arr) < 3 {
		return 0, 0, 0, fmt.Errorf("unexpected lua result %#v", res)
	}
	code, err = toInt64(arr[0])
	if err != nil {
		return 0, 0, 0, err
	}
	cur, err = toInt64(arr[1])
	if err != nil {
		return 0, 0, 0, err
	}
	lim, err = toInt64(arr[2])
	return code, cur, lim, err
}

func toInt64(v any) (int64, error) {
	switch n := v.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case string:
		var x int64
		_, err := fmt.Sscan(n, &x)
		return x, err
	default:
		return 0, fmt.Errorf("not int: %T", v)
	}
}
