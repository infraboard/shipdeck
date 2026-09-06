package gateway_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

func TestFetchGatewayMetrics_Scrape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`apisix_http_status{code="200",route="lane-a"} 10` + "\n" +
			`apisix_http_status{code="500",route="lane-a"} 1` + "\n"))
	}))
	defer srv.Close()

	gw := &gateway.Gateway{MetricsURL: srv.URL}
	out, err := gateway.FetchGatewayMetrics(context.Background(), gw, map[string]gateway.GatewayRoute{
		"lane-a": {Id: "lane-a", LaneId: "lane-a", Managed: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Available {
		t.Fatalf("unavailable: %s", out.Message)
	}
	if out.Summary.RequestTotal != 11 {
		t.Fatalf("total=%v", out.Summary.RequestTotal)
	}
	if len(out.Routes) != 1 || out.Routes[0].LaneId != "lane-a" {
		t.Fatalf("routes=%+v", out.Routes)
	}
}

func TestFetchGatewayMetrics_Prometheus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		var val string
		switch {
		case strings.Contains(q, `code=~"4.."`):
			val = "0.5"
		case strings.Contains(q, `code=~"5.."`):
			val = "0.1"
		case strings.Contains(q, "by (route)"):
			_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{"route":"lane-b"},"value":[1,"3.2"]}]}}`))
			return
		default:
			val = "12.3"
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,"` + val + `"]}]}}`))
	}))
	defer srv.Close()

	gw := &gateway.Gateway{MetricsURL: srv.URL + "/api/v1"}
	out, err := gateway.FetchGatewayMetrics(context.Background(), gw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Available || !out.Summary.IsRate {
		t.Fatalf("out=%+v", out)
	}
	if out.Summary.RequestRate != 12.3 {
		t.Fatalf("rate=%v", out.Summary.RequestRate)
	}
}

func TestResolveMetricsEndpointFallback(t *testing.T) {
	gw := &gateway.Gateway{DataplaneURL: "http://gw.example.com:9080"}
	endpoint, mode := gateway.ResolveMetricsEndpointForTest(gw)
	if mode != "scrape" || !strings.HasSuffix(endpoint, "/apisix/prometheus/metrics") {
		t.Fatalf("endpoint=%s mode=%s", endpoint, mode)
	}
}
