package template

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/tools/pretty"
)

// CatalogWildcard 存库用哨兵值：表示不限定技术栈。
const CatalogWildcard = "*"

// Template 描述模板元数据 + 业务定义。
type Template struct {
	ID       string     `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"资源 Id"`
	Creator  string     `gorm:"column:creator;type:varchar(100)" json:"creator" yaml:"creator" description:"创建人"`
	CreateAt *time.Time `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty" yaml:"create_at,omitempty" description:"创建时间"`
	UpdateAt *time.Time `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty" yaml:"update_at,omitempty" description:"更新时间"`
	TemplateSpec
}

func (Template) TableName() string {
	return "devops_pipeline_templates"
}

func (t *Template) String() string {
	return pretty.ToJSON(t)
}

// TemplateSpec 模板业务定义（DSL）。
type TemplateSpec struct {
	Namespace string `gorm:"column:namespace;type:varchar(100);index" json:"namespace" yaml:"namespace" description:"所属空间 code"`
	// Enabled 是否启用；nil 创建时视为 true。
	Enabled *bool `gorm:"column:enabled;type:boolean;default:true" json:"enabled,omitempty" yaml:"enabled,omitempty" description:"Enabled 是否启用；nil 创建时视为 true"`
	// IsPublic 是否公开；nil 创建时视为 false。
	IsPublic *bool `gorm:"column:is_public;type:boolean;default:false" json:"is_public,omitempty" yaml:"is_public,omitempty" description:"IsPublic 是否公开；nil 创建时视为 false"`
	// RunRoles 可选可执行角色白名单（简单角色名列表，按 Namespace 鉴权）。
	RunRoles []string `gorm:"column:run_roles;type:json;serializer:json" json:"run_roles,omitempty" yaml:"run_roles,omitempty" description:"RunRoles 可选可执行角色白名单（简单角色名列表，按 Namespace 鉴权）"`
	// AuditRoles 可选人审角色白名单；空则人审回退 RunRoles（GitLab Maintainer vs Developer 式分离）。
	AuditRoles []string `gorm:"column:audit_roles;type:json;serializer:json" json:"audit_roles,omitempty" yaml:"audit_roles,omitempty" description:"AuditRoles 可选人审角色白名单；空则人审回退 RunRoles（GitLab Maintainer vs Developer 式分离）"`
	// NotifyWebhookURL 驻留告警 / escalation 推送地址（飞书自定义机器人 webhook 等）；空则回退平台 env。
	NotifyWebhookURL string `gorm:"column:notify_webhook_url;type:text" json:"notify_webhook_url,omitempty" yaml:"notify_webhook_url,omitempty" description:"NotifyWebhookURL 驻留告警 / escalation 推送地址（飞书自定义机器人 webhook 等）；空则回退平台 env"`
	// TimeoutSecond 整单超时秒数；0=不限制。展开到 PipelineTask，由看门狗收口。
	TimeoutSecond int64 `gorm:"column:timeout_second;type:bigint;not null;default:0" json:"timeout_second,omitempty" yaml:"timeout_second,omitempty" description:"TimeoutSecond 整单超时秒数；0=不限制"`
	// WorkspaceAffinity 运行级共享目录亲和默认：none|pipeline。
	WorkspaceAffinity pipeline.WORKSPACE_AFFINITY `gorm:"column:workspace_affinity;type:varchar(32);not null;default:'none'" json:"workspace_affinity,omitempty" yaml:"workspace_affinity,omitempty" description:"运行级共享目录亲和 none|pipeline"`
	// WorkspaceGC SharedDir 回收策略（展开到运行；Phase 2 执行）。
	WorkspaceGC pipeline.WORKSPACE_GC `gorm:"column:workspace_gc;type:varchar(32);not null;default:'on_success'" json:"workspace_gc,omitempty" yaml:"workspace_gc,omitempty" description:"SharedDir 回收策略"`
	// WorkspaceBackend SharedDir 后端 local|object_storage。
	WorkspaceBackend pipeline.WORKSPACE_BACKEND `gorm:"column:workspace_backend;type:varchar(32);not null;default:'local'" json:"workspace_backend,omitempty" yaml:"workspace_backend,omitempty" description:"SharedDir 后端"`
	// WorkspaceObjectURI 对象存储 http(s) 前缀。
	WorkspaceObjectURI string `gorm:"column:workspace_object_uri;type:varchar(512);default:''" json:"workspace_object_uri,omitempty" yaml:"workspace_object_uri,omitempty" description:"对象存储 URI 前缀"`
	// ConcurrencyGroup 并发组；空则按本模板串行，非空则同空间同组只允许一条未终态运行。
	ConcurrencyGroup string `gorm:"column:concurrency_group;type:varchar(100);index" json:"concurrency_group,omitempty" yaml:"concurrency_group,omitempty" description:"ConcurrencyGroup 并发组；空则按本模板串行"`
	// LockScope 准入锁作用域 template|group|template_app；空则按 concurrency_group 推导。
	LockScope pipeline.LOCK_SCOPE `gorm:"column:lock_scope;type:varchar(32);not null;default:''" json:"lock_scope,omitempty" yaml:"lock_scope,omitempty" description:"LockScope 准入锁作用域"`
	// OverlapPolicy 撞锁策略 forbid|queue|allow|replace；默认 forbid。
	OverlapPolicy pipeline.OVERLAP_POLICY `gorm:"column:overlap_policy;type:varchar(32);not null;default:'forbid'" json:"overlap_policy,omitempty" yaml:"overlap_policy,omitempty" description:"OverlapPolicy 撞锁策略"`
	// CoalescePolicy 准入等待合并策略（A2）；默认 none。
	CoalescePolicy pipeline.COALESCE_POLICY `gorm:"column:coalesce_policy;type:varchar(32);not null;default:'none'" json:"coalesce_policy,omitempty" yaml:"coalesce_policy,omitempty" description:"CoalescePolicy 等待合并策略"`
	// CoalesceDims 合并指纹维度。
	CoalesceDims []string `gorm:"column:coalesce_dims;type:json;serializer:json" json:"coalesce_dims,omitempty" yaml:"coalesce_dims,omitempty" description:"CoalesceDims 合并指纹维度"`
	// MaxAdmissionWaiting 同锁等待上限；0=全局默认。
	MaxAdmissionWaiting int `gorm:"column:max_admission_waiting;type:int;not null;default:0" json:"max_admission_waiting,omitempty" yaml:"max_admission_waiting,omitempty" description:"MaxAdmissionWaiting 同锁等待上限；0=默认"`
	// AdmissionWaitSec 准入等待秒数；0=全局默认。
	AdmissionWaitSec int `gorm:"column:admission_wait_sec;type:int;not null;default:0" json:"admission_wait_sec,omitempty" yaml:"admission_wait_sec,omitempty" description:"AdmissionWaitSec 准入等待秒数；0=默认"`
	// ReplaceAfterGate 持锁方待审核时是否仍允许 replace；nil/true=允许，false=降级为 queue。
	ReplaceAfterGate *bool `gorm:"column:replace_after_gate;type:boolean;default:true" json:"replace_after_gate,omitempty" yaml:"replace_after_gate,omitempty" description:"ReplaceAfterGate 门禁后是否仍允许 replace"`
	Catalog          string            `gorm:"column:catalog;type:varchar(100)" json:"catalog" yaml:"catalog" description:"目录"`
	SubCatalog       []string          `gorm:"column:sub_catalog;type:json;serializer:json" json:"sub_catalog,omitempty" yaml:"sub_catalog,omitempty" description:"子目录"`
	Name             string            `gorm:"column:name;type:varchar(255)" json:"name,omitempty" yaml:"name,omitempty" description:"名称"`
	Description      string            `gorm:"column:description;type:text" json:"description" yaml:"description" description:"描述"`
	Strict           *bool             `gorm:"column:strict;type:boolean;default:false" json:"strict,omitempty" yaml:"strict,omitempty" description:"是否严格模式"`
	Tasks            []*task.Task      `gorm:"column:tasks;type:json;serializer:json" json:"tasks" yaml:"tasks" description:"任务定义"`
	Labels           map[string]string `gorm:"column:labels;type:json;serializer:json" json:"labels" yaml:"labels" description:"标签"`
	Extras           map[string]string `gorm:"column:extras;type:json;serializer:json" json:"extras" yaml:"extras" description:"扩展"`
	// BlueprintScenarios 模板声明支持的蓝图场景（如 multi_app）；空表示不支持蓝图创建 dry-run。
	BlueprintScenarios []string `gorm:"column:blueprint_scenarios;type:json;serializer:json" json:"blueprint_scenarios,omitempty" yaml:"blueprint_scenarios,omitempty" description:"BlueprintScenarios 模板声明支持的蓝图场景（如 multi_app）；空表示不支持蓝图创建 dry-run"`
	// BlueprintScenarioJobs 保留落库；历史字段，MVP 不强制业务语义。
	BlueprintScenarioJobs []string        `gorm:"column:blueprint_scenario_jobs;type:json;serializer:json" json:"blueprint_scenario_jobs,omitempty" yaml:"blueprint_scenario_jobs,omitempty" description:"BlueprintScenarioJobs 保留落库；历史字段，MVP 不强制业务语义"`
	BlueprintPriority     int             `gorm:"column:blueprint_priority;type:int;not null;default:0" json:"blueprint_priority,omitempty" yaml:"blueprint_priority,omitempty" description:"蓝图匹配优先级"`
	SupportedEvents       []*OnEvent      `gorm:"column:supported_events;type:json;serializer:json" json:"supported_events,omitempty" yaml:"supported_events,omitempty" description:"支持的事件声明"`
	Params                []*job.RunParam `gorm:"column:params;type:json;serializer:json" json:"params,omitempty" yaml:"params,omitempty" description:"参数声明"`
	// ForkMeta 平台模板 Fork 快照；无则默认不可用平台 CI Runner（§5.5）。
	ForkMeta *ForkMeta `gorm:"column:fork_meta;type:json;serializer:json" json:"fork_meta,omitempty" yaml:"fork_meta,omitempty" description:"ForkMeta 平台模板 Fork 快照"`
}

