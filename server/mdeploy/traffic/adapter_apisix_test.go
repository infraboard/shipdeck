package traffic_test

import (
	"context"
	"sync"
	"testing"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

func stubBackendProbeOK(t *testing.T) {
	t.Helper()
	old := traffic.ProbeBackendTCP
	traffic.ProbeBackendTCP = func(string, time.Duration) error { return nil }
	t.Cleanup(func() { traffic.ProbeBackendTCP = old })
	// 集群内地址不再走平台本机 TCP ✓ ⇒ 需要桩住 clusterproxy ✓（否则会去查设施/agent。
	stubClusterProbeOK(t)
}

// stubClusterProbeOK 桩住"集群内判定"的唯一入口 ✓（= 旧 ProbeBackendTCP 桩的等价物 ✓）。
func stubClusterProbeOK(t *testing.T) {
	t.Helper()
	clusterproxy.Register(reachableClusterExecutor{})
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) { return "cluster-1", nil }
	t.Cleanup(func() { clusterproxy.Reset() })
}

type reachableClusterExecutor struct{}

func (reachableClusterExecutor) Probe(context.Context, string, clusterproxy.Target) (*clusterproxy.ProbeResult, error) {
	return &clusterproxy.ProbeResult{Reachable: true, Viewpoint: "cluster"}, nil
}

