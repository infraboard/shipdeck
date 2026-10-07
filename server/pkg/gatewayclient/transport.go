package gatewayclient

import (
	"context"
	"net/http"
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// ClusterTransport 经**集群 agent 通道**调 Admin API ✓（网关是"环境集群内的服务"时的形态 ✓）。
//
// 与"本机直连"的差别只有一处 ✓（见 `pkg/apisix/transport.go` ✓）：
// 请求由**集群内 agent** 发出 ✓ ⇒ 平台在哪、平台能不能看见集群**都不影响** ✓。
// 这就是"去掉受管隧道 / 去掉每服务 NodePort"的落地 ✓（docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）。
type ClusterTransport struct {
	// ClusterID 目标集群身份（`k8s:<host:port>` ✓，见 `clusterproxy.ClusterIdentity` ✓）
	ClusterID string
	// BaseURL Admin API 基地址（集群内可达 ✓，如 http://apisix.shipdeck-gateway.svc:9180）
	BaseURL string
	// Executor 集群内动作入口 ✓；为空则用 `clusterproxy.Get()` ✓（**唯一入口** ✓，勿旁路 ✗）
	Executor clusterproxy.Executor
}

var _ apisix.Transport = (*ClusterTransport)(nil)

func (t *ClusterTransport) Do(ctx context.Context, req *apisix.Request) (*apisix.Response, error) {
	if req == nil {
		return nil, errNilRequest
	}
	rawURL, err := apisix.BuildURL(t.BaseURL, req)
	if err != nil {
		return nil, err
	}

	headers := make(map[string]string, len(req.Headers))
	for k, vs := range req.Headers {
		if len(vs) == 0 {
			continue
		}
		headers[k] = strings.Join(vs, ", ")
	}

	resp, err := t.executor().HTTP(ctx, t.ClusterID, clusterproxy.HTTPRequest{
		URL:     rawURL,
		Method:  req.Method,
		Headers: headers,
		Body:    string(req.Body),
	})
	if err != nil {
		// **通道**不通（无在线 agent / 超时 / 下发失败 ✓）⇒ 原样上抛 ✓：
		// 调用方必须能把它与"网关返回 4xx/5xx"区分开 ✓（前者是不可信 ✓，后者是网关的明确答复 ✓）。
		return nil, err
	}
	out := &apisix.Response{StatusCode: resp.StatusCode, Body: []byte(resp.Body)}
	if len(resp.Header) > 0 {
		out.Header = http.Header(resp.Header)
	}
	return out, nil
}

func (t *ClusterTransport) executor() clusterproxy.Executor {
	if t.Executor != nil {
		return t.Executor
	}
	return clusterproxy.Get()
}
