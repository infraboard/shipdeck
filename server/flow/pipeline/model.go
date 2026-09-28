package pipeline

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/types"
)

func PipelineTaskIds(p *types.Set[*PipelineTask]) (ids []string) {
	for i := range p.Items {
		item := p.Items[i]
		ids = append(ids, item.Id)
	}
	return
}

func NewPipelineTaskSet() *types.Set[*PipelineTask] {
	return types.New[*PipelineTask]()
}

func ArtifactIds(p *types.Set[*PipelineTask]) (ids []string) {
	for i := range p.Items {
		item := p.Items[i]
		if item.RefArtifactId != "" {
			ids = append(ids, item.RefArtifactId)
		}
	}
	return
}

func RuningPipelineTaskIds(p *types.Set[*PipelineTask]) (ids []string) {
	for i := range p.Items {
		item := p.Items[i]
		if item.Status == STATUS_RUNNING {
			ids = append(ids, item.Id)
		}
	}
	return
}

func GetPipelintTaskByArtifactId(p *types.Set[*PipelineTask], artifactId string) (tasks []*PipelineTask) {
	for i := range p.Items {
		item := p.Items[i]
		item.InitEmbeddedFields()
		if item.RefArtifactId == artifactId {
			tasks = append(tasks, item)
		}
	}
	return
}

func NewPipelineTask(req *RunPipelineRequest) *PipelineTask {
	return &PipelineTask{
		Id:                 uuid.NewString(),
		RunPipelineRequest: req,
		PipelineTaskStatus: NewPipelineTaskStatus(),
	}
}

type PipelineTask struct {
	Id                 string            `gorm:"column:id" json:"id" yaml:"id,omitempty" description:"流水线运行 Id"`
	CreateBy           string            `gorm:"column:create_by" json:"create_by" yaml:"create_by,omitempty" description:"创建人"`
	RunBy              string            `gorm:"column:run_by" json:"run_by" yaml:"run_by,omitempty" description:"本次运行发起人"`
	RefArtifactId      string            `gorm:"column:ref_artifact_id" json:"ref_artifact_id" yaml:"ref_artifact_id,omitempty" description:"关联制品 Id"`
	RefPackageId       string            `gorm:"column:ref_package_id" json:"ref_package_id" yaml:"ref_package_id,omitempty" description:"关联包 Id"`
	RefBlueprintId     string            `gorm:"column:ref_blueprint_id;index" json:"ref_blueprint_id" yaml:"ref_blueprint_id,omitempty" description:"所属蓝图 Id"`
	LarkNotifyGroupId  string            `gorm:"column:lark_notify_group_id" json:"lark_notify_group_id" yaml:"lark_notify_group_id,omitempty" description:"历史飞书通知字段；可作 webhook 回退"`
	NotifyWebhookURL   string            `gorm:"column:notify_webhook_url;type:text" json:"notify_webhook_url,omitempty" yaml:"notify_webhook_url,omitempty" description:"超时/驻留告警 webhook 地址"`
	RunRolesSnapshot   []string          `gorm:"column:run_roles;type:json;serializer:json" json:"run_roles,omitempty" yaml:"run_roles,omitempty" description:"运行发起时 run_roles 快照"`
	AuditRolesSnapshot []string          `gorm:"column:audit_roles;type:json;serializer:json" json:"audit_roles,omitempty" yaml:"audit_roles,omitempty" description:"运行发起时 audit_roles 快照"`
	TemplateName       string            `gorm:"-" json:"template_name,omitempty" yaml:"template_name,omitempty" description:"模板名称（查询填充，不落库）"`
	BlueprintName      string            `gorm:"-" json:"blueprint_name,omitempty" yaml:"blueprint_name,omitempty" description:"蓝图名称（查询填充，不落库）"`
	Duration           *PipelineDuration `gorm:"-" json:"duration,omitempty" yaml:"duration,omitempty" description:"墙钟耗时（计算字段，不落库）"`
	*RunPipelineRequest
	*PipelineTaskStatus
}

