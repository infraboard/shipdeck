package clusterproxy

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// 集群内地址必须走集群 agent ✓ —— 平台本机解析不了 `.svc` ✗
//（真实代价：网关进集群后「连通测试」整块报"网关入口不可达" ✗，见 A43/A45 ✓）。
func TestHTTPClientForClusterInternalUsesAgentTransport(t *testing.T) {
	old := ResolveClusterIDFunc
	ResolveClusterIDFunc = func(context.Context, string) (string, error) { return "k8s:test:6443", nil }
	t.Cleanup(func() { ResolveClusterIDFunc = old })

	cases := []string{
		"http://apisix.shipdeck-gateway.svc:9080/payments",
		"http://apisix.shipdeck-gateway.svc.cluster.local:9080/payments",
		"http://10.103.63.242:9080/payments",
	}
	for _, addr := range cases {
		cli, err := HTTPClientFor(context.Background(), "env-prod", addr, 5*time.Second)
		if err != nil {
			t.Fatalf("%s 应能给出客户端：%v", addr, err)
		}
		tr, ok := cli.Transport.(*Transport)
		if !ok {
			t.Fatalf("%s 是集群内地址，必须经集群 agent，got %T", addr, cli.Transport)
		}
		if tr.ClusterID != "k8s:test:6443" {
			t.Fatalf("集群身份要带上（否则会打到别的集群 ✗），got %q", tr.ClusterID)
		}
		if cli.Timeout != 5*time.Second {
			t.Fatalf("超时要按调用方给，got %s", cli.Timeout)
		}
	}
}

// 集群外地址仍本机直连 ✓（不要为了"统一"把集群外流量也塞进 agent ✗）。
func TestHTTPClientForOutsideClusterKeepsDirect(t *testing.T) {
	called := false
	old := ResolveClusterIDFunc
	ResolveClusterIDFunc = func(context.Context, string) (string, error) {
		called = true
		return "", fmt.Errorf("不该被调用")
	}
	t.Cleanup(func() { ResolveClusterIDFunc = old })

	for _, addr := range []string{"http://127.0.0.1:29080/payments", "http://gw.example.com:9080/x", ""} {
		cli, err := HTTPClientFor(context.Background(), "env-prod", addr, 0)
		if err != nil {
			t.Fatalf("%q 应能给出直连客户端：%v", addr, err)
		}
		if cli.Transport != nil {
			t.Fatalf("%q 是集群外地址，应保持默认传输，got %T", addr, cli.Transport)
		}
		if cli.Timeout != 10*time.Second {
			t.Fatalf("超时缺省应为 10s，got %s", cli.Timeout)
		}
	}
	if called {
		t.Fatal("集群外地址不该去解析集群身份")
	}
}

// 解析不到集群身份时**明确报错** ✓：降级成直连会给出假的"不可达" ✗，比报错更难查 ✗。
func TestHTTPClientForClusterInternalWithoutClusterIdentity(t *testing.T) {
	old := ResolveClusterIDFunc
	ResolveClusterIDFunc = func(context.Context, string) (string, error) { return "", fmt.Errorf("环境下没有 k8s 设施") }
	t.Cleanup(func() { ResolveClusterIDFunc = old })

	if _, err := HTTPClientFor(context.Background(), "env-prod", "http://apisix.shipdeck-gateway.svc:9080/x", 0); err == nil {
		t.Fatal("集群内地址但解析不到集群身份，必须报错")
	}
}

// Transport 必须把 `Host` **单独**带过去 ✓：Go 会静默丢掉 Header 里的 Host ✗
// ⇒ 网关按 Host 染色时探活会打到默认路由 ✗（表现为"测了别的泳道还返回 200"✗）。
func TestTransportCarriesHostOverride(t *testing.T) {
	stub := &hostCaptureStub{}
	Register(stub)
	t.Cleanup(Reset)

	req, err := http.NewRequest(http.MethodGet, "http://apisix.shipdeck-gateway.svc:9080/payments/version", nil)
	if err != nil {
		t.Fatalf("构造请求失败：%v", err)
	}
	req.Host = "pre.demo-payment-prod-slot-b.local"
	req.Header.Set("Host", "should-be-ignored")
	req.Header.Set("Accept", "*/*")

	if _, err := (&Transport{ClusterID: "k8s:test:6443"}).RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip 失败：%v", err)
	}
	if stub.got.Host != "pre.demo-payment-prod-slot-b.local" {
		t.Fatalf("Host 必须经独立字段透传，got %q", stub.got.Host)
	}
	if _, ok := stub.got.Headers["Host"]; ok {
		t.Fatalf("Headers 里不该再带 Host（会被 net/http 忽略 ✗）：%v", stub.got.Headers)
	}
	if stub.got.Headers["Accept"] != "*/*" {
		t.Fatalf("其余请求头要照常带过去：%v", stub.got.Headers)
	}
}

// hostCaptureStub 复用 `probeStub`（其余能力照旧 ✓），只多记一次 HTTP 入参 ✓。
type hostCaptureStub struct {
	probeStub
	got HTTPRequest
}

func (e *hostCaptureStub) HTTP(_ context.Context, _ string, req HTTPRequest) (*HTTPResponse, error) {
	e.got = req
	return &HTTPResponse{StatusCode: 200, Body: "ok"}, nil
}
