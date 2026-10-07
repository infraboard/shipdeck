package apisix

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Request 一次 Admin API 调用（**与传输方式无关** ✓）。
//
// Path 已含 prefix（如 `/apisix/admin/routes` ✓）；URL 由 Transport 拼 base ✓。
type Request struct {
	Method  string
	Path    string
	Query   map[string]string
	Headers http.Header
	Body    []byte
}

// Response 一次调用的响应。**有响应 ≠ 成功** ✓（4xx/5xx 也是响应 ✓）。
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Transport Admin API 调用的**执行者** —— 本包**唯一**的传输接缝 ✓。
//
// 为什么要有它（docs/CLUSTER_AGENT_ARCHITECTURE.md §10.3 ✓）：
// "平台怎么到达网关"是**部署形态**问题（本机直连 ✗ / 受管隧道 ✗ / 经集群 agent ✓），
// 而"调 Admin API 的什么接口"才是**业务**问题 ✓。把前者塞进后者 ⇒
// 20 处调用点各自想办法 ✗（本仓库已经踩过：`host.docker.internal:<NodePort>` + 端口漂移 ⇒ 502 ✗）。
//
// ⇒ 实现只有两个 ✓：
//   - `HTTPTransport`：平台本机直连 ✓（网关在平台可达网络上时的形态 ✓）；
//   - 集群内 transport（见 `pkg/gatewayclient` ✓）：经**集群 agent 通道** ✓
//     ⇒ 网关形态回到"**环境集群内的服务**" ✓，不再需要隧道 ✗ / 每服务 NodePort ✗。
//
// 选择在**一处**做 ✓：`gatewayclient.New` ✓（按地址形态判定 ✓）。
type Transport interface {
	Do(ctx context.Context, req *Request) (*Response, error)
}

// HTTPTransport 平台本机直连（默认 ✓，等价于重构前的行为 ✓）。
type HTTPTransport struct {
	BaseURL string
	Timeout time.Duration
	Client  *http.Client
}

var _ Transport = (*HTTPTransport)(nil)

// BuildURL 拼出一次调用的完整 URL（**唯一实现** ✓）。
//
// 为什么必须唯一 ✓：本机直连与**经集群 agent** 是两条通道 ✓，但**同一个逻辑请求
// 必须打出同一个 URL** ✓ —— 各拼一遍会出现"本机能用、走 agent 不能用"这类只在
// 切换通道时暴露的差异 ✗（query 未转义 / 顺序不稳 / 缺分隔符 ✓），
// 而排查时"到底发了什么"也不再可信 ✗。
func BuildURL(baseURL string, req *Request) (string, error) {
	if req == nil {
		return "", fmt.Errorf("apisix request is nil")
	}
	full := strings.TrimRight(strings.TrimSpace(baseURL), "/") + req.Path
	if len(req.Query) == 0 {
		return full, nil
	}
	q := url.Values{}
	for k, v := range req.Query {
		q.Set(k, v)
	}
	sep := "?"
	if strings.Contains(full, "?") {
		sep = "&"
	}
	return full + sep + q.Encode(), nil
}

func (t *HTTPTransport) Do(ctx context.Context, req *Request) (*Response, error) {
	if req == nil {
		return nil, fmt.Errorf("apisix request is nil")
	}
	httpClient := t.Client
	if httpClient == nil {
		timeout := t.Timeout
		if timeout <= 0 {
			timeout = defaultTimeout
		}
		httpClient = &http.Client{Timeout: timeout}
	}
	full, err := BuildURL(t.BaseURL, req)
	if err != nil {
		return nil, err
	}
	hreq, err := http.NewRequestWithContext(ctx, req.Method, full, bytes.NewReader(req.Body))
	if err != nil {
		return nil, err
	}
	for k, vs := range req.Headers {
		for _, v := range vs {
			hreq.Header.Add(k, v)
		}
	}
	resp, err := httpClient.Do(hreq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &Response{StatusCode: resp.StatusCode, Header: resp.Header, Body: raw}, nil
}
