package clusterproxy

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HTTPClientFor 按**目标地址形态**返回一个合适的 `*http.Client` ✓：
//   - 集群内地址（`<svc>.<ns>` ✓）⇒ 经**集群 agent** 代发 ✓（`Transport` ✓）；
//   - 其余 ⇒ 平台本机直连 ✓。
//
// 为什么必须收口在一处 ✓：平台对网关有**三条**走 HTTP 的路径 ——
// 指标抓取（`gateway.FetchGatewayMetrics` ✓）、Admin 探活（`gateway.AdminProbe` ✓）、
// 数据面连通测试（`deployunit.executeGatewayCheck` ✓）。
// 三条路径只要有一条忘了"按形态选传输" ✗，平台本机就会 `lookup <svc>.<ns>.svc: no such host` ✗
// —— 界面上的表现是"网关明明在线、这块功能却坏了" ✗（真实踩到两次：指标 ✗、连通测试 ✗）。
//
// 与 `GatewayInCluster` 是**同一判据** ✓（地址形态 ✓，见 §10 ✓），不另造第二套"怎么到达网关"✗。
//
// 环境解析不到集群身份时**明确报错** ✗（宁可让调用方说清原因，也不要悄悄直连 ⇒ 假的"不可达" ✗）。
func HTTPClientFor(ctx context.Context, environmentID, address string, timeout time.Duration) (*http.Client, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	plain := &http.Client{Timeout: timeout}
	addr := strings.TrimSpace(address)
	if addr == "" {
		return plain, nil
	}
	kind, err := ClassifyEndpoint(addr)
	if err != nil || kind != AddressClusterInternal {
		return plain, nil
	}
	clusterID, err := ResolveClusterID(ctx, environmentID)
	if err != nil {
		return nil, fmt.Errorf("目标 %s 是集群内地址，但环境 %s 解析不到集群身份，无法经集群 agent 调用: %w", addr, environmentID, err)
	}
	return &http.Client{Timeout: timeout, Transport: &Transport{ClusterID: clusterID}}, nil
}
