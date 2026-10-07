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
	"syscall"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

// 把ScriptExcutor 托管给IOC管理
func init() {
	ioc.Controller().Registry(&ScriptExcutor{
		WorkDirPrefix:           "workspace",
		ScriptDirPrefix:         "shells",
		SharedDirPrefix:         "shared",
		CacheDirPrefix:          "cache",
		ReapDirPrefix:           "data/reap",
		IsVerifyScriptIntegrity: false,
		runningCommands:         make(map[string]*ExecuteScriptRequest),
	})
}

// ScriptExcutor 脚本执行器，负责制定脚本的执行逻辑，比如准备环境变量、执行脚本、处理输出等
type ScriptExcutor struct {
	ioc.ObjectImpl

	// 工作目录前缀，用于确保脚本执行在指定的目录下
	WorkDirPrefix string `toml:"work_dir_prefix" json:"work_dir_prefix" yaml:"work_dir_prefix"`
	// 脚本目录前缀，用于确保脚本路径在指定的目录下, 避免执行不安全的脚本
	ScriptDirPrefix string `toml:"script_dir_prefix" json:"script_dir_prefix" yaml:"script_dir_prefix"`
	// 共享目录前缀，用于确保共享目录在指定的目录下, 避免执行不安全的共享目录
	SharedDirPrefix string `toml:"shared_dir_prefix" json:"shared_dir_prefix" yaml:"shared_dir_prefix"`
	// CacheDirPrefix Agent 本机持久缓存（BuildKit 根、语言包管理器）；不参与 Pipeline WorkspaceGC
	CacheDirPrefix string `toml:"cache_dir_prefix" json:"cache_dir_prefix" yaml:"cache_dir_prefix"`
	// ReapDirPrefix 本地收尸账本目录（不是续跑）
	ReapDirPrefix string `toml:"reap_dir_prefix" json:"reap_dir_prefix" yaml:"reap_dir_prefix"`
	// 是否启用脚本完整性校验, 通过编译时嵌入的脚本 hash 来校验脚本的完整性, 防止脚本被篡改
	IsVerifyScriptIntegrity bool `toml:"is_verify_script_integrity" json:"is_verify_script_integrity" yaml:"is_verify_script_integrity"`

	// 日志记录器，用于记录脚本执行的日志信息
	log *zerolog.Logger
	// 脚本完整性管理器，用于校验脚本的完整性
	integrityManager *ScriptIntegrityManager

	// 当前正在执行中的命令列表，key 为 workDir（通常等于 task_id）
	runningCommands map[string]*ExecuteScriptRequest
	cmdMu           sync.RWMutex
}

func (e *ScriptExcutor) Init() error {
	e.log = log.Sub(e.Name())
	e.integrityManager = NewScriptIntegrityManager(e.ScriptDirPrefix, e.IsVerifyScriptIntegrity)
	if strings.TrimSpace(e.ReapDirPrefix) == "" {
		e.ReapDirPrefix = "data/reap"
	}
	if strings.TrimSpace(e.CacheDirPrefix) == "" {
		e.CacheDirPrefix = "cache"
	}
	e.ReapOnStart()
	return nil
}

func (e *ScriptExcutor) Name() string {
	return APP_NAME
}

// logger 返回**永远非 nil** 的日志器 ✓。
//
// 为什么需要 ✓（2026-10-07 真实踩到 ✗）：`e.log` 只在 `Init()` 里赋值 ✓，
// 而 `Init()` 由 IOC 容器在"加载配置"时调用 ✓ ⇒ 若某条路径（如早期的单测）
// **没有走 IOC 完整初始化** ✗，`e.log` 就是 nil ✗ ⇒ 第一次 `e.logger().Info()`
// 直接 **空指针 panic** ✗，还会把整个测试包的信号一起带走 ✗。
// 用 nop logger 兜底 ⇒ **失败依旧响亮**（返回真实错误 ✓），但不会再因"日志器没准备好"崩 ✗。
func (e *ScriptExcutor) logger() *zerolog.Logger {
	if e.log != nil {
		return e.log
	}
	nop := zerolog.Nop()
	return &nop
}

