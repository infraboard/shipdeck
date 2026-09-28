package mcpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config ShipDeck MCP → 控制面 HTTP。
type Config struct {
	BaseURL   string // e.g. https://devops.example.com 或含 /api/devops-server/v1
	APIKey    string
	Namespace string
	Client    string // cursor|copilot|codex|claude|other；来自 SHIPDECK_CLIENT
	HTTP      *http.Client
}

// Client HTTP 客户端（模型在 IDE；写面经 call_openapi 或直调，不调 /assistant/chat）。
type Client struct {
	cfg    Config
	base   string // .../api/devops-server/v1
	client *http.Client
}

func New(cfg Config) (*Client, error) {
	baseURL := strings.TrimSpace(cfg.BaseURL)
	key := strings.TrimSpace(cfg.APIKey)
	ns := strings.TrimSpace(cfg.Namespace)
	if baseURL == "" {
		return nil, fmt.Errorf("SHIPDECK_BASE_URL is required")
	}
	if key == "" {
		return nil, fmt.Errorf("SHIPDECK_API_KEY is required")
	}
	if ns == "" {
		return nil, fmt.Errorf("SHIPDECK_NAMESPACE is required")
	}
	base, err := normalizeAPIBase(baseURL)
	if err != nil {
		return nil, err
	}
	hc := cfg.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	return &Client{cfg: cfg, base: base, client: hc}, nil
}

