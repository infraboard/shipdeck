package event

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewEvent(spec EventSpec) *Event {
	return &Event{
		Id:        uuid.NewString(),
		CreatedAt: time.Now(),
		EventSpec: spec,
	}
}

type Event struct {
	Id        string    `json:"id" gorm:"column:id;type:varchar(100);primaryKey" description:"资源 Id"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime;index" description:"created 时间"`
	EventSpec
}

func (e *Event) TableName() string {
	return "devops_pipeline_events"
}

func (e *Event) String() string {
	return pretty.ToJSON(e)
}

func NewEventSpec() *EventSpec {
	return &EventSpec{
		Time:            time.Now(),
		Level:           diff.LevelInfo,
		StoragePriority: StoragePriorityMedium,
		Label:           map[string]string{},
		Meta:            map[string]string{},
	}
}

type EventSpec struct {
	// Namespace 所属空间编码，用于多租户隔离查询。
	Operator        string          `gorm:"column:operator;type:varchar(64);not null;default:'';index:idx_event_operator_time,priority:1" json:"-" description:"操作人（label.operator 的独立列）"`
	ActorKind       string          `gorm:"column:actor_kind;type:varchar(64);not null;default:'';index:idx_event_actor_kind_time,priority:1" json:"-" description:"主体类型 user|service_account"`
	CredentialKind  string          `gorm:"column:credential_kind;type:varchar(64);not null;default:'';index:idx_event_credential_kind_time,priority:1" json:"-" description:"凭证类型 session|pat|api_key"`
	Via             string          `gorm:"column:via;type:varchar(64);not null;default:'';index:idx_event_via_time,priority:1" json:"-" description:"调用通道 mcp|web"`
	BlueprintID     string          `gorm:"column:blueprint_id;type:varchar(64);not null;default:'';index:idx_event_blueprint_time,priority:1" json:"-" description:"蓝图 Id"`
	PipelineTaskID  string          `gorm:"column:pipeline_task_id;type:varchar(64);not null;default:'';index:idx_event_pipeline_task_time,priority:1" json:"-" description:"流水线任务 Id"`
	TaskID          string          `gorm:"column:task_id;type:varchar(64);not null;default:'';index:idx_event_task_time,priority:1" json:"-" description:"task Id"`
	ResourceID      string          `gorm:"column:resource_id;type:varchar(64);not null;default:'';index:idx_event_resource_id_time,priority:1" json:"-" description:"资源 Id（接口可作为筛选条件）"`
	TemplateID      string          `gorm:"column:template_id;type:varchar(64);not null;default:'';index:idx_event_template_time,priority:1" json:"-" description:"模板 Id"`
	Namespace       string          `gorm:"column:namespace;type:varchar(100);index;index:idx_event_namespace_time,priority:1" json:"namespace,omitempty" description:"Namespace 所属空间编码，用于多租户隔离查询"`
	Source          string          `gorm:"column:source;type:varchar(100)" json:"source,omitempty" description:"事件来源/操作者"`
	Time            time.Time       `gorm:"column:time;type:datetime(3);not null;index:idx_event_storage_time,priority:2;index:idx_event_application_time,priority:3;index:idx_event_service_time,priority:2;index:idx_event_secret_time,priority:2;index:idx_event_token_time,priority:2;index:idx_event_job_time,priority:2;index:idx_event_agent_time,priority:2;index:idx_event_namespace_id_time,priority:2;index:idx_event_environment_time,priority:2;index:idx_event_facility_time,priority:2;index:idx_event_cron_time,priority:2;index:idx_event_trigger_time,priority:2;index:idx_event_deploy_unit_time,priority:2;index:idx_event_operator_time,priority:2;index:idx_event_actor_kind_time,priority:2;index:idx_event_credential_kind_time,priority:2;index:idx_event_via_time,priority:2;index:idx_event_blueprint_time,priority:2;index:idx_event_pipeline_task_time,priority:2;index:idx_event_task_time,priority:2;index:idx_event_template_time,priority:2;index:idx_event_namespace_time,priority:2" json:"time" description:"事件时间"`
	Level           diff.DiffLevel  `gorm:"column:level;type:int2;index;not null;default:1" json:"level" description:"事件级别"`
	Type            string          `gorm:"column:type;type:varchar(100);index" json:"type,omitempty" description:"事件类型"`
	Reason          string          `gorm:"column:reason;type:varchar(200)" json:"reason,omitempty" description:"原因码"`
	Message         string          `gorm:"column:message;type:text" json:"message,omitempty" description:"事件摘要"`
	Detail          string          `gorm:"column:detail;type:text" json:"detail,omitempty" description:"详细内容"`
	IsDiff          bool            `gorm:"column:is_diff;type:bool;default:false" json:"is_diff,omitempty" description:"是否为字段变更 diff"`
	DiffFieldName   string          `gorm:"column:diff_field_name;type:varchar(100)" json:"diff_field_name,omitempty" description:"变更字段名"`
	Before          string          `gorm:"column:before;type:text" json:"before,omitempty" description:"变更前值"`
	After           string          `gorm:"column:after;type:text" json:"after,omitempty" description:"变更后值"`
	StoragePriority StoragePriority `gorm:"column:storage_priority;type:int2;default:1;index:idx_event_storage_time,priority:1" json:"storage_priority,omitempty" description:"存储优先级"`
	ResourceKind    string          `gorm:"column:resource_kind;type:varchar(50);index" json:"resource_kind,omitempty" description:"资源类型"`
	ResourceName    string          `gorm:"column:resource;type:varchar(200)" json:"resource_name,omitempty" description:"资源名称"`
	// 详情页操作记录的过滤维度。写入时从 label 同步；列表按列过滤，避免在全表上解析 JSON。
	ApplicationID   string            `gorm:"column:application_id;type:varchar(64);not null;default:'';index:idx_event_application_time,priority:1" json:"application_id,omitempty" description:"应用 Id"`
	ServiceID       string            `gorm:"column:service_id;type:varchar(64);not null;default:'';index:idx_event_application_time,priority:2;index:idx_event_service_time,priority:1" json:"service_id,omitempty" description:"服务 Id"`
	SecretID        string            `gorm:"column:secret_id;type:varchar(64);not null;default:'';index:idx_event_secret_time,priority:1" json:"secret_id,omitempty" description:"密钥 Id"`
	TokenID         string            `gorm:"column:token_id;type:varchar(64);not null;default:'';index:idx_event_token_time,priority:1" json:"token_id,omitempty" description:"API Key / Token Id"`
	JobID           string            `gorm:"column:job_id;type:varchar(64);not null;default:'';index:idx_event_job_time,priority:1" json:"job_id,omitempty" description:"Job Id"`
	AgentID         string            `gorm:"column:agent_id;type:varchar(64);not null;default:'';index:idx_event_agent_time,priority:1" json:"agent_id,omitempty" description:"Agent Id"`
	NamespaceID     string            `gorm:"column:namespace_id;type:varchar(64);not null;default:'';index:idx_event_namespace_id_time,priority:1" json:"namespace_id,omitempty" description:"项目空间资源 Id"`
	EnvironmentID   string            `gorm:"column:environment_id;type:varchar(64);not null;default:'';index:idx_event_environment_time,priority:1" json:"environment_id,omitempty" description:"环境 Id"`
	FacilityID      string            `gorm:"column:facility_id;type:varchar(64);not null;default:'';index:idx_event_facility_time,priority:1" json:"设施 Id"`
	CronScheduleID  string            `gorm:"column:cron_schedule_id;type:varchar(64);not null;default:'';index:idx_event_cron_time,priority:1" json:"cron_schedule_id,omitempty" description:"定时调度 Id"`
	TriggerPolicyID string            `gorm:"column:trigger_policy_id;type:varchar(64);not null;default:'';index:idx_event_trigger_time,priority:1" json:"trigger_policy_id,omitempty" description:"触发策略 Id"`
	DeployUnitID    string            `gorm:"column:deploy_unit_id;type:varchar(64);not null;default:'';index:idx_event_deploy_unit_time,priority:1" json:"deploy_unit_id,omitempty" description:"部署单元 Id"`
	Label           map[string]string `gorm:"column:label;type:json;serializer:json" json:"label,omitempty" description:"标签"`
	Meta            map[string]string `gorm:"column:meta;type:json;serializer:json" json:"meta,omitempty" description:"扩展元数据"`
}