// ExecuteScript 执行脚本的核心方法，接受一个 ExecuteScriptRequest 请求，返回一个 ExecutionResult 结果
func (e *ScriptExcutor) ExecuteScript(ctx context.Context, in *ExecuteScriptRequest) (*ExecutionResult, error) {
	// 确保工作目录前缀, 避免脚本执行在不安全的目录下, 同时也方便清理执行结果
	in = in.WithWorkspacePrefix(e.WorkDirPrefix)

	// 确保共享目录前缀, 避免脚本执行在不安全的目录下, 同时也方便清理执行结果
	in = in.WithSharedPrefix(e.SharedDirPrefix)

	// 确保工作目录存在
	if err := e.ensureWorkDir(in.workDir); err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Str("work_dir", in.workDir).Err(err).Msg("创建工作目录失败")
		return nil, err
	}
	// 确保共享目录存在
	if err := e.ensureSharedDir(in.sharedDir); err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Str("shared_dir", in.sharedDir).Err(err).Msg("创建共享目录失败")
		return nil, err
	}

	// 确保输出文件存在
	outputFile := filepath.Join(in.workDir, in.outputFile)
	if err := e.ensureOutputFile(outputFile); err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Str("output_file", outputFile).Err(err).Msg("创建输出文件失败")
		return nil, err
	}

	// 确保元数据存在
	if in.metadata == nil {
		refTask := ""
		if in.tags != nil {
			refTask = strings.TrimSpace(in.tags["task_id"])
		}
		in.metadata = &CommandMetadata{
			ID:        generateID(),
			CreatedBy: getCurrentUser(),
			CreatedAt: time.Now(),
			WorkDir:   in.workDir,
			EnvVars:   in.envVars,
			Timeout:   in.timeout,
			Tags:      in.tags,
			RefTask:   refTask,
		}
	}

	// zerolog 的用法
	e.logger().Info().Str("task_id", in.metadata.ID).Str("script_path", in.ScriptPath).Msg("准备执行脚本")

	// 脚本路径消毒
	scriptPath := e.WithPrefixScripPath(in.ScriptPath)
	fullScriptPath, err := e.sanitizeScriptPath(scriptPath)
	if err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Str("script_path", scriptPath).Err(err).Msg("脚本路径验证失败")
		return nil, err
	}
	e.logger().Info().Str("task_id", in.metadata.ID).Str("full_script_path", fullScriptPath).Msg("脚本路径验证成功")

	// 校验脚本完整性
	if err := e.integrityManager.VerifyScript(fullScriptPath); err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Str("script_path", fullScriptPath).Err(err).Msg("脚本完整性校验失败")
		return nil, fmt.Errorf("脚本完整性校验失败: %v", err)
	}

	// 构建完整的shell命令
	shellArgs := []string{fullScriptPath}
	shellArgs = append(shellArgs, in.Args...)
	shellCommand := strings.Join(shellArgs, " ")

	e.logger().Info().Str("task_id", in.metadata.ID).Str("command", shellCommand).Msg("脚本执行命令")

	// 注入标准变量
	if err := e.InjectEnv(in); err != nil {
		e.logger().Error().Str("task_id", in.metadata.ID).Err(err).Msg("注入脚本环境失败")
		return nil, err
	}

	// 对象存储 workspace：执行前拉取
	if absShared, absErr := filepath.Abs(in.sharedDir); absErr == nil && strings.TrimSpace(absShared) != "" {
		if pullErr := MaybePullObjectWorkspace(absShared, in.envVars); pullErr != nil {
			e.logger().Error().Str("task_id", in.metadata.ID).Err(pullErr).Msg("对象存储 workspace 拉取失败")
			return nil, pullErr
		}
	}

	// 根据超时设置创建 context
	execCtx, cancel := context.WithCancel(ctx)
	if in.timeout > 0 {
		execCtx, cancel = context.WithTimeout(ctx, in.timeout)
		e.logger().Info().Str("task_id", in.metadata.ID).Dur("timeout", in.timeout).Msg("设置脚本执行超时时间")
	}
	in.execCancel = cancel
	defer cancel()

	// 创建命令
	cmd := exec.CommandContext(execCtx, "/bin/sh", "-c", shellCommand)
	cmd.Dir = in.workDir
	cmd.Env = in.buildEnv()
	// 根据参数设置进程组属性
	if in.createProcessGroup {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Setpgid: true, // 创建新的进程组
		}
	}

	// 根据参数设置自定义 Cancel 函数
	if in.useProcessGroupKill {
		cmd.Cancel = func() error {
			if cmd.Process == nil {
				return nil
			}
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		}
		grace := in.terminationGrace
		if grace <= 0 {
			grace = 30 * time.Second
		}
		cmd.WaitDelay = grace
	}

	in.cmd = cmd

	// 脚本执行生成调试脚本（避免被脚本内部的 git clone 等操作清空）
	if in.isDebugScriptEnabled() {
		if debugScriptPath, writeErr := in.WriteDebugScript(fullScriptPath, in.Args); writeErr != nil {
			e.logger().Warn().Str("task_id", in.metadata.ID).Err(writeErr).Msg("生成调试脚本失败")
		} else if debugScriptPath != "" {
			e.logger().Info().Str("task_id", in.metadata.ID).Str("debug_script", debugScriptPath).Msg("已生成调试脚本，可进入工作目录执行 ./debug.sh 进行调试")
		}
	}

	// 执行脚本，并且把结果写到输出到文件里面
	// 开始执行命令

	// 添加到运行中的命令列表中
	e.cmdMu.Lock()
	e.runningCommands[in.workDir] = in
	e.cmdMu.Unlock()
	defer func() {
		e.cmdMu.Lock()
		delete(e.runningCommands, in.workDir)
		e.cmdMu.Unlock()
	}()

	taskId := "unknown"
	if in.metadata != nil {
		taskId = in.metadata.ID
	}

	// 获取日志写入器
	logWriter, err := in.getLogWriter()
	if err != nil {
		e.logger().Error().Str("task_id", taskId).Err(err).Msg("创建日志写入器失败")
		return nil, err
	}
	defer func() {
		if closer, ok := logWriter.(io.Closer); ok {
			closer.Close()
		}
	}()

	// 命令的日志输出到制定的地方
	in.cmd.Stdout = logWriter
	in.cmd.Stderr = logWriter

	// 记录执行开始, 包括时间、工作目录、脚本路径和元数据等信息
	startTime := time.Now()
	logHeader := fmt.Sprintf("\n=== Execution Started ===\nTime: %s\nWorkDir: %s\nScript: %s\nMetadata: %s\n",
		startTime.Format("2006-01-02 15:04:05"),
		in.workDir,
		fullScriptPath,
		in.metadata.String(),
	)
	fmt.Fprint(logWriter, logHeader)
	fmt.Fprint(logWriter, "\n")

	// 执行命令
	e.logger().Info().Str("task_id", taskId).Msg("开始执行命令")
	if err := in.cmd.Start(); err != nil {
		e.logger().Error().Str("task_id", taskId).Err(err).Msg("启动命令失败")
		return nil, err
	}
	if in.cmd.Process != nil {
		e.writeReap(taskId, in.cmd.Process.Pid, in.workDir)
	}
	err = in.cmd.Wait()
	e.deleteReap(taskId)
	endTime := time.Now()
	duration := endTime.Sub(startTime)

	// 构建执行结果
	result := &ExecutionResult{
		Command:   fullScriptPath,
		StartTime: startTime,
		EndTime:   &endTime,
		Duration:  duration,
		Metadata:  in.metadata,
	}

	if err != nil {
		if in.canceled {
			result.Canceled = true
			if result.Message == "" {
				result.Message = "canceled"
			}
		}
		if in.cmd.ProcessState != nil && in.cmd.ProcessState.ExitCode() == -1 {
			e.logger().Error().Str("task_id", taskId).Dur("duration", duration).Dur("timeout", in.timeout).Err(err).Msg("命令执行超时")
		} else {
			e.logger().Error().Str("task_id", taskId).Dur("duration", duration).Err(err).Msg("命令执行失败")
		}

		// 错误信息
		result.Error = err.Error()
		if in.cmd.ProcessState != nil {
			result.ExitCode = in.cmd.ProcessState.ExitCode()
		} else {
			result.ExitCode = -1
		}
	} else {
		e.logger().Info().Str("task_id", taskId).Dur("duration", duration).Msg("命令执行成功")
		result.ExitCode = 0
	}

	applyExitCodeSemantics(result)

	// 对象存储 workspace：成功后推送（deferred 也推，便于跨机续跑）
	if result.Success || result.Deferred {
		if absShared, absErr := filepath.Abs(in.sharedDir); absErr == nil && strings.TrimSpace(absShared) != "" {
			if pushErr := MaybePushObjectWorkspace(absShared, in.envVars); pushErr != nil {
				e.logger().Error().Str("task_id", taskId).Err(pushErr).Msg("对象存储 workspace 推送失败")
				if result.Success {
					result.Success = false
					result.Error = pushErr.Error()
					if err == nil {
						err = pushErr
					}
				}
			}
		}
	}

	// 解析脚本输出参数（无论成功或失败都收集）
	if outputParams, parseErr := ParseOutputParams(outputFile); parseErr == nil && len(outputParams) > 0 {
		result.OutputParams = outputParams
		e.logger().Info().Str("task_id", taskId).Bool("success", result.Success).Int("param_count", len(outputParams)).Msg("成功解析脚本输出参数")
	} else if parseErr != nil && !os.IsNotExist(parseErr) {
		e.logger().Warn().Str("task_id", taskId).Str("output_file", outputFile).Err(parseErr).Msg("解析输出参数文件失败")
	}

	// 保存执行结果(无论成功或失败都保存结果，方便后续查询和调试)
	e.logger().Debug().Str("task_id", taskId).Str("result_file", in.GetResultFilePath()).Msg("准备保存执行结果")
	if saveErr := in.saveResult(result); saveErr != nil {
		e.logger().Error().Str("task_id", taskId).Err(saveErr).Msg("保存执行结果失败")
	}

	// 记录执行结束
	logFooter := fmt.Sprintf("\n=== Execution Finished ===\nTime: %s\nDuration: %v\nSuccess: %t\nDeferred: %t\nExitCode: %d\nError: %v\n",
		endTime.Format("2006-01-02 15:04:05"),
		duration,
		result.Success,
		result.Deferred,
		result.ExitCode,
		err,
	)
	fmt.Fprint(logWriter, logFooter)
	return result, err
}