func (reachableClusterExecutor) Exec(context.Context, string, clusterproxy.ExecRequest) (*clusterproxy.ExecResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (reachableClusterExecutor) HTTP(context.Context, string, clusterproxy.HTTPRequest) (*clusterproxy.HTTPResponse, error) {
	return nil, clusterproxy.ErrChannelUnavailable
}

func (reachableClusterExecutor) Apply(context.Context, string, []byte) (*clusterproxy.ApplyResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (reachableClusterExecutor) Observe(context.Context, string, string, clusterproxy.Ref) (*clusterproxy.Observed, error) {
	return nil, clusterproxy.ErrNotImplemented
}

// unverifiableClusterExecutor 模拟"平台无权下结论"✓（无在线 agent / 超时 / 通道不可用 ✓）。
type unverifiableClusterExecutor struct{}

func (unverifiableClusterExecutor) Probe(context.Context, string, clusterproxy.Target) (*clusterproxy.ProbeResult, error) {
	return nil, clusterproxy.ErrUnverifiable
}

func (unverifiableClusterExecutor) Exec(context.Context, string, clusterproxy.ExecRequest) (*clusterproxy.ExecResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (unverifiableClusterExecutor) HTTP(context.Context, string, clusterproxy.HTTPRequest) (*clusterproxy.HTTPResponse, error) {
	return nil, clusterproxy.ErrChannelUnavailable
}

func (unverifiableClusterExecutor) Apply(context.Context, string, []byte) (*clusterproxy.ApplyResult, error) {
	return nil, clusterproxy.ErrNotImplemented
}

func (unverifiableClusterExecutor) Observe(context.Context, string, string, clusterproxy.Ref) (*clusterproxy.Observed, error) {
	return nil, clusterproxy.ErrNotImplemented
}

type fakeAdmin struct {
	mu        sync.Mutex
	routes    map[string]*apisix.Route
	upstreams map[string]*apisix.Upstream
}

func newFakeAdmin() *fakeAdmin {
	return &fakeAdmin{
		routes:    map[string]*apisix.Route{},
		upstreams: map[string]*apisix.Upstream{},
	}
}

func notFound() error {
	return &apisix.Error{StatusCode: 404, Message: "not found"}
}

func cloneLabels(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (f *fakeAdmin) GetRoute(_ context.Context, id string) (*apisix.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.routes[id]
	if !ok {
		return nil, notFound()
	}
	cp := *r
	cp.Labels = cloneLabels(r.Labels)
	cp.Hosts = append([]string{}, r.Hosts...)
	return &cp, nil
}

func (f *fakeAdmin) PutRoute(_ context.Context, id string, in *apisix.Route) (*apisix.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *in
	cp.ID = id
	cp.Labels = cloneLabels(in.Labels)
	cp.Hosts = append([]string{}, in.Hosts...)
	f.routes[id] = &cp
	out := cp
	return &out, nil
}

func (f *fakeAdmin) PatchRoute(_ context.Context, id string, patch map[string]any) (*apisix.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.routes[id]
	if !ok {
		return nil, notFound()
	}
	if v, ok := patch["vars"].([]any); ok {
		r.Vars = v
	}
	if v, ok := patch["priority"].(int); ok {
		r.Priority = v
	}
	if v, ok := patch["upstream_id"].(string); ok {
		r.UpstreamID = v
	}
	if v, ok := patch["plugins"].(map[string]any); ok {
		r.Plugins = v
	}
	cp := *r
	return &cp, nil
}

func (f *fakeAdmin) ListRoutes(_ context.Context) ([]apisix.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]apisix.Route, 0, len(f.routes))
	for _, r := range f.routes {
		cp := *r
		cp.Labels = cloneLabels(r.Labels)
		cp.Hosts = append([]string{}, r.Hosts...)
		out = append(out, cp)
	}
	return out, nil
}

func (f *fakeAdmin) DeleteRoute(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.routes[id]; !ok {
		return notFound()
	}
	delete(f.routes, id)
	return nil
}

func (f *fakeAdmin) GetUpstream(_ context.Context, id string) (*apisix.Upstream, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.upstreams[id]
	if !ok {
		return nil, notFound()
	}
	cp := *u
	cp.Labels = cloneLabels(u.Labels)
	if u.Nodes != nil {
		cp.Nodes = apisix.Nodes{}
		for k, v := range u.Nodes {
			cp.Nodes[k] = v
		}
	}
	return &cp, nil
}

func (f *fakeAdmin) PutUpstream(_ context.Context, id string, in *apisix.Upstream) (*apisix.Upstream, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *in
	cp.ID = id
	cp.Labels = cloneLabels(in.Labels)
	if in.Nodes != nil {
		cp.Nodes = apisix.Nodes{}
		for k, v := range in.Nodes {
			cp.Nodes[k] = v
		}
	}
	f.upstreams[id] = &cp
	out := cp
	return &out, nil
}

func (f *fakeAdmin) SetUpstreamChecks(_ context.Context, id string, checks *apisix.UpstreamChecks) (*apisix.Upstream, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.upstreams[id]
	if !ok {
		return nil, notFound()
	}
	u.Checks = checks
	cp := *u
	return &cp, nil
}

func (f *fakeAdmin) SetUpstreamNodes(_ context.Context, id string, nodes apisix.Nodes) (*apisix.Upstream, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.upstreams[id]
	if !ok {
		return nil, notFound()
	}
	u.Nodes = apisix.Nodes{}
	for k, v := range nodes {
		u.Nodes[k] = v
	}
	cp := *u
	return &cp, nil
}

func (f *fakeAdmin) DeleteUpstream(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.upstreams[id]; !ok {
		return notFound()
	}
	delete(f.upstreams, id)
	return nil
}

func sampleLaneUnits() []*deployunit.DeployUnit {
	return []*deployunit.DeployUnit{
		{
			Id: "u-blue",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				AppId:     "app-1",
				ServiceId: "svc-1",
				SlotRole:  deployunit.SLOT_BLUE,
				Exposure:  deployunit.ExposureSpec{Enabled: true, PathPrefix: "/api/*", Hosts: []string{"api.example.com"}},
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
					BackendRef: "10.0.1.11:8080",
					IsActive:   true,
				},
			},
		},
		{
			Id: "u-green",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				AppId:     "app-1",
				ServiceId: "svc-1",
				SlotRole:  deployunit.SLOT_GREEN,
				Exposure:  deployunit.ExposureSpec{Enabled: true, PathPrefix: "/api/*", Hosts: []string{"api.example.com"}},
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
					BackendRef: "10.0.1.12:8080",
				},
			},
		},
	}
}

func TestInstallAdmitPluginKeepsExistingPlugins(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", sampleLaneUnits())
	if err := ad.SwitchBlueGreen(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN); err != nil {
		t.Fatal(err)
	}
	routeID, err := traffic.RouteID(route)
	if err != nil {
		t.Fatal(err)
	}
	fake.routes[routeID].Plugins = map[string]any{"proxy-rewrite": map[string]any{"uri": "/"}}
	plugin := map[string]any{"gateway_id": "gw-1", "snapshot_uri": "http://example/snapshot"}
	if err := ad.InstallAdmitPlugin(context.Background(), route, plugin); err != nil {
		t.Fatal(err)
	}
	got := fake.routes[routeID].Plugins
	if got["proxy-rewrite"] == nil {
		t.Fatal("existing plugin dropped")
	}
	inner, _ := got["shipdeck-admit"].(map[string]any)
	if inner["snapshot_uri"] != "http://example/snapshot" || inner["gateway_id"] != "gw-1" {
		t.Fatalf("plugin=%v", inner)
	}
}

