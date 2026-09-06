package promapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/promapi"
)

func TestClient_QueryScalar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if got := r.URL.Query().Get("query"); got != "sum(rate(apisix_http_status[5m]))" {
			t.Fatalf("query=%q", got)
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,"12.5"]}]}}`))
	}))
	defer srv.Close()

	cli := &promapi.Client{BaseURL: srv.URL}
	got, err := cli.QueryScalar(context.Background(), "sum(rate(apisix_http_status[5m]))")
	if err != nil {
		t.Fatal(err)
	}
	if got != 12.5 {
		t.Fatalf("got=%v", got)
	}
}

func TestParseAPISIXScrape(t *testing.T) {
	body := strings.NewReader(`
# HELP apisix_http_status HTTP status codes per service in APISIX
apisix_http_status{code="200",route="lane-1",matched_uri="/api/*"} 100
apisix_http_status{code="404",route="lane-1",matched_uri="/api/*"} 3
apisix_http_status{code="500",route="lane-2",matched_uri="/"} 2
`)
	got, err := promapi.ParseAPISIXScrape(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalRequests != 105 {
		t.Fatalf("total=%v", got.TotalRequests)
	}
	if got.Error4xxTotal != 3 || got.Error5xxTotal != 2 {
		t.Fatalf("4xx=%v 5xx=%v", got.Error4xxTotal, got.Error5xxTotal)
	}
	if got.RouteTotals["lane-1"] != 103 || got.RouteTotals["lane-2"] != 2 {
		t.Fatalf("routes=%v", got.RouteTotals)
	}
}

func TestIsPrometheusServerURL(t *testing.T) {
	if !promapi.IsPrometheusServerURL("http://127.0.0.1:9090") {
		t.Fatal("expected prometheus server")
	}
	if promapi.IsPrometheusServerURL("http://127.0.0.1:9091/apisix/prometheus/metrics") {
		t.Fatal("expected scrape url")
	}
	if promapi.IsPrometheusServerURL("http://127.0.0.1:18080") {
		t.Fatal("random port should not be prometheus server")
	}
}
