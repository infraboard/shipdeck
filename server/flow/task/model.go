package task

import (
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"gorm.io/gorm"
)

func NewTask(spec *TaskSpec) *Task {
	return &Task{
		TaskSpec:   *spec,
		TaskStatus: *NewTaskStatus(),
	}
}

type Task struct {
	// 任务定义
	TaskSpec
	// 任务状态
	TaskStatus
	// Duration 排队/执行耗时（计算字段，不落库）
	Duration *TaskDuration `json:"duration,omitempty" gorm:"-"`
}

func (t *Task) String() string {
	return pretty.ToJSON(t)
}

// InitEmbeddedFields 初始化所有嵌入的指针字段,避免 nil 指针异常
// 该方法应该在从数据库查询后立即调用
func (e *Task) InitEmbeddedFields() *Task {
	if e.StatusExtras == nil {
		e.StatusExtras = make(map[string]string)
	}
	if e.Output == nil {
		e.Output = make(map[string]string)
	}
	if e.TaskState == nil {
		e.TaskState = make(map[string]string)
	}
	if e.InputParams == nil {
		e.InputParams = map[string]string{}
	}
	if e.InputParamsTemplate == nil {
		e.InputParamsTemplate = map[string]string{}
	}
	if e.InputParamsSealed == nil {
		e.InputParamsSealed = map[string]SealedParam{}
	}
	if e.RunnerSpec == nil {
		e.RunnerSpec = map[string]string{}
	}
	if e.AgentLable == nil {
		e.AgentLable = map[string]string{}
	}
	if e.Extras == nil {
		e.Extras = map[string]string{}
	}
	if e.Label == nil {
		e.Label = map[string]string{}
	}
	if e.DependsTasks == nil {
		e.DependsTasks = []string{}
	}
	return e
}

// DAGNodeName 返回流水线 DAG 节点名。
func (t *TaskSpec) DAGNodeName() string {
	if t == nil {
		return ""
	}
	if n := strings.TrimSpace(t.NodeName); n != "" {
		return n
	}
	return strings.TrimSpace(t.Name)
}

func (t *Task) BeforeCreate(_ *gorm.DB) error {
	t.InitEmbeddedFields()
	return nil
}

// IsScheduleTimeout 判断任务调度是否超时（已下发但尚未被 Agent 确认接收）
func (t *Task) IsScheduleTimeout(seconds int) bool {
	if !t.IsSchedulePending() {
		return false
	}
	checkTime := t.StartAt
	if t.ScheduledAt != nil {
		checkTime = t.ScheduledAt
	}
	if checkTime == nil {
		checkTime = t.UpdateAt
	}
	if checkTime == nil {
		return false
	}
	return time.Since(*checkTime) > time.Duration(seconds)*time.Second
}

// IsSchedulePending 是否处于调度/下发阶段且 Agent 尚未确认。
func (t *Task) IsSchedulePending() bool {
	if t.IsScheduleConfirmed() {
		return false
	}
	switch t.Status {
	case STATUS_SCHEDULING, STATUS_DISPATCHED, STATUS_RUNNING:
		return true
	default:
		return false
	}
}

// Validate 验证任务配置，强制要求必须是 Agent 模式
func (e *TaskSpec) Validate() error {
	if len(e.AgentLable) == 0 {
		return exception.NewBadRequest("任务必须指定Agent标签")
	}
	return nil
}

// Clone 克隆任务，生成新的任务ID和状态，保留原任务的配置
// 注意：Clone 仅用于独立任务，Pipeline 任务不支持 Clone
func (t *Task) Clone() *Task {
	// 复制 Define 和 Params
	runnerSpec := make(map[string]string)
	maps.Copy(runnerSpec, t.RunnerSpec)
	newParams := make(map[string]string)
	for k, v := range t.InputParams {
		newParams[k] = v
	}
	tmpl := make(map[string]string)
	for k, v := range t.InputParamsTemplate {
		tmpl[k] = v
	}

	return &Task{
		TaskSpec: TaskSpec{
			Id:                  uuid.New().String(),
			Name:                t.Name,
			Namespace:           t.Namespace,
			CreateAt:            time.Now(),
			RunnerSpec:          runnerSpec,
			InputParams:         newParams,
			InputParamsTemplate: tmpl,
			Description:         t.Description,
			TimeoutSecond:       t.TimeoutSecond,
			IgnoreError:         t.IgnoreError,
			OnFailurePolicy:     t.OnFailurePolicy,
			AgentLable:          t.AgentLable,
			ScheduleAgent:       t.ScheduleAgent,
			UsesWorkspace:       t.UsesWorkspace,
			WorkspaceAffinity:   t.WorkspaceAffinity,
			RefJobName:          t.RefJobName,
			Label:               t.Label,
			Extras:              t.Extras,
		},
		TaskStatus: *NewTaskStatus(),
	}
}