// applyExitCodeSemantics 平台保留退出码：0 成功 / 1 失败 / 2 重试 / 42 deferred / 43 skip / 44 门禁。
func applyExitCodeSemantics(result *ExecutionResult) {
	if result == nil {
		return
	}
	if result.Canceled {
		result.Success = false
		result.Deferred = false
		result.Retry = false
		result.ManualGate = false
		result.Skipped = false
		if result.Message == "" {
			result.Message = "canceled"
		}
		return
	}
	switch result.ExitCode {
	case 0:
		result.Success = true
		result.Deferred = false
		result.Retry = false
		result.ManualGate = false
	case 42:
		result.Success = true
		result.Deferred = true
		result.Retry = false
		result.ManualGate = false
		result.Error = ""
		if result.Message == "" {
			result.Message = "deferred: waiting for next schedule"
		}
	case 2:
		result.Success = false
		result.Deferred = false
		result.Retry = true
		result.ManualGate = false
	case 43:
		result.Success = true
		result.Skipped = true
		result.Deferred = false
		result.Retry = false
		result.ManualGate = false
		result.Error = ""
	case 44:
		result.Success = true
		result.Deferred = false
		result.Retry = false
		result.ManualGate = true
		result.Error = ""
		if result.Message == "" {
			result.Message = "manual gate: pending audit"
		}
	default:
		result.Success = false
		result.Deferred = false
		result.Retry = false
		result.ManualGate = false
	}
}

