package pipeline

import (
	"context"
	"strings"
)

// AfterPipelineTerminal 流水线进入终态后的可选钩子（由 blueprint 等上层注册）。
// 用于 RefBlueprintId 回写蓝图状态；未注册时无操作。
var AfterPipelineTerminal func(ctx context.Context, p *PipelineTask)

func notifyAfterTerminal(ctx context.Context, p *PipelineTask) {
	if p == nil || !p.IsComplete() {
		return
	}
	TriggerWorkspaceGC(ctx, p)
	if key := strings.TrimSpace(p.AdmissionKey); key != "" {
		if svc := TryService(); svc != nil {
			svc.KickAdmissionWait(ctx, key)
		}
	}
	if AfterPipelineTerminal == nil {
		return
	}
	if strings.TrimSpace(p.RefBlueprintId) == "" {
		return
	}
	AfterPipelineTerminal(ctx, p)
}
