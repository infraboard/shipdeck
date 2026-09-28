package trigger

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/tools/pretty"
)

// Policy 触发策略。
type Policy struct {
	ID            string         `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"资源 Id"`
	Creator       string         `gorm:"column:creator;type:varchar(100)" json:"creator" yaml:"creator" description:"创建人"`
	Namespace     string         `gorm:"column:namespace;type:varchar(100);index" json:"namespace" yaml:"namespace" description:"所属空间 code"`
	EventProvider EVENT_PROVIDER `gorm:"column:event_provider;type:varchar(100)" json:"event_provider" yaml:"event_provider" description:"事件提供方"`
	CreateAt      *time.Time     `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty" yaml:"create_at,omitempty" description:"创建时间"`
	UpdateAt      *time.Time     `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty" yaml:"update_at,omitempty" description:"更新时间"`
	PolicySpec
	PipelineTemplateRef *PolicyPipelineTemplateRef `json:"pipeline_template,omitempty" gorm:"-" description:"流水线模板快照"`
	Services            []*PolicyServiceRef        `json:"services,omitempty" gorm:"-" description:"绑定服务摘要（with_services）"`
}

func (e *Policy) String() string { return pretty.ToJSON(e) }

func (e *Policy) TableName() string { return "devops_pipeline_trigger_policies" }

func (e *Policy) InitDefaults() {
	if e == nil {
		return
	}
	if strings.TrimSpace(e.Namespace) == "" {
		e.Namespace = namespace.DEFAULT_NS_NAME
	}
	if e.CustomLabels == nil {
		e.CustomLabels = map[string]string{}
	}
	if e.CustomParams == nil {
		e.CustomParams = []*job.RunParam{}
	}
	if e.ServiceIds == nil {
		e.ServiceIds = []string{}
	}
	if e.BranchPatterns == nil {
		e.BranchPatterns = []string{}
	}
	if e.TagPatterns == nil {
		e.TagPatterns = []string{}
	}
	if e.PathPatterns == nil {
		e.PathPatterns = []string{}
	}
	if e.PathIgnorePatterns == nil {
		e.PathIgnorePatterns = []string{}
	}
	if e.SubEventTypes == nil {
		e.SubEventTypes = []SUB_EVENT_TYPE{}
	}
}

// PolicyPipelineTemplateRef 关联模板简要信息。
type PolicyPipelineTemplateRef struct {
	ID          string `json:"id" description:"资源 Id"`
	Name        string `json:"name,omitempty" description:"名称"`
	Description string `json:"description,omitempty" description:"描述"`
}

// PolicyServiceRef 绑定服务摘要（列表/详情装配，不落库）。
type PolicyServiceRef struct {
	ID            string `json:"id" description:"服务 Id"`
	Name          string `json:"name,omitempty" description:"服务名称"`
	DisplayName   string `json:"display_name,omitempty" description:"展示名称"`
	Path          string `json:"path,omitempty" description:"仓库内路径"`
	Status        string `json:"status,omitempty" description:"状态"`
	ApplicationID string `json:"application_id,omitempty" description:"所属应用 Id"`
	Language      string `json:"language,omitempty" description:"语言"`
	TechStack     string `json:"tech_stack,omitempty" description:"技术栈"`
}

