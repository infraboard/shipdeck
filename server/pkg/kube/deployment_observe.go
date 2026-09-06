package kube

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DeploymentConditionView Deployment 条件摘要。
type DeploymentConditionView struct {
	Type    string `json:"type" description:"类型"`
	Status  string `json:"status" description:"状态"`
	Reason  string `json:"reason,omitempty" description:"原因"`
	Message string `json:"message,omitempty" description:"说明信息"`
}

// WorkloadIssue 工作负载层问题（调度失败、副本异常等）。
type WorkloadIssue struct {
	Level   string `json:"level" description:"level"` // error | warn | info
	Source  string `json:"source,omitempty" description:"source"`
	Message string `json:"message" description:"说明信息"`
}

// DeploymentObservation K8s Deployment 观测快照。
type DeploymentObservation struct {
	Found               bool                      `json:"found" description:"found"`
	Namespace           string                    `json:"namespace" description:"所属空间 code"`
	Name                string                    `json:"name" description:"名称"`
	DesiredReplicas     int32                     `json:"desired_replicas" description:"期望副本数"`
	ReadyReplicas       int32                     `json:"ready_replicas" description:"ready replicas"`
	UpdatedReplicas     int32                     `json:"updated_replicas" description:"updated replicas"`
	AvailableReplicas   int32                     `json:"available_replicas" description:"available replicas"`
	UnavailableReplicas int32                     `json:"unavailable_replicas" description:"unavailable replicas"`
	Generation          int64                     `json:"generation" description:"generation"`
	ObservedGeneration  int64                     `json:"observed_generation" description:"observed generation"`
	Image               string                    `json:"image,omitempty" description:"image"`
	Strategy            string                    `json:"strategy,omitempty" description:"strategy"`
	RolloutComplete     bool                      `json:"rollout_complete" description:"rollout complete"`
	RolloutFailed       bool                      `json:"rollout_failed" description:"rollout failed"`
	Summary             string                    `json:"summary,omitempty" description:"summary"`
	Conditions          []DeploymentConditionView `json:"conditions,omitempty" description:"conditions"`
	Issues              []WorkloadIssue           `json:"issues,omitempty" description:"issues"`
	RecentEvents        []string                  `json:"recent_events,omitempty" description:"recent events"`
}

// ObserveDeployment 读取 Deployment 状态、条件与 Pod/事件问题。
func (c *Client) ObserveDeployment(ctx context.Context, namespace, name, labelSelector string) (*DeploymentObservation, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("deployment name is required")
	}

	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if IsDeploymentNotFound(err) {
			return &DeploymentObservation{
				Found:     false,
				Namespace: ns,
				Name:      name,
				Summary:   fmt.Sprintf("Deployment %s/%s 不存在", ns, name),
			}, nil
		}
		return nil, err
	}

	out := mapDeploymentObservation(dep)
	out.Issues = append(out.Issues, extractDeploymentConditionIssues(dep)...)
	out.Issues = append(out.Issues, c.collectPodIssues(ctx, ns, name, labelSelector)...)
	out.RecentEvents = c.collectDeploymentEvents(ctx, ns, name)
	out.Summary = buildDeploymentSummary(out)
	return out, nil
}

func mapDeploymentObservation(dep *appsv1.Deployment) *DeploymentObservation {
	desired := int32(1)
	if dep.Spec.Replicas != nil {
		desired = *dep.Spec.Replicas
	}
	image := ""
	if len(dep.Spec.Template.Spec.Containers) > 0 {
		image = dep.Spec.Template.Spec.Containers[0].Image
	}
	strategy := string(dep.Spec.Strategy.Type)
	conds := make([]DeploymentConditionView, 0, len(dep.Status.Conditions))
	for _, cond := range dep.Status.Conditions {
		conds = append(conds, DeploymentConditionView{
			Type:    string(cond.Type),
			Status:  string(cond.Status),
			Reason:  cond.Reason,
			Message: cond.Message,
		})
	}
	rollout := &DeploymentRolloutStatus{
		DesiredReplicas:   desired,
		ReadyReplicas:     dep.Status.ReadyReplicas,
		UpdatedReplicas:   dep.Status.UpdatedReplicas,
		AvailableReplicas: dep.Status.AvailableReplicas,
	}
	for _, cond := range dep.Status.Conditions {
		if cond.Type == appsv1.DeploymentProgressing && cond.Status == corev1.ConditionFalse && cond.Reason == "ProgressDeadlineExceeded" {
			rollout.Failed = true
		}
		if cond.Type == appsv1.DeploymentReplicaFailure && cond.Status == corev1.ConditionTrue {
			rollout.Failed = true
		}
	}
	rollout.Complete = deploymentRolloutComplete(dep)
	return &DeploymentObservation{
		Found:               true,
		Namespace:           dep.Namespace,
		Name:                dep.Name,
		DesiredReplicas:     desired,
		ReadyReplicas:       dep.Status.ReadyReplicas,
		UpdatedReplicas:     dep.Status.UpdatedReplicas,
		AvailableReplicas:   dep.Status.AvailableReplicas,
		UnavailableReplicas: dep.Status.UnavailableReplicas,
		Generation:          dep.Generation,
		ObservedGeneration:  dep.Status.ObservedGeneration,
		Image:               image,
		Strategy:            strategy,
		RolloutComplete:     rollout.Complete,
		RolloutFailed:       rollout.Failed,
		Conditions:          conds,
	}
}