// ResetForRerun 重置任务状态用于重新运行
// 保留原任务ID、配置和 PipelineTaskId，只重置执行状态相关字段
func (t *Task) ResetForRerun() {
	pipelineTaskId := t.PipelineTaskId
	taskState := t.TaskState
	output := t.Output
	callbackToken := strings.TrimSpace(t.CallbackToken)
	durable := map[string]string{}
	if t.StatusExtras != nil {
		for _, k := range durableStatusExtraKeys {
			if v := strings.TrimSpace(t.StatusExtras[k]); v != "" {
				durable[k] = v
			}
		}
		if callbackToken == "" {
			callbackToken = strings.TrimSpace(t.StatusExtras[StatusExtraCallbackToken])
		}
	}

	t.TaskStatus = *NewTaskStatus()
	t.PipelineTaskId = pipelineTaskId
	// Resume / Retry 保留 durable state；显式 ClearStatefulFields 再重跑才清空
	if taskState != nil {
		t.TaskState = taskState
	}
	if output != nil {
		t.Output = output
	}
	t.InitEmbeddedFields()
	t.MergeDurableStatusExtras(durable)
	if callbackToken != "" {
		t.CallbackToken = callbackToken
		t.StatusExtras[StatusExtraCallbackToken] = callbackToken
	}
}

// ANSI 颜色代码，与 shell 日志输出保持一致
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGreen  = "\033[32m"
)

// SetLogCallback 设置日志回调函数
func (t *Task) SetLogCallback(callback func(content string)) *Task {
	t.logCallback = callback
	return t
}

// GetLogCallback 获取日志回调函数
func (t *Task) GetLogCallback() func(content string) {
	return t.logCallback
}

// LogDebug 输出 DEBUG 日志
func (t *Task) LogDebug(msg string) {
	if t.logCallback == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	t.logCallback("[DEBUG] " + ts + " - " + msg + "\n")
}

// LogInfo 输出 INFO 日志（无颜色）
func (t *Task) LogInfo(msg string) {
	if t.logCallback == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	t.logCallback("[INFO] " + ts + " - " + msg + "\n")
}

// LogWarn 输出 WARNING 日志（黄色）
func (t *Task) LogWarn(msg string) {
	if t.logCallback == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	t.logCallback(colorYellow + "[WARNING] " + ts + " - " + msg + colorReset + "\n")
}

// LogError 输出 ERROR 日志（红色）
func (t *Task) LogError(msg string) {
	if t.logCallback == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	t.logCallback(colorRed + "[ERROR] " + ts + " - " + msg + colorReset + "\n")
}

// LogSuccess 输出 SUCCESS 日志（绿色）
func (t *Task) LogSuccess(msg string) {
	if t.logCallback == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	t.logCallback(colorGreen + "[SUCCESS] " + ts + " - " + msg + colorReset + "\n")
}

func (e *Task) TableName() string {
	return "devops_tasks"
}

func NewTaskSpec() *TaskSpec {
	return &TaskSpec{
		Id:            uuid.NewString(),
		CreateAt:      time.Now(),
		TimeoutSecond: 60 * 60 * 24,
		Namespace:     "default",
		InputParams:   map[string]string{},
		AgentLable:    map[string]string{},
		DependsTasks:  []string{},
	}
}