func (p *PipelineTask) TableName() string {
	return "devops_pipeline_records"
}

// InitEmbeddedFields 初始化所有嵌入的指针字段,避免 nil 指针异常
// 该方法应该在从数据库查询后立即调用
func (p *PipelineTask) InitEmbeddedFields() *PipelineTask {
	if p.RunPipelineRequest == nil {
		p.RunPipelineRequest = &RunPipelineRequest{}
	}
	if strings.TrimSpace(p.Namespace) == "" {
		p.Namespace = namespace.DEFAULT_NS_NAME
	}
	// NOT NULL jsonb：nil map 序列化后可能无法写入 params 列（与 ReportTaskResult 中补全一致）
	if p.Params == nil {
		p.Params = PipelineRunParams{}
	}
	if p.Labels == nil {
		p.Labels = make(map[string]string)
	}
	if p.Strict == nil {
		f := false
		p.Strict = &f
	}
	if p.PipelineTaskStatus == nil {
		p.PipelineTaskStatus = &PipelineTaskStatus{}
	}
	// NOT NULL jsonb：nil 切片会被序列化成非法 JSON，落库报 22P02
	if p.PipelineTaskStatus.CurrentRunningTaskIds == nil {
		p.PipelineTaskStatus.CurrentRunningTaskIds = []string{}
	}
	// NOT NULL jsonb：nil 切片会被序列化成非法 JSON，落库报 22P02
	if p.PipelineTaskStatus.CurrentAuditTaskIds == nil {
		p.PipelineTaskStatus.CurrentAuditTaskIds = []string{}
	}
	if p.RunRolesSnapshot == nil {
		p.RunRolesSnapshot = []string{}
	}
	if p.AuditRolesSnapshot == nil {
		p.AuditRolesSnapshot = []string{}
	}
	if p.PipelineTaskStatus.Output == nil {
		p.PipelineTaskStatus.Output = make(map[string]string)
	}
	if strings.TrimSpace(string(p.TriggerSource)) == "" {
		p.TriggerSource = TRIGGER_SOURCE_MANUAL
	} else {
		p.TriggerSource = NormalizeTriggerSource(p.TriggerSource)
	}
	p.WorkspaceAffinity = NormalizeWorkspaceAffinity(p.WorkspaceAffinity)
	p.WorkspaceGC = NormalizeWorkspaceGC(p.WorkspaceGC)
	p.WorkspaceBackend = NormalizeWorkspaceBackend(p.WorkspaceBackend)
	p.OverlapPolicy = NormalizeOverlapPolicy(p.OverlapPolicy)
	p.CoalescePolicy = NormalizeCoalescePolicy(p.CoalescePolicy)
	p.AdmissionState = NormalizeAdmissionState(p.AdmissionState)
	if strings.TrimSpace(string(p.LockScope)) != "" {
		p.LockScope = NormalizeLockScope(p.LockScope)
	}
	p.backfillTriggerRefId()
	if p.Tasks == nil {
		p.Tasks = []*task.Task{}
	}
	if p.TasksSnapshot == nil {
		p.TasksSnapshot = []*task.Task{}
	}
	if p.CoalesceDims == nil {
		p.CoalesceDims = []string{}
	}
	// 初始化 Tasks 数组中每个 Task 对象的嵌入字段
	for i := range p.Tasks {
		if p.Tasks[i] != nil {
			p.Tasks[i].InitEmbeddedFields()
		}
	}
	return p
}

// HydratePipelineTasksFromChildRows 用子任务表查询结果填充 PipelineTask.Tasks（与 devops_pipeline_records.tasks 解耦）。
// rows 须为同一 pipeline_task_id，且建议已按 create_at 升序（与 QueryTask 默认一致），以保持与 GenTaskID 下标一致。
func HydratePipelineTasksFromChildRows(p *PipelineTask, rows []*task.Task) {
	if p == nil {
		return
	}
	p.InitEmbeddedFields()
	if len(rows) == 0 {
		p.Tasks = []*task.Task{}
		return
	}
	p.Tasks = make([]*task.Task, len(rows))
	copy(p.Tasks, rows)
	for _, t := range p.Tasks {
		if t != nil {
			t.InitEmbeddedFields()
		}
	}
}