type PolicySpec struct {
	Enabled            *bool             `gorm:"column:enabled;type:boolean;default:true" json:"enabled,omitempty" yaml:"enabled,omitempty" description:"是否启用"`
	IsPublic           *bool             `gorm:"column:is_public;type:boolean;default:false" json:"is_public,omitempty" yaml:"is_public,omitempty" description:"是否公开"`
	Name               string            `json:"name,omitempty" gorm:"column:name;type:varchar(200);not null;default:''" yaml:"name,omitempty" description:"名称"`
	Description        string            `json:"description,omitempty" gorm:"column:description;type:text" yaml:"description,omitempty" description:"描述"`
	// Priority 匹配优先级，数值越大越优先；同优先级按创建时间升序。
	Priority           int               `json:"priority,omitempty" gorm:"column:priority;type:int;not null;default:0" yaml:"priority,omitempty" description:"匹配优先级，越大越优先"`
	PolicyMatch        `yaml:",inline" json:",inline"`
	PipelineTemplateID string            `json:"pipeline_template_id,omitempty" gorm:"column:pipeline_template_id;type:varchar(100)" yaml:"pipeline_template_id,omitempty" description:"流水线模板 Id"`
	CustomParams       []*job.RunParam   `gorm:"column:custom_params;type:json;serializer:json" json:"custom_params,omitempty" yaml:"custom_params,omitempty" description:"自定义运行参数"`
	CustomLabels       map[string]string `gorm:"column:custom_labels;type:json;serializer:json" json:"custom_labels,omitempty" yaml:"custom_labels,omitempty" description:"自定义标签"`
}

func (p *Policy) EnabledValue() bool {
	if p == nil {
		return false
	}
	if p.Enabled == nil {
		return true
	}
	return *p.Enabled
}

func (p *Policy) IsPublicValue() bool {
	return p != nil && p.IsPublic != nil && *p.IsPublic
}

func ApplyPolicySpecBoolDefaultsForCreate(spec *PolicySpec) {
	if spec == nil {
		return
	}
	if spec.Enabled == nil {
		t := true
		spec.Enabled = &t
	}
	if spec.IsPublic == nil {
		f := false
		spec.IsPublic = &f
	}
}

func MergePolicySpecBoolsFromStored(spec *PolicySpec, stored *PolicySpec) {
	if spec == nil {
		return
	}
	if spec.Enabled == nil {
		if stored != nil && stored.Enabled != nil {
			v := *stored.Enabled
			spec.Enabled = &v
		} else {
			t := true
			spec.Enabled = &t
		}
	}
	if spec.IsPublic == nil {
		if stored != nil && stored.IsPublic != nil {
			v := *stored.IsPublic
			spec.IsPublic = &v
		} else {
			f := false
			spec.IsPublic = &f
		}
	}
}

// PolicyMatch 策略匹配维度。
type PolicyMatch struct {
	// ServiceIds 绑定的应用内服务（必填）；构建策略核心绑定对象。
	ServiceIds     []string `json:"service_ids,omitempty" gorm:"column:service_ids;type:json;serializer:json" yaml:"service_ids,omitempty" description:"服务 Id 列表（必填）"`
	BranchPatterns []string `json:"branch_patterns,omitempty" gorm:"column:branch_patterns;type:json;serializer:json" yaml:"branch_patterns,omitempty" description:"分支匹配模式"`
	TagPatterns    []string `json:"tag_patterns,omitempty" gorm:"column:tag_patterns;type:json;serializer:json" yaml:"tag_patterns,omitempty" description:"标签匹配模式"`
	// PathPatterns 变更路径 include（glob）；仅当事件带 changed_paths 时生效。
	// 通常可空：由 Webhook 按 AppService.Path 解析命中服务。
	PathPatterns []string `json:"path_patterns,omitempty" gorm:"column:path_patterns;type:json;serializer:json" yaml:"path_patterns,omitempty" description:"变更路径 include glob"`
	// PathIgnorePatterns 变更路径 exclude；全部命中 ignore 则不匹配。
	PathIgnorePatterns []string        `json:"path_ignore_patterns,omitempty" gorm:"column:path_ignore_patterns;type:json;serializer:json" yaml:"path_ignore_patterns,omitempty" description:"变更路径 exclude glob"`
	EventType          EVENT_TYPE      `json:"event_type" gorm:"column:event_type;type:varchar(100);not null;default:''" yaml:"event_type" description:"事件类型"`
	SubEventTypes      []SUB_EVENT_TYPE `json:"sub_event_types,omitempty" gorm:"column:sub_event_types;type:json;serializer:json" yaml:"sub_event_types,omitempty" description:"子事件类型列表"`
}

func NormalizedPolicyServiceIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		s := strings.TrimSpace(id)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// TriggerRecord 一次触发对应一条记录。
type TriggerRecord struct {
	ID          string `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"触发记录 Id"`
	Name        string `json:"name,omitempty" gorm:"column:name;type:varchar(255);not null;default:''" yaml:"name,omitempty" description:"记录名称"`
	Description string `json:"description,omitempty" gorm:"column:description;type:text" yaml:"description,omitempty" description:"描述"`
	Namespace   string `gorm:"column:namespace;type:varchar(100);index" json:"namespace" yaml:"namespace" description:"所属空间 code"`

	TriggerType TRIGGER_TYPE `json:"trigger_type" gorm:"column:trigger_type;type:varchar(100)" yaml:"trigger_type" description:"触发类型"`
	TriggerAt   time.Time    `gorm:"column:trigger_at;autoCreateTime" json:"trigger_at" yaml:"trigger_at,omitempty" description:"触发时间"`
	TriggerUser string       `json:"trigger_user,omitempty" gorm:"column:trigger_user;type:varchar(100)" yaml:"trigger_user,omitempty" description:"触发人"`

	EventProvider EVENT_PROVIDER `json:"event_provider" gorm:"column:event_provider;type:varchar(100)" yaml:"event_provider" description:"事件提供方"`
	EventType     EVENT_TYPE     `json:"event_type,omitempty" gorm:"column:event_type;type:varchar(100)" yaml:"event_type,omitempty" description:"事件类型"`
	SubEvent      SUB_EVENT_TYPE `json:"sub_event,omitempty" gorm:"column:sub_event;type:varchar(100)" yaml:"sub_event,omitempty" description:"子事件类型"`
	EventData     any            `json:"event_data" gorm:"column:event_data;type:json;serializer:json" yaml:"event_data" description:"原始事件载荷"`

	MatchSnapshot `yaml:",inline" json:",inline"`

	Status  TRIGGER_RECORD_STATUS `json:"status" gorm:"column:status;type:varchar(50);not null;default:'received'" yaml:"status" description:"记录状态"`
	Message string                `json:"message,omitempty" gorm:"column:message;type:text" yaml:"message,omitempty" description:"状态说明/错误信息"`

	ProviderEventID string `json:"provider_event_id,omitempty" gorm:"column:provider_event_id;type:varchar(255)" yaml:"provider_event_id,omitempty" description:"提供方事件 Id"`
	IdempotencyKey  string `json:"idempotency_key,omitempty" gorm:"column:idempotency_key;type:varchar(255);uniqueIndex" yaml:"idempotency_key,omitempty" description:"幂等键"`

	MatchPolicyId      string `json:"match_policy_id,omitempty" gorm:"column:match_policy_id;type:varchar(100)" yaml:"match_policy_id,omitempty" description:"匹配策略 Id"`
	IsPublic           *bool  `json:"is_public,omitempty" gorm:"column:is_public;type:bool;not null;default:false" yaml:"is_public,omitempty" description:"是否公开策略"`
	PipelineTemplateID string `json:"pipeline_template_id,omitempty" gorm:"column:pipeline_template_id;type:varchar(100)" yaml:"pipeline_template_id,omitempty" description:"流水线模板 Id"`
	PipelineTaskId     string `json:"pipeline_task_id,omitempty" gorm:"column:pipeline_task_id;type:varchar(100)" yaml:"pipeline_task_id,omitempty" description:"创建的流水线运行 Id"`

	ExtractedParams map[string]any `json:"extracted_params,omitempty" gorm:"column:extracted_params;type:json;serializer:json" yaml:"extracted_params,omitempty" description:"从事件提取的参数"`

	MatchPolicyRef      *Policy                       `json:"match_policy,omitempty" gorm:"-" description:"匹配策略详情（查询填充）"`
	PipelineTemplateRef *TriggerRecordTemplateRef     `json:"pipeline_template,omitempty" gorm:"-" description:"模板摘要（查询填充）"`
	PipelineTaskRef     *TriggerRecordPipelineTaskRef `json:"pipeline_task,omitempty" gorm:"-" description:"流水线运行摘要（查询填充）"`
}

