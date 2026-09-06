package agent

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/tools/ptr"
)

func NewAgent(req CreateAgentRequest) *Agent {
	now := time.Now()
	return &Agent{
		CreateTime:         now,
		UpdateTime:         &now,
		Id:                 uuid.NewString(),
		CreateAgentRequest: req,
		AgentStatus: AgentStatus{
			Status:  STAUTS_NOT_READY,
			Message: "",
		},
		AgentCrendential: AgentCrendential{
			Key:         uuid.NewString(),
			IsEncrypted: false,
		},
	}
}

type Agent struct {
	// Agent Id
	Id string `json:"id" gorm:"column:id;" optional:"true" description:"Agent Id"`
	// 创建时间
	CreateTime time.Time `json:"create_time" gorm:"column:create_time;type:datetime" optional:"true" description:"创建时间"`
	// 更新时间
	UpdateTime *time.Time `json:"update_time" gorm:"column:update_time;type:datetime" optional:"true" description:"更新时间"`
	// 创建请求
	CreateAgentRequest
	// 注册信息
	AgentRegistryInfo
	// 心跳配置
	HeartbeatConfig
	// 状态
	AgentStatus
	// 凭证
	AgentCrendential
}

func (a *Agent) SetUpdateTime(t time.Time) {
	a.UpdateTime = &t
}

func (e *Agent) ToBusEvent(topic string) *bus.Event {
	data, _ := json.Marshal(e)
	return &bus.Event{
		Subject: topic,
		Data:    data,
	}
}

func (e *Agent) LoadFromEvent(event *bus.Event) error {
	// 反序列化
	err := json.Unmarshal(event.Data, e)
	if err != nil {
		return exception.NewBadRequest("unmarshal agent event error, %s", err)
	}
	return nil
}

func (a *Agent) ValidateKey(id, key string) error {
	if a.Id != id {
		return exception.NewBadRequest("agent id %s not match", id)
	}
	err := a.DecryptedAgentKey()
	if err != nil {
		return exception.NewBadRequest("agent key decrypt error, %s", err)
	}
	if a.Key != key {
		return exception.NewBadRequest("agent key %s not match", key)
	}
	return nil
}

func (a *Agent) UpdateHeartbeatAt(t time.Time) {
	a.AgentStatus.Online(t)
}

type HeartbeatConfig struct {
	// 心跳间隔时间，单位秒
	IntervalSec int `json:"interval_sec" gorm:"column:interval_sec;type:int" description:"心跳间隔时间，单位秒"`
	// 最大允许丢失心跳次数
	MaxMissed int `json:"max_missed" gorm:"column:max_missed;type:int" description:"最大允许丢失心跳次数"`
}

func (a *Agent) TableName() string {
	return "devops_agents"
}

// 加密Agent Key, 防止托库
func (a *Agent) EncryptAgentKey() error {
	// 如果已经加密，则直接返回
	if a.IsEncrypted {
		return nil
	}

	// 加密Agent Key, 使用加密算法来加密, 加密算法使用AES-256-GCM
	// 加密的密钥在那里，默认使用 应用配置的加密key
	// 怎么生成一个应用的加密key  go run server/main.go -f server/etc/application.toml app generate-random-encrypt-key 生产应用专用 加密密钥
	cipherdKey, err := application.Get().EncryptString(a.Key)
	if err != nil {
		return err
	}
	a.Key = cipherdKey
	a.IsEncrypted = true
	return nil
}

func (r *Agent) DecryptedAgentKey() error {
	if r.IsEncrypted {
		// 使用应用配套的密钥来解密秘闻key
		plainText, err := application.Get().DecryptString(r.Key)
		if err != nil {
			return err
		}
		r.Key = plainText
		r.IsEncrypted = false
	}
	return nil
}

func (r *Agent) RefreshCrendential() {
	now := time.Now()
	r.Key = uuid.NewString()
	r.RefreshAt = &now
}

func (a *Agent) String() string {
	return pretty.ToJSON(a)
}

