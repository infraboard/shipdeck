package kube

import (
	"context"
	"fmt"
	appsv1 "k8s.io/api/apps/v1"
	"sort"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// 无法自愈的容器等待原因：出现这些就没必要等满超时了。
var blockedWaitingReasons = map[string]string{
	"CrashLoopBackOff":           "反复崩溃重启",
	"ImagePullBackOff":           "镜像拉取失败",
	"ErrImagePull":               "镜像拉取失败",
	"InvalidImageName":           "镜像名非法",
	"CreateContainerError":       "容器创建失败",
	"CreateContainerConfigError": "容器配置错误",
	"RunContainerError":          "容器启动失败",
}

// DeploymentBlockedReason 检查 Deployment 的 Pod 是否卡在**无法自愈**的状态。
//
// 为什么需要它：只看 Deployment 的副本数时，crashloop 的负载既不 Complete 也不 Failed，
// 门禁只能等满超时，最后丢出一句"等待就绪超时"——而真正的原因（镜像路径不对、
// 配置权限不足）在 Pod 里写得很清楚，却要人去翻。本函数把原因**提前**取出来。
//
// 返回空字符串表示没有发现卡死。
func (c *Client) DeploymentBlockedReason(ctx context.Context, ns, name string) (string, error) {
	if c == nil || c.client == nil {
		return "", fmt.Errorf("kubernetes client is nil")
	}
	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	if dep.Spec.Selector == nil || len(dep.Spec.Selector.MatchLabels) == 0 {
		return "", nil
	}
	pods, err := c.client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{
		LabelSelector: labels.SelectorFromSet(dep.Spec.Selector.MatchLabels).String(),
	})
	if err != nil {
		return "", err
	}

	// 只把**当前版本**（最新 ReplicaSet）的 Pod 当作判据。
	//
	// 为什么：滚动更新期间旧 ReplicaSet 的 Pod 仍然存在（旧模板的 Pod 可能正卡在
	// ImagePullBackOff），如果把它也算进来，就会把"新版本其实已经起来了"误判成失败，
	// 或者反过来让旧失败一直挡住新安装（真实踩到：修好镜像拉取策略后，
	// 旧 RS 那个拉不动的 Pod 仍在，安装被立即判失败）。
	currentHash := c.currentPodTemplateHash(ctx, dep)

	reasons := make([]string, 0, 2)
	for i := range pods.Items {
		pod := pods.Items[i]
		if currentHash != "" && pod.Labels[PodTemplateHashLabel] != currentHash {
			continue
		}
		reasons = append(reasons, blockedReasonsForPod(pod)...)
	}
	if len(reasons) == 0 {
		return "", nil
	}
	sort.Strings(reasons)
	if len(reasons) > 2 {
		reasons = reasons[:2]
	}
	return strings.Join(reasons, "；"), nil
}

// PodTemplateHashLabel ReplicaSet 给 Pod 打上的模板版本标签。
const PodTemplateHashLabel = "pod-template-hash"

// blockedReasonsForPod 单个 Pod 是否卡在**无法自愈**的状态（纯函数 ✓，便于用真实故障形态钉住 ✓）。
//
// ⚠️ **终态 Pod（`Failed` / `Succeeded`）一律不算"卡住"** ✗（2026-10-08 真实踩到 ✓）：
// 终态是**已经死掉**的对象 ✓，它不进副本数 ✓（ReplicaSet 只数非终态 Pod ✓）、
// 重启也不会复活它 ✓ —— 把它当成"负载卡死"是把**过去的事实**读成了**当下的状态** ✗。
//
// 真实代价 ✓：Docker Desktop 上一个被 `Evicted` 的残留 Pod（`apisix-…-6tv6k` ✓，
// `phase=Failed` + 容器 `terminated` + `lastTerminationState.exitCode=137` ✓）一直挂在
// Deployment 里，而 Deployment 本身 `ready=1/1 available=1` 完全健康 ✓；
// 门禁却因此把**健康**的 Deployment 判成"卡死"✗ ⇒ 网关**永远装不回去** ✗，
// 而唯一的绕过办法是手工 `kubectl delete pod` ✗（那是被禁止的 ✓）。
//
// 保留的信号不受影响 ✓：`CrashLoopBackOff` / `ImagePullBackOff` 是 `Waiting` ✓
// （非终态 ✓）；"上次退出码非 0"对**仍在跑/在重启**的 Pod 依然成立 ✓（`phase=Running` ✓）。
func blockedReasonsForPod(pod corev1.Pod) []string {
	if pod.Status.Phase == corev1.PodFailed || pod.Status.Phase == corev1.PodSucceeded {
		return nil
	}
	reasons := make([]string, 0, 2)
	for _, cs := range pod.Status.ContainerStatuses {
		if cs.State.Waiting != nil {
			reason := strings.TrimSpace(cs.State.Waiting.Reason)
			if desc, ok := blockedWaitingReasons[reason]; ok {
				reasons = append(reasons, fmt.Sprintf("Pod %s 容器 %s %s(%s): %s",
					pod.Name, cs.Name, desc, reason, strings.TrimSpace(cs.State.Waiting.Message)))
				continue
			}
		}
		// 已退出且非 0：给出最后一次退出原因
		if t := cs.LastTerminationState.Terminated; t != nil && t.ExitCode != 0 {
			reasons = append(reasons, fmt.Sprintf("Pod %s 容器 %s 上次退出码 %d: %s",
				pod.Name, cs.Name, t.ExitCode, strings.TrimSpace(t.Message)))
		}
	}
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodScheduled && cond.Status == corev1.ConditionFalse &&
			strings.TrimSpace(cond.Reason) != "" && cond.Reason != corev1.PodReasonUnschedulable {
			reasons = append(reasons, fmt.Sprintf("Pod %s 无法调度: %s %s", pod.Name, cond.Reason, strings.TrimSpace(cond.Message)))
		}
	}
	return reasons
}

// currentPodTemplateHash 取 Deployment **最新** ReplicaSet 的 pod-template-hash。
//
// 用 revision 注解判定"最新"：这是 k8s 自己的滚动记录，比"按创建时间猜"可靠。
// 取不到时返回空串，调用方退化为"看全部 Pod"（宁可少一点精确，也不要漏判真故障）。
func (c *Client) currentPodTemplateHash(ctx context.Context, dep *appsv1.Deployment) string {
	if c == nil || c.client == nil || dep == nil || dep.Spec.Selector == nil {
		return ""
	}
	rsList, err := c.client.AppsV1().ReplicaSets(dep.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labels.SelectorFromSet(dep.Spec.Selector.MatchLabels).String(),
	})
	if err != nil {
		return ""
	}
	bestRev, bestHash := -1, ""
	for i := range rsList.Items {
		rs := rsList.Items[i]
		if !metav1.IsControlledBy(&rs, dep) {
			continue
		}
		rev := 0
		if v := strings.TrimSpace(rs.Annotations["deployment.kubernetes.io/revision"]); v != "" {
			if n, convErr := strconv.Atoi(v); convErr == nil {
				rev = n
			}
		}
		if rev > bestRev {
			bestRev, bestHash = rev, rs.Labels[PodTemplateHashLabel]
		}
	}
	return bestHash
}