// backfillTriggerRefId 从 labels / ref 字段补全 trigger_ref_id（兼容历史数据）。
func (p *PipelineTask) backfillTriggerRefId() {
	if p == nil || p.RunPipelineRequest == nil {
		return
	}
	if strings.TrimSpace(p.TriggerRefId) != "" {
		return
	}
	labels := p.Labels
	switch p.TriggerSource {
	case TRIGGER_SOURCE_CRON:
		if labels != nil {
			p.TriggerRefId = strings.TrimSpace(labels["cron_schedule_id"])
		}
	case TRIGGER_SOURCE_DEPLOY:
		if labels != nil {
			p.TriggerRefId = strings.TrimSpace(labels["service_deploy_id"])
		}
	case TRIGGER_SOURCE_WEBHOOK, TRIGGER_SOURCE_MANUAL:
		if labels != nil {
			if id := strings.TrimSpace(labels["trigger_record_id"]); id != "" {
				p.TriggerRefId = id
			}
		}
	case TRIGGER_SOURCE_BLUEPRINT:
		p.TriggerRefId = strings.TrimSpace(p.RefBlueprintId)
	}
}

func (p *PipelineTask) String() string {
	return pretty.ToJSON(p)
}

func (p *PipelineTask) GetCurrentTask() *task.Task {
	if len(p.CurrentRunningTaskIds) == 0 {
		return nil
	}
	currentID := p.CurrentRunningTaskIds[0]
	for i := range p.Tasks {
		t := p.Tasks[i]
		if t != nil && t.Id == currentID {
			return t
		}
	}
	return nil
}

func (p *PipelineTask) GetCurrentTasks() []*task.Task {
	if len(p.CurrentRunningTaskIds) == 0 {
		return []*task.Task{}
	}
	idSet := map[string]struct{}{}
	for _, id := range p.CurrentRunningTaskIds {
		if id != "" {
			idSet[id] = struct{}{}
		}
	}
	out := []*task.Task{}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		if _, ok := idSet[t.Id]; ok {
			out = append(out, t)
		}
	}
	return out
}

// InjectOutputParams 将流水线运行入参注入任务 InputParams，并解析 ${...} 变量引用。
// 语法：${taskName.paramName}（读上游 Output/InputParams）、${paramName}（运行入参/内置变量）。
func (p *PipelineTask) InjectOutputParams(currentTask *task.Task) {
	if currentTask == nil {
		return
	}
	p.InitEmbeddedFields()
	currentTask.InitEmbeddedFields()
	if currentTask.InputParams == nil {
		currentTask.InputParams = map[string]string{}
	}

	// 优先用模板还原，避免重跑时 ${...} 已被上次解析吃掉
	currentTask.InitEmbeddedFields()
	base := currentTask.InputParams
	if len(currentTask.InputParamsTemplate) > 0 {
		base = currentTask.InputParamsTemplate
	} else if paramsContainVarRef(currentTask.InputParams) {
		tmpl := make(map[string]string, len(currentTask.InputParams))
		for k, v := range currentTask.InputParams {
			tmpl[k] = v
		}
		currentTask.InputParamsTemplate = tmpl
		base = tmpl
	}

	pm := make(map[string]string, len(base)+len(p.Params))
	for k, v := range base {
		pm[k] = v
	}
	injectedCount := 0
	for _, param := range p.Params {
		if param == nil {
			continue
		}
		key := strings.TrimSpace(param.Name)
		if key == "" {
			continue
		}
		if _, exists := pm[key]; !exists {
			pm[key] = param.Value
			injectedCount++
		}
	}

	resolved := make(map[string]string, len(pm))
	for key, value := range pm {
		resolved[key] = p.resolveVariableValueForTask(value, currentTask)
	}
	currentTask.InputParams = resolved

	log.L().Debug().
		Str("pipeline_task_id", p.Id).
		Str("current_task_id", currentTask.Id).
		Str("current_task_name", currentTask.Name).
		Int("injected_params_count", injectedCount).
		Msg("完成参数注入与变量解析")
}

