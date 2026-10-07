package gateway

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

const healthHTTPTimeout = 10 * time.Second

// ResolveHealthcheckURL 将 healthcheck_url 解析为绝对 URL。
// 已是绝对地址则原样返回；以 / 开头则拼到 Admin 地址的 origin；否则相对 Admin base。
func ResolveHealthcheckURL(adminAddress, healthcheckURL string) string {
	health := strings.TrimSpace(healthcheckURL)
	if health == "" {
		return ""
	}
	if strings.Contains(health, "://") {
		return health
	}
	base := strings.TrimSpace(adminAddress)
	if base == "" {
		return health
	}
	if !strings.Contains(base, "://") {
		base = "http://" + base
	}
	base = strings.TrimRight(base, "/")
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		if strings.HasPrefix(health, "/") {
			return base + health
		}
		return base + "/" + health
	}
	origin := u.Scheme + "://" + u.Host
	if strings.HasPrefix(health, "/") {
		return origin + health
	}
	return base + "/" + health
}

// AdminProbe 网关 Admin API 探活 —— **"谁在观测"只在这一处表达** ✓。
//
// 判据与 `HTTPHealthcheck` **完全一致** ✓（2xx 才算通；401/403 要**如实报错** ✓ ——
// 那是"密钥不对"，不能让一个用不了的设施被登记上线 ✗）。
// 差别只在**传输方式** ✓（见 docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）：
//   - 集群内地址（`<svc>.<ns>` ✓）⇒ 由**集群 agent 代发** ✓
//     （平台本机对它必然失败 ✗：真实踩到 `lookup apisix.shipdeck-gateway.svc: no such host` ✗
//     ⇒ 网关进集群（`cluster_ip`）时设施登记不上 ✗）；
//   - 其余 ⇒ 平台本机直连 ✓。
func AdminProbe(ctx context.Context, environmentID, targetURL, apiKey string) error {
	targetURL = strings.TrimSpace(targetURL)
	if targetURL == "" {
		return fmt.Errorf("healthcheck url is empty")
	}
	kind, err := clusterproxy.ClassifyAddress(targetURL)
	if err != nil || kind != clusterproxy.AddressClusterInternal {
		return HTTPHealthcheck(ctx, targetURL, apiKey)
	}

	clusterID, err := clusterproxy.ResolveClusterID(ctx, environmentID)
	if err != nil {
		return fmt.Errorf("集群内 Admin 地址 %s 需经集群 agent 探活，但环境 %s 解析不到集群身份: %w", targetURL, environmentID, err)
	}
	headers := map[string]string{"Accept": "application/json, text/plain, */*"}
	if key := strings.TrimSpace(apiKey); key != "" {
		headers["X-API-KEY"] = key
	}
	resp, err := clusterproxy.Get().HTTP(ctx, clusterID, clusterproxy.HTTPRequest{
		URL:     targetURL,
		Method:  http.MethodGet,
		Headers: headers,
		// 与 healthHTTPTimeout 对齐 ✓（先转秒，避免两处超时不一致 ✗）
		TimeoutS: int(healthHTTPTimeout / time.Second),
	})
	if err != nil {
		return err
	}
	if resp == nil {
		return fmt.Errorf("集群内探活未返回响应")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(resp.Body)
		if len(msg) > 512 {
			msg = msg[:512]
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return fmt.Errorf("healthcheck HTTP %d: %s", resp.StatusCode, msg)
	}
	return nil
}

// HTTPHealthcheck 平台**本机**直连的 Admin 探活（集群外地址用 ✓）；GET 自定义健康检查 URL，可选附带 X-API-KEY。
func HTTPHealthcheck(ctx context.Context, targetURL, apiKey string) error {
	targetURL = strings.TrimSpace(targetURL)
	if targetURL == "" {
		return fmt.Errorf("healthcheck url is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	if key := strings.TrimSpace(apiKey); key != "" {
		req.Header.Set("X-API-KEY", key)
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	client := &http.Client{Timeout: healthHTTPTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			msg = resp.Status
		}
		return fmt.Errorf("healthcheck HTTP %d: %s", resp.StatusCode, msg)
	}
	return nil
}

// ApplyProbeLabels 写入探测连通标签（就地修改 labels 副本）。
func ApplyProbeLabels(labels map[string]string, connected bool, at time.Time) map[string]string {
	out := map[string]string{}
	for k, v := range labels {
		out[k] = v
	}
	if connected {
		out[LabelLastProbeOK] = "true"
	} else {
		out[LabelLastProbeOK] = "false"
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	out[LabelLastProbeAt] = at.UTC().Format(time.RFC3339)
	return out
}

// DeleteBlockMessage 删除拦截文案；无阻塞时返回空串。
func DeleteBlockMessage(explicit, implicit int) string {
	if explicit > 0 {
		return fmt.Sprintf("仍有 %d 个部署单元显式引用该网关，请先解绑或改为停用", explicit)
	}
	if implicit > 0 {
		return fmt.Sprintf("仍有 %d 个部署单元隐式依赖该公共网关（未钉 gateway_facility_ref），请先停用网关或为单元改绑后再删除", implicit)
	}
	return ""
}
