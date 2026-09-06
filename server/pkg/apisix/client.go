package apisix

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"resty.dev/v3"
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
}

// Client Apache APISIX Admin API v3 的 REST 封装。
type Client struct {
	http   *resty.Client
	prefix string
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

	httpClient := resty.New().
		SetBaseURL(base).
		SetTimeout(timeout).
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		SetHeader("User-Agent", "devops-mdeploy-apisix/1.0")
	if key := strings.TrimSpace(cfg.APIKey); key != "" {
		httpClient.SetHeader("X-API-KEY", key)
	}

	return &Client{http: httpClient, prefix: prefix}, nil
}

func (c *Client) Close() error {
	if c == nil || c.http == nil {
		return nil
	}
	return c.http.Close()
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
	if c == nil || c.http == nil {
		return nil, nil, fmt.Errorf("apisix client is nil")
	}
	path := c.prefix + rel
	req := c.http.R().SetContext(ctx)
	if len(query) > 0 {
		req.SetQueryParams(query)
	}
	if body != nil {
		req.SetBody(body)
	}
	resp, err := req.Execute(method, path)
	if err != nil {
		return nil, nil, err
	}
	raw := resp.Bytes()
	if resp.IsError() {
		return nil, resp.Header(), &Error{
			StatusCode: resp.StatusCode(),
			Message:    apiMessageFromBody(raw),
			Body:       strings.TrimSpace(string(raw)),
		}
	}
	return raw, resp.Header(), nil
}

func resourcePath(kind, id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("apisix %s id is required", kind)
	}
	return "/" + kind + "/" + url.PathEscape(id), nil
}