// OnEvent 模板声明支持的事件三元组。
type OnEvent struct {
	EventProvider trigger.EVENT_PROVIDER `json:"event_provider" yaml:"event_provider" description:"事件提供方"`
	EventType     trigger.EVENT_TYPE     `json:"event_type,omitempty" yaml:"event_type,omitempty" description:"event type"`
	SubEvent      trigger.SUB_EVENT_TYPE `json:"sub_event,omitempty" yaml:"sub_event,omitempty" description:"sub event"`
}

// DefaultPipelineRunParams 从模板 params 提取默认值（RunParam.Value）。
func DefaultPipelineRunParams(decls []*job.RunParam) map[string]any {
	out := make(map[string]any)
	for _, p := range decls {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		name := strings.TrimSpace(p.Name)
		out[name] = p.Value
	}
	return out
}

// MergePipelineRunParams 合并顺序：模板默认值 < 事件抽取 < 策略/调用方 overlay。
func MergePipelineRunParams(decls []*job.RunParam, overlays ...map[string]any) map[string]any {
	out := DefaultPipelineRunParams(decls)
	for _, overlay := range overlays {
		for k, v := range overlay {
			out[k] = v
		}
	}
	return out
}

// ValidateResolvedPipelineRunParams 校验合并后的 Params 是否满足 Required。
func ValidateResolvedPipelineRunParams(decls []*job.RunParam, resolved map[string]any) error {
	if len(decls) == 0 || resolved == nil {
		return nil
	}
	for _, p := range decls {
		if p == nil || !p.Required {
			continue
		}
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		v, ok := resolved[name]
		if !ok || v == nil {
			return fmt.Errorf("required pipeline param %q is missing", name)
		}
		if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
			return fmt.Errorf("required pipeline param %q is empty", name)
		}
	}
	return nil
}

