package kube

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// Client 基于 client-go 的 Kubernetes 客户端封装。
type Client struct {
	kubeconf *clientcmdapi.Config
	restconf *rest.Config
	client   *kubernetes.Clientset
}

// NewClientFromFile 从相对当前工作目录的 kubeconfig 文件创建客户端。
func NewClientFromFile(kubeConfPath string) (*Client, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(wd, kubeConfPath))
	if err != nil {
		return nil, err
	}
	return NewClient(string(raw))
}

// NewClient 从 kubeconfig YAML 创建客户端（支持 token / 客户端证书 / exec 等 client-go 标准认证）。
func NewClient(kubeConfigYaml string) (*Client, error) {
	kubeConfigYaml = strings.TrimSpace(kubeConfigYaml)
	if kubeConfigYaml == "" {
		return nil, fmt.Errorf("kubeconfig is empty")
	}

	kubeConf, err := clientcmd.Load([]byte(kubeConfigYaml))
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig: %w", err)
	}

	restConf, err := clientcmd.BuildConfigFromKubeconfigGetter("",
		func() (*clientcmdapi.Config, error) {
			return kubeConf, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("build rest config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(restConf)
	if err != nil {
		return nil, fmt.Errorf("new kubernetes clientset: %w", err)
	}

	return &Client{
		kubeconf: kubeConf,
		restconf: restConf,
		client:   clientset,
	}, nil
}

// NewClientFromCredential 支持：
// 1) kubeconfig YAML（可空 endpoint；非空时覆盖 cluster server）
// 2) endpoint + raw bearer token
func NewClientFromCredential(endpoint string, credential []byte) (*Client, error) {
	endpoint = strings.TrimSpace(endpoint)
	cred := strings.TrimSpace(string(credential))
	if cred == "" {
		return nil, fmt.Errorf("kubernetes credential is empty")
	}

	if looksLikeKubeconfig(cred) {
		cli, err := NewClient(cred)
		if err != nil {
			return nil, err
		}
		if endpoint != "" {
			if err := cli.overrideHost(endpoint); err != nil {
				return nil, err
			}
		}
		return cli, nil
	}

	if endpoint == "" {
		return nil, fmt.Errorf("api_endpoint is required when credential is a bearer token")
	}
	restConf := &rest.Config{
		Host:            strings.TrimRight(endpoint, "/"),
		BearerToken:     cred,
		TLSClientConfig: rest.TLSClientConfig{Insecure: true},
	}
	clientset, err := kubernetes.NewForConfig(restConf)
	if err != nil {
		return nil, fmt.Errorf("new kubernetes clientset: %w", err)
	}
	return &Client{restconf: restConf, client: clientset}, nil
}

func looksLikeKubeconfig(cred string) bool {
	return strings.Contains(cred, "apiVersion:") || strings.Contains(cred, "clusters:")
}

func (c *Client) overrideHost(endpoint string) error {
	if c == nil || c.restconf == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	c.restconf.Host = strings.TrimRight(endpoint, "/")
	clientset, err := kubernetes.NewForConfig(c.restconf)
	if err != nil {
		return fmt.Errorf("rebuild kubernetes clientset: %w", err)
	}
	c.client = clientset
	return nil
}

// Close 兼容旧调用；client-go Clientset 无需显式关闭。
func (c *Client) Close() {}

// Clientset 暴露底层 clientset，供内部扩展使用。
func (c *Client) Clientset() *kubernetes.Clientset {
	if c == nil {
		return nil
	}
	return c.client
}

// RESTConfig 暴露底层 rest.Config。
func (c *Client) RESTConfig() *rest.Config {
	if c == nil {
		return nil
	}
	return c.restconf
}

// ServerVersion 返回集群版本字符串（连通性探测）。
func (c *Client) ServerVersion() (string, error) {
	if c == nil || c.client == nil {
		return "", fmt.Errorf("kubernetes client is nil")
	}
	si, err := c.client.Discovery().ServerVersion()
	if err != nil {
		return "", err
	}
	return si.String(), nil
}

// GetVersion 调用 Discovery ServerVersion，映射为精简 VersionInfo。
func (c *Client) GetVersion(ctx context.Context) (*VersionInfo, error) {
	_ = ctx
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	si, err := c.client.Discovery().ServerVersion()
	if err != nil {
		return nil, err
	}
	return &VersionInfo{
		Major:      si.Major,
		Minor:      si.Minor,
		GitVersion: si.GitVersion,
		Platform:   si.Platform,
	}, nil
}

// PodContainerImage 是 kubelet 实际观测到的容器镜像（containerStatuses），不是 Pod spec 的期望镜像。
type PodContainerImage struct {
	Name    string
	Kind    string // app | init | ephemeral
	Image   string
	ImageID string
	Ready   bool
}

// Pod 精简字段（同步实例用）。
type Pod struct {
	Name             string
	UID              string
	Namespace        string
	NodeName         string
	Phase            string
	Ready            bool
	PodIP            string
	Image            string // 兼容旧逻辑：Spec.Containers[0].Image，代表期望态，不用于 artifact exposure
	ContainerImages  []PodContainerImage
	ContainerName    string
	ContainerPort    int32
	RestartCount     int
	StatusMessage    string
	ContainerWaiting string
	Labels           map[string]string
	// StartedAt 容器「最近一次启动时刻」（`running` / `terminated` / `lastState` 依次取，
	// 多容器取最早 ⇒ 见 `containerStartedAt`）。容器从没起来过（Pending / ContainerCreating）⇒ nil。
	StartedAt *time.Time
	// ReadyAt Pod Ready 条件 `lastTransitionTime`，**仅当条件为 True**（见 `podReadyAt`）。
	// 从未就绪（Pending / NotReady）⇒ nil。
	ReadyAt *time.Time
}

// ListPodsByDeployment 按 Deployment selector 列 Pod；失败则回退 labelSelector / app=<name>。
func (c *Client) ListPodsByDeployment(ctx context.Context, namespace, deployName, labelSelector string) ([]Pod, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	ns := namespace
	if ns == "" {
		ns = "default"
	}
	selector := strings.TrimSpace(labelSelector)
	if deployName != "" && selector == "" {
		if sel, err := c.deploymentSelector(ctx, ns, deployName); err == nil && sel != "" {
			selector = sel
		} else {
			selector = "app=" + deployName
		}
	}
	if selector == "" {
		return nil, fmt.Errorf("label selector is empty")
	}

	list, err := c.client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, err
	}
	out := make([]Pod, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, mapPod(&list.Items[i]))
	}
	return out, nil
}