func NewCreateAgentRequest() *CreateAgentRequest {
	return &CreateAgentRequest{
		Name:            "",
		Description:     "",
		Enabled:         ptr.GetPtr(true),
		MaxRunningTasks: ptr.GetPtr(1),
		Metadata:        map[string]string{},
		Label:           map[string]string{},
		Features:        []string{},
	}
}

func NewAgentRegistryRequest() *AgentRegistryRequest {
	return &AgentRegistryRequest{
		AgentRegistryInfo: AgentRegistryInfo{},
	}
}

type AgentRegistryRequest struct {
	// Agent Id
	AgentId string `json:"agent_id" description:"Agent Id"`
	// Agent Key
	AgentKey string `json:"agent_key" description:"Agent Key"`
	// 注册
	AgentRegistryInfo
	// EncKid Agent 上报的应用层加密 kid（非落库列）
	EncKid string `json:"-" gorm:"-"`
	// EncReady Agent 是否已配置解密私钥
	EncReady bool `json:"-" gorm:"-"`
	// ProtoVer 握手协议版本（HTTP 头 x-agent-proto-ver）
	ProtoVer int `json:"-" gorm:"-"`

	// WebSocket连接
	ws *websocket.Conn
}

func (a *AgentRegistryRequest) SetWebSocketConn(conn *websocket.Conn) {
	a.ws = conn
}

func (a *AgentRegistryRequest) GetWebSocketConn() *websocket.Conn {
	return a.ws
}

type AgentRegistryInfo struct {
	// 注册到的节点名称
	NodeName string `json:"node_name" gorm:"column:node_name;type:varchar(100)" optional:"true" description:"节点名称"`
	// Agent 运行的主机名称
	HostName string `json:"host_name" gorm:"column:host_name;type:varchar(100)" optional:"true" description:"主机名称"`
	// Address of the agent
	Address string `json:"address" validate:"required" gorm:"column:address;type:varchar(100)" description:"地址"`
	// 注册时间
	RegistryAt *time.Time `json:"registry_at" gorm:"column:registry_at;type:datetime" optional:"true" description:"注册时间"`
	// Agent 版本信息
	AgentVersion
}

type AgentVersion struct {
	// Git Tag
	GitTag string `json:"git_tag" gorm:"column:git_tag;type:varchar(100)" optional:"true" description:"Git Tag"`
	// Build Time
	BuildTime string `json:"build_time" gorm:"column:build_time;type:varchar(100)" optional:"true" description:"Build Time"`
	// Git Branch
	GitBranch string `json:"git_branch" gorm:"column:git_branch;type:varchar(100)" optional:"true" description:"Git Branch"`
	// Git Commit
	GitCommit string `json:"git_commit" gorm:"column:git_commit;type:varchar(100)" optional:"true" description:"Git Commit"`
}

func (r *AgentRegistryInfo) TableName() string {
	return "devops_agents"
}

func (r *AgentRegistryInfo) String() string {
	return pretty.ToJSON(r)
}

func (r *AgentRegistryInfo) SetRegistryAt(t time.Time) {
	r.RegistryAt = &t
}

func (r *AgentRegistryInfo) SetNodeName(name string) {
	r.NodeName = name
}

type CreateAgentRequest struct {
	// 所属空间编码，创建时由 API 从 Token 注入
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间编码"`
	// Agent 名称
	Name string `json:"name" validate:"required" gorm:"column:name;type:varchar(100)" description:"名称"`
	// Agent 描述
	Description string `json:"description" validate:"required" gorm:"column:description;type:text" description:"描述"`
	// Agent 是否启用
	Enabled *bool `json:"enabled" gorm:"column:enabled;type:bool" description:"是否启用"`
	// Agent 允许同时占槽的最大任务数（默认 1；0=显式不限制）
	MaxRunningTasks *int `json:"max_running_tasks" gorm:"column:max_running_tasks;type:int" description:"允许同时占槽的最大任务数（默认 1；0=显式不限制）"`
	// Agent 的标签, 用于筛选Agent
	Label map[string]string `json:"label" gorm:"column:label;type:json;serializer:json;not null" optional:"true" description:"标签"`
	// Features of the agent, 比如是否支持 镜像扫描, 镜像上传
	Features []string `json:"feature" gorm:"column:feature;type:json;serializer:json;not null" optional:"true" type:"[string]" description:"特性: k8s | aws_jar | aws_sam | static_web, 例如 ['aws_sam']"`
	// Agent 的元数据, 用于存储Agent的配置信息
	Metadata map[string]string `json:"metadata" gorm:"column:metadata;type:json;serializer:json;not null" optional:"true" description:"元数据"`
}

