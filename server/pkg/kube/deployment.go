package kube

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// ApplyDeploymentRollout 更新镜像/副本/策略（由 K8s 控制器完成滚动或重建）。
//
// 补丁实现与创建/清单路径**共用** applyDeploymentSpec（一处实现）：
// 本函数只负责"从集群读回基准对象 + 写回"，不再自己抄一份镜像/策略规则。
func (c *Client) ApplyDeploymentRollout(ctx context.Context, opts DeploymentApplyOptions) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(opts.Namespace)
	if ns == "" {
		ns = "default"
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		return fmt.Errorf("deployment name is required")
	}
	image := strings.TrimSpace(opts.Image)
	if image == "" {
		return fmt.Errorf("image is required")
	}

	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("get deployment %s/%s: %w", ns, name, err)
	}

	if cn := strings.TrimSpace(opts.ContainerName); cn != "" {
		found := false
		for i := range dep.Spec.Template.Spec.Containers {
			if dep.Spec.Template.Spec.Containers[i].Name == cn {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("container %q not found in deployment %s/%s", cn, ns, name)
		}
	}

	applyDeploymentSpec(dep, opts)

	_, err = c.client.AppsV1().Deployments(ns).Update(ctx, dep, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("update deployment %s/%s: %w", ns, name, err)
	}
	return nil
}

// DeploymentRolloutStatus 滚动/重建进度。
type DeploymentRolloutStatus struct {
	DesiredReplicas   int32
	ReadyReplicas     int32
	UpdatedReplicas   int32
	AvailableReplicas int32
	Complete          bool
	Failed            bool
	Message           string
	// ImageSynced 运行中的 Pod 是否都已经是**期望镜像**。
	//
	// 为什么需要它：滚动更新期间，旧 Pod 仍然健康时 Deployment 的
	// available/ready 都等于期望值，于是 Complete 为 true ——
	// 但新版本可能连镜像都拉不下来（新 Pod ErrImagePull）。
	// 只看 Complete 会把"升级失败、旧版本还在顶"判成"升级成功"（真实踩到）。
	ImageSynced bool
}

// GetDeploymentRolloutStatus 读取 Deployment 滚动进度。
func (c *Client) GetDeploymentRolloutStatus(ctx context.Context, namespace, name string) (*DeploymentRolloutStatus, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := namespace
	if ns == "" {
		ns = "default"
	}
	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	desired := int32(1)
	if dep.Spec.Replicas != nil {
		desired = *dep.Spec.Replicas
	}
	out := &DeploymentRolloutStatus{
		DesiredReplicas:   desired,
		ReadyReplicas:     dep.Status.ReadyReplicas,
		UpdatedReplicas:   dep.Status.UpdatedReplicas,
		AvailableReplicas: dep.Status.AvailableReplicas,
	}

	for _, cond := range dep.Status.Conditions {
		if cond.Type == appsv1.DeploymentProgressing {
			if cond.Status == corev1.ConditionFalse && cond.Reason == "ProgressDeadlineExceeded" {
				out.Failed = true
				out.Message = cond.Message
			}
		}
		if cond.Type == appsv1.DeploymentReplicaFailure && cond.Status == corev1.ConditionTrue {
			out.Failed = true
			if out.Message == "" {
				out.Message = cond.Message
			}
		}
	}

	if out.Failed {
		return out, nil
	}

	out.Complete = deploymentRolloutComplete(dep)
	out.ImageSynced = deploymentImageSynced(ctx, c, dep)
	if out.Complete && !out.ImageSynced {
		// 关键区分：副本数够了，但跑的还是旧镜像 —— 对"升级"而言这不算成功
		out.Message = "副本数已满足，但运行中的 Pod 尚未更新到期望镜像（滚动未完成）"
		return out, nil
	}
	if out.Complete {
		out.Message = "deployment rollout complete"
	} else {
		out.Message = fmt.Sprintf("rolling %d/%d ready, %d updated",
			out.ReadyReplicas, out.DesiredReplicas, out.UpdatedReplicas)
	}
	return out, nil
}

// deploymentImageSynced 判断该 Deployment 的 Pod 是否都已使用期望镜像。
//
// 期望副本数 > 0 时，还必须**至少有一个** Pod 存在 —— 否则"刚创建、Pod 还没出现"
// 会被误判为"已同步"（那正是"升级还没开始就被判成功"的窗口）。
func deploymentImageSynced(ctx context.Context, c *Client, dep *appsv1.Deployment) bool {
	if dep == nil || dep.Spec.Selector == nil || len(dep.Spec.Selector.MatchLabels) == 0 {
		return false
	}
	if len(dep.Spec.Template.Spec.Containers) == 0 {
		return false
	}
	pods, err := c.client.CoreV1().Pods(dep.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labels.SelectorFromSet(dep.Spec.Selector.MatchLabels).String(),
	})
	if err != nil {
		// 查不到 Pod 时不武断认为同步（宁可多等一轮，也不要把失败当成功）
		return false
	}
	want := map[string]string{}
	for _, ctr := range dep.Spec.Template.Spec.Containers {
		want[ctr.Name] = ctr.Image
	}
	desired := int32(1)
	if dep.Spec.Replicas != nil {
		desired = *dep.Spec.Replicas
	}
	alive := int32(0)
	for i := range pods.Items {
		pod := pods.Items[i]
		if pod.DeletionTimestamp != nil {
			continue
		}
		alive++
		for _, ctr := range pod.Spec.Containers {
			if image, ok := want[ctr.Name]; ok && image != ctr.Image {
				return false
			}
		}
	}
	if desired > 0 && alive == 0 {
		return false
	}
	return true
}

func deploymentRolloutComplete(dep *appsv1.Deployment) bool {
	if dep == nil {
		return false
	}
	desired := int32(1)
	if dep.Spec.Replicas != nil {
		desired = *dep.Spec.Replicas
	}
	if desired == 0 {
		return dep.Status.UpdatedReplicas == 0
	}
	if dep.Status.UpdatedReplicas < desired {
		return false
	}
	if dep.Status.AvailableReplicas < desired {
		return false
	}
	for _, cond := range dep.Status.Conditions {
		if cond.Type == appsv1.DeploymentProgressing &&
			cond.Status == corev1.ConditionTrue &&
			cond.Reason == "NewReplicaSetAvailable" {
			return true
		}
	}
	return dep.Status.ReadyReplicas >= desired && dep.Status.UpdatedReplicas >= desired
}