func (r *TriggerRecord) IsPublicValue() bool {
	return r != nil && r.IsPublic != nil && *r.IsPublic
}

func ApplyTriggerRecordIsPublicFromPolicy(rec *TriggerRecord, pol *Policy) {
	if rec == nil || pol == nil {
		return
	}
	if pol.IsPublicValue() {
		v := true
		rec.IsPublic = &v
	} else {
		f := false
		rec.IsPublic = &f
	}
}

type MatchSnapshot struct {
	AppId       string `json:"app_id,omitempty" gorm:"column:app_id;type:varchar(64);not null;default:'';index" yaml:"app_id,omitempty" description:"匹配到的应用 Id"`
	AppName     string `json:"app_name,omitempty" gorm:"column:app_name;type:varchar(200);not null;default:''" yaml:"app_name,omitempty" description:"应用名称"`
	ServiceId   string `json:"service_id,omitempty" gorm:"column:service_id;type:varchar(64);not null;default:'';index" yaml:"service_id,omitempty" description:"匹配到的服务 Id"`
	ServiceName string `json:"service_name,omitempty" gorm:"column:service_name;type:varchar(128);not null;default:''" yaml:"service_name,omitempty" description:"服务名称"`
	ServicePath string `json:"service_path,omitempty" gorm:"column:service_path;type:varchar(512);not null;default:''" yaml:"service_path,omitempty" description:"服务仓库内路径"`
	RepoPath    string `json:"repo_path,omitempty" gorm:"column:repo_path;type:varchar(255);not null;default:''" yaml:"repo_path,omitempty" description:"仓库路径"`
	GitBranch   string `json:"git_branch,omitempty" gorm:"column:git_branch;type:varchar(255);not null;default:''" yaml:"git_branch,omitempty" description:"Git 分支"`
	GitTag      string `json:"git_tag,omitempty" gorm:"column:git_tag;type:varchar(255);not null;default:''" yaml:"git_tag,omitempty" description:"Git Tag"`
	GitCommit   string `json:"git_commit,omitempty" gorm:"column:git_commit;type:varchar(64);not null;default:''" yaml:"git_commit,omitempty" description:"Git commit SHA"`
}

type TriggerRecordTemplateRef struct {
	ID          string `json:"id" description:"资源 Id"`
	Name        string `json:"name,omitempty" description:"名称"`
	Description string `json:"description,omitempty" description:"描述"`
}

type TriggerRecordPipelineTaskRef struct {
	ID          string `json:"id" description:"资源 Id"`
	Description string `json:"description,omitempty" description:"描述"`
	Status      string `json:"status,omitempty" description:"状态"`
}

func (e *TriggerRecord) String() string { return pretty.ToJSON(e) }

func (e *TriggerRecord) TableName() string { return "devops_pipeline_trigger_records" }

func (e *TriggerRecord) InitDefaults() {
	if e == nil {
		return
	}
	if strings.TrimSpace(e.Namespace) == "" {
		e.Namespace = namespace.DEFAULT_NS_NAME
	}
	if e.ExtractedParams == nil {
		e.ExtractedParams = map[string]any{}
	}
	// EventData 为 nil 时 GORM json serializer 在 Save 会 NPE；Create/Update 前统一落空对象。
	if e.EventData == nil {
		e.EventData = map[string]any{}
	}
	if e.IsPublic == nil {
		f := false
		e.IsPublic = &f
	}
}
