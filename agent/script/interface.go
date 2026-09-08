package script

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
)

const (
	APP_NAME = "script_excutor"
)

func GetWorkDirAbsPath(workDir string) (string, error) {
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.GetWorkDirAbsPath(workDir)
}

// GetSharedDirAbsPath returns the absolute shared directory path after the same prefix rules as ExecuteScript.
func GetSharedDirAbsPath(sharedDir string) (string, error) {
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.GetSharedDirAbsPath(sharedDir)
}

// GetCacheDirAbsPath returns the absolute agent cache directory (durable; not WorkspaceGC).
func GetCacheDirAbsPath(sub string) (string, error) {
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.GetCacheDirAbsPath(sub)
}

// ResolveCacheScopeAbs returns namespace-scoped cache path under cache/ns/<ns>/….
func ResolveCacheScopeAbs(namespace, sub string) (string, error) {
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.ResolveCacheScopeAbs(namespace, sub)
}

// ExecuteScript 执行脚本的接口函数
// 当前这个脚本引擎对象，别托管到ioc里了，直接暴露一个全局函数就好了，
// 毕竟这个函数是我们对外提供的接口，没必要让调用者关心它是怎么实现的
func ExecuteScript(ctx context.Context, in *ExecuteScriptRequest) (*ExecutionResult, error) {
	// 从IOC容器中获取ScriptExcutor实例
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.ExecuteScript(ctx, in)
}

// CancelScriptByTaskID 取消正在运行的脚本任务。mode=force 立刻 SIGKILL。
func CancelScriptByTaskID(taskID, mode string, grace time.Duration) bool {
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	return executor.CancelByTaskID(taskID, mode, grace)
}

func DumpRunningTaskIDs() []string {
	defer func() { _ = recover() }()
	executor := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	if executor == nil {
		return nil
	}
	return executor.DumpRunningTaskIDs()
}

func NewExecuteScriptRequest(scriptPath string, args []string) *ExecuteScriptRequest {
	return &ExecuteScriptRequest{
		ScriptPath:          scriptPath,
		Args:                args,
		envVars:             make(map[string]string),
		createProcessGroup:  true, // 默认启用进程组管理
		useProcessGroupKill: true, // 默认使用进程组杀死方式
		terminationGrace:    30 * time.Second,
		timeout:             60 * time.Minute,
		logFile:             "stdout.log",
		resultFile:          "result.json",
		outputFile:          "output.env",
		tags:                make(map[string]string),
	}
}

// ExecuteScriptRequest 定义了执行脚本所需的参数和配置
type ExecuteScriptRequest struct {
	ScriptPath string
	Args       []string

	// 元数据
	tags map[string]string
	// 脚本工作目录（默认当前目录）
	workDir string
	// 共享目录
	sharedDir string
	// 脚本执行环境变量（默认空）：SetEnv 写入；InjectEnv 会将其同步落盘为 workspace env 文件并设置 SCRIPT_WORKSPACE_ENV_FILE。
	envVars map[string]string
	// envFileDenyKeys 禁止写入 intput.env 的键（Secret）；进程 env 仍保留。
	envFileDenyKeys map[string]struct{}
	// 脚本执行日志文件路径（默认空，表示不记录日志）
	logFile string
	// 脚本执行超时时间（默认 0，表示不超时）
	timeout time.Duration
	// 脚本执行的命令元数据（可选），用于日志记录和监控
	metadata *CommandMetadata
	// 脚本执行结果文件路径（默认空，表示不保存结果）
	resultFile string
	// 脚本执行输出文件路径（默认空，表示不保存输出）
	outputFile string
	// 需要收集内容的文件列表
	collectFiles []string

	// 日志回调函数, 用于实时输出日志（默认 nil，表示不使用回调）
	logCallback func(string)

	// 进程组管理控制参数, 用于避免脚本执行过程中，产生的子进程无法被正确杀死的问题
	// 是否创建新的进程组（默认 true，用于杀死子进程树）
	// 设为 false 时，子进程不会被放入新的进程组，不能被组杀
	createProcessGroup bool
	// 是否自定义 Cancel 函数以杀死进程组（默认 true）
	useProcessGroupKill bool
	// TERM 后等到 SIGKILL 的秒数
	terminationGrace time.Duration

	execCancel  context.CancelFunc
	termMu      sync.Mutex
	terminating string
	canceled    bool

	// 命令执行信息
	cmd *exec.Cmd
}

