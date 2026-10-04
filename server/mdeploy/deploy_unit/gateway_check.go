package deployunit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// GatewayCheckRequest 经网关测试本单元连通性。
// 临时灰度槽不接主流量。验证白名单时带上已登记的头，不带头的请求仍走当前线上。
type GatewayCheckRequest struct {
	DeployUnitId string `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	HeaderName   string `json:"header_name,omitempty" description:"可选。白名单头名，须是网关已登记的 key"`
	HeaderValue  string `json:"header_value,omitempty" description:"可选。与这次放行值相同"`
	Method       string `json:"method,omitempty" description:"GET 或 POST，空则 GET"`
	Body         string `json:"body,omitempty" description:"仅 POST。业务要求的报文，平台不解读"`
	URL          string `json:"url,omitempty" description:"可选。仍须是这套网关、且路径落在本单元路由上"`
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
	if reason := strings.TrimSpace(acc.CheckBlocked); reason != "" {
		return reason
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
// 有路径前缀用前缀；根路径 / 与空前缀一样视为 /*（整站入口）。
// 否则访问地址是根路径时视为 /*，其它情况用访问地址的路径。
func PublishedRouteURI(exp ExposureSpec, accessURL string) string {
	if p := normalizeRouteURI(exp.PathPrefix); p != "" {
		if p == "/" {
			return "/*"
		}
		return p
	}
	path := requestPath(accessURL)
	if path == "" || path == "/" {
		return "/*"
	}
	return path
}

// GatewayVersionPath 平台约定的经网关连通探测路径：/<service>/version。
// service 取自路由前缀（去掉末尾 *）；根路由 /* 则为 /version。
// 精确路径（如 /routes）也会拼出 /routes/version，但若路由盖不住则由 SelectGatewayCheck 回落。
func GatewayVersionPath(routeURI string) string {
	routeURI = normalizeRouteURI(routeURI)
	switch routeURI {
	case "", "/*", "*", "/":
		return "/version"
	}
	base := strings.TrimRight(strings.TrimSuffix(routeURI, "*"), "/")
	if base == "" {
		return "/version"
	}
	return base + "/version"
}

// SelectGatewayCheck 选出一次「经网关、且只会命中本服务路由」的 URL。
// 优先平台约定 /<service>/version；其次是被路由覆盖的节点探测路径；否则用业务访问地址。
func SelectGatewayCheck(accessURL, routeURI, probePath string) (target string, viaProbe bool) {
	accessURL = strings.TrimSpace(accessURL)
	if accessURL == "" {
		return "", false
	}
	origin := requestOrigin(accessURL)
	if origin == "" {
		return accessURL, false
	}
	if vp := GatewayVersionPath(routeURI); vp != "" && routeCovers(routeURI, vp) {
		return origin + vp, true
	}
	probe := normalizeRouteURI(probePath)
	if probe != "" && routeCovers(routeURI, probe) {
		if probe == "/" {
			return origin + "/", true
		}
		return origin + probe, true
	}
	return accessURL, false
}

// CallableGatewayURL 把路由模式收成一次真实请求。末尾的 * 是匹配符，不会出现在请求路径里。
func CallableGatewayURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return strings.TrimRight(raw, "*")
	}
	if strings.HasSuffix(u.Path, "*") {
		u.Path = strings.TrimSuffix(u.Path, "*")
		if u.Path == "" {
			u.Path = "/"
		}
	}
	u.Fragment = ""
	return u.String()
}

// ApplyGatewayCheckURL 用户改了入口时，仍只能打这套网关，且路径必须落在本单元路由上。
func ApplyGatewayCheckURL(defaultURL, routeURI, override string) (string, error) {
	return ApplyGatewayCheckURLAllowHost(defaultURL, routeURI, override, "")
}

// ApplyGatewayCheckURLAllowHost 允许把展示用的预发 Host 改写成数据面 origin 再探测。
func ApplyGatewayCheckURLAllowHost(defaultURL, routeURI, override, allowHost string) (string, error) {
	base := CallableGatewayURL(defaultURL)
	override = strings.TrimSpace(override)
	if override == "" {
		return base, nil
	}
	origin := requestOrigin(base)
	if origin == "" {
		return "", fmt.Errorf("还没有可测试的访问地址")
	}
	raw := override
	if !strings.Contains(raw, "://") {
		if !strings.HasPrefix(raw, "/") {
			raw = "/" + raw
		}
		raw = origin + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("入口只能使用这套网关的地址")
	}
	allowHost = strings.TrimSpace(allowHost)
	if allowHost != "" && hostnamesEqual(u.Host, allowHost) {
		ou, err := url.Parse(origin)
		if err == nil && ou.Host != "" {
			u.Scheme = ou.Scheme
			u.Host = ou.Host
		}
	}
	if u.Scheme+"://"+u.Host != origin {
		return "", fmt.Errorf("入口只能使用这套网关的地址")
	}
	if strings.Contains(u.EscapedPath(), "*") || strings.Contains(u.Path, "*") {
		return "", fmt.Errorf("路径里的 * 是匹配符，请改成实际路径")
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	if !routeCovers(routeURI, path) {
		return "", fmt.Errorf("这个路径不在本单元的路由上")
	}
	u.Path = path
	u.Fragment = ""
	if len(u.String()) > 512 {
		return "", fmt.Errorf("入口地址过长")
	}
	return u.String(), nil
}

// GatewayCheckCall 一次经网关的探测。Method 空则 GET。
type GatewayCheckCall struct {
	URL         string
	Host        string
	ViaProbe    bool
	HeaderName  string
	HeaderValue string
	Method      string
	Body        string
}

// PrepareGatewayCheckCall 校验可选的白名单头和报文。不改权重，也不代写 x-release-tag。
func PrepareGatewayCheckCall(in GatewayCheckCall) (GatewayCheckCall, error) {
	in.Method = strings.ToUpper(strings.TrimSpace(in.Method))
	if in.Method == "" {
		in.Method = http.MethodGet
	}
	if in.Method != http.MethodGet && in.Method != http.MethodPost {
		return in, fmt.Errorf("连通测试只支持 GET 或 POST")
	}
	in.HeaderName = strings.TrimSpace(in.HeaderName)
	in.HeaderValue = strings.TrimSpace(in.HeaderValue)
	if in.HeaderName == "" && in.HeaderValue != "" {
		return in, fmt.Errorf("填写了值就要带上头名")
	}
	if in.HeaderName != "" {
		if !headerNameOK(in.HeaderName) || forbiddenCheckHeader(in.HeaderName) {
			return in, fmt.Errorf("这个头不能由连通测试携带")
		}
		if in.HeaderValue == "" {
			return in, fmt.Errorf("请填写和白名单相同的值")
		}
		if len(in.HeaderValue) > 256 {
			return in, fmt.Errorf("头的值不能超过 256 个字符")
		}
	}
	if in.Method != http.MethodPost {
		in.Body = ""
	}
	if len(in.Body) > 2048 {
		return in, fmt.Errorf("请求报文不能超过 2048 个字符")
	}
	return in, nil
}

func headerNameOK(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return false
	}
	return true
}

func forbiddenCheckHeader(name string) bool {
	switch strings.ToLower(name) {
	case "host", "cookie", "authorization", "x-release-tag", "content-length", "transfer-encoding", "connection":
		return true
	default:
		return false
	}
}

// ExecuteGatewayCheck 对数据面发 GET。2xx 视为网关已到达该服务。
func ExecuteGatewayCheck(ctx context.Context, rawURL, hostHeader string, viaProbe bool) GatewayCheckResult {
	return ExecuteGatewayCheckCall(ctx, GatewayCheckCall{URL: rawURL, Host: hostHeader, ViaProbe: viaProbe})
}

// ExecuteGatewayCheckCall 经网关发一次请求。可选带上白名单头，便于临时槽验证。
func ExecuteGatewayCheckCall(ctx context.Context, call GatewayCheckCall) GatewayCheckResult {
	prepared, err := PrepareGatewayCheckCall(call)
	out := GatewayCheckResult{URL: strings.TrimSpace(prepared.URL), ViaProbe: prepared.ViaProbe}
	if err != nil {
		out.Message = err.Error()
		return out
	}
	if out.URL == "" {
		out.Message = "还没有可测试的访问地址"
		return out
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var reqBody io.Reader
	if prepared.Body != "" {
		reqBody = strings.NewReader(prepared.Body)
	}
	req, err := http.NewRequestWithContext(ctx, prepared.Method, out.URL, reqBody)
	if err != nil {
		out.Message = "访问地址无法发起请求"
		return out
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", gatewayCheckUserAgent)
	if prepared.Body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if prepared.HeaderName != "" {
		req.Header.Set(prepared.HeaderName, prepared.HeaderValue)
	}
	if host := strings.TrimSpace(prepared.Host); host != "" {
		req.Host = host
	}
	out.RequestText = formatRequestPacket(req)
	if prepared.Body != "" {
		out.RequestText += prepared.Body + "\n"
	}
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
		if prepared.ViaProbe {
			out.Message = "经网关访问探测路径成功"
		} else {
			out.Message = "经网关访问本服务路由成功"
		}
	case resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout:
		out.Message = "网关没有从该服务节点拿到正常响应"
		if us := strings.TrimSpace(resp.Header.Get("X-Apisix-Upstream-Status")); us != "" {
			out.Message += "（上游 " + us + "：多为 traffic_binding.backend_ref 不可达，例如本地 port-forward 已断开）"
		} else {
			out.Message += "（请检查本单元 backend_ref 是否仍监听）"
		}
	default:
		out.Message = fmt.Sprintf("请求已进入该路由，服务返回 HTTP %d", resp.StatusCode)
	}
	return out
}

// AnnotateGatewayCheck 预发/灰度打到公网正式路由时，把 502 说清楚。
func AnnotateGatewayCheck(unit *DeployUnit, out *GatewayCheckResult) {
	if unit == nil || out == nil || out.OK {
		return
	}
	if out.StatusCode != http.StatusBadGateway && out.StatusCode != http.StatusServiceUnavailable && out.StatusCode != http.StatusGatewayTimeout {
		return
	}
	switch {
	case IsPreReleaseUnit(unit):
		out.Message = "预发独立入口没有从预发槽拿到正常响应。请检查预发 backend_ref 是否仍监听（集群外网关常用 NodePort / host.docker.internal）。"
		if strings.TrimSpace(out.Note) == "" {
			out.Note = "预发测试打的是预发 Host 对应的 Route，不是正式主流量。"
		}
	case IsGrayUnit(unit):
		out.Message = "灰度不切主流量。这次若打到正式入口，上游仍是正式槽。正式槽不可达时会 502；灰度要等白名单路由指向灰度槽的 backend_ref。"
	}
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

func hostnamesEqual(a, b string) bool {
	ha := hostnameOnly(a)
	hb := hostnameOnly(b)
	return ha != "" && strings.EqualFold(ha, hb)
}

func hostnameOnly(hostport string) string {
	hostport = strings.TrimSpace(hostport)
	if hostport == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return hostport
}
