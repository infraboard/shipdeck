package agent

import "time"

const (
	ExplainOK                 = "ok"
	HopSchedule               = "schedule"
	HopDispatch               = "dispatch"
	HopConfirm                = "confirm"
	HopReattach               = "reattach"
	HopReclaim                = "reclaim"
	HopWait                   = "wait"
	HopCancel                 = "cancel"
	AgentDrainTimeoutSec      = 60
	GatewayDrainTimeoutSec    = 60
	RuntimeOccupyingCap       = 20
	RebalanceBatchKDefault    = 1
	RebalanceCooldownSecDefault = 300
)

type DrainRequest struct {
	On bool `json:"on"`
}

// CachePruneRequest 清理 Agent 本机构建缓存（cache/ns/<namespace>/）。
type CachePruneRequest struct {
	AgentId   string `json:"agent_id" description:"目标 Agent Id（路径参数亦可）"`
	Namespace string `json:"namespace" description:"命名空间；空=_default；*=全部 ns"`
	Scope     string `json:"scope" description:"all|buildkit|lang，默认 all"`
}

type KickRequest struct {
	AgentID string `json:"agent_id"`
}

type EchoRequest struct {
	AgentID string `json:"agent_id"`
}

type EchoResponse struct {
	AgentID   string `json:"agent_id"`
	Outcome   string `json:"outcome"`
	NodeID    string `json:"node_id,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
}

type PauseEnvRequest struct {
	Namespace string    `json:"namespace,omitempty"`
	Env       string    `json:"env"`
	Until     time.Time `json:"until"`
}

type ResumeEnvRequest struct {
	Namespace string `json:"namespace,omitempty"`
	Env       string `json:"env"`
}

type ExplainRequest struct {
	Namespace string `json:"namespace,omitempty"`
	Env       string `json:"env"`
	Feature   string `json:"feature,omitempty"`
}

type ExplainAgent struct {
	AgentID    string `json:"agent_id"`
	Name       string `json:"name,omitempty"`
	Code       string `json:"code"`
	Reason     string `json:"reason,omitempty"`
	Running    int    `json:"running"`
	MaxRunning int    `json:"max_running"`
	Draining   bool   `json:"draining"`
	Enabled    bool   `json:"enabled"`
	HasSession bool   `json:"has_session"`
}

type ExplainResult struct {
	Env            string          `json:"env"`
	Namespace      string          `json:"namespace"`
	Code           string          `json:"code"`
	Algorithm      string          `json:"algorithm"`
	CandidateCount int             `json:"candidate_count"`
	Selected       string          `json:"selected,omitempty"`
	Filters        map[string]int  `json:"filters,omitempty"`
	Agents         []*ExplainAgent `json:"agents"`
}

type OccupyingTask struct {
	ID     string `json:"id"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status"`
}

type AgentRuntime struct {
	AgentID        string           `json:"agent_id"`
	Name           string           `json:"name,omitempty"`
	Enabled        bool             `json:"enabled"`
	Online         bool             `json:"online"`
	LocalHold      bool             `json:"local_hold"`
	Session        *RuntimeSession  `json:"session,omitempty"`
	Running        int              `json:"running"`
	Occupying      int              `json:"occupying"`
	OccupyingTasks []*OccupyingTask `json:"occupying_tasks,omitempty"`
	// Metric 最近一次 Agent 运行实例上报（可选；非 Presence；不参与 Select）
	Metric *AgentMetricSnapshot `json:"metric,omitempty"`
}

// AgentMetricSnapshot 给 runtime / 指标页用的只读投影（字段同 agent_metric.Metric）。
type AgentMetricSnapshot struct {
	ReportTime             time.Time `json:"report_time"`
	CPUUsagePercent        float64   `json:"cpu_usage_percent"`
	CPUCores               int       `json:"cpu_cores"`
	MemoryUsedMB           int64     `json:"memory_used_mb"`
	MemoryTotalMB          int64     `json:"memory_total_mb"`
	MemoryUsagePercent     float64   `json:"memory_usage_percent"`
	DiskUsedGB             int64     `json:"disk_used_gb"`
	DiskTotalGB            int64     `json:"disk_total_gb"`
	DiskUsagePercent       float64   `json:"disk_usage_percent"`
	LoadAverage1           float64   `json:"load_average_1"`
	LoadAverage5           float64   `json:"load_average_5"`
	LoadAverage15          float64   `json:"load_average_15"`
	ProcessCount           int       `json:"process_count"`
	InodeUsagePercent      float64   `json:"inode_usage_percent"`
	FileHandleUsagePercent float64   `json:"file_handle_usage_percent"`
	RunningTasks           int       `json:"running_tasks"`
	GoroutineCount         int       `json:"goroutine_count"`
}

