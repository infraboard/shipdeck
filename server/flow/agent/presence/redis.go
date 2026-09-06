package presence

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	goredis "github.com/redis/go-redis/v9"
)

func init() {
	ioc.Controller().Registry(&Service{
		LeaseSec: defaultLeaseSec,
	})
}

var _ Presence = (*Service)(nil)

// Service Presence 实现。Redis 走 mcube `redis.Client()`，不另持连接。
// Get 在键不存在时返回 (nil, nil)；命令失败返回 PRESENCE_UNAVAILABLE。
type Service struct {
	ioc.ObjectImpl
	LeaseSec int `json:"lease_sec" toml:"lease_sec" yaml:"lease_sec"`
}

func (p *Service) Name() string {
	return APP_NAME
}

func (p *Service) Init() error {
	if p.LeaseSec <= 0 {
		p.LeaseSec = defaultLeaseSec
	}
	return nil
}

func wrapUnavailable(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, goredis.Nil) {
		return nil
	}
	return agent.NewError(agent.CodePresenceUnavailable, err.Error())
}

func (p *Service) Put(ctx context.Context, s *Session) (*Session, error) {
	if s == nil || strings.TrimSpace(s.AgentID) == "" {
		return nil, agent.NewError(agent.CodeInvNotFound, "agent_id required")
	}
	lease := s.LeaseSec
	if lease <= 0 {
		lease = p.LeaseSec
	}
	connected := s.ConnectedAt
	if connected.IsZero() {
		connected = time.Now()
	}
	if s.MaxRunning < 0 {
		s.MaxRunning = 0
	}
	enabledArg := "0"
	if s.Indexed {
		enabledArg = "1"
	}
	res, err := redis.Client().Eval(ctx, luaPut, []string{sessionKey(s.AgentID)},
		s.AgentID,
		strconv.Itoa(lease),
		s.Namespace,
		s.NodeID,
		s.Env,
		strconv.Itoa(s.MaxRunning),
		s.Features,
		strconv.Itoa(s.ProtoVer),
		boolStr(s.Draining),
		connected.UTC().Format(time.RFC3339Nano),
		s.Advertise,
		enabledArg,
	).Result()
	if err != nil {
		return nil, wrapUnavailable(err)
	}
	epoch, err := toInt64(res)
	if err != nil {
		return nil, wrapUnavailable(err)
	}
	out := s.Clone()
	out.Epoch = epoch
	out.LeaseSec = lease
	out.ConnectedAt = connected
	_ = redis.Client().Del(ctx, goneKey(s.AgentID)).Err()
	return out, nil
}

func (p *Service) Touch(ctx context.Context, agentID string, epoch int64) error {
	res, err := redis.Client().Eval(ctx, luaTouch, []string{sessionKey(agentID)},
		strconv.FormatInt(epoch, 10),
		strconv.Itoa(p.lease()),
	).Result()
	if err != nil {
		return wrapUnavailable(err)
	}
	n, err := toInt64(res)
	if err != nil {
		return wrapUnavailable(err)
	}
	switch n {
	case 0:
		return agent.NewError(agent.CodePresenceNoSession, "session missing")
	case -1:
		return agent.NewError(agent.CodeDispatchStaleNode, "epoch mismatch")
	default:
		return nil
	}
}

func (p *Service) Del(ctx context.Context, agentID string, epoch int64) error {
	res, err := redis.Client().Eval(ctx, luaDel, []string{sessionKey(agentID)},
		agentID,
		strconv.FormatInt(epoch, 10),
	).Result()
	if err != nil {
		return wrapUnavailable(err)
	}
	n, _ := toInt64(res)
	if n == 1 {
		_ = p.markGone(ctx, agentID)
	}
	return nil
}

func (p *Service) Get(ctx context.Context, agentID string) (*Session, error) {
	vals, err := redis.Client().HGetAll(ctx, sessionKey(agentID)).Result()
	if err != nil {
		return nil, wrapUnavailable(err)
	}
	if len(vals) == 0 {
		return nil, nil
	}
	return parseSession(agentID, vals), nil
}

func (p *Service) Candidates(ctx context.Context, namespace, env string) ([]string, error) {
	ids, err := redis.Client().SMembers(ctx, idxKey(namespace, env)).Result()
	if err != nil {
		return nil, wrapUnavailable(err)
	}
	live := make([]string, 0, len(ids))
	for _, id := range ids {
		n, err := redis.Client().Exists(ctx, sessionKey(id)).Result()
		if err != nil {
			return nil, wrapUnavailable(err)
		}
		if n == 0 {
			_ = redis.Client().SRem(ctx, idxKey(namespace, env), id).Err()
			continue
		}
		live = append(live, id)
	}
	return live, nil
}