func (r *CreateAgentRequest) SetMaxRunningTasks(max int) *CreateAgentRequest {
	r.MaxRunningTasks = &max
	return r
}

func (r *CreateAgentRequest) GetMaxRunningTasks() int {
	if r == nil || r.MaxRunningTasks == nil {
		return 1
	}
	return *r.MaxRunningTasks
}

func (r *CreateAgentRequest) SetEnabled(enabled bool) *CreateAgentRequest {
	r.Enabled = &enabled
	return r
}

// 使用"github.com/go-playground/validator/v10" 这个库来进行的参数校验
// https://github.com/go-playground/validator
// https://github.com/go-playground/validator/blob/master/_examples/simple/main.go
func (r *CreateAgentRequest) Validate() error {
	// 自定义 校验逻辑
	return validator.Validate(r)
}

func (r *CreateAgentRequest) SetEnv(envs string) {
	r.SetLabel("env", envs)
}

func (r *CreateAgentRequest) Env() string {
	if r == nil || r.Label == nil {
		return ""
	}
	return strings.TrimSpace(r.Label["env"])
}

func (r *CreateAgentRequest) IsEnabled() bool {
	if r == nil || r.Enabled == nil {
		return true
	}
	return *r.Enabled
}

func (r *CreateAgentRequest) SetLabel(key, value string) {
	if r.Label == nil {
		r.Label = make(map[string]string)
	}
	r.Label[key] = value
}

// Agent 应用层加密绑定（metadata 键）；指向已启用 MLE 的 SA API Key Id。
const (
	MetaEncAPIKeyID    = "enc_api_key_id"
	MetaEncKid         = "enc_kid"
	MetaEncReady       = "enc_ready"        // Agent 最近一次注册是否已配私钥
	MetaEncReportedKid = "enc_reported_kid" // Agent 上报的 enc_kid
)

// GetEncAPIKeyID 返回绑定的加密 API Key Id（空表示不下发密封）。
func (r *CreateAgentRequest) GetEncAPIKeyID() string {
	if r == nil || r.Metadata == nil {
		return ""
	}
	return strings.TrimSpace(r.Metadata[MetaEncAPIKeyID])
}

// SetEncAPIKeyID 写入/清除加密 API Key 绑定。
func (r *CreateAgentRequest) SetEncAPIKeyID(id string) {
	if r.Metadata == nil {
		r.Metadata = map[string]string{}
	}
	id = strings.TrimSpace(id)
	if id == "" {
		delete(r.Metadata, MetaEncAPIKeyID)
		delete(r.Metadata, MetaEncKid)
		return
	}
	r.Metadata[MetaEncAPIKeyID] = id
}

func (r *CreateAgentRequest) AddFeature(features ...string) {
	if r.Features == nil {
		r.Features = make([]string, 0)
	}
	r.Features = append(r.Features, features...)
}

func NewAgentOnlineStatus() *AgentStatus {
	t := time.Now()
	return &AgentStatus{
		Status:            STATUS_ONLINE,
		Message:           "",
		LatestHeartbeatAt: &t,
	}
}

type AgentStatus struct {
	// Status of the agent
	Status STATUS `json:"status" gorm:"column:status;type:integer" optional:"true" description:"状态: UNKNOWN:未知 ONLINE:正常 ERROR:异常 OFFLINE:离线"`
	// Message of the agent
	Message string `json:"message" gorm:"column:message;type:text" optional:"true" description:"状态描述"`
	// 最近一次上报心态报的时间
	LatestHeartbeatAt *time.Time `json:"latest_heartbeat_at" gorm:"column:latest_heartbeat_at;type:datetime" optional:"true" description:"最近一次上报心态报的时间"`
	// 上一次离线时间
	OfflineAt *time.Time `json:"offline_at" gorm:"column:offline_at;type:datetime" optional:"true" description:"离线时间"`
}