func (s *ExecuteScriptRequest) SetWorkDir(dir string) {
	s.workDir = dir
	if s.metadata != nil {
		s.metadata.WorkDir = dir
	}
}

func (s *ExecuteScriptRequest) SetSharedDir(dir string) {
	s.sharedDir = dir
	if s.metadata != nil {
		s.metadata.SharedDir = dir
	}
}

// GetResultFilePath 获取结果文件路径
func (s *ExecuteScriptRequest) GetResultFilePath() string {
	if filepath.IsAbs(s.resultFile) {
		return s.resultFile
	}
	return filepath.Join(s.workDir, s.resultFile)
}

// SetTimeout 设置脚本执行超时时间
func (s *ExecuteScriptRequest) SetTimeout(timeout time.Duration) {
	s.timeout = timeout
	if s.metadata != nil {
		s.metadata.Timeout = timeout
	}
}

func (s *ExecuteScriptRequest) SetTerminationGrace(d time.Duration) {
	if d > 0 {
		s.terminationGrace = d
	}
}

// SetLogFile 设置脚本执行日志文件路径
func (s *ExecuteScriptRequest) SetLogFile(path string) {
	s.logFile = path
}

func (s *ExecuteScriptRequest) SetOutputFile(path string) {
	s.outputFile = path
}

func (s *ExecuteScriptRequest) SetLogCallback(callback func(string)) {
	s.logCallback = callback
}

func (s *ExecuteScriptRequest) SetTags(tags map[string]string) {
	s.tags = tags
	if s.metadata != nil {
		s.metadata.Tags = tags
	}
}

// SetEnv 设置环境变量, key会被强制转换为大写
func (s *ExecuteScriptRequest) SetEnv(key, value string) {
	key = strings.ToUpper(strings.TrimSpace(key))
	s.envVars[key] = value
	if s.metadata != nil {
		s.metadata.EnvVars[key] = value
	}
}

// SetEnvFileDenyKeys 标记不得写入 intput.env 的键（大小写不敏感，内部统一大写）。
func (s *ExecuteScriptRequest) SetEnvFileDenyKeys(keys []string) {
	if s.envFileDenyKeys == nil {
		s.envFileDenyKeys = map[string]struct{}{}
	}
	for _, k := range keys {
		k = strings.ToUpper(strings.TrimSpace(k))
		if k == "" {
			continue
		}
		s.envFileDenyKeys[k] = struct{}{}
	}
}

// SetDebugScript 设置是否启用调试脚本
// 通过环境变量 DEBUG_SCRIPT 控制 (值为 true 或 1 时启用)
func (s *ExecuteScriptRequest) SetDebugScript(v bool) {
	if v {
		s.envVars["DEBUG_SCRIPT"] = "true"
	} else {
		s.envVars["DEBUG_SCRIPT"] = "false"
	}
}

// buildEnv 构建环境变量, 将请求中的环境变量与系统环境变量合并，返回一个新的环境变量列表
func (s *ExecuteScriptRequest) buildEnv() []string {
	env := os.Environ() // 获取系统环境变量

	// 补充自定义环境变量
	for key, value := range s.envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}

	return env
}

// isDebugScriptEnabled 检查是否启用调试脚本
// 通过环境变量 DEBUG_SCRIPT 控制 (值为 true 或 1 时启用)
func (s *ExecuteScriptRequest) isDebugScriptEnabled() bool {
	if val, ok := s.envVars["DEBUG_SCRIPT"]; ok {
		return strings.EqualFold(val, "true") || val == "1"
	}
	return false
}

func (r *ExecuteScriptRequest) WithWorkspacePrefix(workDirPrefix string) *ExecuteScriptRequest {
	if strings.HasPrefix(r.workDir, workDirPrefix) {
		return r
	}
	r.workDir = workDirPrefix + "/" + r.workDir
	return r
}

func (r *ExecuteScriptRequest) WithSharedPrefix(sharedDirPrefix string) *ExecuteScriptRequest {
	if r.sharedDir == "" {
		r.sharedDir = sharedDirPrefix
	} else {
		if strings.HasPrefix(r.sharedDir, sharedDirPrefix) {
			return r
		}
		r.sharedDir = sharedDirPrefix + "/" + r.sharedDir
	}
	return r
}