func TestAPISIXAdapter_SwitchBlueGreen(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", sampleLaneUnits())
	if err := ad.SwitchBlueGreen(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN); err != nil {
		t.Fatal(err)
	}
	up, err := fake.GetUpstream(context.Background(), "lane-1")
	if err != nil {
		t.Fatal(err)
	}
	if up.Nodes["10.0.1.12:8080"] != 100 {
		t.Fatalf("green weight=%d", up.Nodes["10.0.1.12:8080"])
	}
	if up.Nodes["10.0.1.11:8080"] != 0 {
		t.Fatalf("blue weight=%d", up.Nodes["10.0.1.11:8080"])
	}
	if !traffic.IsManagedLabels(up.Labels) {
		t.Fatal("expected managed labels")
	}
	if up.Checks != nil {
		t.Fatal("default probe must not eject nodes")
	}
	rt, err := fake.GetRoute(context.Background(), "lane-1")
	if err != nil {
		t.Fatal(err)
	}
	if rt.URI != "/api/*" {
		t.Fatalf("uri=%s", rt.URI)
	}
}

func TestAPISIXAdapter_UpstreamCheckUsesUnitPath(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	units := sampleLaneUnits()
	units[0].WorkloadSpec.KindSpec = map[string]any{
		"probes": map[string]any{
			"readiness": map[string]any{"enabled": true, "path": "/readyz"},
		},
	}
	old := traffic.LookupServiceHealth
	traffic.LookupServiceHealth = func(context.Context, string) string { return "/actuator/health" }
	t.Cleanup(func() { traffic.LookupServiceHealth = old })
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", units)
	if err := ad.SwitchBlueGreen(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN); err != nil {
		t.Fatal(err)
	}
	up, err := fake.GetUpstream(context.Background(), "lane-1")
	if err != nil {
		t.Fatal(err)
	}
	if up.Checks == nil || up.Checks.Active == nil || up.Checks.Active.HTTPPath != "/readyz" {
		t.Fatalf("checks=%+v", up.Checks)
	}
}

func TestAPISIXAdapter_RefuseUnmanaged(t *testing.T) {
	fake := newFakeAdmin()
	_, _ = fake.PutUpstream(context.Background(), "lane-1", &apisix.Upstream{
		ID:    "lane-1",
		Nodes: apisix.Nodes{"1.1.1.1:80": 1},
	})
	ad := traffic.APISIXAdapter{Client: fake}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", sampleLaneUnits())
	err := ad.SwitchBlueGreen(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN)
	if err == nil {
		t.Fatal("expected refuse unmanaged")
	}
}

func TestAPISIXAdapter_SetWeightsAndObserve(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", sampleLaneUnits())
	if err := ad.SetWeights(context.Background(), route, map[string]int{"blue": 80, "green": 20}); err != nil {
		t.Fatal(err)
	}
	got, err := ad.Observe(context.Background(), route)
	if err != nil {
		t.Fatal(err)
	}
	if got["blue"] != 80 || got["green"] != 20 {
		t.Fatalf("observe=%v", got)
	}
}

func TestAPISIXAdapter_ApplyWhitelistPreservesCanaryWeights(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	units := sampleLaneUnits()
	units = append(units, &deployunit.DeployUnit{
		Id: "u-gray",
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_GRAY,
			TrafficBinding: &deployunit.TrafficBinding{
				Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
				BackendRef: "10.0.1.99:8080",
			},
		},
	})
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", units)
	if err := ad.SetWeights(context.Background(), route, map[string]int{"blue": 80, "green": 20}); err != nil {
		t.Fatal(err)
	}
	if err := ad.SelectReleaseTagSlot(context.Background(), route, "rel-1"); err != nil {
		t.Fatal(err)
	}
	got, err := ad.Observe(context.Background(), route)
	if err != nil {
		t.Fatal(err)
	}
	if got["blue"] != 80 || got["green"] != 20 {
		t.Fatalf("whitelist must not reset canary weights, observe=%v", got)
	}
}

