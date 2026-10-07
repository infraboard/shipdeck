// Package gatewayclient 是"**平台怎么到达网关 Admin API**"的唯一入口 ✓。
//
// 为什么单独一层（docs/CLUSTER_AGENT_ARCHITECTURE.md §10.3 ✓）：
// "网关在哪、平台怎么到达它"是**部署形态**问题 ✓；
// "调哪些 Admin 接口"才是业务问题 ✓。此前两者混在一起 ✗ ⇒
//   - 网关形态被 dev 现象绑架 ✗（`host.docker.internal:<NodePort>` ✗，端口漂移 ⇒ 502 ✗）；
//   - 控制面通道靠"平台恰好能连上本机隧道" ✗（A25 ✓，不是架构 ✓）。
//
// 本包只做**一次**判定 ✓（按地址形态 ✓），两个调用方（`mdeploy/gateway` ✓ / `mdeploy/traffic` ✓）
// 共用它 ✓ ⇒ 不新增第二套"怎么到达网关"的实现 ✓。
package gatewayclient

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// errNilRequest 传输层入参保护（不该发生 ⇒ 明确报错 ✓，不静默 ✓）。
var errNilRequest = errors.New("apisix request is nil")

// Access 网关接入信息（已解析好的 ✓）。
type Access struct {
	// EnvironmentID 网关所属环境（集群内地址必须靠它解析集群身份 ✓）
	EnvironmentID string
	// Endpoint Admin API 基地址（**不含** /apisix/admin ✓），
	// 如 `http://apisix.shipdeck-gateway.svc:9180`（集群内 ✓）或 `http://127.0.0.1:29180`（本机 ✓）
	Endpoint string
	// APIKey Admin API Key ✓
	APIKey string
	// Timeout 单次调用超时（0 ⇒ 默认 ✓）
	Timeout time.Duration
	// Transport 显式指定传输（仅单测/特殊形态 ✓）；为空则按地址形态自动选择 ✓
	Transport apisix.Transport
}

// New 构造 Admin 客户端 ✓，并在**唯一一处**决定传输方式 ✓。
//
// 判定规则（就这一条 ✓，别再各处重复 ✗）：
//   - Endpoint 是**集群内**地址（`<svc>.<ns>` / ClusterIP ✓）⇒ 经**集群 agent 通道** ✓（`ClusterTransport` ✓）；
//     此时环境必须能解析出集群身份 ✓ —— 解析不到就**明确报错** ✓，
//     因为"平台本机直连集群内地址"正是本架构要消除的东西 ✗（平台在集群外 ⇒ 必然 502 ✗）。
//   - 其余（本机 / 域名 / 公网 ✓）⇒ 本机直连 ✓。
func New(ctx context.Context, a Access) (*apisix.Client, error) {
	endpoint := strings.TrimSpace(a.Endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("缺少网关 Admin 地址")
	}
	base := withScheme(endpoint)

	transport := a.Transport
	if transport == nil {
		kind, err := clusterproxy.ClassifyAddress(base)
		if err != nil {
			return nil, fmt.Errorf("无法识别网关地址 %q 的形态：%w", endpoint, err)
		}
		if kind == clusterproxy.AddressClusterInternal {
			clusterID, err := clusterproxy.ResolveClusterID(ctx, a.EnvironmentID)
			if err != nil {
				return nil, fmt.Errorf(
					"网关 %s 是集群内地址，但环境 %s 解析不到集群身份，无法经集群 agent 访问（不再退回平台本机直连 ✓）：%w",
					endpoint, strings.TrimSpace(a.EnvironmentID), err)
			}
			transport = &ClusterTransport{ClusterID: clusterID, BaseURL: base}
		} else {
			transport = &apisix.HTTPTransport{BaseURL: base, Timeout: a.Timeout}
		}
	}

	return apisix.New(apisix.Config{
		BaseURL:   base,
		APIKey:    strings.TrimSpace(a.APIKey),
		Timeout:   a.Timeout,
		Transport: transport,
	})
}

func withScheme(endpoint string) string {
	if strings.Contains(endpoint, "://") {
		return endpoint
	}
	return "http://" + endpoint
}