func (s *ScriptExcutor) GetWorkDirAbsPath(workDir string) (string, error) {
	// 如果是绝对路径，直接返回；如果是相对路径，基于工作目录前缀构建绝对路径
	if filepath.IsAbs(workDir) {
		return workDir, nil
	}
	return filepath.Abs(filepath.Join(s.WorkDirPrefix, workDir))
}

// GetSharedDirAbsPath mirrors WithSharedPrefix then resolves to an absolute path.
func (s *ScriptExcutor) GetSharedDirAbsPath(sharedDir string) (string, error) {
	rel := sharedDir
	if rel == "" {
		rel = s.SharedDirPrefix
	} else if !strings.HasPrefix(rel, s.SharedDirPrefix) {
		rel = s.SharedDirPrefix + "/" + rel
	}
	if filepath.IsAbs(rel) {
		return rel, nil
	}
	return filepath.Abs(rel)
}

// GetCacheDirAbsPath resolves agent-local durable cache root (or a subpath under it).
func (s *ScriptExcutor) GetCacheDirAbsPath(sub string) (string, error) {
	prefix := strings.TrimSpace(s.CacheDirPrefix)
	if prefix == "" {
		prefix = "cache"
	}
	rel := prefix
	sub = strings.TrimSpace(strings.TrimPrefix(sub, "/"))
	if sub != "" {
		rel = filepath.Join(prefix, sub)
	}
	if filepath.IsAbs(rel) {
		return rel, nil
	}
	return filepath.Abs(rel)
}