type TaskSpec struct {
	// 任务Id(唯一标识，由调用方生成, 比如 uuid， 如果没有自动生成唯一Id)
	Id string `json:"id" gorm:"column:id;type:string;primary_key" description:"任务Id(唯一标识，由调用方生成, 比如 uuid， 如果没有自动生成唯一Id)"`
	// 所属空间
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(128);index" description:"所属空间"`
	// 描述, 比如 "构建任务", "部署任务"
	Description string `json:"description" gorm:"column:description;type:text" description:"描述, 比如 \"构建任务\", \"部署任务\""`
	// Name Agent TaskRunner 名（如 docker_runner / k8s_runner），与 Agent 侧注册名一致。
	Name string `json:"name" gorm:"column:name;type:varchar(255)" description:"Name Agent TaskRunner 名（如 docker_runner / k8s_runner），与 Agent 侧注册名一致"`
	// NodeName DAG 节点名（流水线依赖 / ${node.param}）；空则回退 Name。
	NodeName string `json:"node_name" gorm:"column:node_name;type:varchar(255);index" description:"NodeName DAG 节点名（流水线依赖 / ${node.param}）；空则回退 Name"`
	// 关联 Job 名称
	RefJobName string `json:"ref_job_name" gorm:"column:ref_job_name;type:varchar(128);index" description:"关联 Job 名称"`
	// 创建时间
	CreateAt time.Time `json:"create_at" gorm:"column:create_at;type:datetime;index:idx_task_storage_create,priority:2" description:"创建时间"`
	// RunnerSpec 运行器配置, 比如 docker, kubernetes, ssh等
	RunnerSpec map[string]string `json:"runner_spec" gorm:"column:runner_spec;type:json;serializer:json;not null" description:"RunnerSpec 运行器配置, 比如 docker, kubernetes, ssh等"`
	// 运行参数, 比如构建任务的代码分支、部署任务的目标环境等 作为环境变量传递给任务脚本执行
	InputParams map[string]string `json:"input_params" gorm:"column:input_params;type:json;serializer:json;not null" description:"运行参数, 比如构建任务的代码分支、部署任务的目标环境等 作为环境变量传递给任务脚本执行"`
	// InputParamsTemplate 注入前的参数模板（含 ${...}）；重跑时从此还原再解析。
	InputParamsTemplate map[string]string `json:"input_params_template,omitempty" gorm:"column:input_params_template;type:json;serializer:json" description:"InputParamsTemplate 注入前的参数模板（含 ${...}）；重跑时从此还原再解析"`
	// InputParamsSealed 应用层密封参数（仅下发到 Agent，不落库）。
	InputParamsSealed map[string]SealedParam `json:"input_params_sealed,omitempty" gorm:"-" description:"InputParamsSealed 应用层密封参数（仅下发到 Agent，不落库）"`
	// MaxRunningHint 下发给 Agent 的占槽上限（session.max_running；nil=默认 1，0=不限制）。
	MaxRunningHint *int `json:"max_running_hint,omitempty" gorm:"-" description:"MaxRunningHint 下发给 Agent 的占槽上限（nil=默认 1，0=不限制）"`
	// 流水线任务Id(忽略)
	PipelineTaskId string `json:"pipeline_task_id" gorm:"column:pipeline_task_id;type:varchar(100);index" description:"流水线任务Id(忽略)"`

	// 任务超时时间, 0表示不超时
	TimeoutSecond int64 `json:"timeout_second" gorm:"column:timeout_second;type:bigint" description:"任务超时时间, 0表示不超时"`
	// TerminationGraceSec 优雅取消 TERM→KILL 秒数；0=平台默认 30，上限 300。
	TerminationGraceSec int `json:"termination_grace_sec,omitempty" gorm:"column:termination_grace_sec;type:int;default:0" description:"TerminationGraceSec 优雅取消宽限秒数，0=默认 30"`
	// 是否忽略错误（历史字段；等价 on_failure_policy=continue）
	IgnoreError *bool `json:"ignore_error" gorm:"column:ignore_error;type:bool;default:false" description:"是否忽略错误（历史字段；等价 on_failure_policy=continue）"`
	// OnFailurePolicy 失败传播：block / continue / pause；空则看 IgnoreError，再默认 block
	OnFailurePolicy ON_FAILURE_POLICY `json:"on_failure_policy,omitempty" gorm:"column:on_failure_policy;type:varchar(32);default:''" description:"OnFailurePolicy 失败传播：block / continue / pause；空则看 IgnoreError，再默认 block"`
	// 指定Agent标签
	AgentLable map[string]string `json:"agent_lable" gorm:"column:agent_lable;type:json;serializer:json;not null" description:"指定Agent标签"`
	// 需要调度那个Agent执行, 为空表示不指定, 由调度系统根据任务类型和Agent能力自动选择一个Agent执行
	ScheduleAgent string `json:"schedule_agent" gorm:"column:schedule_agent;type:varchar(255);index" description:"需要调度那个Agent执行, 为空表示不指定, 由调度系统根据任务类型和Agent能力自动选择一个Agent执行"`
	// FailIfBusy 槽满/无人在线时立即失败，不进入容量排队。
	FailIfBusy bool `json:"fail_if_busy" gorm:"column:fail_if_busy;type:boolean;default:false" description:"FailIfBusy 槽满/无人在线时立即失败，不进入容量排队"`
	// UsesWorkspace 声明读写 Pipeline SharedDir；true 时有效亲和至少为 pipeline。
	UsesWorkspace bool `json:"uses_workspace" gorm:"column:uses_workspace;type:boolean;default:false" description:"UsesWorkspace 是否读写 Pipeline 共享目录"`
	// WorkspaceAffinity 步骤亲和：空=继承运行级；none|pipeline|same_as:<node>。
	WorkspaceAffinity string `json:"workspace_affinity,omitempty" gorm:"column:workspace_affinity;type:varchar(64);default:''" description:"WorkspaceAffinity 步骤亲和 none|pipeline|same_as:<node>"`
	// 依赖的任务节点列表
	DependsTasks []string `json:"depends_tasks" gorm:"column:depends_tasks;type:json;serializer:json;not null" description:"依赖的任务节点列表"`
	// 执行条件（旧版，保留向后兼容）
	When []Contiditon `json:"when" gorm:"column:when;type:json;serializer:json;" description:"执行条件（旧版，保留向后兼容）"`
	// when 条件表达式（新版 DAG 条件系统）
	// 支持表达式如: "always", "never", "params.env == 'prod'", "deps.build.status == 'success'"
	WhenCondition string `json:"when_condition" gorm:"column:when_condition;type:varchar(1000)" description:"when 条件表达式（新版 DAG 条件系统） 支持表达式如: \"always\", \"never\", \"params.env == 'prod'\", \"deps.build.status == 'success'\""`
	// 额外的其他属性
	Extras map[string]string `json:"extras" form:"extras" gorm:"column:extras;type:json;serializer:json;" description:"额外的其他属性"`
	// 标签
	Label map[string]string `json:"label" gorm:"column:label;type:json;serializer:json;" description:"标签"`
	// StoragePriority 存储等级：low/medium/high/permanent；由全局清理策略按天数删除。
	StoragePriority int16 `json:"storage_priority" gorm:"column:storage_priority;type:int2;default:1;index:idx_task_storage_create,priority:1" description:"StoragePriority 存储等级：low/medium/high/permanent；由全局清理策略按天数删除"`

	// 输出到 Task Log模块
	// 日志回调函数（不序列化，不存储到数据库）
	logCallback func(content string) `json:"-" gorm:"-"`
	// 日志序列号计数器（同一秒内的顺序）
	logSequence int64 `json:"-" gorm:"-"`
}

