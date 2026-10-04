package kube

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) GetService(ctx context.Context, namespace, name string) (*corev1.Service, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("service name is required")
	}
	return c.client.CoreV1().Services(ns).Get(ctx, name, metav1.GetOptions{})
}

// ApplyServiceYAML 创建或更新 Service；更新时保留 ClusterIP。
func (c *Client) ApplyServiceYAML(ctx context.Context, namespace, manifestYAML string) (*corev1.Service, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	svc, err := parseServiceManifest(manifestYAML)
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = strings.TrimSpace(svc.Namespace)
	}
	if ns == "" {
		ns = "default"
	}
	svc.Namespace = ns
	existing, err := c.client.CoreV1().Services(ns).Get(ctx, svc.Name, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("get service %s/%s: %w", ns, svc.Name, err)
		}
		out, cerr := c.client.CoreV1().Services(ns).Create(ctx, svc, metav1.CreateOptions{})
		if cerr != nil {
			return nil, fmt.Errorf("create service %s/%s: %w", ns, svc.Name, cerr)
		}
		return out, nil
	}
	existing.Spec.Selector = svc.Spec.Selector
	existing.Spec.Type = svc.Spec.Type
	existing.Spec.Ports = svc.Spec.Ports
	out, uerr := c.client.CoreV1().Services(ns).Update(ctx, existing, metav1.UpdateOptions{})
	if uerr != nil {
		return nil, fmt.Errorf("update service %s/%s: %w", ns, svc.Name, uerr)
	}
	return out, nil
}
