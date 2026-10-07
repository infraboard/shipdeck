package kube

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
)

// PortForwardRequest 一次受管端口转发的目标与端口映射。
//
// 端口转发只能指向 **Pod**（不能指向 Service），所以要按标签选出 Pod。
// Selector 通常直接用 Service 的 selector（与工作负载一致）。
type PortForwardRequest struct {
	Namespace  string
	Selector   map[string]string
	PodName    string // 显式指定时优先（排障用）
	LocalPort  int
	RemotePort int
}

func (r PortForwardRequest) validate() error {
	if strings.TrimSpace(r.Namespace) == "" {
		return fmt.Errorf("namespace is required")
	}
	if r.LocalPort <= 0 || r.RemotePort <= 0 {
		return fmt.Errorf("local/remote port must be positive (local=%d remote=%d)", r.LocalPort, r.RemotePort)
	}
	if strings.TrimSpace(r.PodName) == "" && len(r.Selector) == 0 {
		return fmt.Errorf("需要 PodName 或 Selector 之一来定位转发目标 Pod")
	}
	return nil
}

// PortForwardTunnel 一个已在运行的受管隧道。
type PortForwardTunnel struct {
	localPort  int
	remotePort int
	podName    string

	stop     chan struct{}
	done     chan struct{}
	closeOne sync.Once

	mu  sync.Mutex
	err error
}

// LocalPort 本地监听端口（平台就是通过 127.0.0.1:LocalPort 访问集群内的服务）。
func (t *PortForwardTunnel) LocalPort() int { return t.localPort }

// PodName 实际转发到的 Pod。
func (t *PortForwardTunnel) PodName() string { return t.podName }

// Done 隧道结束（正常关闭或异常断开）时关闭。
func (t *PortForwardTunnel) Done() <-chan struct{} { return t.done }

// Err 隧道异常结束的原因（正常 Close 时为 nil）。
func (t *PortForwardTunnel) Err() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.err
}

// Close 关闭隧道（幂等）。
func (t *PortForwardTunnel) Close() {
	if t == nil {
		return
	}
	t.closeOne.Do(func() { close(t.stop) })
	select {
	case <-t.done:
	case <-time.After(3 * time.Second):
	}
}

// StartPortForward 建立一条受管端口转发。
//
// 为什么平台自己管而不是让运维手敲 kubectl port-forward：
// `port_forward` 暴露方式登记的地址是 127.0.0.1:<本地端口>，
// 没有隧道时探活必然失败 —— 表现为"组件装好了，设施却登记不上"（真实踩到）。
func (c *Client) StartPortForward(ctx context.Context, req PortForwardRequest) (*PortForwardTunnel, error) {
	if c == nil || c.client == nil || c.restconf == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	if err := req.validate(); err != nil {
		return nil, err
	}

	podName := strings.TrimSpace(req.PodName)
	if podName == "" {
		selected, err := c.findReadyPod(ctx, req.Namespace, req.Selector)
		if err != nil {
			return nil, err
		}
		podName = selected
	}

	roundTripper, upgrader, err := spdy.RoundTripperFor(c.restconf)
	if err != nil {
		return nil, fmt.Errorf("构建 SPDY 传输失败: %w", err)
	}
	// 必须用 RESTClient 生成**绝对** URL（含 apiserver 的 scheme+host）：
	// 手工拼一个只有 Path 的 URL 会让 SPDY 拨号变成 `dial tcp :0`（真实踩到）。
	pfReq := c.client.CoreV1().RESTClient().Post().
		Resource("pods").
		Namespace(req.Namespace).
		Name(podName).
		SubResource("portforward")
	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: roundTripper}, http.MethodPost, pfReq.URL())

	stop, ready := make(chan struct{}), make(chan struct{})
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	forwarder, err := portforward.New(dialer, []string{fmt.Sprintf("%d:%d", req.LocalPort, req.RemotePort)}, stop, ready, out, errOut)
	if err != nil {
		return nil, fmt.Errorf("创建端口转发失败: %w", err)
	}

	tunnel := &PortForwardTunnel{
		localPort:  req.LocalPort,
		remotePort: req.RemotePort,
		podName:    podName,
		stop:       stop,
		done:       make(chan struct{}),
	}
	go func() {
		defer close(tunnel.done)
		if err := forwarder.ForwardPorts(); err != nil {
			tunnel.mu.Lock()
			tunnel.err = fmt.Errorf("端口转发中断: %w (%s)", err, strings.TrimSpace(errOut.String()))
			tunnel.mu.Unlock()
		}
	}()

	// 等监听就绪：没有这一步，安装流程可能在隧道还没起来时就去探活，报一个假失败。
	select {
	case <-ready:
		return tunnel, nil
	case <-tunnel.done:
		// 最常见的失败是本地端口被占用：直接把可操作的建议写进错误里，
		// 否则调用方只能看到一句 SPDY/监听错误
		if err := tunnel.Err(); err != nil && strings.Contains(err.Error(), "address already in use") {
			return nil, fmt.Errorf("本地端口 %d 已被占用（换一个 local_*_port 参数，或先停掉占用它的进程）: %w", req.LocalPort, err)
		}
		return nil, fmt.Errorf("端口转发未就绪即结束: %v", tunnel.Err())
	case <-ctx.Done():
		tunnel.Close()
		return nil, ctx.Err()
	case <-time.After(20 * time.Second):
		tunnel.Close()
		return nil, fmt.Errorf("等待端口转发就绪超时（%d→%d，Pod %s）", req.LocalPort, req.RemotePort, podName)
	}
}

// findReadyPod 按标签选一个 Running 且 Ready 的 Pod。
//
// 优先 Ready：端口转发到还没起来的 Pod 会立刻断开，不如多等一轮。
func (c *Client) findReadyPod(ctx context.Context, ns string, selector map[string]string) (string, error) {
	pods, err := c.client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{
		LabelSelector: labels.SelectorFromSet(selector).String(),
	})
	if err != nil {
		return "", fmt.Errorf("列出 Pod 失败: %w", err)
	}
	type candidate struct {
		name  string
		ready bool
	}
	cands := make([]candidate, 0, len(pods.Items))
	for i := range pods.Items {
		pod := pods.Items[i]
		if pod.DeletionTimestamp != nil || pod.Status.Phase != corev1.PodRunning {
			continue
		}
		ready := false
		for _, cond := range pod.Status.Conditions {
			if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
				ready = true
			}
		}
		cands = append(cands, candidate{name: pod.Name, ready: ready})
	}
	if len(cands) == 0 {
		return "", fmt.Errorf("命名空间 %s 下没有 Running 的 Pod 匹配 %v（工作负载可能还没起来）", ns, selector)
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].ready != cands[j].ready {
			return cands[i].ready
		}
		return cands[i].name < cands[j].name
	})
	return cands[0].name, nil
}