// saveResult 保存执行结果到文件
func (s *ExecuteScriptRequest) saveResult(result *ExecutionResult) error {
	if result == nil {
		return nil
	}

	resultPath := s.resultFile
	if !filepath.IsAbs(resultPath) {
		resultPath = filepath.Join(s.workDir, resultPath)
	}

	// 美化输出JSON
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal result: %v", err)
	}

	if err := os.WriteFile(resultPath, data, 0644); err != nil {
		return fmt.Errorf("failed to save result file: %v", err)
	}
	return nil
}

func (e *ScriptExcutor) InjectEnv(in *ExecuteScriptRequest) error {
	// 注入标准变量
	in.SetEnv("SCRIPT_DIR", e.ScriptDirPrefix)
	// 任务私有目录用 SCRIPT_WORKDIR，避免覆盖 Job 入参 workspace
	//（源码证据插件的 workspace=/workspace/shared/... 容器路径）。
	in.SetEnv("SCRIPT_WORKDIR", in.workDir)
	if _, hasWorkspace := in.envVars["WORKSPACE"]; !hasWorkspace {
		in.SetEnv("WORKSPACE", in.workDir)
	}

	// 共享目录绝对路径（与 WithSharedPrefix 后的 in.sharedDir 一致）
	if strings.TrimSpace(in.sharedDir) != "" {
		if absShared, err := filepath.Abs(in.sharedDir); err == nil {
			in.SetEnv("SHARED_DIR_ABS", absShared)
		}
	}

	// Agent 持久缓存根（BuildKit / 语言包）；跨流水线复用，不随 SharedDir GC
	if absCache, err := e.GetCacheDirAbsPath(""); err == nil {
		in.SetEnv("CACHE_DIR_ABS", absCache)
		_ = os.MkdirAll(absCache, 0o755)
	}

	// 创建 output.env 文件（用于脚本输出参数）
	outputEnvFile := filepath.Join(in.workDir, in.outputFile)
	// 创建空文件（如果已存在则清空）
	if f, err := os.Create(outputEnvFile); err == nil {
		f.Close()
		// 注入环境变量，让脚本可以直接使用
		in.SetEnv("OUTPUT_ENV_FILE", outputEnvFile)
	}
	if absOut, err := filepath.Abs(outputEnvFile); err == nil {
		in.SetEnv("OUTPUT_ENV_ABS", absOut)
	}

	if err := applyEnvFileVars(in); err != nil {
		return err
	}
	return nil
}