// GetWorkDir 返回 Agent 任务私有工作目录相对名。
// 实际 Agent 使用 WorkDir=task.Id（再加 workspace/ 前缀）；嵌套 pipelineId/taskId 从未落地，保留此方法仅兼容旧调用。
func (t *TaskSpec) GetWorkDir() string {
	if t == nil {
		return ""
	}
	return t.Id
}

// GetPipelineSharedDir 返回 Pipeline SharedDir 相对键（shared/<id>）；独立 Job 为 job/<taskId>。
func (t *TaskSpec) GetPipelineSharedDir() string {
	if t == nil {
		return ""
	}
	if pid := strings.TrimSpace(t.PipelineTaskId); pid != "" {
		return pid
	}
	return "job/" + t.Id
}

func (t *TaskSpec) SetAgentLable(key, value string) *TaskSpec {
	if t.AgentLable == nil {
		t.AgentLable = make(map[string]string)
	}
	t.AgentLable[key] = value
	return t
}

func (t *TaskSpec) SetInputParams(key, value string) *TaskSpec {
	if t.InputParams == nil {
		t.InputParams = make(map[string]string)
	}
	t.InputParams[key] = value
	return t
}

// SealedParam 字段级密封（与 token/encryption.SealedValue JSON 对齐）。
type SealedParam struct {
	Kid string `json:"kid" description:"加密密钥 Id"`
	JWE string `json:"jwe" description:"JWE Compact"`
}