func (d *TemplateSpec) InitDefaults() {
	if d == nil {
		return
	}
	if strings.TrimSpace(d.Namespace) == "" {
		d.Namespace = namespace.DEFAULT_NS_NAME
	}
	if d.Labels == nil {
		d.Labels = map[string]string{}
	}
	if d.Extras == nil {
		d.Extras = map[string]string{}
	}
	if d.SupportedEvents == nil {
		d.SupportedEvents = []*OnEvent{}
	}
	if d.Params == nil {
		d.Params = []*job.RunParam{}
	}
	if d.Tasks == nil {
		d.Tasks = []*task.Task{}
	}
	if d.BlueprintScenarios == nil {
		d.BlueprintScenarios = []string{}
	}
	if d.BlueprintScenarioJobs == nil {
		d.BlueprintScenarioJobs = []string{}
	}
	if d.SubCatalog == nil {
		d.SubCatalog = []string{}
	}
	if d.RunRoles == nil {
		d.RunRoles = []string{}
	}
	if d.AuditRoles == nil {
		d.AuditRoles = []string{}
	}
	if d.CoalesceDims == nil {
		d.CoalesceDims = []string{}
	}
	d.OverlapPolicy = pipeline.NormalizeOverlapPolicy(d.OverlapPolicy)
	d.CoalescePolicy = pipeline.NormalizeCoalescePolicy(d.CoalescePolicy)
	if strings.TrimSpace(string(d.LockScope)) != "" {
		d.LockScope = pipeline.NormalizeLockScope(d.LockScope)
	}
}

