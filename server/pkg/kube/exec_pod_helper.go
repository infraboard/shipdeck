package kube

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FindReadyPodForDeployment 按 Deployment 的选择器找一个 Running 且 Ready 的 Pod。
//
// 初始化步骤需要"进容器执行命令"，而 exec 只能针对 Pod；
// 从 Deployment 的 selector 反查是最稳的方式（不依赖 Service 名或实例记录）。
func (c *Client) FindReadyPodForDeployment(ctx context.Context, namespace, deployment string) (string, error) {
	if c == nil || c.client == nil {
		return "", fmt.Errorf("kubernetes client is nil")
	}
	dep, err := c.client.AppsV1().Deployments(namespace).Get(ctx, deployment, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	if dep.Spec.Selector == nil || len(dep.Spec.Selector.MatchLabels) == 0 {
		return "", fmt.Errorf("Deployment %s/%s 没有 selector，无法定位 Pod", namespace, deployment)
	}
	return c.findReadyPod(ctx, namespace, dep.Spec.Selector.MatchLabels)
}

// ExecInPod 在指定 Pod 里执行命令并返回 stdout。
//
// 与 ExecPod 的区别：这里**把输出收回来** —— 初始化步骤要靠输出判断幂等、
// 并从中提取密钥（Vault 的 unseal key / root token）。
func (c *Client) ExecInPod(ctx context.Context, namespace, podName string, command []string) (string, error) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	err := c.ExecPod(ctx, ExecOptions{
		Namespace: namespace,
		PodName:   podName,
		Command:   command,
		Stdout:    out,
		Stderr:    errOut,
	})
	if err != nil {
		return out.String(), fmt.Errorf("%w（stderr: %s）", err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}

// PodExists Pod 是否仍然存在（隧道复用前必须确认，否则会拿到"连得通但转发到已消失的 Pod"）。
func (c *Client) PodExists(ctx context.Context, namespace, podName string) (bool, error) {
	if c == nil || c.client == nil {
		return false, fmt.Errorf("kubernetes client is nil")
	}
	if _, err := c.client.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{}); err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
