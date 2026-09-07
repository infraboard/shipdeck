package pipeline

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// ShouldWorkspaceGC 按策略判断当前终态是否应回收 SharedDir。
func ShouldWorkspaceGC(p *PipelineTask) bool {
	if p == nil || !p.IsComplete() {
		return false
	}
	policy := NormalizeWorkspaceGC(p.WorkspaceGC)
	switch policy {
	case WORKSPACE_GC_RETAIN:
		return false
	case WORKSPACE_GC_ON_TERMINAL:
		return true
	default: // on_success
		return p.Status == STATUS_SUCCESS
	}
}

// ResolveWorkspaceGCAgent 解析应收到 GC 命令的 Agent（锚点或 sticky 步落点）。
func ResolveWorkspaceGCAgent(p *PipelineTask) string {
	if p == nil {
		return ""
	}
	if id := strings.TrimSpace(p.WorkspaceAnchorAgentId); id != "" {
		return id
	}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		eff, err := EffectiveWorkspaceAffinity(p, t)
		if err != nil || eff == string(WORKSPACE_AFFINITY_NONE) {
			continue
		}
		if id := strings.TrimSpace(t.GetScheduledAgentId()); id != "" {
			return id
		}
	}
	return ""
}

// TriggerWorkspaceGC 流水线终态后尽力删除锚点 Agent 上的 shared/<pipelineId>，并清理对象存储副本。
func TriggerWorkspaceGC(ctx context.Context, p *PipelineTask) {
	if !ShouldWorkspaceGC(p) {
		return
	}
	agentIDs := workspaceGCAgentIDs(p)
	for _, agentID := range agentIDs {
		if err := agent.GetService().WorkspaceGC(ctx, agentID, p.Id); err != nil {
			log.L().Warn().
				Str("pipeline_task_id", p.Id).
				Str("agent_id", agentID).
				Err(err).
				Msg("workspace gc dispatch failed")
			continue
		}
		log.L().Info().
			Str("pipeline_task_id", p.Id).
			Str("agent_id", agentID).
			Str("policy", string(NormalizeWorkspaceGC(p.WorkspaceGC))).
			Msg("workspace gc dispatched")
	}
	if SoftWorkspaceAffinity(p) {
		if uri := WorkspaceDriverFor(p).ObjectURI(p.Id); uri != "" {
			if err := deleteRemoteWorkspaceObject(ctx, uri); err != nil {
				log.L().Warn().Str("uri", uri).Err(err).Msg("workspace object delete failed")
			}
		}
	}
}

func workspaceGCAgentIDs(p *PipelineTask) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	add(ResolveWorkspaceGCAgent(p))
	if SoftWorkspaceAffinity(p) {
		for _, t := range p.Tasks {
			if t == nil {
				continue
			}
			eff, err := EffectiveWorkspaceAffinity(p, t)
			if err != nil || eff == string(WORKSPACE_AFFINITY_NONE) {
				continue
			}
			add(t.GetScheduledAgentId())
		}
	}
	return out
}

// deleteRemoteWorkspaceObject 控制面尽力 DELETE（与 Agent 同步协议一致的 http(s)）。
func deleteRemoteWorkspaceObject(ctx context.Context, uri string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || (resp.StatusCode >= 200 && resp.StatusCode < 300) {
		return nil
	}
	return fmt.Errorf("HTTP %d", resp.StatusCode)
}