// resolveVariableValue 解析参数值中所有 ${...} 变量引用（含字符串内嵌，如 prefix/${name}/suffix）。
func (p *PipelineTask) resolveVariableValue(value string) string {
	return p.resolveValue(value)
}

func (p *PipelineTask) resolveVariableValueForTask(value string, selfTask *task.Task) string {
	return p.resolveValueForTask(value, selfTask)
}

// SeedOutputFromRunParams 将流水线运行参数快照写入 Output 字段（便于详情页展示与落库）。
// 变量解析中的 ${param} 仅读 Params，不读 Output。
func (p *PipelineTask) SeedOutputFromRunParams() {
	p.InitEmbeddedFields()
	for _, param := range p.Params {
		if param == nil {
			continue
		}
		name := strings.TrimSpace(param.Name)
		if name == "" {
			continue
		}
		if _, exists := p.Output[name]; exists {
			continue
		}
		p.Output[name] = param.Value
	}
}

func (p *PipelineTask) globalParamValue(name string, selfTask *task.Task) (string, bool) {
	if v, ok := p.builtinParamValue(name, selfTask); ok {
		return v, true
	}
	if value, ok := p.runParamValue(name); ok {
		return value, true
	}
	return "", true
}

func (p *PipelineTask) runParamValue(name string) (string, bool) {
	p.InitEmbeddedFields()
	for _, param := range p.Params {
		if param == nil {
			continue
		}
		n := strings.TrimSpace(param.Name)
		if n == "" {
			continue
		}
		if n == name || strings.EqualFold(n, name) {
			return param.Value, true
		}
	}
	return "", false
}

// getTaskByName 按 DAG 节点名（NodeName，回退 Name）查找任务。
func (p *PipelineTask) getTaskByName(name string) *task.Task {
	for _, t := range p.Tasks {
		if t != nil && t.DAGNodeName() == name {
			return t
		}
	}
	return nil
}

func paramsContainVarRef(m map[string]string) bool {
	for _, v := range m {
		if strings.Contains(v, "${") {
			return true
		}
	}
	return false
}

// getMapKeys 获取 map 的所有 key（用于调试日志）
func getMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func (p *PipelineTask) TaskCount() int {
	return len(p.Tasks)
}

func (p *PipelineTask) MarkedRunning() {
	p.Status = STATUS_RUNNING
	// 从 failed/canceled/success 等终态再次进入运行（如断点重跑）时清空，避免列表/详情仍展示上次结束时间与失败信息。
	p.EndAt = nil
	p.Message = ""
}

func (p *PipelineTask) IsComplete() bool {
	return p.Status == STATUS_FAILED || p.Status == STATUS_SUCCESS || p.Status == STATUS_CANCELED
}

// GenTaskID 为子任务补齐 Id / PipelineTaskId / Namespace / RunBy。
func (p *PipelineTask) GenTaskID() {
	p.InitEmbeddedFields()
	ns := strings.TrimSpace(p.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
		p.Namespace = ns
	}
	for i := range p.Tasks {
		t := p.Tasks[i]
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		if strings.TrimSpace(t.Id) == "" {
			t.Id = fmt.Sprintf("%s-%d", p.Id, i)
		}
		t.PipelineTaskId = p.Id
		t.Namespace = ns
		if strings.TrimSpace(t.RunBy) == "" {
			t.RunBy = p.RunBy
		}
		if strings.TrimSpace(t.NodeName) == "" {
			// 未物化 Job 时，用原 Name 作为 DAG 节点名
			t.NodeName = t.Name
		}
	}
}

// TaskIgnoreError 读取任务 IgnoreError 指针，nil 视为 false。
func TaskIgnoreError(t *task.Task) bool {
	return t != nil && t.IgnoreError != nil && *t.IgnoreError
}