// ensureWorkDir 确保工作目录存在
func (e *ScriptExcutor) ensureWorkDir(workspace string) error {
	if workspace == "" {
		return fmt.Errorf("work directory cannot be empty")
	}

	if _, err := os.Stat(workspace); os.IsNotExist(err) {
		if err := os.MkdirAll(workspace, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (e *ScriptExcutor) ensureOutputFile(outputFile string) error {
	if outputFile == "" {
		return nil
	}

	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		f, err := os.Create(outputFile)
		if err != nil {
			return err
		}
		defer f.Close()
	}
	return nil
}

// ensureWorkDir 确保工作目录存在
func (e *ScriptExcutor) ensureSharedDir(sharedDir string) error {
	if sharedDir == "" {
		return nil
	}

	if _, err := os.Stat(sharedDir); os.IsNotExist(err) {
		if err := os.MkdirAll(sharedDir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (r *ScriptExcutor) WithPrefixScripPath(scriptName string) string {
	return r.ScriptDirPrefix + "/" + scriptName
}

// sanitizeScriptPath 脚本路径消毒, 确保脚本路径在指定的目录下，并且文件存在且可执行
func (s *ScriptExcutor) sanitizeScriptPath(scriptPath string) (string, error) {
	if strings.TrimSpace(scriptPath) == "" {
		return "", fmt.Errorf("script path cannot be empty")
	}

	// 确保脚本路径在工作目录内
	scriptFullPath := scriptPath
	if !filepath.IsAbs(scriptPath) {
		// 直接获取绝对路径
		fullPath, err := filepath.Abs(scriptPath)
		if err != nil {
			return "", fmt.Errorf("failed to get absolute path for script path %s: %v", scriptFullPath, err)
		}
		scriptFullPath = fullPath
	}

	// 检查文件是否存在
	if _, err := os.Stat(scriptFullPath); os.IsNotExist(err) {
		return "", fmt.Errorf("script file does not exist: %s", scriptFullPath)
	}

	// 检查文件是否可执行
	info, err := os.Stat(scriptFullPath)
	if err != nil {
		return "", fmt.Errorf("failed to get script file info: %v", err)
	}

	// 如果是脚本文件，确保它有执行权限
	if info.Mode().Perm()&0111 == 0 {
		// 尝试添加执行权限
		if err := os.Chmod(scriptFullPath, info.Mode()|0111); err != nil {
			return "", fmt.Errorf("script file is not executable and cannot be made executable: %v", err)
		}
	}

	return scriptFullPath, nil
}

// CancelByTaskID 终止正在执行的脚本（workDir 通常等于 task_id）。
func (e *ScriptExcutor) CancelByTaskID(taskID, mode string, grace time.Duration) bool {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false
	}
	e.cmdMu.RLock()
	in := e.runningCommands[taskID]
	if in == nil {
		for _, req := range e.runningCommands {
			if req != nil && req.tags != nil && req.tags["task_id"] == taskID {
				in = req
				break
			}
		}
	}
	e.cmdMu.RUnlock()
	if in == nil || in.cmd == nil {
		return false
	}
	force := strings.EqualFold(strings.TrimSpace(mode), "force")
	in.termMu.Lock()
	if in.terminating == "force" {
		in.termMu.Unlock()
		return true
	}
	if !force && in.terminating == "graceful" {
		in.termMu.Unlock()
		return true
	}
	if force {
		in.terminating = "force"
	} else {
		in.terminating = "graceful"
	}
	in.canceled = true
	in.termMu.Unlock()

	if force {
		if in.cmd.Process != nil {
			_ = syscall.Kill(-in.cmd.Process.Pid, syscall.SIGKILL)
		}
		if in.execCancel != nil {
			in.execCancel()
		}
		return true
	}
	if grace > 0 {
		in.terminationGrace = grace
		if in.cmd != nil {
			in.cmd.WaitDelay = grace
		}
	}
	if in.execCancel != nil {
		in.execCancel()
		return true
	}
	if in.cmd.Cancel != nil {
		_ = in.cmd.Cancel()
		return true
	}
	if in.cmd.Process != nil {
		_ = syscall.Kill(-in.cmd.Process.Pid, syscall.SIGTERM)
		return true
	}
	return false
}

func (e *ScriptExcutor) DumpRunningTaskIDs() []string {
	e.cmdMu.RLock()
	defer e.cmdMu.RUnlock()
	ids := make([]string, 0, len(e.runningCommands))
	seen := map[string]struct{}{}
	for workDir, req := range e.runningCommands {
		id := strings.TrimSpace(workDir)
		if req != nil && req.tags != nil {
			if tid := strings.TrimSpace(req.tags["task_id"]); tid != "" {
				id = tid
			}
		}
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}