func (p *Service) LiveIDs(ctx context.Context, namespace string) ([]string, error) {
	var (
		cursor uint64
		seen   = map[string]struct{}{}
		out    []string
	)
	pattern := "agent:idx:*"
	if strings.TrimSpace(namespace) != "" {
		pattern = idxScanPattern(namespace)
	}
	for {
		keys, next, err := redis.Client().Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return nil, wrapUnavailable(err)
		}
		for _, key := range keys {
			ids, err := redis.Client().SMembers(ctx, key).Result()
			if err != nil {
				return nil, wrapUnavailable(err)
			}
			for _, id := range ids {
				if _, ok := seen[id]; ok {
					continue
				}
				n, err := redis.Client().Exists(ctx, sessionKey(id)).Result()
				if err != nil {
					return nil, wrapUnavailable(err)
				}
				if n == 0 {
					_ = redis.Client().SRem(ctx, key, id).Err()
					continue
				}
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return out, nil
}

func (p *Service) ListSessions(ctx context.Context, namespace string) ([]*Session, error) {
	ns := strings.TrimSpace(namespace)
	var (
		cursor uint64
		out    []*Session
	)
	for {
		keys, next, err := redis.Client().Scan(ctx, cursor, sessionScanPattern(), 200).Result()
		if err != nil {
			return nil, wrapUnavailable(err)
		}
		for _, key := range keys {
			id := strings.TrimPrefix(key, "agent:session:")
			if id == "" || id == key {
				continue
			}
			sess, err := p.Get(ctx, id)
			if err != nil {
				return nil, err
			}
			if sess == nil {
				continue
			}
			if ns != "" && strings.TrimSpace(sess.Namespace) != ns {
				continue
			}
			out = append(out, sess)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return out, nil
}

func (p *Service) ProjectIndex(ctx context.Context, agentID, namespace, env string, enabled bool, maxRunning int) error {
	enabledArg := "0"
	if enabled {
		enabledArg = "1"
	}
	maxArg := ""
	if maxRunning >= 0 {
		maxArg = strconv.Itoa(maxRunning)
	}
	_, err := redis.Client().Eval(ctx, luaProjectIndex, []string{sessionKey(agentID)},
		agentID, namespace, env, enabledArg, maxArg,
	).Result()
	return wrapUnavailable(err)
}

func (p *Service) Healthy(ctx context.Context) error {
	return wrapUnavailable(redis.Client().Ping(ctx).Err())
}

func (p *Service) GC(ctx context.Context, namespace, env string) error {
	_, err := p.Candidates(ctx, namespace, env)
	return err
}

func (p *Service) lease() int {
	if p.LeaseSec <= 0 {
		return defaultLeaseSec
	}
	return p.LeaseSec
}

func (p *Service) TryIncrRunning(ctx context.Context, agentID string) (int, error) {
	res, err := redis.Client().Eval(ctx, luaTryIncr, []string{sessionKey(agentID), runningKey(agentID)}).Result()
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	code, n, err := parseLuaPair(res)
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	switch code {
	case 0:
		return 0, agent.NewError(agent.CodePresenceNoSession, "no session")
	case -1:
		return int(n), agent.NewError(agent.CodeScheduleOccupancyFull, "occupancy full")
	case -2:
		return 0, agent.NewError(agent.CodeAgentDraining, "draining")
	default:
		return int(n), nil
	}
}

func (p *Service) DecrRunning(ctx context.Context, agentID string) error {
	if strings.TrimSpace(agentID) == "" {
		return nil
	}
	_, err := redis.Client().Eval(ctx, luaDecr, []string{runningKey(agentID)}).Result()
	return wrapUnavailable(err)
}

func (p *Service) Running(ctx context.Context, agentID string) (int, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return 0, nil
	}
	n, err := redis.Client().Get(ctx, runningKey(agentID)).Int()
	if errors.Is(err, goredis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	return n, nil
}

func (p *Service) SetDraining(ctx context.Context, agentID string, on bool) error {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return agent.NewError(agent.CodeInvNotFound, "agent_id required")
	}
	res, err := redis.Client().Eval(ctx, luaSetDraining, []string{sessionKey(agentID)}, boolStr(on)).Result()
	if err != nil {
		return wrapUnavailable(err)
	}
	n, err := toInt64(res)
	if err != nil {
		return wrapUnavailable(err)
	}
	if n == 0 {
		return agent.NewError(agent.CodePresenceNoSession, "no session")
	}
	return nil
}

func (p *Service) RepairOccupancy(ctx context.Context, agentID string, count int) (int, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return 0, agent.NewError(agent.CodeInvNotFound, "agent_id required")
	}
	if count < 0 {
		count = 0
	}
	res, err := redis.Client().Eval(ctx, luaRepairOccupancy, []string{runningKey(agentID)}, strconv.Itoa(count)).Result()
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	n, err := toInt64(res)
	if err != nil {
		return 0, wrapUnavailable(err)
	}
	return int(n), nil
}

func parseLuaPair(v any) (code, n int64, err error) {
	arr, ok := v.([]any)
	if !ok || len(arr) < 2 {
		return 0, 0, fmt.Errorf("unexpected lua pair %T", v)
	}
	code, err = toInt64(arr[0])
	if err != nil {
		return 0, 0, err
	}
	n, err = toInt64(arr[1])
	return code, n, err
}

func parseSession(agentID string, vals map[string]string) *Session {
	s := &Session{AgentID: agentID, Namespace: vals["namespace"], NodeID: vals["node_id"], Env: vals["env"], Features: vals["features"], Advertise: vals["advertise"]}
	s.Epoch, _ = strconv.ParseInt(vals["epoch"], 10, 64)
	s.LeaseSec, _ = strconv.Atoi(vals["lease_sec"])
	s.MaxRunning, _ = strconv.Atoi(vals["max_running"])
	s.ProtoVer, _ = strconv.Atoi(vals["proto_ver"])
	s.Draining = vals["draining"] == "1"
	if t, err := time.Parse(time.RFC3339Nano, vals["connected_at"]); err == nil {
		s.ConnectedAt = t
	}
	return s
}

func boolStr(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func toInt64(v any) (int64, error) {
	switch n := v.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case string:
		return strconv.ParseInt(n, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected lua result %T", v)
	}
}