func TestAPISIXAdapter_ApplyWhitelistAndRelease(t *testing.T) {
	stubBackendProbeOK(t)
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	units := sampleLaneUnits()
	units = append(units, &deployunit.DeployUnit{
		Id: "u-gray",
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_GRAY,
			TrafficBinding: &deployunit.TrafficBinding{
				Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
				BackendRef: "10.0.1.99:8080",
			},
		},
	})
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", units)
	if err := ad.SelectReleaseTagSlot(context.Background(), route, "rel-1"); err != nil {
		t.Fatal(err)
	}
	gray, err := fake.GetRoute(context.Background(), "lane-1--gray")
	if err != nil {
		t.Fatal(err)
	}
	if gray.Priority != 10 {
		t.Fatalf("priority=%d", gray.Priority)
	}
	if len(gray.Vars) != 1 || !varMatchesTag(gray.Vars[0], "rel-1") {
		t.Fatalf("vars=%v", gray.Vars)
	}
	if err := ad.SelectReleaseTagSlot(context.Background(), route, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := fake.GetRoute(context.Background(), "lane-1--gray"); !apisix.IsNotFound(err) {
		t.Fatalf("expected gray route deleted, err=%v", err)
	}
	if err := ad.SelectReleaseTagSlot(context.Background(), route, "rel-1"); err != nil {
		t.Fatal(err)
	}
	if err := ad.ReleaseGray(context.Background(), route); err != nil {
		t.Fatal(err)
	}
	if _, err := fake.GetUpstream(context.Background(), "lane-1--gray"); !apisix.IsNotFound(err) {
		t.Fatalf("expected gray upstream deleted, err=%v", err)
	}
}

func TestSelectReleaseTagSlotLeavesServingWhenUnreachable(t *testing.T) {
	ctx := context.Background()
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	units := sampleLaneUnits()
	units = append(units, &deployunit.DeployUnit{
		Id: "u-gray",
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_GRAY,
			TrafficBinding: &deployunit.TrafficBinding{
				Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
				BackendRef: "10.0.1.99:8080",
			},
		},
	})
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "lane-1", units)

	// ① 先让灰度路由**真的建起来** ✓（否则"不撤已有路由"无从谈起 ✗）。
	clusterproxy.Register(reachableClusterExecutor{})
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) { return "cluster-1", nil }
	t.Cleanup(func() { clusterproxy.Reset() })
	if err := ad.SelectReleaseTagSlot(ctx, route, "rel-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := fake.GetRoute(ctx, "lane-1--gray"); err != nil {
		t.Fatalf("灰度路由应已建立：%v", err)
	}

	// ② 通道变成"平台无权下结论" ⇒ 必须 **拒绝切流 + 不破坏现状** ✓。
	clusterproxy.Register(unverifiableClusterExecutor{})
	if err := ad.SelectReleaseTagSlot(ctx, route, "rel-1"); err == nil {
		t.Fatal("unverifiable slot should stay on the current line")
	}
	// 本会话真实故障：平台用自己的网卡判集群内地址 ⇒ 误撤了一条能用的灰度路由 ✗。
	if _, err := fake.GetRoute(ctx, "lane-1--gray"); err != nil {
		t.Fatalf("灰度路由**不应**被删除（拒绝切流即可，不破坏现状 ✓）：%v", err)
	}
	if _, err := fake.GetUpstream(ctx, "lane-1--gray"); err != nil {
		t.Fatalf("灰度 upstream**不应**被删除：%v", err)
	}
}

func varMatchesTag(item any, tag string) bool {
	row, ok := item.([]any)
	if !ok || len(row) != 3 {
		return false
	}
	name, _ := row[0].(string)
	op, _ := row[1].(string)
	value, _ := row[2].(string)
	return name == "http_x_release_tag" && op == "==" && value == tag
}

func TestParseBackendNodes_RejectURL(t *testing.T) {
	if _, err := traffic.ParseBackendNodes("https://hook.example"); err == nil {
		t.Fatal("expected url reject")
	}
	got, err := traffic.ParseBackendNodes("10.0.1.11:8080,10.0.1.12:8080")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("nodes=%v", got)
	}
}

func TestRouteID_Invalid(t *testing.T) {
	_, err := traffic.RouteID(&traffic.RouteContext{LaneId: "lane/1"})
	if err == nil {
		t.Fatal("expected invalid id")
	}
}

