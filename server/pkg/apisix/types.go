package apisix

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Nodes APISIX upstream 节点。Admin API 接受 map（"host:port": weight）或对象数组。
type Nodes map[string]int

func (n Nodes) MarshalJSON() ([]byte, error) {
	if n == nil {
		return []byte("null"), nil
	}
	type alias map[string]int
	return json.Marshal(alias(n))
}

func (n *Nodes) UnmarshalJSON(raw []byte) error {
	if len(raw) == 0 || string(raw) == "null" {
		*n = nil
		return nil
	}
	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err == nil {
		out := make(Nodes, len(asMap))
		for k, v := range asMap {
			w, err := anyToInt(v)
			if err != nil {
				return fmt.Errorf("upstream node %q weight: %w", k, err)
			}
			out[k] = w
		}
		*n = out
		return nil
	}
	var asList []struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Weight int    `json:"weight"`
	}
	if err := json.Unmarshal(raw, &asList); err != nil {
		return fmt.Errorf("decode upstream nodes: %w", err)
	}
	out := make(Nodes, len(asList))
	for _, item := range asList {
		key := item.Host
		if item.Port > 0 {
			key = fmt.Sprintf("%s:%d", item.Host, item.Port)
		}
		out[key] = item.Weight
	}
	*n = out
	return nil
}

func anyToInt(v any) (int, error) {
	switch t := v.(type) {
	case int:
		return t, nil
	case int64:
		return int(t), nil
	case float64:
		return int(t), nil
	case json.Number:
		i, err := t.Int64()
		return int(i), err
	case string:
		return strconv.Atoi(strings.TrimSpace(t))
	default:
		return 0, fmt.Errorf("unsupported weight type %T", v)
	}
}

// Upstream Admin API upstream 资源（写入字段；观测字段忽略）。
type Upstream struct {
	ID     string            `json:"id,omitempty"`
	Name   string            `json:"name,omitempty" description:"名称"`
	Desc   string            `json:"desc,omitempty"`
	Type   string            `json:"type,omitempty"`
	Scheme string            `json:"scheme,omitempty"`
	Nodes  Nodes             `json:"nodes,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
	Checks *UpstreamChecks   `json:"checks,omitempty"`
}

// UpstreamChecks 主动健康检查。http_path 打到节点，不经过路由前缀。
type UpstreamChecks struct {
	Active *UpstreamActiveCheck `json:"active,omitempty"`
}

// UpstreamActiveCheck APISIX upstream.checks.active。
type UpstreamActiveCheck struct {
	Type         string                `json:"type,omitempty"`
	HTTPPath     string                `json:"http_path,omitempty"`
	Timeout      int                   `json:"timeout,omitempty"`
	Concurrency  int                   `json:"concurrency,omitempty"`
	Healthy      *UpstreamCheckOutcome `json:"healthy,omitempty"`
	Unhealthy    *UpstreamCheckOutcome `json:"unhealthy,omitempty"`
}

// UpstreamCheckOutcome 连续成功或失败后如何标记节点。
type UpstreamCheckOutcome struct {
	Interval     int   `json:"interval,omitempty"`
	Successes    int   `json:"successes,omitempty"`
	HTTPFailures int   `json:"http_failures,omitempty"`
	HTTPStatuses []int `json:"http_statuses,omitempty"`
}

// HTTPActiveChecks 对节点发 GET path，200 为健康。
func HTTPActiveChecks(path string) *UpstreamChecks {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return &UpstreamChecks{
		Active: &UpstreamActiveCheck{
			Type:        "http",
			HTTPPath:    path,
			Timeout:     2,
			Concurrency: 1,
			Healthy: &UpstreamCheckOutcome{
				Interval:     5,
				Successes:    2,
				HTTPStatuses: []int{200},
			},
			Unhealthy: &UpstreamCheckOutcome{
				Interval:     5,
				HTTPFailures: 3,
				HTTPStatuses: []int{500, 502, 503, 504},
			},
		},
	}
}

// Route Admin API route 资源。Plugins / Vars 保持宽松 JSON，避免绑死插件模型。
type Route struct {
	ID         string            `json:"id,omitempty"`
	Name       string            `json:"name,omitempty" description:"名称"`
	Desc       string            `json:"desc,omitempty"`
	URI        string            `json:"uri,omitempty"`
	URIs       []string          `json:"uris,omitempty"`
	Host       string            `json:"host,omitempty"`
	Hosts      []string          `json:"hosts,omitempty"`
	Methods    []string          `json:"methods,omitempty"`
	UpstreamID string            `json:"upstream_id,omitempty"`
	Status     int               `json:"status,omitempty"`
	Priority   int               `json:"priority,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	Plugins    map[string]any    `json:"plugins,omitempty"`
	Vars       []any             `json:"vars,omitempty"`
}

type envelope struct {
	Key      string          `json:"key"`
	Value    json.RawMessage `json:"value"`
	ErrorMsg string          `json:"error_msg"`
	Message  string          `json:"message" description:"说明信息"`
}

type listEnvelope struct {
	Total int             `json:"total" description:"总数"`
	List  json.RawMessage `json:"list"`
}

func decodeList[T any](raw []byte) (items []T, total int, err error) {
	var env listEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, 0, fmt.Errorf("decode apisix list: %w", err)
	}
	envelopes, err := decodeListItems(env.List)
	if err != nil {
		return nil, 0, err
	}
	out := make([]T, 0, len(envelopes))
	for _, item := range envelopes {
		payload := item.Value
		if len(payload) == 0 || string(payload) == "null" {
			continue
		}
		var v T
		if err := json.Unmarshal(payload, &v); err != nil {
			return nil, 0, fmt.Errorf("decode apisix list item: %w", err)
		}
		out = append(out, v)
	}
	total = env.Total
	if total <= 0 {
		total = len(out)
	}
	return out, total, nil
}

// decodeListItems 兼容 Admin API：空列表有时返回 []，带 page 参数时空结果可能是 {}。
func decodeListItems(raw json.RawMessage) ([]envelope, error) {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	switch raw[0] {
	case '[':
		var list []envelope
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, fmt.Errorf("decode apisix list array: %w", err)
		}
		return list, nil
	case '{':
		var asMap map[string]envelope
		if err := json.Unmarshal(raw, &asMap); err != nil {
			return nil, fmt.Errorf("decode apisix list object: %w", err)
		}
		out := make([]envelope, 0, len(asMap))
		for _, item := range asMap {
			out = append(out, item)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("decode apisix list: unexpected json %s", string(raw))
	}
}

func decodeResource[T any](raw []byte) (*T, error) {
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("decode apisix envelope: %w", err)
	}
	payload := env.Value
	if len(payload) == 0 || string(payload) == "null" {
		payload = raw
	}
	var out T
	if err := json.Unmarshal(payload, &out); err != nil {
		return nil, fmt.Errorf("decode apisix resource: %w", err)
	}
	return &out, nil
}

func apiMessageFromBody(raw []byte) string {
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return strings.TrimSpace(string(raw))
	}
	if env.ErrorMsg != "" {
		return env.ErrorMsg
	}
	if env.Message != "" {
		return env.Message
	}
	return strings.TrimSpace(string(raw))
}
