// Package clusterproxy 定义**集群内动作的唯一入口**。
//
// 为什么需要它（架构升级的落点 ✓）：平台在概念上**高于** k8s 集群 ✓（1 平台 : N 环境 : 每环境多套 k8s ✓），
// 它**不能**假设自己看得见集群内部 ✗。此前 `traffic/backend_probe.go` 在**平台自己的网卡**上做 TCP 探测 ✗
// ⇒ 平台在集群外时，集群内地址必然被判"不可达" ✗ ⇒ 灰度上游不敢指向集群内地址 ✗ ⇒ 502 ✓
// （本会话整串故障的根因 ✓：**"谁在观测/谁在执行"从未被表达出来** ✗）。
//
// 设计要点（详见 docs/CLUSTER_AGENT_ARCHITECTURE.md ✓）：
//
//	· 所有集群内动作（probe / exec / apply / observe）都走本接口 ✓，调用方只依赖它 ✓；
//	· 实现可替换 ✓：v0 = 平台用已有 kube 凭据在集群内执行 ✓（今天即可用 ✓）；
//	              v1 = 走**集群内 agent** 通道 ✓（平台不再直连集群 ✓✓）。
//	⇒ 调用点从第一天就是对的 ✓，v0→v1 只是换实现，**不打补丁** ✓。
package clusterproxy

import (
	"context"
	"fmt"
	"strings"
)

// Target 一次集群内探测的目标。
type Target struct {
	// Address 期望态里写的地址：集群内用 <svc>.<ns>:<port>（推荐 ✓），也兼容 host:port 形态 ✓
	Address string
	// Protocol tcp（默认）/ http
	Protocol string
	// Path HTTP 探测路径（Protocol=http 时使用）
	Path string
}

// ProbeResult 探测结论。**必须由集群内视角给出** ✓。
type ProbeResult struct {
	Reachable bool   `json:"reachable"`
	Reason    string `json:"reason,omitempty"`
	// Viewpoint 结论来源（cluster=集群内判定 ✓ / host=平台本机判定 ✓）—— 便于排查"谁在观测" ✓
	Viewpoint string `json:"viewpoint"`
	// Detail 细节（Service/Endpoints 名称、端口、错误等 ✓）
	Detail string `json:"detail,omitempty"`
}

// HTTPRequest 一次**集群内** HTTP 调用（控制面语义 ✓：要回传状态码/响应体 ✓）。
//
// 为什么它也属于"集群内动作"（见 docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）：
// 平台对网关 **Admin API** 的调用，产品语义上就是"访问**环境集群内**的一个服务" ✓；
// 平台在集群外时**不可**本机直连 ✗ —— 否则只能靠受管隧道 ✗ / 给每个服务开 NodePort ✗
// （真实代价：端口漂移 ⇒ 502 ✗；平台本机判集群内地址 ⇒ 误判 ✗）。
type HTTPRequest struct {
	// URL 完整地址（集群内推荐 `<svc>.<ns>.svc:<port>` 或 ClusterIP ✓）
	URL string `json:"url"`
	// Method 默认 GET ✓
	Method string `json:"method,omitempty"`
	// Headers 请求头（如 `X-API-KEY` ✓）
	Headers map[string]string `json:"headers,omitempty"`
	// Host 覆写 `Host` 头 ✓（网关按 **Host 染色**分发路由 ✓：预发/灰度泳道靠它命中本泳道路由 ✓）。
	//
	// 为什么必须单独一个字段 ✗ 不能塞进 Headers ✓：Go 的 `net/http` **忽略** Header 里的 `Host` ✗
	// （写请求时只认 `req.Host` ✓）⇒ 塞 Headers 会被**静默丢掉** ✗ ⇒ 探活打到默认路由 ✗
	// （表现为"测的是别的泳道、还返回 200"✗ —— 比报错更难发现 ✗）。
	Host string `json:"host,omitempty"`
	// Body 请求体原文（JSON ✓）
	Body string `json:"body,omitempty"`
	// TimeoutS 超时（秒 ✓；<=0 用实现默认 ✓）
	TimeoutS int `json:"timeout_s,omitempty"`
}

// HTTPResponse 集群内调用的结果。**有响应 ≠ 成功** ✓ ⇒ 4xx/5xx 也**原样回传** ✓
// （否则"网关说 401（key 不对）"会被误判成"网关不可达" ✗）。
type HTTPResponse struct {
	StatusCode int                 `json:"status_code"`
	Header     map[string][]string `json:"header,omitempty"`
	Body       string              `json:"body,omitempty"`
}

// ExecRequest 集群内执行请求（命令/脚本 ✓）。
type ExecRequest struct {
	Namespace string            `json:"namespace"`
	Pod       string            `json:"pod,omitempty"`
	Command   []string          `json:"command"`
	Env       map[string]string `json:"env,omitempty"`
	TimeoutS  int               `json:"timeout_s,omitempty"`
}

// ExecResult 集群内执行结果。
type ExecResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
}

// ApplyResult 期望态下发结果。
type ApplyResult struct {
	Applied []string `json:"applied,omitempty"`
	Errors  []string `json:"errors,omitempty"`
}

// Ref 资源引用。
type Ref struct {
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name"`
	Kind      string `json:"kind,omitempty"`
}