func TestExecuteSwitch_ApisixFailClosed(t *testing.T) {
	orig, _ := traffic.GetAdapter(deployunit.TRAFFIC_PROVIDER_APISIX)
	t.Cleanup(func() { traffic.RegisterAdapter(deployunit.TRAFFIC_PROVIDER_APISIX, orig) })
	traffic.RegisterAdapter(deployunit.TRAFFIC_PROVIDER_APISIX, failAdapter{})

	route := traffic.BuildRouteContext("ns", "svc", "env", "lane-1", sampleLaneUnits())
	executed, err := traffic.ExecuteSwitch(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN)
	if err == nil {
		t.Fatal("expected fail closed")
	}
	if !executed {
		t.Fatal("adapter should have been invoked")
	}
}

func TestExecuteSwitch_ManualSkipped(t *testing.T) {
	route := traffic.BuildRouteContext("ns", "svc", "env", "lane-1", []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE,
			TrafficBinding: &deployunit.TrafficBinding{
				Provider: deployunit.TRAFFIC_PROVIDER_MANUAL,
			},
		}},
	})
	executed, err := traffic.ExecuteSwitch(context.Background(), route, deployunit.SLOT_STABLE, deployunit.SLOT_STABLE)
	if err != nil {
		t.Fatal(err)
	}
	if executed {
		t.Fatal("manual should skip")
	}
}

func TestBuildRouteContext_HostPortIsNotGatewayRef(t *testing.T) {
	route := traffic.BuildRouteContext("ns", "svc", "env", "lane", []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			AppId: "app-1",
			TrafficBinding: &deployunit.TrafficBinding{
				Provider:           deployunit.TRAFFIC_PROVIDER_APISIX,
				GatewayFacilityRef: "gw-1",
				GatewayRef:         "custom-route",
				BackendRef:         "10.0.1.11:8080",
			},
		}},
	})
	if route.GatewayRef != "custom-route" {
		t.Fatalf("gateway_ref=%q", route.GatewayRef)
	}
	if route.GatewayFacilityRef != "gw-1" {
		t.Fatalf("facility=%q", route.GatewayFacilityRef)
	}
	if route.WebhookURL != "" && route.WebhookURL == "10.0.1.11:8080" {
		t.Fatal("backend_ref should not be webhook")
	}
}

func TestEnsurePreReleasePublishesLaneHostRoute(t *testing.T) {
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	pre := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	pre.LaneId = "shop-web-prod-validate"
	pre.ServiceId = "svc-1"
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	pre.SlotRole = deployunit.SLOT_PRE_RELEASE
	pre.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/payments*", Hosts: []string{"pre.shop.xxx.com"}}
	pre.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.0.9:8080",
		IsActive:   true,
	}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "shop-web-prod-validate", []*deployunit.DeployUnit{pre})
	if err := ad.EnsurePreRelease(context.Background(), route); err != nil {
		t.Fatal(err)
	}
	rt, err := fake.GetRoute(context.Background(), "shop-web-prod-validate")
	if err != nil {
		t.Fatal(err)
	}
	if rt.URI != "/payments*" || len(rt.Hosts) != 1 || rt.Hosts[0] != "pre.shop.xxx.com" {
		t.Fatalf("route uri=%s hosts=%v", rt.URI, rt.Hosts)
	}
	if rt.Priority != 10 {
		t.Fatalf("priority=%d", rt.Priority)
	}
	up, err := fake.GetUpstream(context.Background(), "shop-web-prod-validate")
	if err != nil {
		t.Fatal(err)
	}
	if up.Nodes["10.0.0.9:8080"] <= 0 {
		t.Fatalf("nodes=%v", up.Nodes)
	}
}

func TestEnsurePreReleaseRootPrefixIsCatchAll(t *testing.T) {
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	pre := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	pre.LaneId = "shop-web-prod-pre-lane"
	pre.ServiceId = "svc-1"
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	pre.SlotRole = deployunit.SLOT_PRE_RELEASE
	pre.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/", Hosts: []string{"pre.shop.xxx.com"}}
	pre.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "host.docker.internal:30699",
		IsActive:   true,
	}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "shop-web-prod-pre-lane", []*deployunit.DeployUnit{pre})
	if err := ad.EnsurePreRelease(context.Background(), route); err != nil {
		t.Fatal(err)
	}
	rt, err := fake.GetRoute(context.Background(), "shop-web-prod-pre-lane")
	if err != nil {
		t.Fatal(err)
	}
	if rt.URI != "/*" {
		t.Fatalf("root path_prefix must publish as /*, got %q", rt.URI)
	}
}

