package clusterproxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Transport 让 **net/http** 客户端透明地经集群 agent 发请求 ✓（实现 `http.RoundTripper` ✓）。
//
// 为什么需要 ✓：metrics 抓取 / Prometheus 查询这类调用**直接用 `*http.Client`** ✗，
// 当目标是**集群内**地址时，必须换成**集群内视角** ✓ ——
// 否则平台本机必然失败 ✗（真实踩到：`dial tcp: lookup apisix.shipdeck-gateway.svc: no such host` ✗，
// 网关进集群后「网关指标」整块不可用 ✗）。
//
// 与 `GatewayInCluster` / `gatewayclient.New` 是**同一判据** ✓（地址形态 ✓），
// 所以调用方只需按形态选 Transport ✓，不新造第二套"怎么到达网关"✗。
type Transport struct {
	ClusterID string
}

var _ http.RoundTripper = (*Transport)(nil)

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("clusterproxy.Transport: 请求为空")
	}
	headers := map[string]string{}
	for k, vs := range req.Header {
		// `Host` 必须走 `req.Host` 单独传 ✓（Go 会忽略 Header 里的 Host ✗，这里也跟着丢掉 ✗）。
		if strings.EqualFold(k, "Host") {
			continue
		}
		if len(vs) > 0 {
			headers[k] = vs[0]
		}
	}
	body := ""
	if req.Body != nil {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		_ = req.Body.Close()
		body = string(raw)
	}
	resp, err := Get().HTTP(req.Context(), t.ClusterID, HTTPRequest{
		URL:     req.URL.String(),
		Method:  req.Method,
		Host:    req.Host,
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("clusterproxy.Transport: 集群内调用未返回响应（url=%s）", req.URL.String())
	}
	return &http.Response{
		StatusCode:    resp.StatusCode,
		Status:        fmt.Sprintf("%d %s", resp.StatusCode, strings.TrimSpace(http.StatusText(resp.StatusCode))),
		Header:        http.Header(resp.Header),
		Body:          io.NopCloser(bytes.NewReader([]byte(resp.Body))),
		ContentLength: int64(len(resp.Body)),
		Request:       req,
	}, nil
}