// getLogWriter 获取日志文件写入器
// 如果指定了日志回调函数，会创建一个多路写入器，将日志同时写入文件和回调函数
func (s *ExecuteScriptRequest) getLogWriter() (io.Writer, error) {
	logPath := s.logFile
	if !filepath.IsAbs(logPath) {
		logPath = filepath.Join(s.workDir, logPath)
	}

	// 如果文件存在, 清空文件内容
	if _, err := os.Stat(logPath); err == nil {
		if err := os.Truncate(logPath, 0); err != nil {
			return nil, fmt.Errorf("清空日志文件失败: %v", err)
		}
	}

	var logWriter io.Writer
	// 如果文件不存在，创建目录和文件, 存在则直接打开
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
			return nil, fmt.Errorf("创建日志目录失败: %v", err)
		}
		file, err := os.Create(logPath)
		if err != nil {
			return nil, fmt.Errorf("创建日志文件失败: %v", err)
		}
		logWriter = file
	} else {
		file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("打开日志文件失败: %v", err)
		}
		logWriter = file
	}

	// 如果有回调函数，创建一个多路写入器
	if s.logCallback != nil {
		return io.MultiWriter(logWriter, &callbackWriter{callback: s.logCallback}), nil
	}

	return logWriter, nil
}

// callbackWriter 实现 io.Writer 接口的回调写入器
type callbackWriter struct {
	callback func(string)
}

func (c *callbackWriter) Write(p []byte) (n int, err error) {
	if c.callback != nil {
		c.callback(string(p))
	}
	return len(p), nil
}

// CommandMetadata 命令元数据
type CommandMetadata struct {
	ID          string            `json:"id"`                    // 命令唯一ID
	Name        string            `json:"name"`                  // 命令名称
	Description string            `json:"description,omitempty"` // 命令描述
	Tags        map[string]string `json:"tags,omitempty"`        // 标签
	CreatedBy   string            `json:"created_by"`            // 创建者
	CreatedAt   time.Time         `json:"created_at"`            // 创建时间
	Timeout     time.Duration     `json:"timeout"`               // 超时时间
	EnvVars     map[string]string `json:"env_vars"`              // 环境变量
	WorkDir     string            `json:"work_dir"`              // 工作目录
	SharedDir   string            `json:"shared_dir"`            // 共享目录
	RefTask     string            `json:"ref_task,omitempty"`    // 关联的任务
}

func (s *CommandMetadata) GetTagValue(tagKey string) string {
	if s.Tags == nil {
		return ""
	}
	return s.Tags[tagKey]
}

func (s *CommandMetadata) String() string {
	return fmt.Sprintf("ID=%s, Name=%s, CreatedBy=%s, CreatedAt=%s, Timeout=%s, WorkDir=%s",
		s.ID, s.Name, s.CreatedBy, s.CreatedAt.Format("2006-01-02 15:04:05"), s.Timeout.String(), s.WorkDir)
}

// ExecutionResult 命令执行结果
type ExecutionResult struct {
	// 命令
	Command string `json:"command"`
	// 错误原因
	Error string `json:"error,omitempty"`
	// 命令退出码
	ExitCode int `json:"exit_code"`
	// 命令开始执行时间
	StartTime time.Time `json:"start_time"`
	// 命令结束执行时间
	EndTime *time.Time `json:"end_time"`
	// 命令执行时长
	Duration time.Duration `json:"duration"`
	// 命令执行是否成功
	Success bool `json:"success"`
	// Canceled 由 cancel/abort 终止（约定退出码 143/137）
	Canceled bool `json:"canceled,omitempty"`
	// Deferred exit 42：本段完成，等待平台再调度
	Deferred bool `json:"deferred,omitempty"`
	// Retry exit 2：同 phase 立即重试
	Retry bool `json:"retry,omitempty"`
	// ManualGate exit 44：主动人工门禁
	ManualGate bool `json:"manual_gate,omitempty"`
	// 是否跳过执行（跳过视为成功，但标记为 Skip 以便管道状态同步）
	Skipped bool `json:"skipped,omitempty"`
	// 非错误的说明信息（比如跳过原因等）
	Message string `json:"message,omitempty"`
	// 元数据
	Metadata *CommandMetadata `json:"metadata"`
	// 脚本输出参数（供下一个任务使用）
	OutputParams map[string]string `json:"output_params,omitempty"`
}

func (r *ExecutionResult) GetTaskId() string {
	if r == nil || r.Metadata == nil {
		return ""
	}
	if id := strings.TrimSpace(r.Metadata.GetTagValue("task_id")); id != "" {
		return id
	}
	if id := strings.TrimSpace(r.Metadata.RefTask); id != "" {
		return id
	}
	return ""
}

func (r *ExecutionResult) ToJson() string {
	// 美化输出JSON
	data, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	return string(data)
}
