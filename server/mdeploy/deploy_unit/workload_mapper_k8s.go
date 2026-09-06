package deployunit

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// MapK8sDeploymentObservation 将 K8s Deployment 观测映射为统一工作负载视图。
func MapK8sDeploymentObservation(unit *DeployUnit, obs *kube.DeploymentObservation) *WorkloadObserveResponse {
	basic := WorkloadBasicInfo{
		Name:          unit.Name,
		EnvName:       unit.EnvName,
		EnvironmentId: unit.EnvironmentId,
		Platform:      unit.Platform,
		Kind:          unit.Kind,
		Phase:         unit.Phase,
		PhaseMessage:  unit.PhaseMessage,
		ArtifactRef:   unit.WorkloadSpec.ArtifactRef,
		ArtifactTag:   unit.WorkloadSpec.ArtifactTag,
	}
	if unit.Target.K8sNamespace != "" {
		basic.RuntimeScope = strings.TrimSpace(unit.Target.K8sNamespace)
	} else {
		basic.RuntimeScope = "default"
	}

	out := &WorkloadObserveResponse{
		DeployUnitId: unit.Id,
		Basic:        basic,
		Runtime: WorkloadRuntimeView{
			Health: WORKLOAD_HEALTH_UNKNOWN,
		},
	}
	if obs == nil {
		out.Runtime.Summary = "未采集到目标侧工作负载"
		return out
	}

	out.PlatformPayload = &WorkloadPlatformPayload{K8s: obs}
	out.Runtime = mapK8sRuntime(obs)
	out.Conditions = mapK8sConditions(obs.Conditions)
	out.Issues = mapK8sIssues(obs.Issues)
	out.Issues = append(out.Issues, mapK8sEventIssues(obs.RecentEvents)...)

	if out.Runtime.Summary == "" {
		out.Runtime.Summary = buildUnifiedSummary(out.Runtime)
	}
	if msg := strings.TrimSpace(unit.PhaseMessage); msg != "" && out.Runtime.Health == WORKLOAD_HEALTH_UNKNOWN {
		out.Runtime.Summary = msg
	}
	return out
}

func mapK8sRuntime(obs *kube.DeploymentObservation) WorkloadRuntimeView {
	rt := WorkloadRuntimeView{
		Present:            obs.Found,
		ReadyCount:         int(obs.ReadyReplicas),
		DesiredCount:       int(obs.DesiredReplicas),
		UpdatedCount:       int(obs.UpdatedReplicas),
		AvailableCount:     int(obs.AvailableReplicas),
		UnavailableCount:   int(obs.UnavailableReplicas),
		RolloutComplete:    obs.RolloutComplete,
		RolloutFailed:      obs.RolloutFailed,
		PublishStrategy:    normalizePublishStrategy(obs.Strategy),
		PackageRef:         obs.Image,
		Generation:         obs.Generation,
		ObservedGeneration: obs.ObservedGeneration,
		Summary:            unifySummaryText(obs.Summary),
	}
	if obs.Found {
		rt.RuntimeRef = fmt.Sprintf("%s/%s", obs.Namespace, obs.Name)
	}
	rt.Health = deriveK8sHealth(obs)
	return rt
}

func deriveK8sHealth(obs *kube.DeploymentObservation) WorkloadHealth {
	if obs == nil || !obs.Found {
		return WORKLOAD_HEALTH_ABSENT
	}
	if obs.RolloutFailed {
		return WORKLOAD_HEALTH_FAILED
	}
	if obs.RolloutComplete {
		return WORKLOAD_HEALTH_HEALTHY
	}
	if obs.DesiredReplicas > 0 && obs.ReadyReplicas > 0 && obs.ReadyReplicas < obs.DesiredReplicas {
		return WORKLOAD_HEALTH_DEGRADED
	}
	if obs.DesiredReplicas > 0 && obs.ReadyReplicas == 0 {
		return WORKLOAD_HEALTH_PROGRESSING
	}
	return WORKLOAD_HEALTH_PROGRESSING
}

func normalizePublishStrategy(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rollingupdate", "rolling_update":
		return "rolling"
	case "recreate":
		return "recreate"
	default:
		if raw == "" {
			return "rolling"
		}
		return strings.ToLower(raw)
	}
}

func unifySummaryText(s string) string {
	s = strings.TrimSpace(s)
	replacer := strings.NewReplacer(
		"Deployment ", "工作负载 ",
		"deployment ", "工作负载 ",
		"deployment", "工作负载",
	)
	return replacer.Replace(s)
}

