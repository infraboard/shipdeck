// Package proberunner 提供**集群内探测**能力（TaskRunner 插件 ✓）。
//
// 为什么放在 agent 里（架构升级的关键 ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md）：
// "这个地址通不通"这类判定**必须由集群内视角**回答 ✓ —— 平台在集群外时无权下结论 ✗
// （本会话真实故障：平台用自己的网卡判集群内地址 ⇒ 误判不可达 ⇒ **撤掉了一条能用的灰度路由** ✗）。
//
// agent 部署在集群内 ✓ ⇒ 它执行 dial/HTTP 的结论就是**权威结论** ✓
// ⇒ 平台侧 `clusterproxy.ClusterInternalProber` 接到这条通道后 ✓，
//
//	`backend_ref` 就能安全地使用集群内 Service DNS ✓✓（内部集群内通信 ✓）。
package proberunner

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/tasks"
)

const TASK_NAME = "probe"

func init() {
	tasks.RegisterTaskRunner(TASK_NAME, &ProbeRunner{})
}

// ProbeRunner 集群内拨测：TCP / HTTP。
type ProbeRunner struct{}

// Run 执行探测；参数通过 InputParams 传入（address / protocol / path / timeout_second ✓）。
func (r *ProbeRunner) Run(ctx context.Context, in *tasks.RunTaskRequest) (*script.ExecutionResult, error) {
	if in == nil {
		return nil, fmt.Errorf("请求为空")
	}
	address := strings.TrimSpace(in.InputParams["address"])
	protocol := strings.ToLower(strings.TrimSpace(in.InputParams["protocol"]))
	path := strings.TrimSpace(in.InputParams["path"])
	timeout := 3 * time.Second
	if in.TimeoutSecond > 0 {
		timeout = time.Duration(in.TimeoutSecond) * time.Second
	}

	start := time.Now()
	reachable, detail := Probe(ctx, address, protocol, path, timeout)
	end := time.Now()
	res := &script.ExecutionResult{
		Command:   fmt.Sprintf("probe %s %s", protocol, address),
		StartTime: start,
		EndTime:   &end,
		Duration:  end.Sub(start),
		Success:   reachable,
	}
	if reachable {
		res.ExitCode = 0
	} else {
		res.ExitCode = 1
		res.Error = detail
	}
	// 结论回传：agent 在集群内 ✓ ⇒ 这是**权威结论** ✓
	if in.TaskLogCallBack != nil {
		in.TaskLogCallBack(fmt.Sprintf("probe %s protocol=%s reachable=%v detail=%s",
			address, protocol, reachable, detail))
	}
	return res, nil
}

// Probe 执行一次探测（纯逻辑 ✓，可单测 ✓）。
//
// protocol 为空时按地址推断：带 http(s):// 前缀或给了 path ⇒ http ✓，否则 tcp ✓。
func Probe(ctx context.Context, address, protocol, path string, timeout time.Duration) (bool, string) {
	address = strings.TrimSpace(address)
	if address == "" {
		return false, "地址为空"
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	if protocol == "" {
		if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") || path != "" {
			protocol = "http"
		} else {
			protocol = "tcp"
		}
	}
	switch protocol {
	case "http", "https":
		url := address
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "http://" + url
		}
		if path != "" {
			url = strings.TrimRight(url, "/") + "/" + strings.TrimLeft(path, "/")
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false, "构造请求失败：" + err.Error()
		}
		client := &http.Client{Timeout: timeout}
		resp, err := client.Do(req)
		if err != nil {
			return false, "HTTP 探测失败：" + err.Error()
		}
		defer resp.Body.Close()
		// 只要**有响应**即视为"入口可达" ✓（4xx/5xx 说明链路通了 ✓，业务错误不应判为不可达 ✗✓）
		return true, fmt.Sprintf("HTTP %d", resp.StatusCode)
	default:
		conn, err := net.DialTimeout("tcp", address, timeout)
		if err != nil {
			return false, "TCP 探测失败：" + err.Error()
		}
		_ = conn.Close()
		return true, "TCP 连通"
	}
}
