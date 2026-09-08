package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// WorkspaceAnchorSetter 原子写入 workspace 锚点（仅当尚空时）。
type WorkspaceAnchorSetter interface {
	TrySetWorkspaceAnchor(ctx context.Context, pipelineID, agentID string) (set bool, err error)
}

// affinityDecision ResolveWorkspaceAffinity 结果。
type affinityDecision struct {
	Defer bool
	NeedAnchor bool
	// Soft 对象存储后端：偏好同机，失败可降级自由调度。
	Soft bool
}

// EffectiveWorkspaceAffinity 计算步骤有效亲和策略。
// 返回 none | pipeline | same_as:<node>。
func EffectiveWorkspaceAffinity(p *PipelineTask, t *task.Task) (string, error) {
	if t == nil {
		return string(WORKSPACE_AFFINITY_NONE), nil
	}
	raw := NormalizeStepWorkspaceAffinity(t.WorkspaceAffinity)
	pipeDefault := WORKSPACE_AFFINITY_NONE
	if p != nil && p.RunPipelineRequest != nil {
		pipeDefault = NormalizeWorkspaceAffinity(p.WorkspaceAffinity)
	}

	switch {
	case raw == string(WORKSPACE_AFFINITY_NONE):
		if t.UsesWorkspace {
			return "", fmt.Errorf("uses_workspace=true 与 workspace_affinity=none 互斥")
		}
		return string(WORKSPACE_AFFINITY_NONE), nil
	case raw == string(WORKSPACE_AFFINITY_PIPELINE):
		return string(WORKSPACE_AFFINITY_PIPELINE), nil
	case strings.HasPrefix(raw, WorkspaceAffinitySameAsPrefix):
		return raw, nil
	case raw == "":
		if t.UsesWorkspace {
			return string(WORKSPACE_AFFINITY_PIPELINE), nil
		}
		if pipeDefault == WORKSPACE_AFFINITY_PIPELINE {
			return string(WORKSPACE_AFFINITY_PIPELINE), nil
		}
		return string(WORKSPACE_AFFINITY_NONE), nil
	default:
		return "", fmt.Errorf("unsupported workspace_affinity %q", t.WorkspaceAffinity)
	}
}

// AffinityGroupRequiresLocalNS sticky 组含任一非平台资格步 → 整组仅本空间（§5.5.4）。
func AffinityGroupRequiresLocalNS(p *PipelineTask) bool {
	if p == nil {
		return false
	}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		eff, err := EffectiveWorkspaceAffinity(p, t)
		if err != nil || eff == string(WORKSPACE_AFFINITY_NONE) {
			continue
		}
		if !taskStampedPlatformEligible(t) {
			return true
		}
	}
	return false
}

func taskStampedPlatformEligible(t *task.Task) bool {
	if t == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(t.Extras["platform_eligible"]), "true")
}

// MarkAffinityLocalOnly 将 sticky 组整组标记为禁平台选人。
func MarkAffinityLocalOnly(p *PipelineTask) {
	if p == nil || !AffinityGroupRequiresLocalNS(p) {
		return
	}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		eff, err := EffectiveWorkspaceAffinity(p, t)
		if err != nil || eff == string(WORKSPACE_AFFINITY_NONE) {
			continue
		}
		t.InitEmbeddedFields()
		if t.Extras == nil {
			t.Extras = map[string]string{}
		}
		t.Extras["platform_affinity_local_only"] = "true"
	}
}

