package apprelease

import (
	"context"
	"strings"
)

// ExecutionTerminalOutcome 执行面终态 → 发版单阶段映射（C4）
type ExecutionTerminalOutcome string

const (
	// ExecutionTerminalVerified Program/独立 Session 办结成功 → 阶段 verified（不自动 passed）
	ExecutionTerminalVerified ExecutionTerminalOutcome = "verified"
	// ExecutionTerminalFailed 失败或取消 → 阶段 failed
	ExecutionTerminalFailed ExecutionTerminalOutcome = "failed"
)

// SyncExecutionTerminalRequest 由 release_session / release_program 在终态时回调
type SyncExecutionTerminalRequest struct {
	ApplicationReleaseId string
	Namespace            string
	ReleaseProgramId     string
	ReleaseSessionId     string
	Outcome              ExecutionTerminalOutcome
	Operator             string
}

type ExecutionTerminalSyncer func(context.Context, *SyncExecutionTerminalRequest) error

var executionTerminalSyncer ExecutionTerminalSyncer

// SetExecutionTerminalSyncer 由 apprelease/impl.Init 注册，避免包循环依赖
func SetExecutionTerminalSyncer(fn ExecutionTerminalSyncer) {
	executionTerminalSyncer = fn
}

// SyncExecutionTerminal 供执行面包调用；未注册或无 application_release_id 时 noop
func SyncExecutionTerminal(ctx context.Context, in *SyncExecutionTerminalRequest) {
	if executionTerminalSyncer == nil || in == nil {
		return
	}
	if strings.TrimSpace(in.ApplicationReleaseId) == "" {
		return
	}
	_ = executionTerminalSyncer(ctx, in)
}
