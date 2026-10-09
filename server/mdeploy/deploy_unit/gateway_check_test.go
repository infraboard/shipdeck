package deployunit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSelectGatewayCheckDoesNotCrossRoutes(t *testing.T) {
	got, via := SelectGatewayCheck("http://127.0.0.1:9080/routes", "/routes", "/healthz")
	if got != "http://127.0.0.1:9080/routes" || via {
		t.Fatalf("exact route must not use another path, url=%s via=%v", got, via)
	}
	// 根路由且**不带 Host**：裸 `/version` 会和别的服务撞车（假绿 ✗）⇒ 改打访问地址本身 ✓。
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/", "/*", "/healthz")
	if got != "http://127.0.0.1:9080/" || !via {
		t.Fatalf("catch-all without host should probe the site root, url=%s via=%v", got, via)
	}
	// 根路由 + **带 Host**：路由已被域名隔离 ✓，仍用平台约定路径 ✓。
	got, via = SelectGatewayCheckWithHost("http://127.0.0.1:9080/", "/*", "/healthz", "demo-shop-web-prod.local")
	if got != "http://127.0.0.1:9080/version" || !via {
		t.Fatalf("catch-all with host keeps /version, url=%s via=%v", got, via)
	}
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/payments", "/payments*", "/healthz")
	if got != "http://127.0.0.1:9080/payments/version" || !via {
		t.Fatalf("prefix route should use /<service>/version, url=%s via=%v", got, via)
	}
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/stock/1", "/stock*", "/stock/healthz")
	if got != "http://127.0.0.1:9080/stock/version" || !via {
		t.Fatalf("member prefix prefers /version over health, url=%s via=%v", got, via)
	}
}

func TestGatewayVersionPath(t *testing.T) {
	cases := map[string]string{
		"/*":         "/version",
		"/payments*": "/payments/version",
		"/stock*":    "/stock/version",
		"/orders":    "/orders/version",
		"/":          "/version",
	}
	for in, want := range cases {
		if got := GatewayVersionPath(in); got != want {
			t.Fatalf("%s => %s, want %s", in, got, want)
		}
	}
}

func TestApplyGatewayCheckURL(t *testing.T) {
	got, err := ApplyGatewayCheckURL("http://127.0.0.1:9080/payments*", "/payments*", "")
	if err != nil || got != "http://127.0.0.1:9080/payments" {
		t.Fatalf("strip star: %s %v", got, err)
	}
	got, err = ApplyGatewayCheckURL("http://127.0.0.1:9080/payments*", "/payments*", "http://127.0.0.1:9080/payments/1")
	if err != nil || got != "http://127.0.0.1:9080/payments/1" {
		t.Fatalf("same route: %s %v", got, err)
	}
	if _, err = ApplyGatewayCheckURL("http://127.0.0.1:9080/payments*", "/payments*", "http://127.0.0.1:9080/orders"); err == nil {
		t.Fatal("other path should be rejected")
	}
	if _, err = ApplyGatewayCheckURL("http://127.0.0.1:9080/payments*", "/payments*", "http://evil.example/payments"); err == nil {
		t.Fatal("other host should be rejected")
	}
	if _, err = ApplyGatewayCheckURL("http://127.0.0.1:9080/payments*", "/payments*", "http://127.0.0.1:9080/payments*"); err == nil {
		t.Fatal("literal star should be rejected")
	}
}

func TestPublishedRouteURI(t *testing.T) {
	if got := PublishedRouteURI(ExposureSpec{PathPrefix: "routes"}, "http://gw/routes"); got != "/routes" {
		t.Fatalf("prefix %s", got)
	}
	if got := PublishedRouteURI(ExposureSpec{}, "http://gw/"); got != "/*" {
		t.Fatalf("root %s", got)
	}
	if got := PublishedRouteURI(ExposureSpec{PathPrefix: "/"}, "http://gw/"); got != "/*" {
		t.Fatalf("slash prefix should be catch-all, got %s", got)
	}
	// `/` 前缀就是根路由 ✓；不带 Host 时打站点根 ✓（裸 `/version` 会和别的服务撞车 ✗，见 A49 ✓）。
	got, via := SelectGatewayCheck("http://127.0.0.1:9080/", PublishedRouteURI(ExposureSpec{PathPrefix: "/"}, "http://127.0.0.1:9080/"), "/healthz")
	if got != "http://127.0.0.1:9080/" || !via {
		t.Fatalf("slash prefix check url=%s via=%v", got, via)
	}
}

// 集群内网关必须用**调用方给的传输** ✓（经集群 agent ✓）：真实踩到 —— 网关进集群后
// 数据面地址是 `apisix.shipdeck-gateway.svc` ✗，平台本机解析不了 ⇒ 整块报"网关入口不可达" ✗（A43 ✓）。
func TestExecuteGatewayCheckUsesGivenClient(t *testing.T) {
	rt := &stubRoundTripper{}
	got := ExecuteGatewayCheckCall(t.Context(), GatewayCheckCall{
		URL:    "http://apisix.shipdeck-gateway.svc:9080/payments/version",
		Host:   "pre.demo-payment-prod-slot-b.local",
		Client: &http.Client{Transport: rt},
	})
	if !rt.used {
		t.Fatal("必须用调用方给的传输（集群内网关 ⇒ 经集群 agent）")
	}
	if got.OK || got.StatusCode != 0 {
		t.Fatalf("传输层被桩接管却拿到响应：%+v", got)
	}
	if !strings.Contains(got.Message, "网关入口不可达") {
		t.Fatalf("传输失败仍应是「网关入口不可达」：%q", got.Message)
	}
}

type stubRoundTripper struct{ used bool }

func (s *stubRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	s.used = true
	return nil, errors.New(`dial tcp: lookup apisix.shipdeck-gateway.svc: no such host`)
}

func TestGatewayCheckHostSkipsGrayClonedHost(t *testing.T) {
	acc := &AccessView{URL: "http://apisix.shipdeck-gateway.svc:9080/payments", Host: "pre.demo-payment-prod-slot-b.local"}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{ReleaseShape: SHAPE_GRAY, SlotRole: SLOT_GRAY}}
	if got := GatewayCheckHost(gray, acc); got != "" {
		t.Fatalf("灰度槽不该带克隆来的 pre. 域名（会打到预发验证路由 ✗），got %q", got)
	}
	// 其余槽照旧带本槽域名 ✓（它们的路由就是按 Host 建的 ✓）。
	if got := GatewayCheckHost(&DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{ReleaseShape: SHAPE_PRE_RELEASE}}, acc); got != "pre.demo-payment-prod-slot-b.local" {
		t.Fatalf("预发槽应带本槽域名，got %q", got)
	}
	if got := GatewayCheckHost(&DeployUnit{}, acc); got != "pre.demo-payment-prod-slot-b.local" {
		t.Fatalf("正式槽应带本槽域名，got %q", got)
	}
	if got := GatewayCheckHost(nil, nil); got != "" {
		t.Fatalf("空入参应为空，got %q", got)
	}
}

// 灰度槽的 host **不都是**克隆来的 ✓：`demo-shop-web-prod-gray` 的域名就是它自己的，
// 而它在网关上的灰度路由本来就按这个 Host 建 ⇒ 不带 Host 就打不到它 ✗，
// 反而命中别的服务的 `/version` 并回 200 ✗（假绿 ✗，见 A49 ✓）。
func TestGatewayCheckHostKeepsGrayOwnHost(t *testing.T) {
	acc := &AccessView{URL: "http://apisix.shipdeck-gateway.svc:9080/", Host: "demo-shop-web-prod.local"}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{ReleaseShape: SHAPE_GRAY, SlotRole: SLOT_GRAY}}
	if got := GatewayCheckHost(gray, acc); got != "demo-shop-web-prod.local" {
		t.Fatalf("灰度槽自己的域名要带上（否则打不到它的路由 ✗），got %q", got)
	}
}

// 网关自己回的「没命中路由」不是"服务返回 404" ✗：报文必须说清楚 ✓。
func TestAnnotateGatewayCheckExplainsRouteMiss(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error_msg":"404 Route Not Found"}`))
	}))
	defer srv.Close()
	out := ExecuteGatewayCheck(context.Background(), srv.URL+"/", "", true)
	if out.OK {
		t.Fatal("404 不该算通")
	}
	if !strings.Contains(out.Message, "没有命中任何路由") {
		t.Fatalf("应说明是网关没命中路由，got %q", out.Message)
	}
}

func TestExecuteGatewayCheckOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/routes" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"service":"demo-gateway"}`))
	}))
	defer srv.Close()
	got := ExecuteGatewayCheck(t.Context(), srv.URL+"/routes", "shop.example", false)
	if !got.OK || got.StatusCode != 200 || got.Message == "" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.RequestText, "GET /routes HTTP/1.1") || !strings.Contains(got.RequestText, "Host: shop.example") {
		t.Fatalf("request packet:\n%s", got.RequestText)
	}
	if !strings.Contains(got.ResponseText, "HTTP/1.1 200 OK") || !strings.Contains(got.ResponseText, `"service":"demo-gateway"`) {
		t.Fatalf("response packet:\n%s", got.ResponseText)
	}
}

func TestExecuteGatewayCheckKeepsUpstreamStatusAndHidesCookie(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "session=secret")
		w.Header().Set("X-APISIX-Upstream-Status", "502")
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	got := ExecuteGatewayCheck(t.Context(), srv.URL+"/routes", "", false)
	if got.StatusCode != http.StatusFound {
		t.Fatalf("redirect must stay on the gateway response, status=%d", got.StatusCode)
	}
	if strings.Contains(got.ResponseText, "secret") || !strings.Contains(got.ResponseText, "Set-Cookie: （已隐藏）") {
		t.Fatalf("cookie leaked:\n%s", got.ResponseText)
	}
	if !strings.Contains(got.ResponseText, "X-Apisix-Upstream-Status: 502") && !strings.Contains(got.ResponseText, "X-APISIX-Upstream-Status: 502") {
		t.Fatalf("upstream status missing:\n%s", got.ResponseText)
	}
}

func TestExecuteGatewayCheckTruncatesBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("a", gatewayCheckBodyLimit+32)))
	}))
	defer srv.Close()
	got := ExecuteGatewayCheck(t.Context(), srv.URL+"/", "", false)
	if !strings.Contains(got.ResponseText, "已截断") {
		t.Fatalf("expected truncation:\n%s", got.ResponseText)
	}
	_, body, ok := strings.Cut(got.ResponseText, "\n\n")
	if !ok || strings.Count(body, "a") != gatewayCheckBodyLimit {
		t.Fatalf("body not limited, count=%d", strings.Count(body, "a"))
	}
}

func TestExecuteGatewayCheckSendsAdmitHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gray-Uid") != "u10001" {
			t.Fatalf("header %q", r.Header.Get("X-Gray-Uid"))
		}
		if r.Header.Get("X-Release-Tag") != "" {
			t.Fatal("client must not supply the release tag")
		}
		if r.Method != http.MethodPost {
			t.Fatalf("method %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"order_id":"gray"}` {
			t.Fatalf("body %s", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"version":"v1.0.0"}`))
	}))
	defer srv.Close()
	got := ExecuteGatewayCheckCall(t.Context(), GatewayCheckCall{
		URL: srv.URL + "/payments", Method: "POST", Body: `{"order_id":"gray"}`,
		HeaderName: "X-Gray-Uid", HeaderValue: "u10001",
	})
	if !got.OK || !strings.Contains(got.RequestText, "X-Gray-Uid: u10001") || !strings.Contains(got.ResponseText, "v1.0.0") {
		t.Fatalf("%+v", got)
	}
}

func TestPrepareGatewayCheckRejectsReleaseTag(t *testing.T) {
	_, err := PrepareGatewayCheckCall(GatewayCheckCall{HeaderName: "x-release-tag", HeaderValue: "rs"})
	if err == nil {
		t.Fatal("release tag must not be supplied by the check")
	}
}

func TestGatewayCheckBlockReason(t *testing.T) {
	if GatewayCheckBlockReason(&AccessView{Blocker: AccessBlockerNotApplicable}) == "" {
		t.Fatal("worker should be blocked")
	}
	if GatewayCheckBlockReason(&AccessView{URL: "http://gw/routes"}) != "" {
		t.Fatal("url should be testable")
	}
	if GatewayCheckBlockReason(&AccessView{URL: "http://gw/", CheckBlocked: "预发还没有上游"}) == "" {
		t.Fatal("check_blocked should disable button")
	}
}

func TestApplyGatewayCheckURLAllowHost(t *testing.T) {
	got, err := ApplyGatewayCheckURLAllowHost("http://127.0.0.1:19080/version", "/*", "http://pre.shop.xxx.com:19080/version", "pre.shop.xxx.com")
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://127.0.0.1:19080/version" {
		t.Fatalf("%s", got)
	}
}

func TestAnnotateGatewayCheckPre(t *testing.T) {
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	out := GatewayCheckResult{StatusCode: 502, Message: "网关没有从该服务节点拿到正常响应"}
	AnnotateGatewayCheck(pre, &out)
	if !strings.Contains(out.Message, "预发独立入口") {
		t.Fatalf("message=%s", out.Message)
	}
}

// 灰度槽打主路由 502 时，报文必须**指向正式槽** ✓、并给出"验证自己"的正确方式 ✓
// （真实误判：灰度单元被误报成"自己不可达" ✗，其实是正式槽没部署 ✓）。
func TestAnnotateGatewayCheckGray(t *testing.T) {
	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.ReleaseShape = SHAPE_GRAY
	out := GatewayCheckResult{StatusCode: 502, Message: "网关没有从该服务节点拿到正常响应"}
	AnnotateGatewayCheck(gray, &out)
	if !strings.Contains(out.Message, "正式槽") || !strings.Contains(out.Message, "灰度单元") {
		t.Fatalf("message=%s", out.Message)
	}
	if !strings.Contains(out.Note, "带准入头") {
		t.Fatalf("note=%s", out.Note)
	}
	// 成功时不得改动任何文案 ✓（只有失败+5xx 才注解 ✓）。
	ok := GatewayCheckResult{StatusCode: 200, Message: "经网关访问本服务路由成功"}
	AnnotateGatewayCheck(gray, &ok)
	if ok.Message != "经网关访问本服务路由成功" || ok.Note != "" {
		t.Fatalf("msg=%s note=%s", ok.Message, ok.Note)
	}
}

// 2026-10-08 现场 ✓：网关搬进集群后记录收敛成 Service DNS ⇒ 正式槽**没建 Service** 时是
// **503（解析不到）** ✗，而"上游在但实例全挂"才是 **502** ✓ —— 两种必须分开说 ✓，
// 否则用户会把"槽还没部署"读成"网关/灰度坏了" ✗。
func TestAnnotateGatewayCheckDistinguishes503And502(t *testing.T) {
	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.ReleaseShape = SHAPE_GRAY

	unavailable := GatewayCheckResult{StatusCode: 503}
	AnnotateGatewayCheck(gray, &unavailable)
	if !strings.Contains(unavailable.Message, "解析不到") || !strings.Contains(unavailable.Message, "Service") {
		t.Fatalf("503 必须说清是解析不到上游，message=%s", unavailable.Message)
	}
	if !strings.Contains(unavailable.Message, "灰度单元") {
		t.Fatalf("仍须声明与灰度自身无关，message=%s", unavailable.Message)
	}

	bad := GatewayCheckResult{StatusCode: 502}
	AnnotateGatewayCheck(gray, &bad)
	if strings.Contains(bad.Message, "解析不到") {
		t.Fatalf("502 不得复用 503 的措辞，message=%s", bad.Message)
	}
	if !strings.Contains(bad.Message, "没有活实例") {
		t.Fatalf("502 应指向连不上/没有活实例，message=%s", bad.Message)
	}

	// 正式槽自己 5xx ✓ 也要注解（以前只在灰度/预发分支处理 ✗ ⇒ 用户只看到裸报文 ✗）。
	stable := NewDeployUnit(*NewCreateDeployUnitSpec())
	stable.ReleaseShape = SHAPE_SINGLE
	serving := GatewayCheckResult{StatusCode: 503, Message: "网关没有从该服务节点拿到正常响应"}
	AnnotateGatewayCheck(stable, &serving)
	if !strings.Contains(serving.Message, "正式入口的上游") {
		t.Fatalf("稳定槽 5xx 必须给出人话结论，message=%s", serving.Message)
	}
}