func TestEnsurePreReleaseCoversReleaseTag(t *testing.T) {
	fake := newFakeAdmin()
	ad := traffic.APISIXAdapter{Client: fake}
	pre := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	pre.LaneId = "shop-web-prod-validate"
	pre.ServiceId = "svc-1"
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	pre.SlotRole = deployunit.SLOT_PRE_RELEASE
	pre.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/*", Hosts: []string{"pre.shop.xxx.com"}}
	pre.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.0.9:8080",
		IsActive:   true,
	}
	route := traffic.BuildRouteContext("ns", "svc-1", "env", "shop-web-prod-validate", []*deployunit.DeployUnit{pre})
	route.ReleaseTag = "pre-aaaaaaaa-bbbbbbbb"
	if err := ad.EnsurePreRelease(context.Background(), route); err != nil {
		t.Fatal(err)
	}
	rt, err := fake.GetRoute(context.Background(), "shop-web-prod-validate")
	if err != nil {
		t.Fatal(err)
	}
	pr, _ := rt.Plugins["proxy-rewrite"].(map[string]any)
	headers, _ := pr["headers"].(map[string]any)
	set, _ := headers["set"].(map[string]any)
	if set["x-release-tag"] != "pre-aaaaaaaa-bbbbbbbb" {
		t.Fatalf("plugins=%v", rt.Plugins)
	}
	route.ReleaseTag = "pre-cccccccc-dddddddd"
	if err := ad.EnsurePreRelease(context.Background(), route); err != nil {
		t.Fatal(err)
	}
	rt, err = fake.GetRoute(context.Background(), "shop-web-prod-validate")
	if err != nil {
		t.Fatal(err)
	}
	pr, _ = rt.Plugins["proxy-rewrite"].(map[string]any)
	headers, _ = pr["headers"].(map[string]any)
	set, _ = headers["set"].(map[string]any)
	if set["x-release-tag"] != "pre-cccccccc-dddddddd" {
		t.Fatalf("updated plugins=%v", rt.Plugins)
	}
}

func TestEnsurePreReleaseRejectsHostURICollision(t *testing.T) {
	fake := newFakeAdmin()
	_, err := fake.PutRoute(context.Background(), "other", &apisix.Route{
		ID: "other", URI: "/*", Hosts: []string{"pre.shop.xxx.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	ad := traffic.APISIXAdapter{Client: fake}
	pre := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	pre.LaneId = "shop-pre"
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	pre.SlotRole = deployunit.SLOT_PRE_RELEASE
	pre.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/*", Hosts: []string{"pre.shop.xxx.com"}}
	pre.TrafficBinding = &deployunit.TrafficBinding{Provider: deployunit.TRAFFIC_PROVIDER_APISIX, BackendRef: "10.0.0.9:8080"}
	route := traffic.BuildRouteContext("ns", "svc", "env", "shop-pre", []*deployunit.DeployUnit{pre})
	if err := ad.EnsurePreRelease(context.Background(), route); err == nil {
		t.Fatal("expected collision")
	}
}

type failAdapter struct{}

func (failAdapter) SwitchBlueGreen(context.Context, *traffic.RouteContext, deployunit.SLOT_ROLE, deployunit.SLOT_ROLE) error {
	return apisixErr("no gateway")
}
func (failAdapter) SetWeights(context.Context, *traffic.RouteContext, map[string]int) error {
	return nil
}
func (failAdapter) ApplyWhitelist(context.Context, *traffic.RouteContext, *deployunit.TrafficPolicy) error {
	return nil
}
func (failAdapter) SyncReleaseTagHeader(context.Context, *traffic.RouteContext, string) error {
	return nil
}
func (failAdapter) Observe(context.Context, *traffic.RouteContext) (map[string]int, error) {
	return nil, nil
}
func (failAdapter) ReleaseGray(context.Context, *traffic.RouteContext) error { return nil }

func apisixErr(msg string) error { return &failErr{msg: msg} }

type failErr struct{ msg string }

func (e failErr) Error() string { return e.msg }
