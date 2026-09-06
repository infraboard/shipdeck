package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/cache"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// CreateAgent implements agent.Service.
func (i *AgentServiceImpl) CreateAgent(ctx context.Context, in *agent.CreateAgentRequest) (*agent.Agent, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Namespace = strings.TrimSpace(in.Namespace)
	if in.Namespace == "" {
		in.Namespace = namespace.DEFAULT_NS_NAME
	}

	ins := agent.NewAgent(*in)

	// 加密Agent Key
	err := ins.EncryptAgentKey()
	if err != nil {
		return nil, err
	}

	// 保存到数据库
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}

	// 主动删除缓存（新建Agent后，如果之前有同名查询缓存需清理）
	i.invalidateAgentCache(ctx, ins.Id, ins.Name)
	return ins, nil
}

// invalidateAgentCache 主动删除Agent缓存
func (i *AgentServiceImpl) invalidateAgentCache(ctx context.Context, agentId, agentName string) {
	if agentId != "" {
		cacheKey := "agent:id:" + agentId
		if err := cache.C().Del(ctx, cacheKey); err != nil {
			i.log.Warn().Err(err).Str("cache_key", cacheKey).Msg("删除Agent ID缓存失败")
		} else {
			i.log.Debug().Str("cache_key", cacheKey).Msg("已删除Agent ID缓存")
		}
	}

	if agentName != "" {
		cacheKey := "agent:name:" + agentName
		if err := cache.C().Del(ctx, cacheKey); err != nil {
			i.log.Warn().Err(err).Str("cache_key", cacheKey).Msg("删除Agent Name缓存失败")
		} else {
			i.log.Debug().Str("cache_key", cacheKey).Msg("已删除Agent Name缓存")
		}
	}
}

// QueryAgent implements agent.Service.
// 查询Agent, 查询可用的Agent列表
// 1. 开启， 2. 状态在线, 3.标签匹配  env=dev
func (s *AgentServiceImpl) QueryAgent(ctx context.Context, in *agent.QueryAgentRequest) (*types.Set[*agent.Agent], error) {
	set := types.New[*agent.Agent]()
	query := datasource.DBFromCtx(ctx).Model(&agent.Agent{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
		} else {
			query = query.Where("namespace = ?", ns)
		}
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if in.Feature != "" {
		query = query.Where("feature @> ?", fmt.Sprintf(`["%s"]`, in.Feature))
	}
	if len(in.AgentIds) > 0 {
		query = query.Where("id IN ?", in.AgentIds)
	}

	if in.Status != nil {
		liveIDs, err := s.liveIDsForQuery(ctx, in)
		if err != nil {
			return nil, err
		}
		switch *in.Status {
		case agent.STATUS_ONLINE:
			if len(liveIDs) == 0 {
				return set, nil
			}
			query = query.Where("id IN ?", liveIDs)
		case agent.STATUS_OFFLINE:
			if len(liveIDs) > 0 {
				query = query.Where("id NOT IN ?", liveIDs)
			}
		}
	}

	for k, v := range in.Label {
		switch datasource.DBFromCtx(ctx).Dialector.Name() {
		case "postgres":
			query = query.Where("label->>? = ?", k, v)
		case "mysql":
			query = query.Where("JSON_UNQUOTE(JSON_EXTRACT(label, ?)) = ?", "$."+k, v)
		default:
			return nil, fmt.Errorf("unsupported dialect for label filter")
		}
	}

	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	query = query.
		Order("create_time desc").
		Limit(int(in.PageSize)).
		Offset(int(in.ComputeOffset()))

	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	if err := s.overlaySessions(ctx, set.Items...); err != nil {
		return nil, err
	}
	return set, nil
}

func (s *AgentServiceImpl) liveIDsForQuery(ctx context.Context, in *agent.QueryAgentRequest) ([]string, error) {
	ns := strings.TrimSpace(in.Namespace)
	env := ""
	if in.Label != nil {
		env = strings.TrimSpace(in.Label["env"])
	}
	if env != "" && ns != "" {
		return s.presence.Candidates(ctx, ns, env)
	}
	if ns == "" {
		return nil, nil
	}
	return s.presence.LiveIDs(ctx, ns)
}

func (s *AgentServiceImpl) overlaySessions(ctx context.Context, items ...*agent.Agent) error {
	for _, a := range items {
		if a == nil {
			continue
		}
		sess, err := s.presence.Get(ctx, a.Id)
		if err != nil {
			return err
		}
		if sess == nil {
			a.Status = agent.STATUS_OFFLINE
			a.NodeName = ""
			continue
		}
		a.Status = agent.STATUS_ONLINE
		a.NodeName = sess.NodeID
		t := sess.ConnectedAt
		a.LatestHeartbeatAt = &t
	}
	return nil
}

// DescribeAgent implements agent.Service.
// 使用缓存优化频繁查询，减少数据库压力
func (i *AgentServiceImpl) DescribeAgent(ctx context.Context, in *agent.DescribeAgentRequest) (*agent.Agent, error) {
	var ins agent.Agent

	// 构建缓存key（区分按ID和按Name查询）
	var cacheKey string
	if in.DescribeBy == agent.DESCRIBE_BY_NAME {
		cacheKey = "agent:name:" + in.Value
	} else {
		cacheKey = "agent:id:" + in.Value
	}

	// 从缓存获取或查询数据库
	err := cache.NewGetter(ctx, func(ctx context.Context, key string) (any, error) {
		// 缓存未命中，查询数据库
		agentObj := &agent.Agent{}
		query := datasource.DBFromCtx(ctx)
		switch in.DescribeBy {
		case agent.DESCRIBE_BY_NAME:
			query = query.Where("name = ?", in.Value)
		default:
			query = query.Where("id = ?", in.Value)
		}

		if err := query.Take(agentObj).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, exception.NewNotFound("agent %s not found", in.Value)
			}
			return nil, err
		}

		i.log.Debug().Str("cache_key", key).Str("agent_id", agentObj.Id).Msg("缓存未命中, 查询数据库")
		return agentObj, nil
	}).Get(cacheKey, &ins)

	if err != nil {
		return nil, err
	}

	if err := i.overlaySessions(ctx, &ins); err != nil {
		return nil, err
	}
	return &ins, nil
}

