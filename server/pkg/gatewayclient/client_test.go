package gatewayclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// 判据（docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）：
// 网关是**集群内**地址 ⇒ 走集群 agent ✓（平台本机绝不去连 ✗）；
// 网关在平台可达的网络上 ⇒ 本机直连 ✓。选择**只在这一处**发生 ✓。

func TestNewRoutesClusterInternalGatewayThroughAgent(t *testing.T) {
	oldResolve := clusterproxy.ResolveClusterIDFunc
	clusterproxy.Reset()
	t.Cleanup(func() {
		clusterproxy.ResolveClusterIDFunc = oldResolve
		clusterproxy.Reset()
	})
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) { return "k8s:127.0.0.1:6443", nil }

	stub := &recordingExecutor{resp: &clusterproxy.HTTPResponse{
		StatusCode: http.StatusUnauthorized,
		Body:       `{"error_msg":"invalid api key"}`,
	}}
	clusterproxy.Register(stub)

	cli, err := New(context.Background(), Access{
		EnvironmentID: "env-1",
		Endpoint:      "http://apisix.shipdeck-gateway.svc:9180",
		APIKey:        "k-1",
	})
	if err != nil {
		t.Fatalf("构造客户端失败：%v", err)
	}

	// 401 必须作为 **apisix.Error** 冒出来（= 网关的明确答复 ✓），
	// **不是** channel 不可用 ✗ —— 否则"key 不对"会被误读成"网关不可达" ✗。
	_, err = cli.Probe(context.Background())
	var apiErr *apisix.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("应把 401 原样回传为 apisix.Error，实际 %v", err)
	}

	if stub.clusterID != "k8s:127.0.0.1:6443" {
		t.Fatalf("必须按环境解析出的集群身份下发，实际 %q", stub.clusterID)
	}
	if !strings.Contains(stub.req.URL, "apisix.shipdeck-gateway.svc:9180/apisix/admin/routes") {
		t.Fatalf("URL 应由集群内基地址拼出，实际 %q", stub.req.URL)
	}
	if !headerEquals(stub.req.Headers, "X-API-KEY", "k-1") {
		t.Fatalf("必须带上 Admin Key，实际 %v", stub.req.Headers)
	}
}

// HTTP 头名大小写不敏感（平台侧 http.Header 会规范化 ✓）⇒ 断言不要依赖大小写 ✓。
func headerEquals(h map[string]string, key, want string) bool {
	for k, v := range h {
		if strings.EqualFold(k, key) {
			return v == want
		}
	}
	return false
}

func TestNewRejectsClusterInternalGatewayWithoutClusterIdentity(t *testing.T) {
	oldResolve := clusterproxy.ResolveClusterIDFunc
	t.Cleanup(func() { clusterproxy.ResolveClusterIDFunc = oldResolve })
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) {
		return "", errors.New("环境未解析到 k8s 设施")
	}

	_, err := New(context.Background(), Access{
		EnvironmentID: "env-1",
		Endpoint:      "apisix.shipdeck-gateway.svc:9180",
	})
	if err == nil {
		t.Fatal("集群内地址但解析不到集群身份 ⇒ 必须报错（不得悄悄退回本机直连）")
	}
	if !strings.Contains(err.Error(), "集群内地址") {
		t.Fatalf("错误信息应说清原因，实际 %v", err)
	}
}

func TestNewDirectlyReachesExternalGateway(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		if !strings.HasSuffix(r.URL.Path, "/apisix/admin/routes") {
			t.Errorf("路径不对：%s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	cli, err := New(context.Background(), Access{Endpoint: srv.URL, Timeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("构造客户端失败：%v", err)
	}
	if _, err := cli.Probe(context.Background()); err != nil {
		t.Fatalf("直连应成功：%v", err)
	}
	if !hit {
		t.Fatal("外部地址必须走本机直连（否则 dev 形态也一起坏掉）")
	}
}

func TestClusterTransportKeepsChannelErrorsDistinct(t *testing.T) {
	tr := &ClusterTransport{
		ClusterID: "k8s:h:6443",
		BaseURL:   "http://gw.ns:9180",
		Executor:  &recordingExecutor{err: clusterproxy.ErrChannelUnavailable},
	}
	_, err := tr.Do(context.Background(), &apisix.Request{Method: http.MethodGet, Path: "/apisix/admin/routes"})
	if !errors.Is(err, clusterproxy.ErrChannelUnavailable) {
		t.Fatalf("通道错误必须原样上抛（供上层区分'不可信'与'网关拒绝'），实际 %v", err)
	}
}

// 两条通道（本机直连 / 经集群 agent）**必须对同一逻辑请求拼出同一个 URL** ✓。
//
// 这是 `apisix.BuildURL` 存在的理由（**唯一实现** ✓）：曾经只有直连拼 URL ✓，
// 经 agent 是手拼 `k+"="+v` ✗ ⇒ query 未转义、顺序不稳 ⇒ 切通道才暴露 ✗。
// 变异：把 `ClusterTransport` 换回手拼 ⇒ 本用例红 ✓。
func TestClusterTransportBuildsSameURLAsDirectTransport(t *testing.T) {
	req := &apisix.Request{
		Method: http.MethodGet,
		Path:   "/apisix/admin/routes",
		Query:  map[string]string{"label": "shipdeck serving", "page": "1"},
	}

	var directURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		directURL = r.URL.RequestURI()
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	direct := &apisix.HTTPTransport{BaseURL: srv.URL, Timeout: 3 * time.Second}
	if _, err := direct.Do(context.Background(), req); err != nil {
		t.Fatalf("直连失败：%v", err)
	}

	stub := &recordingExecutor{resp: &clusterproxy.HTTPResponse{StatusCode: http.StatusOK, Body: `[]`}}
	cluster := &ClusterTransport{ClusterID: "k8s:h:6443", BaseURL: srv.URL, Executor: stub}
	if _, err := cluster.Do(context.Background(), req); err != nil {
		t.Fatalf("经集群 agent 失败：%v", err)
	}

	if !strings.HasSuffix(stub.req.URL, directURL) {
		t.Fatalf("两条通道必须拼出同一个 URL：直连=%q 经 agent=%q", directURL, stub.req.URL)
	}
	if strings.Contains(stub.req.URL, " ") {
		t.Fatalf("query 必须转义（未转义的地址会被网关/代理改写），实际 %q", stub.req.URL)
	}
}

type recordingExecutor struct {
	clusterID string
	req       clusterproxy.HTTPRequest
	resp      *clusterproxy.HTTPResponse
	err       error
}

func (e *recordingExecutor) Probe(context.Context, string, clusterproxy.Target) (*clusterproxy.ProbeResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (e *recordingExecutor) HTTP(_ context.Context, clusterID string, req clusterproxy.HTTPRequest) (*clusterproxy.HTTPResponse, error) {
	e.clusterID = clusterID
	e.req = req
	if e.err != nil {
		return nil, e.err
	}
	return e.resp, nil
}

func (e *recordingExecutor) Exec(context.Context, string, clusterproxy.ExecRequest) (*clusterproxy.ExecResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (e *recordingExecutor) Apply(context.Context, string, []byte) (*clusterproxy.ApplyResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (e *recordingExecutor) Observe(context.Context, string, string, clusterproxy.Ref) (*clusterproxy.Observed, error) {
	return nil, clusterproxy.ErrNotImplemented
}
