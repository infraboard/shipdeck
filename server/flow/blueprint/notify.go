package blueprint

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/tools/diff"
)

func init() {
	// 挂到 pipeline 钩子，避免 pipeline→blueprint 包循环依赖
	pipeline.AfterPipelineTerminal = func(ctx context.Context, p *pipeline.PipelineTask) {
		NotifyPipelineTerminal(ctx, p)
	}
}

// PipelineTerminalEvent 流水线终态事件（由 pipeline 编排层回调）。
type PipelineTerminalEvent struct {
	BlueprintID    string
	PipelineTaskID string
	PlanKey        string
	Status         pipeline.STATUS
	Namespace      string
}

// PipelineTerminalHandler 蓝图侧处理流水线终态（impl 注册：Sync + ComputeStatus）。
type PipelineTerminalHandler func(ctx context.Context, ev PipelineTerminalEvent) error

var (
	terminalMu      sync.RWMutex
	terminalHandler PipelineTerminalHandler
)

// RegisterPipelineTerminalHandler 由 blueprint/impl 在启动时注册；可重复覆盖。
func RegisterPipelineTerminalHandler(h PipelineTerminalHandler) {
	terminalMu.Lock()
	defer terminalMu.Unlock()
	terminalHandler = h
}

// NotifyPipelineTerminal pipeline 在流水线进入终态且带 RefBlueprintId 时调用。
// handler 未注册时静默跳过。
func NotifyPipelineTerminal(ctx context.Context, p *pipeline.PipelineTask) {
	if p == nil || !p.IsComplete() {
		return
	}
	bpID := strings.TrimSpace(p.RefBlueprintId)
	if bpID == "" {
		return
	}
	terminalMu.RLock()
	h := terminalHandler
	terminalMu.RUnlock()
	if h == nil {
		return
	}
	ns := ""
	if p.RunPipelineRequest != nil {
		ns = strings.TrimSpace(p.Namespace)
	}
	var st pipeline.STATUS
	if p.PipelineTaskStatus != nil {
		st = p.Status
	}
	ev := PipelineTerminalEvent{
		BlueprintID:    bpID,
		PipelineTaskID: p.Id,
		PlanKey:        PlanKeyFromPipelineTask(p),
		Status:         st,
		Namespace:      ns,
	}
	defer func() {
		if r := recover(); r != nil {
			log.L().Error().Interface("panic", r).
				Str("blueprint_id", ev.BlueprintID).
				Str("pipeline_task_id", ev.PipelineTaskID).
				Msg("blueprint terminal handler panic")
			recordTerminalSyncFailed(ctx, ev, fmt.Errorf("panic: %v", r))
		}
	}()
	if err := h(ctx, ev); err != nil {
		log.L().Error().Err(err).
			Str("blueprint_id", ev.BlueprintID).
			Str("pipeline_task_id", ev.PipelineTaskID).
			Msg("blueprint terminal handler failed")
		recordTerminalSyncFailed(ctx, ev, err)
	}
}

// recordTerminalSyncFailed 终态回写失败可观测事件；event 服务未就绪时静默跳过。
func recordTerminalSyncFailed(ctx context.Context, ev PipelineTerminalEvent, cause error) {
	defer func() { _ = recover() }()
	msg := "blueprint terminal sync failed"
	if cause != nil {
		msg = cause.Error()
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ev.Namespace).
		SetLevel(diff.LevelError).
		SetType(event.TypeBlueprintTerminalSyncFailed).
		SetResourceKind(event.ResourceKindBlueprint).
		SetMessage(msg).
		SetLabel(event.LabelBlueprintID, ev.BlueprintID).
		SetLabel(event.LabelPipelineTaskID, ev.PipelineTaskID))
}
