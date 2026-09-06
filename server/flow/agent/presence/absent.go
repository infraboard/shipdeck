package presence

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/redis"
	goredis "github.com/redis/go-redis/v9"
)

const goneTTL = 24 * time.Hour

func (p *Service) markGone(ctx context.Context, agentID string) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil
	}
	return wrapUnavailable(redis.Client().SetNX(ctx, goneKey(agentID), time.Now().UTC().Format(time.RFC3339Nano), goneTTL).Err())
}

func (p *Service) clearGone(ctx context.Context, agentID string) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return
	}
	_ = redis.Client().Del(ctx, goneKey(agentID)).Err()
}

func (p *Service) IsGone(ctx context.Context, agentID string) (bool, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return false, nil
	}
	n, err := redis.Client().Exists(ctx, goneKey(agentID)).Result()
	if err != nil {
		return false, wrapUnavailable(err)
	}
	return n > 0, nil
}

// AbsentSince 无 session 时返回首次观测到离线的时刻；有 session 返回 nil。
// Redis 命令失败返回 PRESENCE_UNAVAILABLE，调用方必须冻结离线回收。
func (p *Service) AbsentSince(ctx context.Context, agentID string) (*time.Time, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, nil
	}
	n, err := redis.Client().Exists(ctx, sessionKey(agentID)).Result()
	if err != nil {
		return nil, wrapUnavailable(err)
	}
	if n > 0 {
		p.clearGone(ctx, agentID)
		return nil, nil
	}
	if err := p.markGone(ctx, agentID); err != nil {
		return nil, err
	}
	raw, err := redis.Client().Get(ctx, goneKey(agentID)).Result()
	if err != nil {
		if err == goredis.Nil {
			now := time.Now()
			return &now, nil
		}
		return nil, wrapUnavailable(err)
	}
	t, perr := time.Parse(time.RFC3339Nano, raw)
	if perr != nil {
		t, perr = time.Parse(time.RFC3339, raw)
	}
	if perr != nil {
		now := time.Now()
		return &now, nil
	}
	return &t, nil
}
