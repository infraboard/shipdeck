package kube

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EnsureNamespace 幂等地确保命名空间存在。
//
// 为什么安装流程要管这个：系统组件的落点是安装参数决定的（可能是全新的命名空间），
// 若要求运维先手工 `kubectl create ns`，那"点一下安装"就不成立了 ——
// 而且失败信息会是一句不易关联的 `namespaces "xxx" not found`。
func (c *Client) EnsureNamespace(ctx context.Context, name string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(name)
	if ns == "" {
		return fmt.Errorf("namespace is required")
	}
	_, err := c.client.CoreV1().Namespaces().Get(ctx, ns, metav1.GetOptions{})
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return err
	}
	_, err = c.client.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: ns,
			Labels: map[string]string{
				// 标出这是平台为系统组件创建并管理的命名空间
				"shipdeck.io/managed-by": "system-component",
			},
		},
	}, metav1.CreateOptions{})
	if apierrors.IsAlreadyExists(err) {
		return nil
	}
	return err
}