func (c *Client) deploymentSelector(ctx context.Context, ns, name string) (string, error) {
	d, err := c.client.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	return metav1.FormatLabelSelector(d.Spec.Selector), nil
}

func mapPod(item *corev1.Pod) Pod {
	ready := false
	restartCount := 0
	containerName := ""
	waitingReason := ""
	statusMessage := item.Status.Message
	if statusMessage == "" {
		statusMessage = item.Status.Reason
	}
	for _, cs := range item.Status.ContainerStatuses {
		restartCount += int(cs.RestartCount)
		if containerName == "" {
			containerName = cs.Name
		}
		if cs.Ready {
			ready = true
		}
		if cs.State.Waiting != nil && waitingReason == "" {
			waitingReason = cs.State.Waiting.Reason
			if cs.State.Waiting.Message != "" {
				statusMessage = cs.State.Waiting.Message
			} else if cs.State.Waiting.Reason != "" {
				statusMessage = cs.State.Waiting.Reason
			}
		}
	}
	image := ""
	var containerPort int32
	if len(item.Spec.Containers) > 0 {
		image = item.Spec.Containers[0].Image
		if containerName == "" {
			containerName = item.Spec.Containers[0].Name
		}
		if len(item.Spec.Containers[0].Ports) > 0 {
			containerPort = item.Spec.Containers[0].Ports[0].ContainerPort
		}
	}
	// Pending / NotReady 的「卡在哪」全在异常条件里
	//（如 PodScheduled=False 的 "0/1 nodes are available: 1 Insufficient memory"）✓。
	// 没有这一步，实例列表的「说明」列只剩 "synced from kubernetes" ⇒ 用户看不出卡在哪 ✗。
	if statusMessage == "" {
		statusMessage = podBlockedMessage(item)
	}
	labels := item.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	return Pod{
		Name:             item.Name,
		UID:              string(item.UID),
		Namespace:        item.Namespace,
		NodeName:         item.Spec.NodeName,
		Phase:            string(item.Status.Phase),
		Ready:            ready && item.Status.Phase == corev1.PodRunning,
		PodIP:            item.Status.PodIP,
		Image:            image,
		ContainerImages:  podContainerImages(item),
		ContainerName:    containerName,
		ContainerPort:    containerPort,
		RestartCount:     restartCount,
		StatusMessage:    statusMessage,
		ContainerWaiting: waitingReason,
		Labels:           labels,
		StartedAt:        containerStartedAt(item),
		ReadyAt:          podReadyAt(item),
	}
}

