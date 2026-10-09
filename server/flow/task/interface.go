package task

import (
	"context"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	APP_NAME = "task"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// 运行任务
	RunTask(ctx context.Context, in *Task) (*Task, error)
	// 重新运行任务（根据已有任务ID重新执行）
	ReRunTask(ctx context.Context, in *ReRunTaskRequest) (*Task, error)

	// 保存任务
	SaveTask(ctx context.Context, in *Task) error
	// 更新任务状态
	UpdateTaskStatus(ctx context.Context, in *UpdateTaskStatusRequest) error

	// 检查并处理调度超时的任务
	CheckScheduleTimeout(ctx context.Context, timeoutSeconds int) error
	// ReclaimOrphanRunningTasks 回收「日志已结束但仍运行中」的卡死任务（结果回写丢失时释放 Agent 并发）。
	// 带 orphanReclaimGrace 宽限 ✓（否则会误杀"日志刚结束、结果帧还在路上"的活任务 ✗）；
	// **唯一调用方是看门狗** ✓（不得放回 RunTask 热点路径 ✗，见 impl 注释）。
	ReclaimOrphanRunningTasks(ctx context.Context) (int, error)
	// CheckExecutionTimeout 执行超时兜底：占槽且已确认的任务超过该任务 timeout_second 仍无终态 ⇒ 回收释放槽位
	// （基准 start_at ⇒ scheduled_at ⇒ update_at，与 Task.IsScheduleTimeout 同源；覆盖"结果回写丢失"造成的永久占槽）
	CheckExecutionTimeout(ctx context.Context) (int, error)
	// ReconcileOfflineAgentTasks Agent 离线后仍运行中的任务标失败
	ReconcileOfflineAgentTasks(ctx context.Context, graceSeconds int) (int, error)
	// WakeDeferredTasks 扫描等待中且 wake_at 到期的有状态步骤并重新调度
	WakeDeferredTasks(ctx context.Context, batch int) (int, error)
	// FailParkedTimeouts 等待中/待审核超时失败（maxWaitSec/auditTimeoutSec 为平台默认秒数）
	FailParkedTimeouts(ctx context.Context, maxWaitSec, auditTimeoutSec, batch int) (int, error)
	// EscalateParkedApproachingTimeouts 超时前告警（ratio 为 elapsed/limit 阈值，建议 0.8）
	EscalateParkedApproachingTimeouts(ctx context.Context, maxWaitSec, auditTimeoutSec, batch int, ratio float64) (int, error)
	// DescribeTaskByCallbackToken 按 callback token 查找等待中任务（webhook 唤醒）
	DescribeTaskByCallbackToken(ctx context.Context, token string) (*Task, error)
	// ResumeWaitingTaskID CAS 唤醒等待中步骤并重新调度（schedule/manual/callback）
	ResumeWaitingTaskID(ctx context.Context, taskID, reason string) error
	// 更新任务的调度确认状态（仅更新 scheduled_confirmed 字段）
	UpdateScheduleConfirmed(ctx context.Context, taskId string, confirmed bool) error
	// ConfirmSchedule Agent 确认接收：scheduled_confirmed + 状态切为运行中
	ConfirmSchedule(ctx context.Context, taskId, agentId string) error
	// CheckpointDispatch 在 TASK_RUN 写出前落库 scheduling + scheduled_agent + 足迹，供 Confirm 命中。
	CheckpointDispatch(ctx context.Context, in *Task) error
	// MarkLogUploadDone Agent 日志流结束：写入 log_upload_done_at
	MarkLogUploadDone(ctx context.Context, taskId string) error
	// ClaimScheduling queued/pending → scheduling；失败者不得 TryIncr
	ClaimScheduling(ctx context.Context, taskID string) (bool, error)
	// RevertSchedulingToQueued 占槽失败后把本轮 CAS 滚回排队中
	RevertSchedulingToQueued(ctx context.Context, taskID string) error
	// Reconcile 重连 Dump：命中附着，不含则 AGENT_EXEC_LOST
	Reconcile(ctx context.Context, agentID string, dump []string) error
	// ReclaimDeleted 档案删除后立刻回收名下占槽
	ReclaimDeleted(ctx context.Context, agentID string) error
	// WakeQueued 有界弹出容量等待队并再次 Select（env 允许为空：集群 agent 无环境归属）
	WakeQueued(ctx context.Context, namespace, env string, limit int) (int, error)
	// DrainWaitQueues 逐队列唤醒一轮（槽位被兜底回收后必须有人唤队，否则排队任务只能等 1h 超时）
	DrainWaitQueues(ctx context.Context, maxQueues int) (int, error)
	// ReindexStrandedQueuedTasks 把"行在排队、等待队里却没有"的任务按原排队时刻补回队（幂等）
	ReindexStrandedQueuedTasks(ctx context.Context, batch int) (int, error)
	// FailQueueTimeouts occupancy/no_agent 到期失败；无 wait_reason 的 queued 超时当编排崩溃
	FailQueueTimeouts(ctx context.Context, batch int) (int, error)
	// ResumeExpiredEnvPauses until 到期打开环境并 Wake（不得 SCHEDULE_WAIT_TIMEOUT）
	ResumeExpiredEnvPauses(ctx context.Context, batch int) (int, error)
	// RequestCancel 先落账取消意图，再尽力下发 cancel。pending/queued 立刻 canceled。
	RequestCancel(ctx context.Context, in *CancelTaskRequest) (*Task, error)
	// ReapCancelDeadlines 到期未 Result：graceful 再发 force；已 force 则 CAS canceled。
	ReapCancelDeadlines(ctx context.Context, batch int) (int, error)

	// OccupyingCounts 占槽态 Task 按 scheduled_agent 分组 COUNT，供 RepairOccupancy Lua SET
	OccupyingCounts(ctx context.Context) (map[string]int, error)
	// 查询任务
	QueryTask(ctx context.Context, in *QueryTaskRequest) (*types.Set[*Task], error)
	// 任务执行分析（耗时分布 / 慢 Job）
	QueryTaskAnalytics(ctx context.Context, in *QueryTaskAnalyticsRequest) (*TaskAnalytics, error)
	// 描述任务
	DescribeTask(ctx context.Context, in *DescribeTaskRequest) (*Task, error)
}