type RuntimeSession struct {
	NodeID      string    `json:"node_id,omitempty"`
	Epoch       int64     `json:"epoch"`
	Env         string    `json:"env,omitempty"`
	MaxRunning  int       `json:"max_running"`
	Draining    bool      `json:"draining"`
	LeaseSec    int       `json:"lease_sec"`
	ConnectedAt time.Time `json:"connected_at,omitempty"`
}

type EnvRuntime struct {
	Namespace string          `json:"namespace"`
	Env       string          `json:"env"`
	IdxCount  int             `json:"idx_count"`
	LiveCount int             `json:"live_count"`
	GhostIDs  []string        `json:"ghost_ids,omitempty"`
	Agents    []*AgentRuntime `json:"agents"`
}

// GatewayBoard Presence 只读投影：按 session.node_id 看当前挂了哪些 Agent。不是 Gateway 档案。
type GatewayBoard struct {
	Namespace     string              `json:"namespace"`
	SelfNodeID    string              `json:"self_node_id"`
	GatewayCount  int                 `json:"gateway_count"`
	AgentCount    int                 `json:"agent_count"`
	DrainingCount int                 `json:"draining_count"`
	Gateways      []*GatewayBoardNode `json:"gateways"`
}

type GatewayBoardNode struct {
	NodeID          string               `json:"node_id"`
	IsSelf          bool                 `json:"is_self"`
	ProcessDraining bool                 `json:"process_draining"`
	AgentCount      int                  `json:"agent_count"`
	DrainingCount   int                  `json:"draining_count"`
	Running         int                  `json:"running"`
	Agents          []*GatewayBoardAgent `json:"agents"`
}

type GatewayBoardAgent struct {
	AgentID     string    `json:"agent_id"`
	Name        string    `json:"name,omitempty"`
	Enabled     bool      `json:"enabled"`
	LocalHold   bool      `json:"local_hold"`
	Env         string    `json:"env,omitempty"`
	Running     int       `json:"running"`
	MaxRunning  int       `json:"max_running"`
	Draining    bool      `json:"draining"`
	ConnectedAt time.Time `json:"connected_at,omitempty"`
}

// GatewaySelf 本进程运行态（Drain / 排错），不是 Gateway 性能指标。
type GatewaySelf struct {
	NodeID          string `json:"node_id"`
	LocalWS         int    `json:"local_ws"`
	Draining        bool   `json:"draining"`
	DrainTimeoutSec int    `json:"drain_timeout_sec"`
}

type RepairOccupancyResult struct {
	AgentID   string `json:"agent_id"`
	Before    int    `json:"before"`
	After     int    `json:"after"`
	Occupying int    `json:"occupying"`
}

type DrainAgentRequest struct {
	AgentID string `json:"agent_id"`
	On      bool   `json:"on"`
}

// RebalanceRequest 人工再均衡：从最胖（或指定）Gateway 上 Kick 空闲连接（§8.5）。
type RebalanceRequest struct {
	Namespace string `json:"namespace,omitempty"`
	DryRun    bool   `json:"dry_run"`
	// BatchK 本批最多 Kick 几个；0=配置默认（通常 1）
	BatchK int `json:"batch_k,omitempty"`
	// NodeID 可选：指定源节点；空则自动选连接最多的 serving 节点
	NodeID string `json:"node_id,omitempty"`
}

type RebalanceCandidate struct {
	AgentID string `json:"agent_id"`
	Name    string `json:"name,omitempty"`
	NodeID  string `json:"node_id"`
	Env     string `json:"env,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

type RebalanceResult struct {
	DryRun     bool                  `json:"dry_run"`
	SourceNode string                `json:"source_node,omitempty"`
	BatchK     int                   `json:"batch_k"`
	Selected   []*RebalanceCandidate `json:"selected"`
	Skipped    []*RebalanceCandidate `json:"skipped,omitempty"`
	Kicked     []string              `json:"kicked,omitempty"`
	Errors     map[string]string     `json:"errors,omitempty"`
}
