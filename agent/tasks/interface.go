package tasks

import (
	"context"
	"github.com/infraboard/shipdeck/agent/script"
	"time"
)

var (
	// Task 运行器注册表
	taskRunnerRegistry = make(map[string]TaskRunner)
)

func RegisterTaskRunner(name string, runner TaskRunner) {
	taskRunnerRegistry[name] = runner
}

func GetTaskRunner(name string) TaskRunner {
	return taskRunnerRegistry[name]
}

// Task 是一个接口，定义了任务的基本行为
// 任务名称: task_debug, 任务描述: 调试任务, 任务类型: debug, 任务参数: {}
type TaskRunner interface {
	Run(context.Context, *RunTaskRequest) (*script.ExecutionResult, error)
}

// Canceler 插件把信号透进容器/Pod。未实现则仅进程组信号。
type Canceler interface {
	Cancel(taskID, mode string, grace time.Duration) error
}

func NewRunTaskRequest(workDir string, name string) *RunTaskRequest {
	return &RunTaskRequest{
		WorkDir:     workDir,
		Name:        name,
		InputParams: make(map[string]string),
		RunnerSpec:  make(map[string]string),
		Tags:        make(map[string]string),
	}
}

type RunTaskRequest struct {
	// 任务名称, 比如 "build", "deploy" 每一个名称 在Agent测有一个唯一的Task与之对应
	Name string `json:"name"`

	// 运行参数, 比如构建任务的代码分支、部署任务的目标环境等 作为环境变量传递给任务脚本执行
	InputParams map[string]string `json:"input_params"`
	// EnvFileDenyKeys 禁止写入 Task 私有 intput.env 的键（Secret / 令牌）；仍可进进程 env。
	EnvFileDenyKeys []string `json:"env_file_deny_keys,omitempty"`
	// RunnerSpec 为 Runner 专用配置（map），例如 docker_runner 的 docker_runner_spec JSON 放在此 map 的对应键下
	RunnerSpec map[string]string `json:"runner_spec"`
	// 工作目录, 任务执行过程中产生的文件都放在这个目录下, 由Agent负责清理
	WorkDir string `json:"work_dir"`
	// 共享目录, 任务执行过程中产生的文件都放在这个目录下, 由Agent负责清理
	SharedDir string `json:"shared_dir"`
	// Namespace 业务命名空间；用于 Agent 本机 cache/ns/<ns>/ 隔离（非 SharedDir）
	Namespace string `json:"namespace,omitempty"`
	// 任务超时时间, 0表示不超时
	TimeoutSecond int64 `json:"timeout_second"`
	// 元数据
	Tags map[string]string `json:"tags"`

	// 运行过程中的日志回调
	//
	// ⚠️ **必须 `json:"-"`** ✓（2026-10-07 修 ✗→✓）：它是**进程内回调**，永远不参与传输 ✗。
	// 带 json tag 会让任何"把请求序列化"的路径直接失败 ✗ ——
	// 实测 `agent/client` 的 `RunTask` 报 `json: unsupported type: tasks.TaskLogCallBack` ✗，
	// 该失败长期被 `agent/tasks` 的 nil 日志器 panic 掩盖 ✗（见 OPEN_ITEMS D8 ✓）。
	TaskLogCallBack TaskLogCallBack `json:"-"`
}

type TaskLogCallBack func(log string)

func (r *RunTaskRequest) SetInputParams(key, value string) *RunTaskRequest {
	if r.InputParams == nil {
		r.InputParams = make(map[string]string)
	}
	r.InputParams[key] = value
	return r
}

func (r *RunTaskRequest) SetTag(key, value string) *RunTaskRequest {
	if r.Tags == nil {
		r.Tags = make(map[string]string)
	}
	r.Tags[key] = value
	return r
}

func (r *RunTaskRequest) SetRunnerSpec(key, value string) *RunTaskRequest {
	if r.RunnerSpec == nil {
		r.RunnerSpec = make(map[string]string)
	}
	r.RunnerSpec[key] = value
	return r
}

func (r *RunTaskRequest) SetSharedDir(sharedDir string) *RunTaskRequest {
	r.SharedDir = sharedDir
	return r
}

func (t *RunTaskRequest) GetTimeout() time.Duration {
	if t.TimeoutSecond > 0 {
		return time.Duration(t.TimeoutSecond) * time.Second
	}

	return time.Duration(60) * time.Minute
}
