package kube

import (
	"context"
	"fmt"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ScaleDeployment 调整 Deployment 副本数。
func (c *Client) ScaleDeployment(ctx context.Context, namespace, name string, replicas int32) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("deployment name is required")
	}

	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	dep.Spec.Replicas = &replicas
	_, err = c.client.AppsV1().Deployments(ns).Update(ctx, dep, metav1.UpdateOptions{})
	return err
}

// DeleteDeployment 删除 Deployment。
func (c *Client) DeleteDeployment(ctx context.Context, namespace, name string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("deployment name is required")
	}
	return c.client.AppsV1().Deployments(ns).Delete(ctx, name, metav1.DeleteOptions{})
}

// DeploymentExists 判断 Deployment 是否存在。
func (c *Client) DeploymentExists(ctx context.Context, namespace, name string) (bool, error) {
	if c == nil || c.client == nil {
		return false, fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return false, fmt.Errorf("deployment name is required")
	}
	_, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if IsDeploymentNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// RestartDeployment 通过更新 restartedAt 注解触发滚动重启。
func (c *Client) RestartDeployment(ctx context.Context, namespace, name string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("deployment name is required")
	}

	dep, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	if dep.Spec.Template.Annotations == nil {
		dep.Spec.Template.Annotations = map[string]string{}
	}
	dep.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = time.Now().Format(time.RFC3339)
	_, err = c.client.AppsV1().Deployments(ns).Update(ctx, dep, metav1.UpdateOptions{})
	return err
}