func (s *EventSpec) SetNamespace(ns string) *EventSpec {
	s.Namespace = NormalizeNamespace(ns)
	return s
}

// NormalizeNamespace 空 Namespace 统一落为 default，便于按空间过滤操作记录。
func NormalizeNamespace(ns string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return "default"
	}
	return ns
}

func (s *EventSpec) SetLevel(l diff.DiffLevel) *EventSpec {
	s.Level = l
	return s
}

func (s *EventSpec) SetOperator(operator string) *EventSpec {
	operator = strings.TrimSpace(operator)
	if operator == "" {
		return s
	}
	s.Source = operator
	return s.SetLabel(LabelOperator, operator).SetMeta(LabelOperator, operator)
}

// SetActorLabels 写入调用主体与凭证摘要（不落明文）。
func (s *EventSpec) SetActorLabels(actorKind, credentialKind, credentialID string) *EventSpec {
	if actorKind != "" {
		s.SetLabel(LabelActorKind, actorKind)
	}
	if credentialKind != "" {
		s.SetLabel(LabelCredentialKind, credentialKind)
	}
	if credentialID != "" {
		s.SetLabel(LabelCredentialID, credentialID)
		s.SetLabel(LabelTokenID, credentialID)
	}
	return s
}

func (s *EventSpec) SetType(t string) *EventSpec {
	s.Type = t
	return s
}