// Observed 观测到的资源（JSON 形式，便于透传 ✓）。
type Observed struct {
	Kind    string `json:"kind"`
	Ref     Ref    `json:"ref"`
	Present bool   `json:"present"`
	// Ready 是否就绪（例如 Service 有可用 Endpoints ✓）
	Ready  bool           `json:"ready"`
	Detail string         `json:"detail,omitempty"`
	Raw    map[string]any `json:"raw,omitempty"`
}

// Executor 集群内动作的唯一入口 ✓。
type Executor interface {
	// Probe 判定"该地址从**集群内**是否可达" ✓。
	Probe(ctx context.Context, clusterID string, t Target) (*ProbeResult, error)
	// HTTP 在**集群内**发起一次 HTTP 调用并回传响应 ✓（控制面：网关 Admin API ✓）。
	HTTP(ctx context.Context, clusterID string, req HTTPRequest) (*HTTPResponse, error)
	// Exec 在集群内执行 ✓。
	Exec(ctx context.Context, clusterID string, in ExecRequest) (*ExecResult, error)
	// Apply 下发期望态 ✓。
	Apply(ctx context.Context, clusterID string, manifests []byte) (*ApplyResult, error)
	// Observe 观测资源 ✓。
	Observe(ctx context.Context, clusterID string, kind string, ref Ref) (*Observed, error)
}

// AddressKind 地址形态（决定"该由谁判定" ✓）。
type AddressKind int

const (
	// AddressClusterInternal 集群内地址：<svc>.<ns> / <svc>.<ns>.svc… / ClusterIP ✓
	// ⇒ **必须**由集群内视角判定 ✓（平台本机探测必然误判 ✗）
	AddressClusterInternal AddressKind = iota
	// AddressExternal 集群外地址（host.docker.internal / 公网 IP / 域名 ✓）⇒ 平台本机探测即可 ✓
	AddressExternal
)

// ClassifyAddress 判断地址属于集群内还是集群外（纯函数 ✓，可单测 ✓）。
//
// 判据（保守 ✓，避免把外部地址误判成集群内 ✗）：
//  1. 形如 `<svc>.<ns>` / `<svc>.<ns>.svc` / `<svc>.<ns>.svc.cluster.local` ⇒ 集群内 ✓
//  2. 形如 `10.x` / `172.16-31.x` / `192.168.x`（k8s 默认 ClusterIP 段 ✓）⇒ 集群内 ✓
//  3. 其余（host.docker.internal、公网、普通域名 ✓）⇒ 集群外 ✓
func ClassifyAddress(addr string) (AddressKind, error) {
	host, _, err := SplitHostPort(addr)
	if err != nil {
		return AddressExternal, err
	}
	if IsClusterDNSName(host) {
		return AddressClusterInternal, nil
	}
	if IsPrivateClusterIP(host) {
		return AddressClusterInternal, nil
	}
	return AddressExternal, nil
}

// ClassifyEndpoint 按 URL 形态判定地址归属（纯函数 ✓）——
// 与 `ClassifyAddress` 同一判据 ✓，只多一步"去掉 scheme / path" ✓。
//
// 为什么要它 ✓：网关 Admin 地址是 `http://<host>:<port>` 形态 ✓（见 gatewayclient.Access ✓）；
// 直接把带 scheme 的串喂给 `ClassifyAddress` 会把 `http://10.104.83.63:80` 误判为集群外 ✗。
func ClassifyEndpoint(endpoint string) (AddressKind, error) {
	hostport := endpoint
	if i := strings.Index(hostport, "://"); i >= 0 {
		hostport = hostport[i+3:]
	}
	if i := strings.IndexAny(hostport, "/?#"); i >= 0 {
		hostport = hostport[:i]
	}
	return ClassifyAddress(hostport)
}

// SplitHostPort 拆出 host/port（纯函数 ✓）。
func SplitHostPort(addr string) (string, string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", "", fmt.Errorf("地址为空")
	}
	i := strings.LastIndex(addr, ":")
	if i <= 0 || i == len(addr)-1 {
		return strings.ToLower(addr), "", fmt.Errorf("地址缺少端口：%s", addr)
	}
	host := strings.ToLower(strings.TrimSpace(addr[:i]))
	port := strings.TrimSpace(addr[i+1:])
	if host == "" || port == "" {
		return "", "", fmt.Errorf("地址不完整：%s", addr)
	}
	return host, port, nil
}

// IsClusterDNSName 是否是集群内 Service DNS 名（纯函数 ✓）。
func IsClusterDNSName(host string) bool {
	if host == "localhost" || host == "127.0.0.1" {
		return false
	}
	if strings.HasSuffix(host, ".svc.cluster.local") || strings.HasSuffix(host, ".svc") {
		return true
	}
	// <svc>.<ns> 形态：恰好一段点（如 demo-shop-web-prod-gray.default ✓）
	if strings.Count(host, ".") == 1 && !strings.Contains(host, "docker.internal") {
		return true
	}
	return false
}

// IsPrivateClusterIP 是否落在 k8s 默认 ClusterIP 私网段（纯函数 ✓）。
func IsPrivateClusterIP(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) != 4 {
		return false
	}
	nums := make([]int, 4)
	for i, p := range parts {
		n := 0
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return false
			}
			n = n*10 + int(ch-'0')
		}
		if n > 255 {
			return false
		}
		nums[i] = n
	}
	switch {
	case nums[0] == 10:
		return true
	case nums[0] == 172 && nums[1] >= 16 && nums[1] <= 31:
		return true
	case nums[0] == 192 && nums[1] == 168:
		return true
	}
	return false
}
