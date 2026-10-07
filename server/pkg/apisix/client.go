package apisix

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultAdminPrefix = "/apisix/admin"
	defaultTimeout     = 10 * time.Second
)

// Config Admin API 客户端。不含发布会话 / 泳道等业务字段。
type Config struct {
	// BaseURL 例如 http://127.0.0.1:9180（不要带 /apisix/admin）
	BaseURL string
	// APIKey 对应请求头 X-API-KEY；本地未开鉴权时可空
	APIKey  string
	Timeout time.Duration
	// Prefix 默认 /apisix/admin
	Prefix string
	// Transport 传输实现 ✓（为空则用**本机直连** `HTTPTransport` ✓）。
	//
	// ⚠️ 业务调用点**不要**自己判断"该直连还是该经集群 agent" ✗ ——
	// 那是**部署形态**问题 ✓，统一在 `pkg/gatewayclient` 决定 ✓（见 `transport.go` 说明 ✓）。
	Transport Transport
}

// Client Apache APISIX Admin API v3 的 REST 封装。
//
// 所有调用都收口到 `transport` ✓（= 本包**唯一**的传输接缝 ✓）——
// 换传输方式（本机直连 ↔ 经集群 agent）**不改任何业务调用点** ✓。
type Client struct {
	transport Transport
	prefix    string
	headers   http.Header
	closeOnce sync.Once
}

func New(cfg Config) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("apisix admin base url is required")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	prefix := strings.TrimRight(strings.TrimSpace(cfg.Prefix), "/")
	if prefix == "" {
		prefix = defaultAdminPrefix
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/json")
	headers.Set("Accept", "application/json")
	headers.Set("User-Agent", "devops-mdeploy-apisix/1.0")
	if key := strings.TrimSpace(cfg.APIKey); key != "" {
		headers.Set("X-API-KEY", key)
	}

	transport := cfg.Transport
	if transport == nil {
		transport = &HTTPTransport{BaseURL: base, Timeout: timeout}
	}
	return &Client{transport: transport, prefix: prefix, headers: headers}, nil
}

func (c *Client) Close() error {
	if c == nil || c.transport == nil {
		return nil
	}
	var err error
	c.closeOnce.Do(func() {
		if closer, ok := c.transport.(interface{ Close() error }); ok {
			err = closer.Close()
		}
	})
	return err
}

// ProbeResult Admin API 探测结果。
type ProbeResult struct {
	Version string
}

// Probe 探测 Admin API（GET /routes），并尽量从响应头解析版本。
func (c *Client) Probe(ctx context.Context) (*ProbeResult, error) {
	_, hdr, err := c.doWithHeaders(ctx, http.MethodGet, "/routes", nil, nil)
	if err != nil {
		return nil, err
	}
	return &ProbeResult{Version: versionFromHeaders(hdr)}, nil
}

// Ping 探测 Admin API 是否可达（GET /routes）。
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.Probe(ctx)
	return err
}

func versionFromHeaders(h http.Header) string {
	if h == nil {
		return ""
	}
	for _, key := range []string{"X-APISIX-Version", "Apisix-Version"} {
		if v := strings.TrimSpace(h.Get(key)); v != "" {
			return v
		}
	}
	// Server: APISIX/3.18.0
	if s := strings.TrimSpace(h.Get("Server")); s != "" {
		upper := strings.ToUpper(s)
		if strings.HasPrefix(upper, "APISIX/") {
			return strings.TrimSpace(s[len("APISIX/"):])
		}
	}
	// X-API-VERSION 多为协议版本（v3），仅作兜底
	if v := strings.TrimSpace(h.Get("X-API-VERSION")); v != "" && !strings.EqualFold(v, "v3") {
		return v
	}
	return ""
}

func (c *Client) do(ctx context.Context, method, rel string, body any) ([]byte, error) {
	raw, _, err := c.doWithHeaders(ctx, method, rel, nil, body)
	return raw, err
}

func (c *Client) doWithQuery(ctx context.Context, method, rel string, query map[string]string, body any) ([]byte, error) {
	raw, _, err := c.doWithHeaders(ctx, method, rel, query, body)
	return raw, err
}

func (c *Client) doWithHeaders(ctx context.Context, method, rel string, query map[string]string, body any) ([]byte, http.Header, error) {
	if c == nil || c.transport == nil {
		return nil, nil, fmt.Errorf("apisix client is nil")
	}
	req := &Request{
		Method:  method,
		Path:    c.prefix + rel,
		Query:   query,
		Headers: c.headers.Clone(),
	}
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		req.Body = raw
	}
	resp, err := c.transport.Do(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	if resp == nil {
		return nil, nil, fmt.Errorf("apisix transport 返回空响应")
	}
	raw := resp.Body
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, resp.Header, &Error{
			StatusCode: resp.StatusCode,
			Message:    apiMessageFromBody(raw),
			Body:       strings.TrimSpace(string(raw)),
		}
	}
	return raw, resp.Header, nil
}

func resourcePath(kind, id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("apisix %s id is required", kind)
	}
	return "/" + kind + "/" + url.PathEscape(id), nil
}