func (r *AgentStatus) SetLatestHeartbeatAt(t time.Time) {
	r.LatestHeartbeatAt = &t
}

func (r *AgentStatus) SetOfflineAt(t time.Time) {
	r.OfflineAt = &t
}

func (r *AgentStatus) SetStatus(status STATUS) {
	r.Status = status
}

func (r *AgentStatus) TableName() string {
	return "devops_agents"
}

func (r *AgentStatus) String() string {
	return pretty.ToJSON(r)
}

func (r *AgentStatus) Online(t time.Time) {
	r.Status = STATUS_ONLINE
	r.SetLatestHeartbeatAt(t)
}

func (r *AgentStatus) IsOnline() bool {
	return r.Status == STATUS_ONLINE
}

func (r *AgentStatus) Offline(t time.Time) {
	r.Status = STATUS_OFFLINE
	r.SetOfflineAt(t)
}

func (r *AgentStatus) NotReady(msg string) {
	r.Message = msg
	r.Status = STAUTS_NOT_READY
	r.SetLatestHeartbeatAt(time.Now())
}

type AgentCrendential struct {
	// Agent Key, Agent注册时提供，用于校验Agent是否合法
	Key string `json:"key" gorm:"column:key;type:varchar(200)" mask:",3,4" optional:"true" description:"Agent Key"`
	// key是否加密, 默认加密
	IsEncrypted bool `json:"is_encrypted" gorm:"column:is_encrypted;type:bool" optional:"true" description:"是否加密"`
	// 凭证刷新时间
	RefreshAt *time.Time `json:"refresh_at" gorm:"column:refresh_at;type:datetime" optional:"true" description:"刷新时间"`
}

func (c AgentCrendential) TableName() string {
	return "devops_agents"
}

type AgentRegistryInfoRequest struct {
	AgentRegistryInfo
	AgentStatus
}

func (r *AgentRegistryInfoRequest) TableName() string {
	return "devops_agents"
}

// Agent Set
// 构造函数
//
//	func New[T any]() *Set[T] {
//		return NewSet[T]()
//	}
//
// set := types.New[*agent.Agent]()
// set := types.New[*Job]()
// set := types.New[*Task]()
type Set[T any] struct {
	Total int64 `json:"total" description:"总数"`
	Items []T   `json:"items" description:"列表项"`
}

// Agent Set
// type Set struct {
// 	Total int64   `json:"total"`
// 	Items []Agent `json:"items"`
// }

// func (s *Set) String() string {
// 	return pretty.ToJSON(s)
// }

// func (s *Set) Add(items ...Agent) *Set {
// 	s.Items = append(s.Items, items...)
// 	s.Total += int64(len(items))
// 	return s
// }

// func (s *Set) Len() int {
// 	return int(s.Total)
// }

// // Job Set
// type JobSet struct {
// 	Total int64   `json:"total"`
// 	Items []Job   `json:"items"`
// }

// func (s *Set) String() string {
// 	return pretty.ToJSON(s)
// }

// func (s *Set) Add(items ...Agent) *Set {
// 	s.Items = append(s.Items, items...)
// 	s.Total += int64(len(items))
// 	return s
// }

// func (s *Set) Len() int {
// 	return int(s.Total)
// }

// // Task Set
// type TaskSet struct {
// 	Total int64   `json:"total"`
// 	Items []Task  `json:"items"`
// }

// func (s *Set) String() string {
// 	return pretty.ToJSON(s)
// }

// func (s *Set) Add(items ...Agent) *Set {
// 	s.Items = append(s.Items, items...)
// 	s.Total += int64(len(items))
// 	return s
// }

// func (s *Set) Len() int {
// 	return int(s.Total)
// }
