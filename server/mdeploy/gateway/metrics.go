package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
	"github.com/infraboard/shipdeck/server/pkg/promapi"
)

const metricsWindow = "5m"

// FetchGatewayMetrics 从 Prometheus 或 APISIX 指标导出读取网关概览指标。
//
// **"从哪抓"由网关地址形态决定** ✓：集群内地址（`<svc>.<ns>` ✓）经**集群 agent** ✓
// （否则平台本机解析不了 `.svc` ⇒ 整个「网关指标」不可用 ✗，见 `clusterproxy.Transport` ✓）。
func FetchGatewayMetrics(ctx context.Context, gw *Gateway, routeIndex map[string]GatewayRoute) (*GatewayMetrics, error) {
	if gw == nil {
		return &GatewayMetrics{Available: false, Message: "gateway is required"}, nil
	}
	endpoint, mode := resolveMetricsEndpoint(gw)
	if endpoint == "" {
		return &GatewayMetrics{
			Available: false,
			Message:   "未配置 metrics_url，且无法从数据面推断 APISIX 指标地址；请在网关登记 Prometheus 或 /apisix/prometheus/metrics",
		}, nil
	}
	httpClient, err := newMetricsHTTPClient(ctx, gw)
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	switch mode {
	case "prometheus":
		return fetchViaPrometheus(ctx, endpoint, routeIndex, httpClient)
	default:
		return fetchViaScrape(ctx, endpoint, routeIndex, httpClient)
	}
}

// newMetricsHTTPClient 按**网关位置**选择传输 ✓（集群内 ⇒ 经 agent ✓；其余 ⇒ 平台本机直连 ✓）。
func newMetricsHTTPClient(ctx context.Context, gw *Gateway) (*http.Client, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	if gw == nil {
		return client, nil
	}
	addr := strings.TrimSpace(gw.Address)
	if addr == "" {
		return client, nil
	}
	kind, err := clusterproxy.ClassifyEndpoint(addr)
	if err != nil || kind != clusterproxy.AddressClusterInternal {
		return client, nil
	}
	clusterID, err := clusterproxy.ResolveClusterID(ctx, gw.EnvironmentId)
	if err != nil {
		return nil, fmt.Errorf("网关 %s 是集群内地址，但环境 %s 解析不到集群身份，无法经集群 agent 抓取指标: %w", addr, gw.EnvironmentId, err)
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: &clusterproxy.Transport{ClusterID: clusterID}}, nil
}

func fetchViaPrometheus(ctx context.Context, base string, routeIndex map[string]GatewayRoute, httpClient *http.Client) (*GatewayMetrics, error) {
	cli := &promapi.Client{BaseURL: promapi.NormalizePrometheusBase(base), HTTP: httpClient}
	total, err := cli.QueryScalar(ctx, fmt.Sprintf("sum(rate(apisix_http_status[%s]))", metricsWindow))
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	err4xx, err := cli.QueryScalar(ctx, fmt.Sprintf(`sum(rate(apisix_http_status{code=~"4.."}[%s]))`, metricsWindow))
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	err5xx, err := cli.QueryScalar(ctx, fmt.Sprintf(`sum(rate(apisix_http_status{code=~"5.."}[%s]))`, metricsWindow))
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	routeSamples, err := cli.QueryVector(ctx, fmt.Sprintf(`topk(20, sum by (route) (rate(apisix_http_status[%s])))`, metricsWindow))
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	out := &GatewayMetrics{
		Available: true,
		Source:    "prometheus",
		Window:    metricsWindow,
		Message:   "Prometheus 近 5 分钟平均 QPS",
		Summary:   buildSummary(total, err4xx, err5xx, true),
		Routes:    routeMetricsFromSamples(routeSamples, routeIndex, true),
	}
	return out, nil
}