// ResolveWorkspaceAffinity 在 RunTask 前写入 ScheduleAgent / 校验冲突；选锚单飞时 Defer。
// anchorFlightTaken：本批 Advance 是否已放行一个「无锚点 sticky 首步」。
func ResolveWorkspaceAffinity(p *PipelineTask, t *task.Task, anchorFlightTaken bool) (affinityDecision, error) {
	var d affinityDecision
	if p == nil || t == nil {
		return d, nil
	}
	MarkAffinityLocalOnly(p)
	soft := SoftWorkspaceAffinity(p)
	d.Soft = soft
	if soft {
		if err := ValidateWorkspaceObjectURI(p.WorkspaceObjectURI); err != nil {
			return d, err
		}
	}

	eff, err := EffectiveWorkspaceAffinity(p, t)
	if err != nil {
		return d, err
	}
	if eff == string(WORKSPACE_AFFINITY_NONE) {
		return d, nil
	}

	anchor := strings.TrimSpace(p.WorkspaceAnchorAgentId)
	manual := strings.TrimSpace(t.ScheduleAgent)

	if manual != "" {
		if !soft && anchor != "" && manual != anchor {
			return d, fmt.Errorf("schedule_agent=%s 与 workspace 锚点 %s 冲突", manual, anchor)
		}
		if strings.HasPrefix(eff, WorkspaceAffinitySameAsPrefix) {
			node := strings.TrimSpace(eff[len(WorkspaceAffinitySameAsPrefix):])
			up := p.getTaskByName(node)
			if up == nil {
				return d, fmt.Errorf("workspace_affinity same_as:%s 上游节点不存在", node)
			}
			upAgent := strings.TrimSpace(up.GetScheduledAgentId())
			if !soft && upAgent != "" && manual != upAgent {
				return d, fmt.Errorf("schedule_agent=%s 与 same_as:%s 实际 Agent %s 冲突", manual, node, upAgent)
			}
		}
		if anchor == "" {
			d.NeedAnchor = true
		}
		t.LogInfo(fmt.Sprintf("workspace affinity: 使用手工 schedule_agent=%s (eff=%s soft=%v)", manual, eff, soft))
		return d, nil
	}

	switch {
	case strings.HasPrefix(eff, WorkspaceAffinitySameAsPrefix):
		node := strings.TrimSpace(eff[len(WorkspaceAffinitySameAsPrefix):])
		up := p.getTaskByName(node)
		if up == nil {
			return d, fmt.Errorf("workspace_affinity same_as:%s 上游节点不存在", node)
		}
		upAgent := strings.TrimSpace(up.GetScheduledAgentId())
		if upAgent == "" {
			if soft {
				d.NeedAnchor = true
				t.LogInfo(fmt.Sprintf("workspace soft affinity: same_as:%s 上游未调度，自由调度 + 对象同步", node))
				return d, nil
			}
			return d, fmt.Errorf("workspace_affinity same_as:%s 上游尚未调度到 Agent", node)
		}
		t.ScheduleAgent = upAgent
		t.LogInfo(fmt.Sprintf("workspace affinity: same_as:%s → schedule_agent=%s soft=%v", node, upAgent, soft))
		return d, nil

	case eff == string(WORKSPACE_AFFINITY_PIPELINE):
		if anchor != "" {
			t.ScheduleAgent = anchor
			t.LogInfo(fmt.Sprintf("workspace affinity: pipeline sticky → schedule_agent=%s soft=%v", anchor, soft))
			return d, nil
		}
		// 硬亲和：选锚单飞；软亲和：允许并行（依赖对象存储同步）
		if !soft && anchorFlightTaken {
			d.Defer = true
			t.LogInfo("workspace affinity: 等待选锚首步完成，本轮推迟")
			return d, nil
		}
		d.NeedAnchor = true
		if soft {
			t.LogInfo("workspace soft affinity: 并行自由调度（对象存储同步）")
		} else {
			t.LogInfo("workspace affinity: sticky 组选锚首步，自由调度")
		}
		return d, nil
	}
	return d, nil
}

// EnsureWorkspaceAnchorFromTasks 若锚点为空，从已调度的 sticky 步骤回填（容量排队后补 Agent 等）。
func EnsureWorkspaceAnchorFromTasks(ctx context.Context, o *Orchestrator, p *PipelineTask) error {
	if p == nil || strings.TrimSpace(p.WorkspaceAnchorAgentId) != "" {
		return nil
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
			return RememberWorkspaceAnchor(ctx, o, p, id)
		}
		if id := strings.TrimSpace(t.ScheduleAgent); id != "" && t.Status.IsActive() {
			return RememberWorkspaceAnchor(ctx, o, p, id)
		}
	}
	return nil
}
func RememberWorkspaceAnchor(ctx context.Context, o *Orchestrator, p *PipelineTask, agentID string) error {
	agentID = strings.TrimSpace(agentID)
	if p == nil || agentID == "" {
		return nil
	}
	if cur := strings.TrimSpace(p.WorkspaceAnchorAgentId); cur != "" {
		return nil
	}
	if o != nil {
		if setter, ok := o.Pipelines.(WorkspaceAnchorSetter); ok {
			set, err := setter.TrySetWorkspaceAnchor(ctx, p.Id, agentID)
			if err != nil {
				return err
			}
			if set {
				p.WorkspaceAnchorAgentId = agentID
			}
			// !set：并发侧已写入；本内存对象在下次加载前可能仍空，由后续 Advance 再读库
			return nil
		}
	}
	p.WorkspaceAnchorAgentId = agentID
	if o == nil {
		return nil
	}
	return o.persistPipeline(ctx, p)
}
