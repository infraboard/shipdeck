package promapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client Prometheus HTTP API v1 只读客户端（instant query）。
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

type Sample struct {
	Metric map[string]string
	Value  float64
}

type queryResponse struct {
	Status string `json:"status" description:"状态"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  []any             `json:"value"`
		} `json:"result"`
	} `json:"data"`
	ErrorType string `json:"errorType"`
	Error     string `json:"error"`
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (c *Client) base() string {
	return strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
}

// QueryScalar 执行 instant query，取第一个样本值。
func (c *Client) QueryScalar(ctx context.Context, promQL string) (float64, error) {
	samples, err := c.QueryVector(ctx, promQL)
	if err != nil {
		return 0, err
	}
	if len(samples) == 0 {
		return 0, nil
	}
	return samples[0].Value, nil
}

// QueryVector 执行 instant query，返回向量样本。
func (c *Client) QueryVector(ctx context.Context, promQL string) ([]Sample, error) {
	base := c.base()
	if base == "" {
		return nil, fmt.Errorf("prometheus base url is required")
	}
	endpoint := base + "/api/v1/query"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	q := req.URL.Query()
	q.Set("query", promQL)
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("prometheus query failed: %s", strings.TrimSpace(string(body)))
	}
	var out queryResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	if out.Status != "success" {
		msg := strings.TrimSpace(out.Error)
		if msg == "" {
			msg = "prometheus query not successful"
		}
		return nil, fmt.Errorf("%s", msg)
	}
	samples := make([]Sample, 0, len(out.Data.Result))
	for _, row := range out.Data.Result {
		if len(row.Value) < 2 {
			continue
		}
		v, err := parseSampleValue(row.Value[1])
		if err != nil {
			continue
		}
		samples = append(samples, Sample{Metric: row.Metric, Value: v})
	}
	return samples, nil
}

func parseSampleValue(v any) (float64, error) {
	switch t := v.(type) {
	case string:
		return strconv.ParseFloat(t, 64)
	case float64:
		return t, nil
	case json.Number:
		return t.Float64()
	default:
		return 0, fmt.Errorf("unsupported sample value %T", v)
	}
}

// IsPrometheusServerURL 判断是否为 Prometheus 查询根地址（非 APISIX 直出 scrape）。
func IsPrometheusServerURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if strings.Contains(raw, "/apisix/prometheus/metrics") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	path := strings.TrimRight(u.Path, "/")
	if strings.HasPrefix(path, "/api/v1") {
		return true
	}
	if path != "" && strings.HasSuffix(path, "/metrics") {
		return false
	}
	if path != "" {
		return false
	}
	// 裸根地址仅标准 Prometheus 端口视为查询服务；其它端口走 scrape。
	switch u.Port() {
	case "9090":
		return true
	default:
		return false
	}
}

// NormalizePrometheusBase 去掉 /api/v1 后缀，保留 scheme://host:port。
func NormalizePrometheusBase(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return strings.TrimRight(raw, "/")
	}
	path := strings.TrimSuffix(u.Path, "/")
	if strings.HasSuffix(path, "/api/v1") {
		u.Path = strings.TrimSuffix(path, "/api/v1")
	} else if path == "/api/v1" {
		u.Path = ""
	}
	u.RawQuery = ""
	u.Fragment = ""
	out := u.String()
	return strings.TrimRight(out, "/")
}
