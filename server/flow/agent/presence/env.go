package presence

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"

	"github.com/infraboard/mcube/v2/ioc/config/redis"
	goredis "github.com/redis/go-redis/v9"
)

// PauseEnv 冻结该 env 的新 Select，until 必填。已占槽任务不受影响。
func (p *Service) PauseEnv(ctx context.Context, namespace, env string, until time.Time) error {
	namespace = strings.TrimSpace(namespace)
	env = strings.TrimSpace(env)
	if namespace == "" || env == "" {
		return agent.NewError(agent.CodeEnvPaused, "namespace and env required")
	}
	if until.IsZero() || !until.After(time.Now()) {
		return agent.NewError(agent.CodeEnvPaused, "PauseEnv until required and must be in the future")
	}
	key := envGateKey(namespace, env)
	ttl := time.Until(until)
	err := redis.Client().Set(ctx, key, until.UTC().Format(time.RFC3339Nano), ttl).Err()
	return wrapUnavailable(err)
}

func (p *Service) ResumeEnv(ctx context.Context, namespace, env string) error {
	namespace = strings.TrimSpace(namespace)
	env = strings.TrimSpace(env)
	if namespace == "" || env == "" {
		return nil
	}
	return wrapUnavailable(redis.Client().Del(ctx, envGateKey(namespace, env)).Err())
}

func (p *Service) EnvPausedUntil(ctx context.Context, namespace, env string) (*time.Time, error) {
	namespace = strings.TrimSpace(namespace)
	env = strings.TrimSpace(env)
	if namespace == "" || env == "" {
		return nil, nil
	}
	raw, err := redis.Client().Get(ctx, envGateKey(namespace, env)).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, wrapUnavailable(err)
	}
	until, perr := time.Parse(time.RFC3339Nano, raw)
	if perr != nil {
		until, perr = time.Parse(time.RFC3339, raw)
	}
	if perr != nil {
		return nil, nil
	}
	if !until.After(time.Now()) {
		_ = redis.Client().Del(ctx, envGateKey(namespace, env)).Err()
		return nil, nil
	}
	return &until, nil
}

func (p *Service) WaitPush(ctx context.Context, namespace, env, taskID string, queuedAt time.Time) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	if queuedAt.IsZero() {
		queuedAt = time.Now()
	}
	err := redis.Client().ZAdd(ctx, waitKey(namespace, env), goredis.Z{
		Score:  float64(queuedAt.UnixMilli()),
		Member: taskID,
	}).Err()
	return wrapUnavailable(err)
}

func (p *Service) WaitPop(ctx context.Context, namespace, env string, n int) ([]string, error) {
	if n <= 0 {
		n = 1
	}
	res, err := redis.Client().ZPopMin(ctx, waitKey(namespace, env), int64(n)).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, wrapUnavailable(err)
	}
	out := make([]string, 0, len(res))
	for _, z := range res {
		id := stringifyMember(z.Member)
		if id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

func (p *Service) WaitRemove(ctx context.Context, namespace, env, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	return wrapUnavailable(redis.Client().ZRem(ctx, waitKey(namespace, env), taskID).Err())
}

func (p *Service) WaitLen(ctx context.Context, namespace, env string) (int64, error) {
	n, err := redis.Client().ZCard(ctx, waitKey(namespace, env)).Result()
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	return n, nil
}

func (p *Service) ListWaitQueues(ctx context.Context) ([]WaitQueue, error) {
	var (
		cursor uint64
		out    []WaitQueue
		seen   = map[string]struct{}{}
	)
	for {
		keys, next, err := redis.Client().Scan(ctx, cursor, waitScanPattern(), 200).Result()
		if err != nil {
			return nil, wrapUnavailable(err)
		}
		for _, key := range keys {
			ns, env, ok := parseWaitKey(key)
			if !ok {
				continue
			}
			id := ns + "\x00" + env
			if _, ok := seen[id]; ok {
				continue
			}
			n, err := redis.Client().ZCard(ctx, key).Result()
			if err != nil {
				return nil, wrapUnavailable(err)
			}
			if n == 0 {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, WaitQueue{Namespace: ns, Env: env})
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return out, nil
}

func (p *Service) WaitRank(ctx context.Context, namespace, env, taskID string) (bool, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false, nil
	}
	_, err := redis.Client().ZScore(ctx, waitKey(namespace, env), taskID).Result()
	if err == goredis.Nil {
		return false, nil
	}
	if err != nil {
		return false, wrapUnavailable(err)
	}
	return true, nil
}

// parseWaitKey 解析 `agent:wait:<ns>:<env>`。**env 允许为空** ✓：集群 agent 服务一整个集群、
// 无唯一环境归属 ✓ ⇒ 其排队键就是 `agent:wait:<ns>:`。旧实现把空 env 判为非法键 ✗ ⇒
// `ListWaitQueues` 看不见这类队列 ✗，看门狗也就永远唤不醒它们 ✗（真实事故 A37 的一半成因 ✓）。
func parseWaitKey(key string) (ns, env string, ok bool) {
	rest := strings.TrimPrefix(key, "agent:wait:")
	if rest == key || rest == "" {
		return "", "", false
	}
	i := strings.LastIndex(rest, ":")
	if i <= 0 {
		return "", "", false
	}
	return rest[:i], rest[i+1:], true
}

func stringifyMember(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return strings.TrimSpace(strconv.FormatInt(toIntOrZero(v), 10))
	}
}

func toIntOrZero(v any) int64 {
	n, err := toInt64(v)
	if err != nil {
		return 0
	}
	return n
}