func (s *EventSpec) SetMessage(msg string) *EventSpec {
	s.Message = msg
	return s
}

func (s *EventSpec) SetDetail(detail string) *EventSpec {
	s.Detail = detail
	return s
}

func (s *EventSpec) SetReason(reason string) *EventSpec {
	s.Reason = reason
	return s
}

func (s *EventSpec) SetResourceKind(kind string) *EventSpec {
	s.ResourceKind = kind
	return s
}

func (s *EventSpec) SetResourceName(name string) *EventSpec {
	s.ResourceName = name
	return s
}

// SyncIndexedLabels 把详情页会拿来筛选的 label 复制到同名列。label 仍保留，供展示和其余低频键。
func (s *EventSpec) SyncIndexedLabels() {
	if s == nil {
		return
	}
	s.ApplicationID = indexedLabelValue(s.Label, LabelApplicationID)
	s.ServiceID = indexedLabelValue(s.Label, LabelServiceID)
	s.SecretID = indexedLabelValue(s.Label, LabelSecretID)
	s.TokenID = indexedLabelValue(s.Label, LabelTokenID)
	s.JobID = indexedLabelValue(s.Label, LabelJobID)
	s.AgentID = indexedLabelValue(s.Label, LabelAgentID)
	s.NamespaceID = indexedLabelValue(s.Label, LabelNamespaceID)
	s.EnvironmentID = indexedLabelValue(s.Label, LabelEnvironmentID)
	s.FacilityID = indexedLabelValue(s.Label, LabelFacilityID)
	s.CronScheduleID = indexedLabelValue(s.Label, LabelCronScheduleID)
	s.TriggerPolicyID = indexedLabelValue(s.Label, LabelTriggerPolicyID)
	s.DeployUnitID = indexedLabelValue(s.Label, LabelDeployUnitID)
	// 以下 9 个键原先只存在 label JSON 里，被当作过滤条件时只能全表扫描 + 逐行 JSON 提取。
	// 真实事故：actor_kind=service_account 的查询在 78 万行表上要 9 秒（命中仅 2 行）。
	s.Operator = indexedLabelValue(s.Label, LabelOperator)
	s.ActorKind = indexedLabelValue(s.Label, LabelActorKind)
	s.CredentialKind = indexedLabelValue(s.Label, LabelCredentialKind)
	s.Via = indexedLabelValue(s.Label, LabelVia)
	s.BlueprintID = indexedLabelValue(s.Label, LabelBlueprintID)
	s.PipelineTaskID = indexedLabelValue(s.Label, LabelPipelineTaskID)
	s.TaskID = indexedLabelValue(s.Label, LabelTaskID)
	s.TemplateID = indexedLabelValue(s.Label, LabelTemplateID)
	s.ResourceID = indexedLabelValue(s.Label, LabelResourceID)
}

func indexedLabelValue(labels map[string]string, key string) string {
	if len(labels) == 0 {
		return ""
	}
	v := strings.TrimSpace(labels[key])
	if len(v) > indexedLabelIDLen {
		v = v[:indexedLabelIDLen]
	}
	return v
}

// ClipIndexedID 查询侧与列宽对齐，避免超长 Id 对不上回填值。
func ClipIndexedID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > indexedLabelIDLen {
		value = value[:indexedLabelIDLen]
	}
	return value
}

func (s *EventSpec) SetLabel(key, value string) *EventSpec {
	if s.Label == nil {
		s.Label = map[string]string{}
	}
	if key != "" && value != "" {
		s.Label[key] = value
	}
	return s
}

func (s *EventSpec) SetMeta(key, value string) *EventSpec {
	if s.Meta == nil {
		s.Meta = map[string]string{}
	}
	if key != "" && value != "" {
		s.Meta[key] = value
	}
	return s
}

func (s *EventSpec) SetDiffDetail(fieldName, before, after string) *EventSpec {
	s.IsDiff = true
	s.DiffFieldName = fieldName
	s.Before = before
	s.After = after
	return s
}

func (s *EventSpec) SetStoragePriority(p StoragePriority) *EventSpec {
	s.StoragePriority = p
	return s
}