// podContainerImages 从 kubelet 的 containerStatuses 取实际观测镜像（所有容器，含 sidecar / init / ephemeral）。
// 不能用 Pod spec 的第一个容器：那只是期望声明，不能证明实际拉起了什么。
func podContainerImages(item *corev1.Pod) []PodContainerImage {
	if item == nil {
		return nil
	}
	out := make([]PodContainerImage, 0, len(item.Status.ContainerStatuses)+len(item.Status.InitContainerStatuses)+len(item.Status.EphemeralContainerStatuses))
	add := func(statuses []corev1.ContainerStatus, kind string) {
		for _, cs := range statuses {
			out = append(out, PodContainerImage{
				Name:    cs.Name,
				Kind:    kind,
				Image:   cs.Image,
				ImageID: cs.ImageID,
				Ready:   cs.Ready,
			})
		}
	}
	add(item.Status.ContainerStatuses, "app")
	add(item.Status.InitContainerStatuses, "init")
	add(item.Status.EphemeralContainerStatuses, "ephemeral")
	return out
}

// containerStartedAt 取容器「最近一次启动时刻」（多容器取最早 ⇒ 实例"起跑"时刻）。
//
// 三个真实来源，按优先级（都不满足 ⇒ nil）：
//  1. `state.running.startedAt`       —— 容器正在运行 ⇒ 当前这次的启动时刻；
//  2. `state.terminated.startedAt`    —— 已退出（Completed / Error）⇒ 最后一次运行的启动时刻；
//  3. `lastState.terminated.startedAt` —— Waiting（CrashLoopBackOff / 重启中）⇒ 上一次运行的启动时刻。
//
// 只认第 1 条会把「已退出」和「反复重启」的实例都显示成"未启动" ✗（实例列表里明明有 Completed Pod）；
// 三条都没有（Pending / ContainerCreating，容器从没起来过）⇒ 返回 nil ✓，
// 由上层保留既有值、前端显示「未启动」⇒ 这才是真正的"卡在启动前" ✓。
func containerStartedAt(item *corev1.Pod) *time.Time {
	var earliest *time.Time
	for i := range item.Status.ContainerStatuses {
		t := containerStartTime(&item.Status.ContainerStatuses[i])
		if t == nil {
			continue
		}
		if earliest == nil || t.Before(*earliest) {
			earliest = t
		}
	}
	return earliest
}

func containerStartTime(cs *corev1.ContainerStatus) *time.Time {
	if cs == nil {
		return nil
	}
	if running := cs.State.Running; running != nil && !running.StartedAt.IsZero() {
		t := running.StartedAt.Time
		return &t
	}
	if terminated := cs.State.Terminated; terminated != nil && !terminated.StartedAt.IsZero() {
		t := terminated.StartedAt.Time
		return &t
	}
	if last := cs.LastTerminationState.Terminated; last != nil && !last.StartedAt.IsZero() {
		t := last.StartedAt.Time
		return &t
	}
	return nil
}

// podReadyAt 取 Pod Ready 条件的 `lastTransitionTime`；条件不为 True 时返回 nil。
// k8s 只在**具备 Ready 条件**时给出该时间（Pending Pod 可能连条件都没有 ⇒ nil）。
func podReadyAt(item *corev1.Pod) *time.Time {
	for i := range item.Status.Conditions {
		cond := item.Status.Conditions[i]
		if cond.Type != corev1.PodReady || cond.Status != corev1.ConditionTrue || cond.LastTransitionTime.IsZero() {
			continue
		}
		t := cond.LastTransitionTime.Time
		return &t
	}
	return nil
}

// podBlockedMessage 取「卡在哪」：Pod 条件里第一条异常（status != True）的 message。
// Pending（PodScheduled=False，如 Insufficient memory）与 NotReady（Ready=False）都会命中 ✓；
// 条件全为 True（健康 Pod）时返回空串 ✓。
func podBlockedMessage(item *corev1.Pod) string {
	for i := range item.Status.Conditions {
		cond := item.Status.Conditions[i]
		if cond.Status == corev1.ConditionTrue {
			continue
		}
		if msg := strings.TrimSpace(cond.Message); msg != "" {
			return msg
		}
	}
	return ""
}

// GetConfigMapOrSecretData 读取 CM/Secret data。
func (c *Client) GetConfigMapOrSecretData(ctx context.Context, ns, name string, secret bool) (map[string][]byte, error) {
	if c == nil || c.client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	if ns == "" {
		ns = "default"
	}
	if secret {
		obj, err := c.client.CoreV1().Secrets(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		out := make(map[string][]byte, len(obj.Data))
		for k, v := range obj.Data {
			out[k] = append([]byte(nil), v...)
		}
		return out, nil
	}
	obj, err := c.client.CoreV1().ConfigMaps(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(obj.Data))
	for k, v := range obj.Data {
		out[k] = []byte(v)
	}
	return out, nil
}