// ClearInputParamsSealed 落库前清除密封字段（避免密文堆积）。
func (t *TaskSpec) ClearInputParamsSealed() {
	if t == nil {
		return
	}
	t.InputParamsSealed = nil
}

func (t *TaskSpec) GetTimeout() time.Duration {
	if t.TimeoutSecond > 0 {
		return time.Duration(t.TimeoutSecond) * time.Second
	}

	return time.Duration(60) * time.Minute
}

// inputa == "a"
type Contiditon struct {
	// 输入参数
	InputParam string `json:"input_param" description:"输入参数"`
	// 操作符
	Operator CONDITION_OPERATOR `json:"operator" description:"操作符"`
	// In的值列吧
	Values []string `json:"values" description:"In的值列吧"`
}

// DefaultScheduledConfirmTTL 确认调度窗口默认值（秒）✓：下发 → Agent Confirm 的容忍时间。
// 唯一来源 ✓：`NewTaskStatus` 初值、`MarkScheduled` 兜底、看门狗宽限都引用这里（勿各自写 15 ✗）。
const DefaultScheduledConfirmTTL int64 = 15

func NewTaskStatus() *TaskStatus {
	s := &TaskStatus{
		Status:              STATUS_PENDDING,
		StatusExtras:        map[string]string{},
		Output:              make(map[string]string),
		TaskState:           make(map[string]string),
		ScheduledConfirmTTL: DefaultScheduledConfirmTTL,
	}
	s.SetScheduledConfirmed(false)
	s.SetScheduledAgentId("")
	return s
}