func extractDeploymentConditionIssues(dep *appsv1.Deployment) []WorkloadIssue {
	if dep == nil {
		return nil
	}
	out := make([]WorkloadIssue, 0, 4)
	for _, cond := range dep.Status.Conditions {
		if cond.Status == corev1.ConditionTrue {
			continue
		}
		msg := strings.TrimSpace(cond.Message)
		if msg == "" {
			msg = cond.Reason
		}
		if msg == "" {
			continue
		}
		level := "warn"
		if cond.Type == appsv1.DeploymentReplicaFailure || cond.Reason == "ProgressDeadlineExceeded" {
			level = "error"
		}
		out = append(out, WorkloadIssue{
			Level:   level,
			Source:  "deployment/" + string(cond.Type),
			Message: msg,
		})
	}
	return out
}

func (c *Client) collectPodIssues(ctx context.Context, ns, deployName, labelSelector string) []WorkloadIssue {
	pods, err := c.ListPodsByDeployment(ctx, ns, deployName, labelSelector)
	if err != nil {
		return []WorkloadIssue{{
			Level:   "warn",
			Source:  "pods",
			Message: "列举 Pod 失败: " + err.Error(),
		}}
	}
	out := make([]WorkloadIssue, 0, len(pods))
	seen := map[string]struct{}{}
	for _, pod := range pods {
		msg := strings.TrimSpace(pod.StatusMessage)
		if pod.ContainerWaiting != "" {
			msg = strings.TrimSpace(pod.ContainerWaiting + ": " + msg)
		}
		if msg == "" && !pod.Ready && strings.EqualFold(pod.Phase, "Pending") {
			msg = "Pod 处于 Pending，可能调度失败或镜像拉取中"
		}
		if msg == "" {
			continue
		}
		key := pod.Name + "|" + msg
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		level := "warn"
		if strings.Contains(strings.ToLower(msg), "failed") ||
			strings.Contains(strings.ToLower(msg), "error") ||
			strings.Contains(strings.ToLower(msg), "unschedulable") ||
			strings.Contains(strings.ToLower(msg), "crashloop") {
			level = "error"
		}
		out = append(out, WorkloadIssue{
			Level:   level,
			Source:  "pod/" + pod.Name,
			Message: msg,
		})
	}
	return out
}

func (c *Client) collectDeploymentEvents(ctx context.Context, ns, name string) []string {
	if c == nil || c.client == nil {
		return nil
	}
	list, err := c.client.CoreV1().Events(ns).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=Deployment", name),
	})
	if err != nil || list == nil {
		return nil
	}
	type ev struct {
		at  time.Time
		msg string
	}
	items := make([]ev, 0, len(list.Items))
	for i := range list.Items {
		e := &list.Items[i]
		if e.Type != corev1.EventTypeWarning && !strings.Contains(strings.ToLower(e.Reason), "fail") {
			continue
		}
		msg := strings.TrimSpace(e.Message)
		if msg == "" {
			msg = e.Reason
		}
		if msg == "" {
			continue
		}
		items = append(items, ev{at: e.LastTimestamp.Time, msg: msg})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].at.After(items[j].at) })
	out := make([]string, 0, 5)
	for i := range items {
		if i >= 5 {
			break
		}
		out = append(out, items[i].msg)
	}
	return out
}

func buildDeploymentSummary(obs *DeploymentObservation) string {
	if obs == nil {
		return ""
	}
	if !obs.Found {
		return obs.Summary
	}
	if obs.RolloutFailed {
		for _, issue := range obs.Issues {
			if issue.Level == "error" && issue.Message != "" {
				return issue.Message
			}
		}
		return fmt.Sprintf("Deployment 滚动失败：%d/%d ready", obs.ReadyReplicas, obs.DesiredReplicas)
	}
	if obs.RolloutComplete {
		return fmt.Sprintf("Deployment 就绪：%d/%d replicas available", obs.AvailableReplicas, obs.DesiredReplicas)
	}
	return fmt.Sprintf("Deployment 滚动中：%d/%d ready, %d updated, %d unavailable",
		obs.ReadyReplicas, obs.DesiredReplicas, obs.UpdatedReplicas, obs.UnavailableReplicas)
}