// UpdateAgent implements agent.Service.
// 1. 查询Agent
// 2. 更新Agent
// 有很强的通用性
func (i *AgentServiceImpl) UpdateAgent(ctx context.Context, in *agent.UpdateAgentRequest) (*agent.Agent, error) {
	ins, err := i.DescribeAgent(ctx, &in.DescribeAgentRequest)
	if err != nil {
		return nil, err
	}

	// namespace 创建后不可修改
	ns := ins.Namespace
	ins.CreateAgentRequest = in.CreateAgentRequest
	ins.Namespace = ns
	ins.SetUpdateTime(time.Now())
	err = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Updates(ins).Error
	if err != nil {
		return nil, err
	}

	i.invalidateAgentCache(ctx, ins.Id, ins.Name)
	ins, err = i.DescribeAgent(ctx, &in.DescribeAgentRequest)
	if err != nil {
		return nil, err
	}
	if err := i.presence.ProjectIndex(ctx, ins.Id, ins.Namespace, ins.Env(), ins.IsEnabled(), ins.GetMaxRunningTasks()); err != nil {
		i.log.Warn().Err(err).Str("agent_id", ins.Id).Msg("更新 Presence 索引失败")
	}
	return ins, nil
}

// 删除Agent
func (i *AgentServiceImpl) DeleteAgent(ctx context.Context, in *agent.DeleteAgentRequest) error {
	ins, err := i.DescribeAgent(ctx, &in.DescribeAgentRequest)
	if err != nil {
		return err
	}

	if err := i.Kick(ctx, ins.Id); err != nil {
		i.log.Warn().Str("agent_id", ins.Id).Err(err).Msg("删除档案前 Kick 失败")
	}

	err = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(ins).Error
	if err != nil {
		return err
	}

	i.invalidateAgentCache(ctx, ins.Id, ins.Name)
	if err := task.GetService().ReclaimDeleted(ctx, ins.Id); err != nil {
		i.log.Warn().Str("agent_id", ins.Id).Err(err).Msg("删除档案后回收占槽失败")
	}
	return nil
}