type UpdateTaskStatusRequest struct {
	DescribeTaskRequest
	TaskStatus
}

// ReRunTaskRequest 重新运行任务请求
func NewReRunTaskRequest(taskId string) *ReRunTaskRequest {
	return &ReRunTaskRequest{
		TaskId: taskId,
		Clone:  false,
	}
}

type ReRunTaskRequest struct {
	// 原任务ID
	TaskId string `json:"task_id" description:"原任务ID"`
	// 是否克隆为新任务运行
	// false: 重新运行原任务（覆盖原任务状态）
	// true:  克隆为新任务运行（保留原任务记录）
	Clone bool `json:"clone" form:"clone" description:"是否克隆为新任务运行 false: 重新运行原任务（覆盖原任务状态） true: 克隆为新任务运行（保留原任务记录）"`
}

func NewQueryTaskRequest() *QueryTaskRequest {
	return &QueryTaskRequest{
		PageRequest:    *request.NewDefaultPageRequest(),
		PipelineTaskId: []string{},
		WithDetail:     false,
		Label:          make(map[string]string),
	}
}

type QueryTaskRequest struct {
	// 分页请求
	request.PageRequest
	// 所属空间
	Namespace string `json:"namespace" form:"namespace" description:"所属空间"`
	// 流水线任务ID
	PipelineTaskId []string `json:"pipeline_task_id" form:"pipeline_task_id" description:"流水线任务ID"`
	// 是否包含日志和详情
	WithDetail bool `json:"with_detail" form:"with_detail" description:"是否包含日志和详情"`
	// 标签过滤
	Label map[string]string `json:"label" form:"label" description:"标签过滤"`
	// 调度的Agent ID
	ScheduledAgentId string `json:"scheduled_agent_id" form:"scheduled_agent_id" description:"调度的Agent ID"`
	// 任务状态（单值，与 StatusIn 互斥时 StatusIn 优先）
	Status STATUS `json:"status" form:"status" description:"任务状态（单值，与 StatusIn 互斥时 StatusIn 优先）"`
	// 任务状态 IN 查询
	StatusIn []STATUS `json:"status_in" form:"status_in" description:"任务状态 IN 查询"`
	// 关联 Job 名称
	RefJobName string `json:"ref_job_name" form:"ref_job_name" description:"关联 Job 名称"`
	// 排序：create_at（默认）| run_ms | queue_ms | total_ms
	OrderBy string `json:"order_by" form:"order_by" description:"排序 create_at|run_ms|queue_ms|total_ms"`
	// 最小执行耗时（毫秒），用于拉出慢任务
	MinRunMs int64 `json:"min_run_ms" form:"min_run_ms" description:"最小执行耗时毫秒"`
	// 最小排队耗时（毫秒），用于拉出容量问题
	MinQueueMs int64 `json:"min_queue_ms" form:"min_queue_ms" description:"最小排队耗时毫秒"`
	// 容量排队原因 occupancy|no_agent|env_paused
	WaitReason string `json:"wait_reason" form:"wait_reason" description:"容量排队原因 occupancy|no_agent|env_paused"`
	// 时间窗 24h|7d|30d（与 catalog duration_windows 对齐）；与 since 同时出现时 since 优先
	Window string `json:"window" form:"window" description:"时间窗 24h|7d|30d"`
	// 仅统计此时间之后创建的任务（RFC3339 或空）
	Since string `json:"since" form:"since" description:"创建时间下界 RFC3339"`
}