func (p *PipelineTask) GetTaskById(taskId string) *task.Task {
	for i := range p.Tasks {
		t := p.Tasks[i]
		if t.Id == taskId {
			return t
		}
	}
	return nil
}

func (p *PipelineTask) GetTaskIndex(taskId string) int {
	for i := range p.Tasks {
		t := p.Tasks[i]
		if t.Id == taskId {
			return i
		}
	}
	return -1
}

func (p *PipelineTask) MarkedFailed(format string, a ...any) *PipelineTask {
	p.Status = STATUS_FAILED
	now := time.Now()
	p.EndAt = &now
	p.Message = fmt.Sprintf(format, a...)
	p.CurrentRunningTaskIds = []string{}
	p.CurrentAuditTaskIds = []string{}
	return p
}

func (p *PipelineTask) MarkedCanceled(format string, a ...any) {
	p.Status = STATUS_CANCELED
	now := time.Now()
	p.EndAt = &now
	p.Message = fmt.Sprintf(format, a...)
	p.CurrentRunningTaskIds = []string{}
	p.CurrentAuditTaskIds = []string{}
}

func (p *PipelineTask) MarkedSuccess() {
	p.Status = STATUS_SUCCESS
	now := time.Now()
	p.EndAt = &now
	p.CurrentRunningTaskIds = []string{}
	p.CurrentAuditTaskIds = []string{}
}

func NewRunPipelineRequest() *RunPipelineRequest {
	return &RunPipelineRequest{
		Params:            PipelineRunParams{},
		Labels:            make(map[string]string),
		TriggerSource:     TRIGGER_SOURCE_MANUAL,
		WorkspaceAffinity: WORKSPACE_AFFINITY_NONE,
		WorkspaceGC:       WORKSPACE_GC_ON_SUCCESS,
		WorkspaceBackend:  WORKSPACE_BACKEND_LOCAL,
	}
}

