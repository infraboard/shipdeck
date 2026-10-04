package deployunit

import (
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
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/", "/*", "/healthz")
	if got != "http://127.0.0.1:9080/version" || !via {
		t.Fatalf("catch-all should use /version, url=%s via=%v", got, via)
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
	got, via := SelectGatewayCheck("http://127.0.0.1:9080/", PublishedRouteURI(ExposureSpec{PathPrefix: "/"}, "http://127.0.0.1:9080/"), "/healthz")
	if got != "http://127.0.0.1:9080/version" || !via {
		t.Fatalf("slash prefix check url=%s via=%v", got, via)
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