type TaskStatus struct {
	// 状态
	Status STATUS `json:"status" gorm:"column:status;type:varchar(100);index" description:"状态"`
	// 关联URL (比如日志URL, 结果URL等)
	RefURL string `json:"ref_url" gorm:"column:ref_url;type:varchar(255)" description:"关联URL (比如日志URL, 结果URL等)"`
	// 失败原因
	Message string `json:"message" gorm:"column:message;type:text" description:"失败原因"`
	// 异步任务调用时的返回详情
	Detail string `json:"detail,omitempty" gorm:"column:detail;type:text" description:"异步任务调用时的返回详情"`
	// 启动人
	RunBy string `json:"run_by" gorm:"column:run_by;type:varchar(100)" description:"启动人"`
	// 开始时间
	StartAt *time.Time `json:"start_at" gorm:"column:start_at;type:datetime" description:"开始时间"`
	// 更新时间
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at;type:datetime" description:"更新时间"`
	// 结束时间
	EndAt *time.Time `json:"end_at" gorm:"column:end_at;type:datetime" description:"结束时间"`
	// 退出码
	ExitCode int `json:"exit_code" gorm:"column:exit_code;type:int" description:"退出码"`
	// 其他信息
	StatusExtras map[string]string `json:"status_extras" gorm:"column:status_extras;type:json;serializer:json;not null" description:"其他信息"`

	// 调度时间
	ScheduledAt *time.Time `json:"scheduled_at" gorm:"column:scheduled_at;type:datetime" description:"调度时间"`
	// 具体执行任务的AgentId
	ScheduledAgentId *string `json:"scheduled_agent" gorm:"column:scheduled_agent;type:varchar(255);index" description:"具体执行任务的AgentId"`
	// 确认调度超时, 默认15秒
	ScheduledConfirmTTL int64 `json:"scheduled_confirm_ttl" gorm:"column:scheduled_confirm_ttl;type:bigint;default:15" description:"确认调度超时, 默认15秒"`
	// 调度确认, Agent确认接收任务, 下发成功后设置为true
	ScheduledConfirmed *bool `json:"scheduled_confirmed" gorm:"column:scheduled_confirmed;type:boolean;default:false" description:"调度确认, Agent确认接收任务, 下发成功后设置为true"`

	// 任务输出参数（供下一个任务使用）
	Output map[string]string `json:"output,omitempty" gorm:"column:output;type:json;serializer:json;not null" description:"任务输出参数（供下一个任务使用）"`

	// TaskState 有状态步骤 durable 状态（exit 42 跨调度保留）
	TaskState map[string]string `json:"task_state,omitempty" gorm:"column:task_state;type:json;serializer:json" description:"TaskState 有状态步骤 durable 状态（exit 42 跨调度保留）"`
	// WakeAt 等待中步骤的下次调度时间
	WakeAt *time.Time `json:"wake_at,omitempty" gorm:"column:wake_at;type:datetime;index" description:"WakeAt 等待中步骤的下次调度时间"`
	// WaitReason 容量等待原因：occupancy / no_agent / env_paused；空表示本请求内即将 Select。
	WaitReason string `json:"wait_reason,omitempty" gorm:"column:wait_reason;type:varchar(32);index" description:"WaitReason 容量等待原因 occupancy/no_agent/env_paused"`
	// QueueDeadline occupancy/no_agent 等到此时失败；env_paused 为 PauseEnv until。
	QueueDeadline *time.Time `json:"queue_deadline,omitempty" gorm:"column:queue_deadline;type:datetime;index" description:"QueueDeadline 容量等待截止时间"`
	// WaitQueuedAt 进入容量队列的时刻，FIFO 排序用。
	WaitQueuedAt *time.Time `json:"wait_queued_at,omitempty" gorm:"column:wait_queued_at;type:datetime" description:"WaitQueuedAt 进入容量队列的时刻"`
	// CancelRequestedAt 取消意图落账时刻；占槽态保持直到 Result 或 deadline 收口。
	CancelRequestedAt *time.Time `json:"cancel_requested_at,omitempty" gorm:"column:cancel_requested_at;type:datetime;index" description:"CancelRequestedAt 取消意图落账时刻"`
	// CancelMode graceful | force
	CancelMode string `json:"cancel_mode,omitempty" gorm:"column:cancel_mode;type:varchar(16)" description:"CancelMode graceful|force"`
	// CancelDeadline 控制面等 Result 的截止；到期再 force / CAS canceled。
	CancelDeadline *time.Time `json:"cancel_deadline,omitempty" gorm:"column:cancel_deadline;type:datetime;index" description:"CancelDeadline 取消收口截止时间"`
	// CallbackToken Step Functions 风格唤醒凭证（webhook callback）
	CallbackToken string `json:"callback_token,omitempty" gorm:"column:callback_token;type:varchar(64);index" description:"CallbackToken Step Functions 风格唤醒凭证（webhook callback）"`

	// LogUploadDoneAt 日志上传结束时间；nil=未结束，有值=Agent 已发 task_log_eof（前端据此停轮询）。
	LogUploadDoneAt *time.Time `json:"log_upload_done_at,omitempty" gorm:"column:log_upload_done_at;type:datetime(3)" description:"LogUploadDoneAt 日志上传结束时间；nil=未结束，有值=Agent 已发 task_log_eof（前端据此停轮询）"`
}

func (r *TaskStatus) String() string {
	return pretty.ToJSON(r)
}

func (r *TaskStatus) SetScheduledConfirmed(confirmed bool) *TaskStatus {
	r.ScheduledConfirmed = &confirmed
	return r
}

func (r *TaskStatus) SetScheduledAgentId(agentId string) *TaskStatus {
	r.ScheduledAgentId = &agentId
	return r
}

func (r *TaskStatus) GetScheduledAgentId() string {
	if r.ScheduledAgentId == nil {
		return ""
	}
	return *r.ScheduledAgentId
}

func (r *TaskStatus) TableName() string {
	return "devops_tasks"
}

func (r *TaskStatus) MarkedRunning() {
	if r.StartAt == nil {
		r.setStartAt(time.Now())
	}
	r.Status = STATUS_RUNNING
}

func (r *TaskStatus) MarkQueued() {
	now := time.Now()
	if r.StartAt == nil {
		r.setStartAt(now)
	}
	r.Status = STATUS_QUEUED
}

func (r *TaskStatus) MarkScheduling() {
	r.Status = STATUS_SCHEDULING
}

func (r *TaskStatus) MarkDispatched() {
	r.Status = STATUS_DISPATCHED
}