func fetchViaScrape(ctx context.Context, metricsURL string, routeIndex map[string]GatewayRoute, httpClient *http.Client) (*GatewayMetrics, error) {
	snap, err := promapi.FetchAPISIXScrape(ctx, metricsURL, httpClient)
	if err != nil {
		return &GatewayMetrics{Available: false, Message: err.Error()}, nil
	}
	routes := make([]GatewayRouteMetrics, 0, len(snap.RouteTotals))
	for routeID, total := range snap.RouteTotals {
		item := GatewayRouteMetrics{
			RouteId:      routeID,
			RequestTotal: total,
		}
		if meta, ok := routeIndex[routeID]; ok {
			item.LaneId = meta.LaneId
			item.Managed = meta.Managed
		}
		routes = append(routes, item)
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].RequestTotal > routes[j].RequestTotal })
	if len(routes) > 20 {
		routes = routes[:20]
	}
	out := &GatewayMetrics{
		Available: true,
		Source:    "apisix_scrape",
		Message:   "APISIX 指标导出累计值；配置 Prometheus 地址可展示 QPS",
		Summary: &GatewayMetricsSummary{
			RequestTotal:  snap.TotalRequests,
			Error4xxTotal: snap.Error4xxTotal,
			Error5xxTotal: snap.Error5xxTotal,
			IsRate:        false,
		},
		Routes: routes,
	}
	if snap.TotalRequests > 0 {
		out.Summary.Error4xxRatio = snap.Error4xxTotal / snap.TotalRequests
		out.Summary.Error5xxRatio = snap.Error5xxTotal / snap.TotalRequests
	}
	return out, nil
}

func buildSummary(total, err4xx, err5xx float64, isRate bool) *GatewayMetricsSummary {
	s := &GatewayMetricsSummary{
		RequestRate:  total,
		Error4xxRate: err4xx,
		Error5xxRate: err5xx,
		IsRate:       isRate,
	}
	if isRate {
		s.RequestTotal = 0
	} else {
		s.RequestTotal = total
		s.RequestRate = 0
	}
	if total > 0 {
		s.Error4xxRatio = err4xx / total
		s.Error5xxRatio = err5xx / total
	}
	return s
}

func routeMetricsFromSamples(samples []promapi.Sample, routeIndex map[string]GatewayRoute, isRate bool) []GatewayRouteMetrics {
	out := make([]GatewayRouteMetrics, 0, len(samples))
	for _, s := range samples {
		routeID := strings.TrimSpace(s.Metric["route"])
		if routeID == "" {
			routeID = "_"
		}
		item := GatewayRouteMetrics{RouteId: routeID}
		if isRate {
			item.RequestRate = s.Value
		} else {
			item.RequestTotal = s.Value
		}
		if meta, ok := routeIndex[routeID]; ok {
			item.LaneId = meta.LaneId
			item.Managed = meta.Managed
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		if isRate {
			return out[i].RequestRate > out[j].RequestRate
		}
		return out[i].RequestTotal > out[j].RequestTotal
	})
	return out
}

func resolveMetricsEndpoint(gw *Gateway) (endpoint, mode string) {
	if u := strings.TrimSpace(gw.MetricsURL); u != "" {
		if promapi.IsPrometheusServerURL(u) {
			return promapi.NormalizePrometheusBase(u), "prometheus"
		}
		return u, "scrape"
	}
	if dp := strings.TrimSpace(gw.DataplaneURL); dp != "" {
		return joinURLPath(dp, "/apisix/prometheus/metrics"), "scrape"
	}
	if host := hostFromGatewayAddress(gw.Address); host != "" {
		return fmt.Sprintf("http://%s:9091/apisix/prometheus/metrics", host), "scrape"
	}
	return "", ""
}

func joinURLPath(base, path string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if path == "" {
		return base
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

func hostFromGatewayAddress(address string) string {
	address = strings.TrimSpace(address)
	if address == "" {
		return ""
	}
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	host := u.Hostname()
	if host == "127.0.0.1" || host == "localhost" {
		return host
	}
	return host
}

func RouteIndexFrom(items []GatewayRoute) map[string]GatewayRoute {
	out := make(map[string]GatewayRoute, len(items))
	for _, r := range items {
		id := strings.TrimSpace(r.Id)
		if id == "" {
			continue
		}
		out[id] = r
	}
	return out
}

// ResolveMetricsEndpointForTest 暴露 endpoint 推断逻辑供单测使用。
func ResolveMetricsEndpointForTest(gw *Gateway) (string, string) {
	return resolveMetricsEndpoint(gw)
}

// MetricsHTTPClientForTest 暴露"按网关位置选传输"的逻辑供单测使用。
func MetricsHTTPClientForTest(ctx context.Context, gw *Gateway) (*http.Client, error) {
	return newMetricsHTTPClient(ctx, gw)
}
