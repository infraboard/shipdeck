//go:build integration

package gateway_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

func TestFetchGatewayMetrics_LocalAPISIXScrape(t *testing.T) {
	scrapeURL := strings.TrimSpace(os.Getenv("APISIX_METRICS_URL"))
	if scrapeURL == "" {
		scrapeURL = "http://127.0.0.1:9091/apisix/prometheus/metrics"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gw := &gateway.Gateway{
		DataplaneURL: "http://127.0.0.1:9080",
		MetricsURL:   scrapeURL,
	}
	out, err := gateway.FetchGatewayMetrics(ctx, gw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Available {
		t.Fatalf("metrics unavailable: %s (run make apisix-up and ensure prometheus export on :9091)", out.Message)
	}
	if out.Source != "apisix_scrape" {
		t.Fatalf("source=%s", out.Source)
	}
	if out.Summary == nil || out.Summary.IsRate {
		t.Fatalf("summary=%+v", out.Summary)
	}
}
