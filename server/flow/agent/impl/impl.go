package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"

	_ "github.com/infraboard/shipdeck/server/flow/agent/handlers"
)

func init() {
	ioc.Controller().Registry(&AgentServiceImpl{
		RegistryLockTimeoutSeconds: 15,
		MinAgentProto:              2,
		MaxAgentProto:              2,
		ReconnectDumpTimeoutSec:    5,
		agents:                     make(map[string]*agent.Connection),
		cmdSubs:                    make(map[string]bus.Subscription),
	})
}

var _ agent.Service = (*AgentServiceImpl)(nil)
var _ agent.Register = (*AgentServiceImpl)(nil)
var _ dispatch.Gateway = (*AgentServiceImpl)(nil)

type AgentServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	// Agent调度确认超时时间，单位秒
	ScheduledConfirmTTL     int64 `json:"scheduled_confirm_ttl" toml:"scheduled_confirm_ttl" yaml:"scheduled_confirm_ttl" description:"Agent调度确认超时时间，单位秒"`
	ReconnectDumpTimeoutSec int   `json:"reconnect_dump_timeout_sec" toml:"reconnect_dump_timeout_sec" yaml:"reconnect_dump_timeout_sec" description:"Put 后无 Dump 视为空快照的秒数"`
	GatewayDrainTimeoutSec  int   `json:"gateway_drain_timeout_sec" toml:"gateway_drain_timeout_sec" yaml:"gateway_drain_timeout_sec" description:"进程退出排空等待秒数"`
	AgentDrainTimeoutSec    int   `json:"agent_drain_timeout_sec" toml:"agent_drain_timeout_sec" yaml:"agent_drain_timeout_sec" description:"Agent Drain 冲刷在途任务的秒数"`
	RebalanceBatchK         int   `json:"rebalance_batch_k" toml:"rebalance_batch_k" yaml:"rebalance_batch_k" description:"再均衡每批最多 Kick 几个空闲连接，默认 1"`
	RebalanceCooldownSec    int   `json:"rebalance_cooldown_sec" toml:"rebalance_cooldown_sec" yaml:"rebalance_cooldown_sec" description:"同一 agent 两次再均衡 Kick 冷却秒，默认 300"`
	RebalanceMaxAgeSec      int   `json:"rebalance_max_age_sec" toml:"rebalance_max_age_sec" yaml:"rebalance_max_age_sec" description:"0=关；空闲且 connected_at 超龄才纳入再均衡候选"`

	// 单个Agent节点的名称，用于区分不同的Agent节点
	NodeName string `json:"node_name" toml:"node_name" yaml:"node_name" description:"单个Agent节点的名称，用于区分不同的Agent节点"`
	// 注册锁超时时间（秒）默认15秒
	RegistryLockTimeoutSeconds int64 `json:"registry_lock_timeout_second" toml:"registry_lock_timeout_second" yaml:"registry_lock_timeout_second" description:"注册锁超时时间（秒）默认15秒"`
	// 握手允许的协议版本区间
	MinAgentProto int `json:"min_agent_proto" toml:"min_agent_proto" yaml:"min_agent_proto"`
	MaxAgentProto int `json:"max_agent_proto" toml:"max_agent_proto" yaml:"max_agent_proto"`

	presence   presence.Presence
	dispatcher dispatch.Dispatcher
	cmdSubs    map[string]bus.Subscription

	// 保护在线的agent连接列表的锁
	lock sync.RWMutex
	// 在线的agent连接列表
	agents map[string]*agent.Connection
	// 服务关闭上下文，用于通知 Agent 连接与消息循环退出
	shutdownCtx    context.Context
	shutdownCancel context.CancelFunc
	gwDraining     atomic.Bool
}

func (a *AgentServiceImpl) Name() string {
	return agent.APP_NAME
}

func (a *AgentServiceImpl) Init() error {
	a.log = log.Sub(a.Name())

	// 自动迁移数据库
	if datasource.Get().AutoMigrate {
		if err := datasource.DBFromCtx(context.Background()).AutoMigrate(&agent.Agent{}); err != nil {
			return err
		}
		a.log.Info().Msg("自动迁移数据库成功")
	}

	if a.NodeName == "" {
		host, err := os.Hostname()
		if err != nil {
			a.log.Error().Msgf("get hostname error, %s", err)
			return err
		}
		a.NodeName = host
		a.log.Info().Msgf("use hostname as node name: %s", a.NodeName)
	}
	a.presence = presence.GetService()
	disp := dispatch.GetService()
	if svc, ok := disp.(*dispatch.Service); ok {
		svc.Bind(a.NodeName, a.presence, a)
	}
	a.dispatcher = disp

	if a.ReconnectDumpTimeoutSec <= 0 {
		a.ReconnectDumpTimeoutSec = 5
	}
	if a.GatewayDrainTimeoutSec <= 0 {
		a.GatewayDrainTimeoutSec = agent.GatewayDrainTimeoutSec
	}
	if a.AgentDrainTimeoutSec <= 0 {
		a.AgentDrainTimeoutSec = agent.AgentDrainTimeoutSec
	}
	if a.RebalanceBatchK <= 0 {
		a.RebalanceBatchK = agent.RebalanceBatchKDefault
	}
	if a.RebalanceCooldownSec <= 0 {
		a.RebalanceCooldownSec = agent.RebalanceCooldownSecDefault
	}

	a.shutdownCtx, a.shutdownCancel = context.WithCancel(context.Background())
	return nil
}

// 检查连接是否存在
func (i *AgentServiceImpl) ConnExists(agentId string) bool {
	i.lock.RLock()
	defer i.lock.RUnlock()
	return i.agents[agentId] != nil
}

// 原子性地获取并删除连接
func (i *AgentServiceImpl) GetAndRemoveConn(agentId string) *agent.Connection {
	i.lock.Lock()
	defer i.lock.Unlock()

	conn := i.agents[agentId]
	if conn == nil {
		return nil
	}

	delete(i.agents, agentId)
	return conn
}

func (i *AgentServiceImpl) AddConn(conn *agent.Connection) {
	i.lock.Lock()
	defer i.lock.Unlock()
	i.agents[conn.Agent.Id] = conn
}

func (i *AgentServiceImpl) DelConn(agentId string) {
	i.lock.Lock()
	defer i.lock.Unlock()
	delete(i.agents, agentId)
}

// 在连接上执行操作（线程安全）
func (i *AgentServiceImpl) WithConn(agentId string, fn func(conn *agent.Connection) error) error {
	i.lock.RLock()
	conn := i.agents[agentId]
	i.lock.RUnlock()

	if conn == nil {
		return fmt.Errorf("connection not found")
	}

	return fn(conn)
}