type RunPipelineRequest struct {
	// Namespace 所属空间（唯一隔离字段，替代原 Team）。
	Namespace string `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" yaml:"namespace,omitempty" description:"所属空间 code"`
	// RefBlueprintId 所属蓝图；RunPipeline 时拷贝到 PipelineTask.ref_blueprint_id。
	RefBlueprintId string `gorm:"-" json:"ref_blueprint_id,omitempty" yaml:"ref_blueprint_id,omitempty" description:"所属蓝图 Id（可选）"`
	// BlueprintPlanKey 与 labels.blueprint_plan_key 同步；不落库。
	BlueprintPlanKey string `gorm:"-" json:"-" yaml:"-" diff:"计划,key"`
	// Description 本次运行描述。
	Description string `gorm:"column:description;type:text" json:"description,omitempty" yaml:"description,omitempty" diff:"描述" description:"本次运行描述"`
	// TemplateId 非空且未传 Tasks 时由 template 模块展开。
	TemplateId string `gorm:"column:template_id;type:varchar(100)" json:"template_id,omitempty" yaml:"template_id,omitempty" diff:"模板" description:"流水线模板 Id；与 tasks 二选一优先"`
	// Strict 是否启用严格依赖校验；nil 视为 false。
	Strict *bool `gorm:"column:strict;type:bool;not null;default:false" json:"strict,omitempty" yaml:"strict,omitempty" diff:"-" description:"是否启用严格依赖校验"`
	// IsPublic 兼容字段；新运行固定 false。
	IsPublic *bool `gorm:"column:is_public;type:boolean;default:false" json:"is_public,omitempty" yaml:"is_public,omitempty" diff:"-" description:"兼容字段；新运行固定 false"`
	// Labels 流水线运行级标签。
	Labels map[string]string `gorm:"column:labels;type:json;serializer:json" json:"labels,omitempty" yaml:"labels,omitempty" diff:"-" description:"运行级标签"`
	// Params 运行参数；DAG when 使用 ToAnyMap()。
	Params PipelineRunParams `gorm:"column:params;type:json;serializer:json" json:"params,omitempty" yaml:"params,omitempty" diff:"-" description:"运行参数（供 when/脚本读取）"`
	// Tasks 内联任务定义（DAG 节点）。不落 records 表，以 devops_tasks 为权威。
	Tasks []*task.Task `gorm:"-" json:"tasks,omitempty" yaml:"tasks,omitempty" diff:"-" description:"内联 DAG 节点；无 template_id 时必填"`
	// TimeoutSecond 整单超时秒数；0=不限制。看门狗超时后标 failed 并取消未完成步骤。
	TimeoutSecond int64 `gorm:"column:timeout_second;type:bigint;not null;default:0" json:"timeout_second,omitempty" yaml:"timeout_second,omitempty" diff:"整单超时" description:"整单超时秒数；0=不限制"`
	// ConcurrencyGroup 并发组；空则按 template_id 串行。
	ConcurrencyGroup string `gorm:"column:concurrency_group;type:varchar(100);index" json:"concurrency_group,omitempty" yaml:"concurrency_group,omitempty" diff:"并发组" description:"并发组；空则按本模板串行"`
	// LockScope 准入锁作用域（运行快照）。
	LockScope LOCK_SCOPE `gorm:"column:lock_scope;type:varchar(32);not null;default:''" json:"lock_scope,omitempty" yaml:"lock_scope,omitempty" diff:"锁作用域" description:"准入锁作用域"`
	// AdmissionAppKey 解析出的应用键快照（template_app）；空表示未解析到。
	AdmissionAppKey string `gorm:"column:admission_app_key;type:varchar(128)" json:"admission_app_key,omitempty" yaml:"admission_app_key,omitempty" description:"准入应用键快照"`
	// OverlapPolicy 撞锁策略快照。
	OverlapPolicy OVERLAP_POLICY `gorm:"column:overlap_policy;type:varchar(32);not null;default:'forbid'" json:"overlap_policy,omitempty" yaml:"overlap_policy,omitempty" diff:"重叠策略" description:"撞锁策略"`
	// CoalescePolicy 合并策略快照。
	CoalescePolicy COALESCE_POLICY `gorm:"column:coalesce_policy;type:varchar(32);not null;default:'none'" json:"coalesce_policy,omitempty" yaml:"coalesce_policy,omitempty" diff:"合并策略" description:"等待合并策略"`
	// CoalesceDims 合并指纹维度（运行快照）。
	CoalesceDims []string `gorm:"column:coalesce_dims;type:json;serializer:json" json:"coalesce_dims,omitempty" yaml:"coalesce_dims,omitempty" description:"合并指纹维度"`
	// MaxAdmissionWaiting 同锁等待上限快照；0=全局。
	MaxAdmissionWaiting int `gorm:"column:max_admission_waiting;type:int;not null;default:0" json:"max_admission_waiting,omitempty" yaml:"max_admission_waiting,omitempty" description:"同锁等待上限"`
	// AdmissionWaitSec 等待秒数快照；0=全局。
	AdmissionWaitSec int `gorm:"column:admission_wait_sec;type:int;not null;default:0" json:"admission_wait_sec,omitempty" yaml:"admission_wait_sec,omitempty" description:"准入等待秒数"`
	// ReplaceAfterGate 持锁方待审核/门禁时是否仍允许 replace；nil/true=允许，false=降级 queue。
	ReplaceAfterGate *bool `gorm:"column:replace_after_gate;type:boolean;default:true" json:"replace_after_gate,omitempty" yaml:"replace_after_gate,omitempty" description:"门禁后是否仍允许 replace"`
	// AdmissionState none|waiting|materializing|acquired。
	AdmissionState ADMISSION_STATE `gorm:"column:admission_state;type:varchar(32);not null;default:'none';index" json:"admission_state,omitempty" yaml:"admission_state,omitempty" description:"准入状态"`
	// AdmissionKey 规范化互斥键。
	AdmissionKey string `gorm:"column:admission_key;type:varchar(64);index" json:"admission_key,omitempty" yaml:"admission_key,omitempty" description:"准入锁键"`
	// AdmissionEnqueuedAt 进入 waiting 的时间。
	AdmissionEnqueuedAt *time.Time `gorm:"column:admission_enqueued_at" json:"admission_enqueued_at,omitempty" yaml:"admission_enqueued_at,omitempty" description:"准入入队时间"`
	// AdmissionDeadline 等待截止。
	AdmissionDeadline *time.Time `gorm:"column:admission_deadline;index" json:"admission_deadline,omitempty" yaml:"admission_deadline,omitempty" description:"准入等待截止"`
	// AdmissionWaitsOn 当前持锁运行 id。
	AdmissionWaitsOn string `gorm:"column:admission_waits_on;type:varchar(100)" json:"admission_waits_on,omitempty" yaml:"admission_waits_on,omitempty" description:"等待的持锁运行 Id"`
	// AdmissionFingerprint 合并指纹（A2）。
	AdmissionFingerprint string `gorm:"column:admission_fingerprint;type:varchar(128);index" json:"admission_fingerprint,omitempty" yaml:"admission_fingerprint,omitempty" description:"准入合并指纹"`
	// AdmissionQueuePosition 同 key 等待排位（1-based；仅 waiting 时 Describe 填充，不落库）。
	AdmissionQueuePosition int `gorm:"-" json:"admission_queue_position,omitempty" yaml:"-" description:"准入等待排位"`
	// TasksSnapshot 准入等待期间暂存 DAG（获锁后再写 devops_tasks）。
	TasksSnapshot []*task.Task `gorm:"column:tasks_snapshot;type:json;serializer:json" json:"-" yaml:"-" description:"准入等待任务快照"`
	// StoragePriority 存储等级；子 Task 创建时继承。
	StoragePriority int16 `gorm:"column:storage_priority;type:int2;default:1;index:idx_pipeline_storage_start,priority:1" json:"storage_priority,omitempty" yaml:"storage_priority,omitempty" diff:"存储等级" description:"存储等级；子任务继承"`
	// TriggerSource 触发来源（落库 devops_pipeline_records.trigger_source）。
	TriggerSource TRIGGER_SOURCE `gorm:"column:trigger_source;type:varchar(32);not null;default:'manual'" json:"trigger_source,omitempty" yaml:"trigger_source,omitempty" diff:"触发来源" description:"触发来源，如 manual|cron|webhook"`
	// TriggerRefId 触发来源关联 ID（如 cron_schedule_id、service_deploy_id）。
	TriggerRefId string `gorm:"column:trigger_ref_id;type:varchar(100);index" json:"trigger_ref_id,omitempty" yaml:"trigger_ref_id,omitempty" diff:"触发关联" description:"触发来源关联 Id"`
	// WorkspaceAffinity 运行级共享目录亲和默认策略：none|pipeline。
	WorkspaceAffinity WORKSPACE_AFFINITY `gorm:"column:workspace_affinity;type:varchar(32);not null;default:'none'" json:"workspace_affinity,omitempty" yaml:"workspace_affinity,omitempty" diff:"共享目录亲和" description:"运行级共享目录亲和：none|pipeline"`
	// WorkspaceGC SharedDir 回收策略：on_success|on_terminal|retain（Phase 2 执行）。
	WorkspaceGC WORKSPACE_GC `gorm:"column:workspace_gc;type:varchar(32);not null;default:'on_success'" json:"workspace_gc,omitempty" yaml:"workspace_gc,omitempty" diff:"共享目录回收" description:"SharedDir 回收策略"`
	// WorkspaceBackend SharedDir 后端：local|object_storage（Phase 3）。
	WorkspaceBackend WORKSPACE_BACKEND `gorm:"column:workspace_backend;type:varchar(32);not null;default:'local'" json:"workspace_backend,omitempty" yaml:"workspace_backend,omitempty" diff:"共享目录后端" description:"SharedDir 后端 local|object_storage"`
	// WorkspaceObjectURI 对象存储前缀（http(s)://...）；完整对象为 {uri}/{pipeline_id}.tar.gz。
	WorkspaceObjectURI string `gorm:"column:workspace_object_uri;type:varchar(512);default:''" json:"workspace_object_uri,omitempty" yaml:"workspace_object_uri,omitempty" diff:"对象存储 URI" description:"对象存储 URI 前缀（http/https）"`
	// RunBy 发起人（API 从 Token 注入，落库至 PipelineTask.run_by）。
	RunBy string `gorm:"-" json:"run_by,omitempty" yaml:"run_by,omitempty" description:"发起人（通常由服务端注入）"`
}