func (r *QueryTaskRequest) AddPipelineTaskId(ids ...string) *QueryTaskRequest {
	r.PipelineTaskId = append(r.PipelineTaskId, ids...)
	return r
}

func (r *QueryTaskRequest) SetLabel(key, value string) *QueryTaskRequest {
	r.Label[key] = value
	return r
}

func (r *QueryTaskRequest) SetScheduledAgentId(agentId string) *QueryTaskRequest {
	r.ScheduledAgentId = agentId
	return r
}

func (r *QueryTaskRequest) SetStatus(status STATUS) *QueryTaskRequest {
	r.Status = status
	return r
}

func (r *QueryTaskRequest) SetStatusIn(statuses ...STATUS) *QueryTaskRequest {
	r.StatusIn = statuses
	return r
}

func NewDescribeTaskRequest(taskId string) *DescribeTaskRequest {
	return &DescribeTaskRequest{
		TaskId: taskId,
	}
}

type DescribeTaskRequest struct {
	TaskId string `json:"task_id" description:"task Id"`
	// 所属空间（可选，用于跨空间隔离校验）
	Namespace string `json:"namespace" description:"所属空间（可选，用于跨空间隔离校验）"`
}

// 存在则更新（同时更新 TaskSpec 和 TaskStatus，因为 Params 在 TaskSpec 中）
// 使用结构体更新避免遗漏字段
type TaskUpdate struct {
	// 任务状态
	*TaskStatus
	// 运行参数, 动态更新合并过来的参数（列名 input_params）
	Params map[string]string `json:"params" gorm:"column:input_params;serializer:json;not null" description:"运行参数, 动态更新合并过来的参数（列名 input_params）"`
	// 运行器配置, 动态更新合并过来的配置
	RunnerSpec map[string]string `json:"runner_spec" gorm:"column:runner_spec;serializer:json;not null" description:"运行器配置, 动态更新合并过来的配置"`
}

func (r *TaskUpdate) TableName() string {
	return "devops_tasks"
}
