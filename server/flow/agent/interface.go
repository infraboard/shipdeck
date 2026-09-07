package agent

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/types"
)

const (
	APP_NAME = "agent"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

const (
	CancelModeGraceful = "graceful"
	CancelModeForce    = "force"
)

type CancelTaskRequest struct {
	TaskID   string `json:"task_id"`
	AgentID  string `json:"agent_id"`
	Mode     string `json:"mode"`
	GraceSec int    `json:"grace_sec"`
}

type Service interface {
	// 创建Agent
	CreateAgent(context.Context, *CreateAgentRequest) (*Agent, error)
	// 更新Agent
	UpdateAgent(context.Context, *UpdateAgentRequest) (*Agent, error)
	// 查询列表
	QueryAgent(context.Context, *QueryAgentRequest) (*types.Set[*Agent], error)
	// 查询详情
	DescribeAgent(context.Context, *DescribeAgentRequest) (*Agent, error)
	// 删除Agent
	DeleteAgent(context.Context, *DeleteAgentRequest) error

	// 运行任务
	RunTask(context.Context, *task.Task) (*task.Task, error)
	// CancelTask 向已调度 Agent 下发取消（TERM→KILL）。ACK=已开始停，不是已停完。
	CancelTask(ctx context.Context, in *CancelTaskRequest) error

	DrainGateway(ctx context.Context, on bool) error
	GatewaySelf(ctx context.Context) *GatewaySelf
	Kick(ctx context.Context, agentID string) error
	Echo(ctx context.Context, agentID string) (*EchoResponse, error)
	Explain(ctx context.Context, in *ExplainRequest) (*ExplainResult, error)
	Runtime(ctx context.Context, agentID string) (*AgentRuntime, error)
	RuntimeByEnv(ctx context.Context, namespace, env string) (*EnvRuntime, error)
	GatewayBoard(ctx context.Context, namespace string) (*GatewayBoard, error)
	// Rebalance 从最胖（或指定）Gateway Kick 空闲连接；dry_run 只返回候选（§8.5）
	Rebalance(ctx context.Context, in *RebalanceRequest) (*RebalanceResult, error)
	RepairOccupancy(ctx context.Context, agentID string) (*RepairOccupancyResult, error)
	RepairOccupancyAll(ctx context.Context) ([]*RepairOccupancyResult, error)
	DrainAgent(ctx context.Context, agentID string, on bool) error
	// WorkspaceGC 通知锚点 Agent 删除 shared/<pipelineTaskId>。
	WorkspaceGC(ctx context.Context, agentID, pipelineTaskID string) error
	// CachePrune 通知 Agent 清理 cache/ns/<namespace>/（构建依赖缓存，非 SharedDir）。
	CachePrune(ctx context.Context, in *CachePruneRequest) error
	PauseEnv(ctx context.Context, in *PauseEnvRequest) error
	ResumeEnv(ctx context.Context, in *ResumeEnvRequest) error
}

type DeleteAgentRequest struct {
	// Id
	DescribeAgentRequest
}

func NewDeleteAgentRequestById(id string) *DeleteAgentRequest {
	return &DeleteAgentRequest{
		DescribeAgentRequest: *NewDescribeAgentRequestById(id),
	}
}

func NewDeleteAgentRequestByName(name string) *DeleteAgentRequest {
	return &DeleteAgentRequest{
		DescribeAgentRequest: *NewDescribeAgentRequestByName(name),
	}
}

func NewUpdateAgentRequest() *UpdateAgentRequest {
	return &UpdateAgentRequest{}
}

type UpdateAgentRequest struct {
	// Id
	DescribeAgentRequest
	// Agent 信息
	CreateAgentRequest
}

func NewQueryAgentRequest() *QueryAgentRequest {
	return &QueryAgentRequest{
		PageRequest: *request.NewDefaultPageRequest(),
		AgentIds:    []string{},
		Label:       map[string]string{},
	}
}

type QueryAgentRequest struct {
	request.PageRequest
	// 所属空间编码，由 API 从 Token 注入
	Namespace string `json:"namespace" form:"namespace" description:"所属空间编码，由 API 从 Token 注入"`
	// Agent状态
	Enabled *bool `json:"enabled" form:"enabled" description:"Agent状态"`
	// AgentIds
	AgentIds []string `json:"agent_ids" form:"agent_ids" description:"agent Id 列表"`
	// 特性, 比如sam_deploy
	Feature string `json:"feature" form:"feature" description:"特性, 比如sam_deploy"`
	// 资源标签过滤
	Label map[string]string `json:"label" form:"label" description:"资源标签过滤"`
	// 状态
	Status *STATUS `json:"status" form:"status" description:"状态"`
}

func (r *QueryAgentRequest) SetEnvName(v string) *QueryAgentRequest {
	// Agent 表单/创建使用 label.env；任务侧 agent_lable.env_name 的取值与之对应
	r.SetLable("env", v)
	return r
}

func (r *QueryAgentRequest) SetStatus(v STATUS) *QueryAgentRequest {
	r.Status = &v
	return r
}

func (r *QueryAgentRequest) SetFeature(v string) *QueryAgentRequest {
	r.Feature = v
	return r
}

func (r *QueryAgentRequest) SetEnabled(v bool) *QueryAgentRequest {
	r.Enabled = &v
	return r
}

func (r *QueryAgentRequest) SetLable(key, value string) *QueryAgentRequest {
	if r.Label == nil {
		r.Label = make(map[string]string)
	}
	r.Label[key] = value
	return r
}

func (r *QueryAgentRequest) String() string {
	return pretty.ToJSON(r)
}

func NewDescribeAgentRequestById(id string) *DescribeAgentRequest {
	return &DescribeAgentRequest{
		Value: id,
	}
}

func NewDescribeAgentRequestByName(name string) *DescribeAgentRequest {
	return &DescribeAgentRequest{
		DescribeBy: DESCRIBE_BY_NAME,
		Value:      name,
	}
}

type DescribeAgentRequest struct {
	// 方式
	DescribeBy DESCRIBE_BY `json:"describe_by" description:"方式"`
	// Agent ID
	Value string `json:"value"`
}

func (r *DescribeAgentRequest) WithId(id string) *DescribeAgentRequest {
	r.DescribeBy = DESCRIBE_BY_ID
	r.Value = id
	return r
}

func (r *DescribeAgentRequest) WithName(name string) *DescribeAgentRequest {
	r.DescribeBy = DESCRIBE_BY_NAME
	r.Value = name
	return r
}

func EncryptAgentKey(text string) (string, error) {
	return application.Get().EncryptString(text)
}

func DecryptAgentKey(cipheredKey string) (string, error) {
	return application.Get().DecryptString(cipheredKey)
}

func ComparedEncryptKey(cipheredSrc, cipheredTarget string) (bool, error) {
	if cipheredSrc == cipheredTarget {
		return true, nil
	}
	if cipheredSrc == "" || cipheredTarget == "" {
		return false, nil
	}

	src, err := DecryptAgentKey(cipheredSrc)
	if err != nil {
		return false, err
	}
	targeet, err := DecryptAgentKey(cipheredTarget)
	if err != nil {
		return false, err
	}
	return src == targeet, nil
}