func normalizeAPIBase(raw string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil {
		return "", fmt.Errorf("invalid SHIPDECK_BASE_URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("SHIPDECK_BASE_URL must include scheme and host")
	}
	path := strings.TrimRight(u.Path, "/")
	if path == "" || path == "/" {
		u.Path = "/api/devops-server/v1"
	} else if !strings.HasSuffix(path, "/api/devops-server/v1") {
		u.Path = path + "/api/devops-server/v1"
	} else {
		u.Path = path
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func (c *Client) Namespace() string { return c.cfg.Namespace }

func (c *Client) AgentClient() string { return strings.TrimSpace(c.cfg.Client) }

// VerifyNamespace M2：对照 /assistant/catalog.bound_namespace。
func (c *Client) VerifyNamespace(ctx context.Context) error {
	cat, err := c.GetCatalog(ctx)
	if err != nil {
		return err
	}
	bound, _ := cat["bound_namespace"].(string)
	bound = strings.TrimSpace(bound)
	if bound == "" {
		return fmt.Errorf("catalog 未返回 bound_namespace，无法校验 M2；请升级控制面")
	}
	if bound != c.cfg.Namespace {
		return fmt.Errorf("SHIPDECK_NAMESPACE=%q 与 Key 绑定空间 %q 不一致（设计 M2）", c.cfg.Namespace, bound)
	}
	return nil
}

func (c *Client) GetCatalog(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.get(ctx, "/assistant/catalog", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) SearchSpaceAIResources(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/ai_resource/search", body)
}

func (c *Client) GetSpaceAIResource(ctx context.Context, id string) (json.RawMessage, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	q := url.Values{}
	q.Set("namespace", c.cfg.Namespace)
	return c.getRaw(ctx, "/ai_resource/"+url.PathEscape(id), q)
}

func (c *Client) GetSpaceAIApplyPlan(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	if client, _ := body["client"].(string); strings.TrimSpace(client) == "" && c.cfg.Client != "" {
		body["client"] = strings.TrimSpace(c.cfg.Client)
	}
	return c.postRaw(ctx, "/ai_resource/apply-plan", body)
}

func (c *Client) ExportSpaceAIResources(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/ai_resource/export", body)
}

func (c *Client) GetContextPack(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/context-pack", body)
}

func (c *Client) GetPipelineTask(ctx context.Context, taskID string) (json.RawMessage, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}
	return c.getRaw(ctx, "/task/"+url.PathEscape(taskID), nil)
}

func (c *Client) GetQualityEval(ctx context.Context, artifactID string) (json.RawMessage, error) {
	artifactID = strings.TrimSpace(artifactID)
	if artifactID == "" {
		return nil, fmt.Errorf("artifact_id is required")
	}
	q := url.Values{}
	// quality-eval GET 以 artifact path 为准；可选 environment_id
	return c.getRaw(ctx, "/artifact/"+url.PathEscape(artifactID)+"/quality-eval", q)
}

func (c *Client) ListReleaseSessions(ctx context.Context, query map[string]string) (json.RawMessage, error) {
	q := url.Values{}
	q.Set("page_size", "20")
	q.Set("page_number", "1")
	for k, v := range query {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		if strings.EqualFold(k, "namespace") && v != c.cfg.Namespace {
			return nil, fmt.Errorf("namespace %q != SHIPDECK_NAMESPACE %q（设计 M2）", v, c.cfg.Namespace)
		}
		q.Set(k, v)
	}
	return c.getRaw(ctx, "/release_session", q)
}

func (c *Client) ResolveFacility(ctx context.Context, environmentID, kind string) (json.RawMessage, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil, fmt.Errorf("environment_id is required")
	}
	q := url.Values{}
	q.Set("environment_id", environmentID)
	q.Set("page_size", "50")
	q.Set("page_number", "1")
	if k := strings.TrimSpace(kind); k != "" {
		q.Set("kind", k)
	}
	return c.getRaw(ctx, "/facility", q)
}

func (c *Client) SearchEvents(ctx context.Context, query map[string]string) (json.RawMessage, error) {
	q := url.Values{}
	q.Set("namespace", c.cfg.Namespace)
	q.Set("page_size", "20")
	q.Set("page_number", "1")
	for k, v := range query {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		if strings.EqualFold(k, "namespace") && v != c.cfg.Namespace {
			return nil, fmt.Errorf("namespace %q != SHIPDECK_NAMESPACE %q（设计 M2）", v, c.cfg.Namespace)
		}
		q.Set(k, v)
	}
	return c.getRaw(ctx, "/pipeline_events", q)
}

func (c *Client) CorrelateChanges(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/correlate-changes", body)
}

func (c *Client) SearchOpenAPI(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	return c.postRaw(ctx, "/assistant/openapi-search", body)
}

func (c *Client) GetReportExcerpt(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/report-excerpt", body)
}

func (c *Client) ListUncoveredLines(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/uncovered-lines", body)
}

func (c *Client) ListImageFindings(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/image-findings", body)
}

func (c *Client) ListSastFindings(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/sast-findings", body)
}

func (c *Client) ListScaFindings(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/sca-findings", body)
}

func (c *Client) ChatOps(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	if err := c.injectNamespace(body); err != nil {
		return nil, err
	}
	return c.postRaw(ctx, "/assistant/chatops", body)
}

// CallOpenAPI 代理调控制面 OpenAPI（仍走同一 Bearer Key + 鉴权；Header X-ShipDeck-Via: mcp）。
func (c *Client) CallOpenAPI(ctx context.Context, method, path string, query map[string]string, body any) (json.RawMessage, int, error) {
	return c.CallOpenAPIWithHeaders(ctx, method, path, query, body, nil)
}

// AllowedCallOpenAPIHeader 仅放行执行审批重放头（大小写不敏感）。
func FilterCallOpenAPIHeaders(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range in {
		if !strings.EqualFold(strings.TrimSpace(k), "X-Execution-Approval") {
			continue
		}
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		out["X-Execution-Approval"] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (c *Client) CallOpenAPIWithHeaders(ctx context.Context, method, path string, query map[string]string, body any, headers map[string]string) (json.RawMessage, int, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	if method == "" {
		return nil, 0, fmt.Errorf("method is required")
	}
	if path == "" || !strings.HasPrefix(path, "/") {
		return nil, 0, fmt.Errorf("path must start with /")
	}
	if strings.Contains(path, "..") {
		return nil, 0, fmt.Errorf("path must not contain ..")
	}
	lower := strings.ToLower(path)
	if strings.Contains(lower, "/assistant/chat") {
		return nil, 0, fmt.Errorf("禁止经 MCP 调用 /assistant/chat（模型在 IDE）")
	}
	if strings.Contains(lower, "/secret") {
		return nil, 0, fmt.Errorf("禁止经 MCP 调用 Secret 相关路径")
	}

	u := c.base + path
	if len(query) > 0 {
		q := url.Values{}
		for k, v := range query {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k == "" || v == "" {
				continue
			}
			if strings.EqualFold(k, "namespace") && v != c.cfg.Namespace {
				return nil, 0, fmt.Errorf("namespace %q != SHIPDECK_NAMESPACE %q（设计 M2）", v, c.cfg.Namespace)
			}
			q.Set(k, v)
		}
		if enc := q.Encode(); enc != "" {
			u += "?" + enc
		}
	}

	var reader io.Reader
	if body != nil && method != http.MethodGet && method != http.MethodHead {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, 0, err
	}
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-ShipDeck-Via", "mcp")
	for k, v := range FilterCallOpenAPIHeaders(headers) {
		req.Header.Set(k, v)
	}
	raw, status, err := c.doStatus(req)
	return raw, status, err
}

func (c *Client) injectNamespace(body map[string]any) error {
	if raw, ok := body["namespace"]; ok {
		ns := strings.TrimSpace(fmt.Sprint(raw))
		if ns != "" && ns != c.cfg.Namespace {
			return fmt.Errorf("namespace %q != SHIPDECK_NAMESPACE %q（设计 M2）", ns, c.cfg.Namespace)
		}
	}
	body["namespace"] = c.cfg.Namespace
	return nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values, dest any) error {
	raw, err := c.getRaw(ctx, path, q)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dest)
}

func (c *Client) getRaw(ctx context.Context, path string, q url.Values) (json.RawMessage, error) {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

func (c *Client) postRaw(ctx context.Context, path string, body any) (json.RawMessage, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *Client) do(req *http.Request) (json.RawMessage, error) {
	raw, _, err := c.doStatus(req)
	return raw, err
}

func (c *Client) doStatus(req *http.Request) (json.RawMessage, int, error) {
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = resp.Status
		}
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(msg, 800))
	}
	return json.RawMessage(raw), resp.StatusCode, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