func buildUnifiedSummary(rt WorkloadRuntimeView) string {
	if !rt.Present {
		return "目标侧工作负载不存在"
	}
	if rt.RolloutFailed {
		return fmt.Sprintf("发布失败：就绪 %d / 期望 %d", rt.ReadyCount, rt.DesiredCount)
	}
	if rt.RolloutComplete {
		return fmt.Sprintf("运行正常：就绪 %d / 期望 %d", rt.ReadyCount, rt.DesiredCount)
	}
	return fmt.Sprintf("发布进行中：就绪 %d / 期望 %d，已更新 %d", rt.ReadyCount, rt.DesiredCount, rt.UpdatedCount)
}

func mapK8sConditions(in []kube.DeploymentConditionView) []WorkloadObserveCondition {
	out := make([]WorkloadObserveCondition, 0, len(in))
	for _, c := range in {
		out = append(out, WorkloadObserveCondition{
			Type:    mapConditionType(c.Type),
			Status:  c.Status,
			Reason:  c.Reason,
			Message: c.Message,
		})
	}
	return out
}

func mapConditionType(k8sType string) string {
	switch k8sType {
	case "Available":
		return "available"
	case "Progressing":
		return "progressing"
	case "ReplicaFailure":
		return "replica_failure"
	default:
		return strings.ToLower(k8sType)
	}
}

func mapK8sIssues(in []kube.WorkloadIssue) []WorkloadObserveIssue {
	out := make([]WorkloadObserveIssue, 0, len(in))
	for _, item := range in {
		out = append(out, WorkloadObserveIssue{
			Level:    item.Level,
			Category: categorizeIssue(item),
			Source:   item.Source,
			Message:  item.Message,
		})
	}
	return out
}

func mapK8sEventIssues(events []string) []WorkloadObserveIssue {
	out := make([]WorkloadObserveIssue, 0, len(events))
	for _, msg := range events {
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		out = append(out, WorkloadObserveIssue{
			Level:    "warn",
			Category: ISSUE_CATEGORY_UNKNOWN,
			Source:   "event",
			Message:  msg,
		})
	}
	return out
}

func categorizeIssue(item kube.WorkloadIssue) WorkloadIssueCategory {
	src := strings.ToLower(item.Source + " " + item.Message)
	switch {
	case strings.Contains(src, "schedul"), strings.Contains(src, "pending"), strings.Contains(src, "unschedul"):
		return ISSUE_CATEGORY_SCHEDULING
	case strings.Contains(src, "rollout"), strings.Contains(src, "progress"), strings.Contains(src, "deployment/"):
		return ISSUE_CATEGORY_ROLLOUT
	case strings.Contains(src, "replica"), strings.Contains(src, "capacity"):
		return ISSUE_CATEGORY_CAPACITY
	case strings.Contains(src, "image"), strings.Contains(src, "pull"), strings.Contains(src, "crash"):
		return ISSUE_CATEGORY_RUNTIME
	case strings.Contains(src, "config"), strings.Contains(src, "mount"), strings.Contains(src, "volume"):
		return ISSUE_CATEGORY_CONFIG
	case strings.Contains(src, "network"), strings.Contains(src, "dns"):
		return ISSUE_CATEGORY_NETWORK
	default:
		return ISSUE_CATEGORY_UNKNOWN
	}
}

// BuildWorkloadObserveFromUnit 无平台观测时的兜底（VM/Lambda/Stack 未接入前）。
func BuildWorkloadObserveFromUnit(unit *DeployUnit, summary string) *WorkloadObserveResponse {
	basic := WorkloadBasicInfo{
		Name:          unit.Name,
		EnvName:       unit.EnvName,
		EnvironmentId: unit.EnvironmentId,
		Platform:      unit.Platform,
		Kind:          unit.Kind,
		Phase:         unit.Phase,
		PhaseMessage:  unit.PhaseMessage,
		ArtifactRef:   unit.WorkloadSpec.ArtifactRef,
		ArtifactTag:   unit.WorkloadSpec.ArtifactTag,
	}
	if summary == "" {
		summary = strings.TrimSpace(unit.PhaseMessage)
	}
	return &WorkloadObserveResponse{
		DeployUnitId: unit.Id,
		Basic:        basic,
		Runtime: WorkloadRuntimeView{
			Health:       WORKLOAD_HEALTH_UNKNOWN,
			Summary:      summary,
			ReadyCount:   unit.ReadyReplicas,
			DesiredCount: unit.DesiredReplicas,
			Present:      unit.Phase != PHASE_RELEASED && unit.Phase != PHASE_PENDING,
		},
	}
}