func (r *RunPipelineRequest) HasNodes() bool {
	if r == nil {
		return false
	}
	if strings.TrimSpace(r.TemplateId) != "" {
		return true
	}
	if r.Tasks == nil {
		return false
	}
	return len(r.Tasks) > 0
}

// StrictValue 返回是否启用严格模式；nil 视为 false（与历史「未传 strict」一致）。
func (r *RunPipelineRequest) StrictValue() bool {
	if r == nil || r.Strict == nil {
		return false
	}
	return *r.Strict
}

// IsPublicValue 是否公开；nil 视为 false。
func (r *RunPipelineRequest) IsPublicValue() bool {
	if r == nil || r.IsPublic == nil {
		return false
	}
	return *r.IsPublic
}

func NewPipelineTaskStatus() *PipelineTaskStatus {
	return &PipelineTaskStatus{
		Status:                STATUS_PENDDING,
		StartAt:               time.Now(),
		Output:                make(map[string]string),
		CurrentRunningTaskIds: []string{}, // 若为 nil，GORM json serializer 对 NOT NULL jsonb 会写成 ""，PostgreSQL 报 22P02
		CurrentAuditTaskIds:   []string{}, // 若为 nil，GORM json serializer 对 NOT NULL jsonb 会写成 ""，PostgreSQL 报 22P02
	}
}

