package gateway_test

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// 网关进集群后，「网关指标」必须经**集群 agent** 抓取 ✓
// （否则平台本机解析不了 `<svc>.<ns>` ⇒ 整块指标不可用 ✗，真实踩到 `lookup ...svc: no such host` ✗）。
func TestMetricsHTTPClientSelectsClusterTransport(t *testing.T) {
	old := clusterproxy.ResolveClusterIDFunc
	clusterproxy.ResolveClusterIDFunc = func(_ context.Context, env string) (string, error) {
		return "k8s:" + env, nil
	}
	defer func() { clusterproxy.ResolveClusterIDFunc = old }()

	// 集群内地址 ⇒ 经 agent 的 Transport
	cli, err := gateway.MetricsHTTPClientForTest(context.Background(), &gateway.Gateway{
		EnvironmentId: "env-1",
		Address:       "http://apisix.shipdeck-gateway.svc:9180",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cli.Transport.(*clusterproxy.Transport); !ok {
		t.Fatalf("集群内网关必须用 clusterproxy.Transport，got %T", cli.Transport)
	}

	// 集群外地址（遗留/本机）⇒ 平台本机直连（默认 Transport）
	cli2, err := gateway.MetricsHTTPClientForTest(context.Background(), &gateway.Gateway{
		EnvironmentId: "env-1",
		Address:       "http://127.0.0.1:29180",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cli2.Transport != nil {
		t.Fatalf("集群外网关应用默认 Transport，got %T", cli2.Transport)
	}
}
