package kube

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// ApplyDeploymentOptions K8s Deployment 直驱参数。
type ApplyDeploymentOptions struct {
	Namespace      string
	Name           string
	Image          string
	ContainerName  string
	Replicas       *int32
	StrategyType   appsv1.DeploymentStrategyType
	MaxUnavailable *string
	MaxSurge       *string
	ExtraEnv       map[string]string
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
}

// ApplyDeploymentRollout 更新镜像/副本/策略（由 K8s 控制器完成滚动或重建）。
func (c *Client) ApplyDeploymentRollout(ctx context.Context, opts ApplyDeploymentOptions) error {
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

	containerIdx := 0
	if cn := strings.TrimSpace(opts.ContainerName); cn != "" {
		found := false
		for i := range dep.Spec.Template.Spec.Containers {
			if dep.Spec.Template.Spec.Containers[i].Name == cn {
				containerIdx = i
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("container %q not found in deployment %s/%s", cn, ns, name)
		}
	}
	dep.Spec.Template.Spec.Containers[containerIdx].Image = image
	mergeContainerEnv(&dep.Spec.Template.Spec.Containers[containerIdx], opts.ExtraEnv)

	if opts.Replicas != nil {
		dep.Spec.Replicas = opts.Replicas
	}

	strategyType := opts.StrategyType
	if strategyType == "" {
		strategyType = appsv1.RollingUpdateDeploymentStrategyType
	}
	dep.Spec.Strategy.Type = strategyType
	if strategyType == appsv1.RollingUpdateDeploymentStrategyType {
		if dep.Spec.Strategy.RollingUpdate == nil {
			dep.Spec.Strategy.RollingUpdate = &appsv1.RollingUpdateDeployment{}
		}
		if opts.MaxUnavailable != nil && strings.TrimSpace(*opts.MaxUnavailable) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxUnavailable))
			dep.Spec.Strategy.RollingUpdate.MaxUnavailable = &v
		}
		if opts.MaxSurge != nil && strings.TrimSpace(*opts.MaxSurge) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxSurge))
			dep.Spec.Strategy.RollingUpdate.MaxSurge = &v
		}
	}

	_, err = c.client.AppsV1().Deployments(ns).Update(ctx, dep, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("update deployment %s/%s: %w", ns, name, err)
	}
	return nil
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
	if out.Complete {
		out.Message = "deployment rollout complete"
	} else {
		out.Message = fmt.Sprintf("rolling %d/%d ready, %d updated",
			out.ReadyReplicas, out.DesiredReplicas, out.UpdatedReplicas)
	}
	return out, nil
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