type PipelineTaskStatus struct {
	Status                STATUS     `gorm:"column:status" json:"status" yaml:"status,omitempty" description:"运行状态"`
	CurrentRunningTaskIds []string   `gorm:"column:current_task_ids;type:json;serializer:json" json:"current_running_task_ids" yaml:"current_running_task_ids,omitempty" description:"当前执行中的子任务 Id 列表"`
	CurrentAuditTaskIds   []string   `gorm:"column:current_audit_task_ids;type:json;serializer:json" json:"current_audit_task_ids" yaml:"current_audit_task_ids,omitempty" description:"当前待审核子任务 Id 列表"`
	Message               string     `gorm:"column:message" json:"message" yaml:"message,omitempty" description:"失败/提示信息"`
	StartAt               time.Time  `gorm:"column:start_at;index:idx_pipeline_storage_start,priority:2" json:"start_at" yaml:"start_at,omitempty" description:"开始时间"`
	EndAt                 *time.Time `gorm:"column:end_at" json:"end_at" yaml:"end_at,omitempty" description:"结束时间"`
	UpdateAt              *time.Time `gorm:"column:update_at" json:"update_at" yaml:"update_at,omitempty" description:"最近更新时间"`
	// EscalationAt 整单超时前告警时刻；非空表示已告警过（幂等）。
	EscalationAt *time.Time        `gorm:"column:escalation_at" json:"escalation_at,omitempty" yaml:"escalation_at,omitempty" description:"整单超时前告警时刻"`
	Output       map[string]string `gorm:"column:output;type:json;serializer:json" json:"output,omitempty" yaml:"output,omitempty" description:"运行入参快照（展示用）"`
	// WorkspaceAnchorAgentId sticky workspace 锚点 Agent；首个 sticky 步调度成功后 CAS 写入。
	WorkspaceAnchorAgentId string `gorm:"column:workspace_anchor_agent_id;type:varchar(255);index" json:"workspace_anchor_agent_id,omitempty" yaml:"workspace_anchor_agent_id,omitempty" description:"Workspace 亲和锚点 Agent Id"`
}
