package deployunit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// GatewayCheckRequest 经网关测试本单元连通性。
type GatewayCheckRequest struct {
	DeployUnitId string `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
}

// GatewayCheckResult 从数据面经本单元已发布路由做的一次连通测试。
// 不直连 Pod，也不把 /healthz 打到别的服务的路由上。
type GatewayCheckResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code,omitempty"`
	URL        string `json:"url,omitempty"`
	Route      string `json:"route,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
	Message    string `json:"message"`
	// ViaProbe 为 true 时，请求路径是探测路径且被本单元路由覆盖；否则打的是业务入口。
	ViaProbe bool `json:"via_probe,omitempty"`
	// Note 全链路说明：只验证这一条路由。
	Note string `json:"note,omitempty"`
	// RequestText / ResponseText 是这次探测的 HTTP 报文，和结论同一次请求，不另打一枪。
	// 响应体最多保留 4KB；Cookie / Authorization 一类头只留名字。
	RequestText  string `json:"request_text,omitempty"`
	ResponseText string `json:"response_text,omitempty"`
}

const (
	gatewayCheckBodyLimit = 4096
	gatewayCheckUserAgent = "Shipdeck-GatewayCheck"
)

// GatewayCheckBlockReason 按钮不可用时的原因。空串表示可以测。
func GatewayCheckBlockReason(acc *AccessView) string {
	if acc == nil || acc.Blocker == AccessBlockerNotApplicable {
		return "该服务没有经网关的入口"
	}
	if strings.TrimSpace(acc.URL) == "" {
		if acc.Blocker == AccessBlockerGatewayMissing {
			return "环境还没有网关数据面，请先添加网关"
		}
		return "还没有可测试的访问地址"
	}
	return ""
}

// PublishedRouteURI 本单元发布到边缘网关的路由。
// 有路径前缀用前缀；否则访问地址是根路径时视为 /*，其它情况用访问地址的路径。
func PublishedRouteURI(exp ExposureSpec, accessURL string) string {
	if p := normalizeRouteURI(exp.PathPrefix); p != "" {
		return p
	}
	path := requestPath(accessURL)
	if path == "" || path == "/" {
		return "/*"
	}
	return path
}

// SelectGatewayCheck 选出一次「经网关、且只会命中本服务路由」的 URL。
// 探测路径只有在被该路由覆盖时才用，否则用业务访问地址。
func SelectGatewayCheck(accessURL, routeURI, probePath string) (target string, viaProbe bool) {
	accessURL = strings.TrimSpace(accessURL)
	if accessURL == "" {
		return "", false
	}
	probe := normalizeRouteURI(probePath)
	if probe != "" && routeCovers(routeURI, probe) {
		if origin := requestOrigin(accessURL); origin != "" {
			if probe == "/" {
				return origin + "/", true
			}
			return origin + probe, true
		}
	}
	return accessURL, false
}

// ExecuteGatewayCheck 对数据面发 GET。2xx 视为网关已到达该服务。
func ExecuteGatewayCheck(ctx context.Context, rawURL, hostHeader string, viaProbe bool) GatewayCheckResult {
	out := GatewayCheckResult{URL: strings.TrimSpace(rawURL), ViaProbe: viaProbe}
	if out.URL == "" {
		out.Message = "还没有可测试的访问地址"
		return out
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, out.URL, nil)
	if err != nil {
		out.Message = "访问地址无法发起请求"
		return out
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", gatewayCheckUserAgent)
	if host := strings.TrimSpace(hostHeader); host != "" {
		req.Host = host
	}
	out.RequestText = formatRequestPacket(req)
	start := time.Now()
	resp, err := gatewayCheckHTTPClient.Do(req)
	out.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		out.Message = "网关入口不可达"
		out.ResponseText = responseUnavailable(err)
		return out
	}
	defer resp.Body.Close()
	body, truncated := readPacketBody(resp.Body)
	out.ResponseText = formatResponsePacket(resp, body, truncated)
	out.StatusCode = resp.StatusCode
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		out.OK = true
		if viaProbe {
			out.Message = "经网关访问探测路径成功"
		} else {
			out.Message = "经网关访问本服务路由成功"
		}
	case resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout:
		out.Message = "网关没有从该服务节点拿到正常响应"
	default:
		out.Message = fmt.Sprintf("请求已进入该路由，服务返回 HTTP %d", resp.StatusCode)
	}
	return out
}

// 不跟随重定向：3xx 本身就是网关给出的响应，跟过去会变成下一条请求的报文。
var gatewayCheckHTTPClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func formatRequestPacket(req *http.Request) string {
	if req == nil || req.URL == nil {
		return ""
	}
	uri := req.URL.RequestURI()
	if uri == "" {
		uri = "/"
	}
	proto := req.Proto
	if proto == "" {
		proto = "HTTP/1.1"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s %s\n", req.Method, uri, proto)
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	if host != "" {
		fmt.Fprintf(&b, "Host: %s\n", host)
	}
	writeHeaders(&b, req.Header)
	b.WriteString("\n")
	return b.String()
}

func formatResponsePacket(resp *http.Response, body []byte, truncated bool) string {
	if resp == nil {
		return responseUnavailable(nil)
	}
	proto := resp.Proto
	if proto == "" {
		proto = "HTTP/1.1"
	}
	status := resp.Status
	if status == "" {
		status = fmt.Sprintf("%d", resp.StatusCode)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", proto, status)
	writeHeaders(&b, resp.Header)
	b.WriteString("\n")
	writeBody(&b, resp.Header.Get("Content-Type"), body, truncated)
	return b.String()
}

func writeHeaders(b *strings.Builder, h http.Header) {
	names := make([]string, 0, len(h))
	for name := range h {
		if strings.EqualFold(name, "Host") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, value := range h[name] {
			fmt.Fprintf(b, "%s: %s\n", name, redactHeaderValue(name, value))
		}
	}
}

func redactHeaderValue(name, value string) string {
	switch strings.ToLower(name) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie":
		if strings.TrimSpace(value) == "" {
			return ""
		}
		return "（已隐藏）"
	default:
		if len(value) > 512 {
			return value[:512] + "…（已截断）"
		}
		return value
	}
}

func readPacketBody(r io.Reader) ([]byte, bool) {
	if r == nil {
		return nil, false
	}
	buf, err := io.ReadAll(io.LimitReader(r, gatewayCheckBodyLimit+1))
	if err != nil && len(buf) == 0 {
		return nil, false
	}
	if len(buf) > gatewayCheckBodyLimit {
		return buf[:gatewayCheckBodyLimit], true
	}
	return buf, false
}

func writeBody(b *strings.Builder, contentType string, body []byte, truncated bool) {
	if len(body) == 0 {
		return
	}
	ct := strings.ToLower(contentType)
	binary := strings.Contains(ct, "octet-stream") || strings.HasPrefix(ct, "image/") || strings.HasPrefix(ct, "audio/") || strings.HasPrefix(ct, "video/")
	if binary || !utf8.Valid(body) {
		b.WriteString("（响应体不是文本，已省略）\n")
		return
	}
	b.Write(body)
	if truncated {
		b.WriteString("\n…（已截断，仅保留前 4KB）\n")
	} else if !strings.HasSuffix(string(body), "\n") {
		b.WriteString("\n")
	}
}

func responseUnavailable(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "（未收到 HTTP 响应：超过 5 秒）\n"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "（未收到 HTTP 响应：连接被拒绝）\n"
	default:
		return "（未收到 HTTP 响应：连接失败）\n"
	}
}

func normalizeRouteURI(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t?#") {
		return ""
	}
	if strings.Contains(raw, "://") {
		if u, err := url.Parse(raw); err == nil {
			raw = u.Path
		}
	}
	if raw == "" {
		return ""
	}
	if !strings.HasPrefix(raw, "/") && raw != "*" {
		raw = "/" + raw
	}
	return raw
}

func routeCovers(routeURI, requestPath string) bool {
	routeURI = strings.TrimSpace(routeURI)
	requestPath = strings.TrimSpace(requestPath)
	if requestPath == "" {
		return false
	}
	if !strings.HasPrefix(requestPath, "/") {
		requestPath = "/" + requestPath
	}
	switch routeURI {
	case "", "/*", "*":
		return true
	case "/":
		return requestPath == "/"
	}
	if strings.HasSuffix(routeURI, "*") {
		prefix := strings.TrimSuffix(routeURI, "*")
		if prefix == "" || prefix == "/" {
			return true
		}
		base := strings.TrimRight(prefix, "/")
		if requestPath == base {
			return true
		}
		return strings.HasPrefix(requestPath, base+"/")
	}
	return requestPath == routeURI
}

func requestOrigin(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func requestPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Path
}
