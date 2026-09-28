package pipeline

import (
	"context"
	"fmt"
	"runtime"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "pipeline_task"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

func TryService() Service {
	defer func() { _ = recover() }()
	v := ioc.Controller().Get(AppName)
	if v == nil {
		return nil
	}
	s, _ := v.(Service)
	return s
}

type Service interface {
	RunPipeline(context.Context, *RunPipelineRequest) (*PipelineTask, error)
	// ReportTaskResult 编排内合并任务结果并推进 DAG（Agent 等内部路径调用）。
	ReportTaskResult(context.Context, *UpdateTaskRequest) (*task.Task, error)
	RerunTask(context.Context, *RerunTaskRequest) (*task.Task, error)
	RerunFromCheckpoint(context.Context, *RerunFromCheckpointRequest) (*task.Task, error)
	QueryPipelineTask(context.Context, *QueryPipelineTaskRequest) (*types.Set[*PipelineTask], error)
	QueryPipelineAnalytics(context.Context, *QueryPipelineAnalyticsRequest) (*PipelineAnalytics, error)
	DescribePipelineTask(context.Context, *DescribePipelineTask) (*PipelineTask, error)
	SyncPipeline(context.Context, *SyncPipelineRequest) error
	CancelPipeline(context.Context, *CancelPipelineRequest) (*PipelineTask, error)
	// AuditTask 对待审核步骤：approve 放行 / retry 重试 / reject 终止流水线
	AuditTask(context.Context, *AuditTaskRequest) (*PipelineTask, error)
	// ResumeWaitingTask 手动唤醒「等待中」步骤（与 watchdog wake 同路径）
	ResumeWaitingTask(context.Context, *ResumeWaitingTaskRequest) (*task.Task, error)
	// CallbackResumeTask 外部系统凭 callback token 唤醒（Auth 免登录，token 即凭证）
	CallbackResumeTask(context.Context, *CallbackResumeTaskRequest) (*task.Task, error)
	// ReconcileStuckPipelines 看门狗：推进「子任务已终态但流水线仍非终态」的运行。
	ReconcileStuckPipelines(context.Context, int) (int, error)
	// FailTimedOutPipelines 看门狗：整单 TimeoutSecond 到期则 failed 并取消未完成步骤。
	FailTimedOutPipelines(context.Context, int) (int, error)
	// EscalateApproachingTimeouts 看门狗：整单超时前按 ratio 告警一次（webhook + Message）。
	EscalateApproachingTimeouts(ctx context.Context, batch int, ratio float64) (int, error)
	// KickAdmissionWait 持锁释放后尝试晋升准入等待队首。
	KickAdmissionWait(ctx context.Context, admissionKey string)
	// FailAdmissionWaitTimeouts 看门狗：准入等待超时收口。
	FailAdmissionWaitTimeouts(ctx context.Context, batch int) (int, error)
	// FailStuckMaterializing 看门狗：卡住的 materializing 收口。
	FailStuckMaterializing(ctx context.Context, batch int) (int, error)
	// WarnLongAdmissionHolders 看门狗：持锁过久打 Warn。
	WarnLongAdmissionHolders(ctx context.Context, batch int) (int, error)
	// KickOrphanAdmissionWaits 看门狗：无持锁仍有 waiting 时补 Kick。
	KickOrphanAdmissionWaits(ctx context.Context, batch int) (int, error)
	// DescribeAdmissionStats 空间准入观测（waiting/holding + 进程计数）。
	DescribeAdmissionStats(ctx context.Context, namespace string) (*AdmissionStats, error)
	// ListNamespacesNearAdmissionCap 看门狗：waiting 接近空间 cap 的命名空间。
	ListNamespacesNearAdmissionCap(ctx context.Context, limit int) ([]*AdmissionStats, error)
}

func NewSyncPipelineRequest() *SyncPipelineRequest {
	return &SyncPipelineRequest{
		PipelineTaskIds: []string{},
	}
}

type SyncPipelineRequest struct {
	PipelineTaskIds []string `form:"pipeline_task_ids" json:"pipeline_task_ids" description:"待重扫的流水线运行 Id 列表"`
	Namespace       string   `form:"namespace" json:"namespace" description:"所属空间 code"`
}

func (r *SyncPipelineRequest) AddPipelineTaskId(id string) {
	r.PipelineTaskIds = append(r.PipelineTaskIds, id)
}

func NewCancelPipelineRequest(id string) *CancelPipelineRequest {
	return &CancelPipelineRequest{PipelineTaskId: id}
}

type CancelPipelineRequest struct {
	PipelineTaskId string `json:"pipeline_task_id" form:"-" description:"流水线运行 Id"`
	Namespace      string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Reason         string `json:"reason" form:"reason" description:"取消原因（可选）"`
	Force          bool   `json:"force" form:"force" description:"强制取消仍占槽步骤（立刻 SIGKILL）"`
}

// AUDIT_ACTION 人工审核动作。
type AUDIT_ACTION string

const (
	AUDIT_APPROVE AUDIT_ACTION = "approve"
	AUDIT_RETRY   AUDIT_ACTION = "retry"
	AUDIT_REJECT  AUDIT_ACTION = "reject"
)

type AuditTaskRequest struct {
	PipelineTaskId string       `json:"pipeline_task_id" description:"流水线运行 Id"`
	TaskId         string       `json:"task_id" description:"待审核子任务 Id"`
	Action         AUDIT_ACTION `json:"action" description:"approve|retry|reject"`
	Reason         string       `json:"reason,omitempty" description:"审核意见/原因"`
	Namespace      string       `json:"namespace,omitempty" description:"所属空间 code"`
	ApprovedBy     string       `json:"approved_by,omitempty" description:"审核人（可由服务端从 Token 注入）"`
}

type ResumeWaitingTaskRequest struct {
	TaskId    string `json:"task_id" description:"等待中的子任务 Id"`
	Namespace string `json:"namespace,omitempty" description:"所属空间 code"`
}

// CallbackResumeTaskRequest Step Functions 风格：外部 webhook 凭 token 操作等待中步骤。
// action: resume（默认，再跑一轮）| heartbeat（续期）| success（直接成功）| failure（直接失败）。
type CallbackResumeTaskRequest struct {
	Token        string            `json:"token" description:"步骤 callback token"`
	Action       string            `json:"action,omitempty" description:"resume|heartbeat|success|failure"`
	State        map[string]string `json:"state,omitempty" description:"回写到步骤的状态键值"`
	Message      string            `json:"message,omitempty" description:"说明信息"`
	WakeAfterSec int               `json:"wake_after_sec,omitempty" description:"heartbeat：延长下次检查秒数；0 用任务原间隔"`
}

type RerunTaskRequest struct {
	TaskId    string `json:"task_id" description:"要重跑的子任务 Id"`
	Namespace string `json:"namespace,omitempty" description:"所属空间 code"`
	Clone     bool   `json:"clone" description:"true=克隆新节点；false=原任务重置再跑"`
}

func NewRerunTaskRequest(taskId string, clone bool) *RerunTaskRequest {
	return &RerunTaskRequest{TaskId: taskId, Clone: clone}
}

// RerunFromCheckpointRequest 从检查点回退重跑：CheckpointName 须为失败节点的祖先。
type RerunFromCheckpointRequest struct {
	FailedTaskId   string `json:"failed_task_id" description:"失败子任务 Id"`
	CheckpointName string `json:"checkpoint_name" description:"回退到的祖先检查点节点名"`
	Namespace      string `json:"namespace,omitempty" description:"所属空间 code"`
}

func NewRerunFromCheckpointRequest(failedTaskId, checkpointName string) *RerunFromCheckpointRequest {
	return &RerunFromCheckpointRequest{
		FailedTaskId:   failedTaskId,
		CheckpointName: checkpointName,
	}
}

func NewReportTaskRequest(t *task.Task) *UpdateTaskRequest {
	st := t.TaskStatus
	return &UpdateTaskRequest{
		PipelineTaskId: t.PipelineTaskId,
		TaskId:         t.Id,
		TaskStatus:     &st,
	}
}

type UpdateTaskRequest struct {
	PipelineTaskId string `json:"pipeline_task_id" description:"流水线运行 Id"`
	TaskId         string `json:"task_id" description:"task Id"`
	*task.TaskStatus
}

func (r *UpdateTaskRequest) String() string {
	return pretty.ToJSON(r)
}

func NewQueryPipelineTaskRequest() *QueryPipelineTaskRequest {
	return &QueryPipelineTaskRequest{
		PageRequest: request.NewDefaultPageRequest(),
		SkipPage:    false,
		Label:       map[string]string{},
	}
}

type QueryPipelineTaskRequest struct {
	*request.PageRequest
	SkipPage         bool           `form:"skip_page" json:"skip_page"`
	Namespace        string         `form:"namespace" json:"namespace" description:"所属空间 code"`
	IsPublic         *bool          `form:"is_public" json:"is_public" description:"是否公开"`
	Status           []STATUS       `form:"status" json:"status" description:"状态"`
	Keywords         string         `form:"keywords" json:"keywords" description:"关键词"`
	RunBy            string         `form:"run_by" json:"run_by,omitempty"`
	PipelineTaskIds  []string       `form:"pipeline_task_ids" json:"pipeline_task_ids" description:"pipeline task Id 列表"`
	RefBlueprintId   string         `form:"ref_blueprint_id" json:"ref_blueprint_id" description:"ref blueprint Id"`
	TemplateId       string         `form:"template_id" json:"template_id,omitempty"`
	ConcurrencyGroup string         `form:"concurrency_group" json:"concurrency_group,omitempty"`
	TriggerSource    TRIGGER_SOURCE `form:"trigger_source" json:"trigger_source,omitempty"`
	// AdmissionState 准入状态筛选：waiting|acquired|none。
	AdmissionState    ADMISSION_STATE   `form:"admission_state" json:"admission_state,omitempty" description:"准入状态筛选 waiting|acquired|none"`
	Label             map[string]string `form:"label" json:"label,omitempty"`
	WithBlueprintName bool              `form:"with_blueprint_name" json:"with_blueprint_name,omitempty"`
	WithTemplateName  bool              `form:"with_template_name" json:"with_template_name,omitempty"`
	// WithTasks 列表页进度/DAG 预览：批量填充子 Task（默认 false，详情走 Describe）
	WithTasks bool `form:"with_tasks" json:"with_tasks,omitempty" description:"WithTasks 列表页进度/DAG 预览：批量填充子 Task（默认 false，详情走 Describe）"`
	// Parked 有状态驻留筛选：audit=含待审核步骤；waiting=含等待中步骤（非 Pipeline 独立 STATUS）
	Parked string `form:"parked" json:"parked,omitempty" description:"Parked 有状态驻留筛选：audit=含待审核步骤；waiting=含等待中步骤（非 Pipeline 独立 STATUS）"`
	// Anomaly 与 catalog anomaly_kinds 对齐，分析大盘拉回列表用
	Anomaly string `form:"anomaly" json:"anomaly,omitempty" description:"异常类型 failed|timeout|canceled|admission_wait|audit|waiting|escalation|live_slow"`
	// 排序：start_at（默认）| run_ms
	OrderBy string `form:"order_by" json:"order_by" description:"排序 start_at|run_ms"`
	// 最小墙钟耗时（毫秒）
	MinRunMs int64 `form:"min_run_ms" json:"min_run_ms" description:"最小墙钟耗时毫秒"`
	// 时间窗 24h|7d|30d（与 catalog duration_windows 对齐）；与 since 同时出现时 since 优先
	Window string `form:"window" json:"window" description:"时间窗 24h|7d|30d"`
	// 开始时间下界 RFC3339
	Since string `form:"since" json:"since" description:"开始时间下界 RFC3339"`
}

func (r *QueryPipelineTaskRequest) AddStatus(ts ...STATUS) {
	r.Status = append(r.Status, ts...)
}

func NewDescribePipelineTask(pipelineTaskId string) *DescribePipelineTask {
	return &DescribePipelineTask{PipelineTaskId: pipelineTaskId}
}

type DescribePipelineTask struct {
	Namespace         string `json:"namespace,omitempty" form:"namespace"`
	PipelineTaskId    string `json:"pipeline_task_id" form:"-" description:"流水线运行 Id"`
	WithTemplateName  bool   `form:"with_template_name" json:"with_template_name,omitempty"`
	WithBlueprintName bool   `form:"with_blueprint_name" json:"with_blueprint_name,omitempty"`
}

func Recover() {
	if r := recover(); r != nil {
		const size = 64 << 10
		buf := make([]byte, size)
		buf = buf[:runtime.Stack(buf, false)]
		err, ok := r.(error)
		if !ok {
			err = fmt.Errorf("%v", r)
		}
		log.L().Error().Msgf("panic: %s ...\n%s", err, string(buf))
	}
}
