package kube

import (
	"context"
	"fmt"
	"io"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// PodLogOptions 拉取 Pod 日志参数。
type PodLogOptions struct {
	Namespace string
	PodName   string
	Container string
	TailLines *int64
	Follow    bool
}

// ExecOptions 进入容器执行 shell 参数。
type ExecOptions struct {
	Namespace string
	PodName   string
	Container string
	Command   []string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	TTY       bool
	SizeQueue remotecommand.TerminalSizeQueue
}

// DeletePod 删除 Pod（常用于重启实例）。
func (c *Client) DeletePod(ctx context.Context, namespace, name string) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("pod name is required")
	}
	return c.client.CoreV1().Pods(ns).Delete(ctx, name, metav1.DeleteOptions{})
}

// StreamPodLogs 返回 Pod 日志流；调用方负责 Close。
func (c *Client) StreamPodLogs(ctx context.Context, opts PodLogOptions) (io.ReadCloser, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(opts.Namespace)
	if ns == "" {
		ns = "default"
	}
	pod := strings.TrimSpace(opts.PodName)
	if pod == "" {
		return nil, fmt.Errorf("pod name is required")
	}

	req := c.client.CoreV1().Pods(ns).GetLogs(pod, &corev1.PodLogOptions{
		Container: strings.TrimSpace(opts.Container),
		TailLines: opts.TailLines,
		Follow:    opts.Follow,
	})
	return req.Stream(ctx)
}

// ExecPod 在容器内执行命令（SPDY）。
func (c *Client) ExecPod(ctx context.Context, opts ExecOptions) error {
	if c == nil || c.client == nil || c.restconf == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(opts.Namespace)
	if ns == "" {
		ns = "default"
	}
	pod := strings.TrimSpace(opts.PodName)
	if pod == "" {
		return fmt.Errorf("pod name is required")
	}
	container := strings.TrimSpace(opts.Container)
	cmd := opts.Command
	if len(cmd) == 0 {
		cmd = []string{"/bin/sh"}
	}

	req := c.client.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(pod).
		Namespace(ns).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: container,
			Command:   cmd,
			Stdin:     opts.Stdin != nil,
			Stdout:    opts.Stdout != nil,
			Stderr:    opts.Stderr != nil,
			TTY:       opts.TTY,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(c.restconf, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("new spdy executor: %w", err)
	}
	return exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:             opts.Stdin,
		Stdout:            opts.Stdout,
		Stderr:            opts.Stderr,
		Tty:               opts.TTY,
		TerminalSizeQueue: opts.SizeQueue,
	})
}

// ProxyPodHTTP 经 kube-apiserver 访问 Pod HTTP。port 空则用 Pod 声明的第一个容器端口。
func (c *Client) ProxyPodHTTP(ctx context.Context, namespace, podName, port, path string) (int, []byte, error) {
	if c == nil || c.client == nil {
		return 0, nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = "default"
	}
	podName = strings.TrimSpace(podName)
	if podName == "" {
		return 0, nil, fmt.Errorf("pod name is required")
	}
	resource := podName
	if p := strings.TrimSpace(port); p != "" {
		resource = podName + ":" + p
	}
	path = strings.TrimPrefix(strings.TrimSpace(path), "/")
	if path == "" {
		path = "healthz"
	}
	if ctx == nil {
		ctx = context.Background()
	}
	result := c.client.CoreV1().RESTClient().Get().
		Namespace(ns).
		Resource("pods").
		Name(resource).
		SubResource("proxy").
		Suffix(path).
		Do(ctx)
	status := 0
	result.StatusCode(&status)
	raw, err := result.Raw()
	return status, raw, err
}
