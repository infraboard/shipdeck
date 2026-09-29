package deployunit

import (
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
	if got != "http://127.0.0.1:9080/healthz" || !via {
		t.Fatalf("catch-all should use probe, url=%s via=%v", got, via)
	}
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/payments", "/payments*", "/healthz")
	if got != "http://127.0.0.1:9080/payments" || via {
		t.Fatalf("prefix route must cover the probe, url=%s via=%v", got, via)
	}
	got, via = SelectGatewayCheck("http://127.0.0.1:9080/stock/1", "/stock*", "/stock/healthz")
	if got != "http://127.0.0.1:9080/stock/healthz" || !via {
		t.Fatalf("member prefix, url=%s via=%v", got, via)
	}
}

func TestPublishedRouteURI(t *testing.T) {
	if got := PublishedRouteURI(ExposureSpec{PathPrefix: "routes"}, "http://gw/routes"); got != "/routes" {
		t.Fatalf("prefix %s", got)
	}
	if got := PublishedRouteURI(ExposureSpec{}, "http://gw/"); got != "/*" {
		t.Fatalf("root %s", got)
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

func TestGatewayCheckBlockReason(t *testing.T) {
	if GatewayCheckBlockReason(&AccessView{Blocker: AccessBlockerNotApplicable}) == "" {
		t.Fatal("worker should be blocked")
	}
	if GatewayCheckBlockReason(&AccessView{URL: "http://gw/routes"}) != "" {
		t.Fatal("url should be testable")
	}
}