func (d *TemplateSpec) Validate() error {
	if d == nil {
		return fmt.Errorf("TemplateSpec is nil")
	}
	d.InitDefaults()

	d.Catalog = strings.TrimSpace(d.Catalog)
	if d.Catalog == CatalogWildcard {
		d.SubCatalog = []string{}
	} else {
		seen := make(map[string]struct{}, len(d.SubCatalog))
		out := make([]string, 0, len(d.SubCatalog))
		for _, s := range d.SubCatalog {
			t := strings.TrimSpace(s)
			if t == "" {
				continue
			}
			if _, ok := seen[t]; ok {
				continue
			}
			seen[t] = struct{}{}
			out = append(out, t)
		}
		d.SubCatalog = out
	}

	if len(d.Tasks) == 0 {
		return fmt.Errorf("TemplateSpec.tasks is empty")
	}

	seen := make(map[string]struct{}, len(d.Tasks))
	for _, t := range d.Tasks {
		if t == nil {
			return fmt.Errorf("task is nil")
		}
		t.InitEmbeddedFields()
		node := t.DAGNodeName()
		if node == "" {
			return fmt.Errorf("task node_name/name is empty")
		}
		if strings.TrimSpace(t.NodeName) == "" {
			t.NodeName = node
		}
		if _, ok := seen[node]; ok {
			return fmt.Errorf("duplicate task node_name: %s", node)
		}
		seen[node] = struct{}{}
		if strings.TrimSpace(t.RefJobName) == "" {
			return fmt.Errorf("task %q ref_job_name is required", node)
		}
		if strings.TrimSpace(t.AgentLable["env_name"]) == "" {
			return fmt.Errorf("task %q agent_lable.env_name is required", node)
		}
	}

	for _, t := range d.Tasks {
		node := t.DAGNodeName()
		for _, dep := range t.DependsTasks {
			if _, ok := seen[dep]; !ok {
				return fmt.Errorf("task %q depends on %q which does not exist", node, dep)
			}
		}
	}
	if _, err := pipeline.BuildDAGFromTasks(d.Tasks, d.StrictValue()); err != nil {
		return fmt.Errorf("invalid task dag: %w", err)
	}

	d.NotifyWebhookURL = strings.TrimSpace(d.NotifyWebhookURL)
	if d.NotifyWebhookURL != "" {
		if !strings.HasPrefix(d.NotifyWebhookURL, "https://") && !strings.HasPrefix(d.NotifyWebhookURL, "http://") {
			return fmt.Errorf("notify_webhook_url must be http(s) URL")
		}
	}

	seenParam := make(map[string]struct{}, len(d.Params))
	for _, p := range d.Params {
		if p == nil {
			return fmt.Errorf("TemplateSpec.params contains nil")
		}
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return fmt.Errorf("TemplateSpec.params entry has empty name")
		}
		if _, dup := seenParam[name]; dup {
			return fmt.Errorf("duplicate TemplateSpec.params name: %s", name)
		}
		seenParam[name] = struct{}{}
	}

	for i, ev := range d.SupportedEvents {
		if ev == nil {
			return fmt.Errorf("TemplateSpec.supported_events[%d] is nil", i)
		}
		if strings.TrimSpace(string(ev.EventProvider)) == "" {
			return fmt.Errorf("TemplateSpec.supported_events[%d].event_provider is empty", i)
		}
		if err := ev.EventProvider.Validate(); err != nil {
			return fmt.Errorf("TemplateSpec.supported_events[%d]: %w", i, err)
		}
	}
	return nil
}

// ApplyTemplateSpecBoolDefaultsForCreate 创建时补齐 nil。
func ApplyTemplateSpecBoolDefaultsForCreate(spec *TemplateSpec) {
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
	if spec.Strict == nil {
		f := false
		spec.Strict = &f
	}
}

// MergeTemplateSpecBoolsFromStored 全量更新时未传 bool 从已存记录继承。
func MergeTemplateSpecBoolsFromStored(spec *TemplateSpec, stored *TemplateSpec) {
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
	if spec.Strict == nil {
		if stored != nil && stored.Strict != nil {
			v := *stored.Strict
			spec.Strict = &v
		} else {
			f := false
			spec.Strict = &f
		}
	}
}

func (s *TemplateSpec) IsPublicValue() bool {
	return s != nil && s.IsPublic != nil && *s.IsPublic
}

func (s *TemplateSpec) EnabledValue() bool {
	if s == nil {
		return false
	}
	if s.Enabled == nil {
		return true
	}
	return *s.Enabled
}

func (s *TemplateSpec) StrictValue() bool {
	return s != nil && s.Strict != nil && *s.Strict
}

func (s *TemplateSpec) NormalizedRunRoles() []string {
	if s == nil {
		return nil
	}
	return normalizeTemplateRoleNames(s.RunRoles)
}

func (s *TemplateSpec) NormalizedAuditRoles() []string {
	if s == nil {
		return nil
	}
	return normalizeTemplateRoleNames(s.AuditRoles)
}

func normalizeTemplateRoleNames(roles []string) []string {
	if len(roles) == 0 {
		return nil
	}
	out := make([]string, 0, len(roles))
	seen := map[string]struct{}{}
	for _, r := range roles {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	return out
}