func (r *TaskStatus) IsRunning() bool {
	return r.Status == STATUS_RUNNING
}

func (r *TaskStatus) IsActive() bool {
	return r.Status.IsActive()
}

// MarkScheduled 标记任务已被分配给指定的Agent
// 用于Agent模式下的任务分发
// 同时设置确认超时时间窗口（默认15秒）
func (r *TaskStatus) MarkScheduled(agentId string) *TaskStatus {
	now := time.Now()
	r.ScheduledAt = &now
	r.SetScheduledAgentId(agentId)
	r.SetScheduledConfirmed(false)
	// 确保设置确认超时时间，如果未设置则默认 DefaultScheduledConfirmTTL
	if r.ScheduledConfirmTTL <= 0 {
		r.ScheduledConfirmTTL = DefaultScheduledConfirmTTL
	}
	return r
}

// IsScheduled 检查任务是否已被分配给Agent
func (r *TaskStatus) IsScheduled() bool {
	return r.ScheduledAgentId != nil && *r.ScheduledAgentId != ""
}

// IsScheduleConfirm 检查任务是否具有完整的调度信息（调度时间和超时时间都已设置）
// 用于判断是否需要进行调度超时检查
func (r *TaskStatus) IsScheduleConfirm() bool {
	return r.ScheduledAt != nil && r.ScheduledConfirmTTL > 0
}

// ConfirmScheduled 确认Agent已接收任务分配
func (r *TaskStatus) ConfirmScheduled() *TaskStatus {
	r.SetScheduledConfirmed(true)
	return r
}

// IsScheduleConfirmed 检查任务分配是否已被Agent确认
func (r *TaskStatus) IsScheduleConfirmed() bool {
	return r.ScheduledConfirmed != nil && *r.ScheduledConfirmed
}

func (r *TaskStatus) setStartAt(t time.Time) {
	r.StartAt = &t
}

func (t *TaskStatus) WithExtra(key, value string) *TaskStatus {
	t.StatusExtras[key] = value
	return t
}

func (t *TaskStatus) WithRefURL(refURL string) *TaskStatus {
	t.RefURL = refURL
	return t
}

func (t *TaskStatus) Failedf(format string, a ...any) *TaskStatus {
	t.setEndAt(time.Now())
	t.Status = STATUS_FAILED
	t.Message = fmt.Sprintf(format, a...)
	return t
}

func (t *TaskStatus) FailedCode(code, format string, a ...any) *TaskStatus {
	t.Failedf(format, a...)
	if t.StatusExtras == nil {
		t.StatusExtras = map[string]string{}
	}
	code = strings.TrimSpace(code)
	if code != "" {
		t.StatusExtras[StatusExtraFailCode] = code
		if t.Message != "" && !strings.Contains(t.Message, code) {
			t.Message = code + ": " + t.Message
		}
	}
	return t
}

func (t *TaskStatus) FailCode() string {
	if t == nil || t.StatusExtras == nil {
		return ""
	}
	return strings.TrimSpace(t.StatusExtras[StatusExtraFailCode])
}

func FailCodeAllowsAutoRetry(code string) bool {
	switch strings.TrimSpace(code) {
	case "CONFIRM_TIMEOUT", "DISPATCH_ACK_TIMEOUT", "SCHEDULE_WAIT_TIMEOUT":
		return false
	default:
		return true
	}
}

func (t *TaskStatus) Canceledf(format string, a ...any) *TaskStatus {
	t.setEndAt(time.Now())
	t.Status = STATUS_CANCELED
	t.Message = fmt.Sprintf(format, a...)
	return t
}

func (t *TaskStatus) Success(format string, a ...any) *TaskStatus {
	t.setEndAt(time.Now())
	t.Status = STATUS_SUCCESS
	t.Message = fmt.Sprintf(format, a...)
	return t
}

func (t *TaskStatus) Skipf(format string, a ...any) *TaskStatus {
	t.setEndAt(time.Now())
	t.Status = STATUS_SKIP
	t.Message = fmt.Sprintf(format, a...)
	return t
}

func (t *TaskStatus) setEndAt(v time.Time) {
	t.EndAt = &v
}

func (t *TaskStatus) WithDetail(format string, a ...any) *TaskStatus {
	t.Detail = fmt.Sprintf(format, a...)
	return t
}
