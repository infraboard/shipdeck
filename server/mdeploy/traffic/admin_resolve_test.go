package traffic

import (
	"context"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/gatewayclient"

	"github.com/infraboard/mcube/v2/exception"
)

type stubAdmin struct{}

func (stubAdmin) GetRoute(context.Context, string) (*apisix.Route, error) { return nil, nil }
func (stubAdmin) PutRoute(context.Context, string, *apisix.Route) (*apisix.Route, error) {
	return nil, nil
}
func (stubAdmin) PatchRoute(context.Context, string, map[string]any) (*apisix.Route, error) {
	return nil, nil
}
func (stubAdmin) DeleteRoute(context.Context, string) error { return nil }
func (stubAdmin) ListRoutes(context.Context) ([]apisix.Route, error) {
	return nil, nil
}
func (stubAdmin) GetUpstream(context.Context, string) (*apisix.Upstream, error) {
	return nil, nil
}
func (stubAdmin) PutUpstream(context.Context, string, *apisix.Upstream) (*apisix.Upstream, error) {
	return nil, nil
}
func (stubAdmin) SetUpstreamNodes(context.Context, string, apisix.Nodes) (*apisix.Upstream, error) {
	return nil, nil
}
func (stubAdmin) SetUpstreamChecks(context.Context, string, *apisix.UpstreamChecks) (*apisix.Upstream, error) {
	return nil, nil
}
func (stubAdmin) DeleteUpstream(context.Context, string) error { return nil }

func TestResolveAdminClient_YamlFallbackWhenNoShared(t *testing.T) {
	oldPick := pickGateway
	oldNew := newAdminClient
	oldCfg := GetConfig().Apisix
	t.Cleanup(func() {
		pickGateway = oldPick
		newAdminClient = oldNew
		GetConfig().Apisix = oldCfg
	})

	GetConfig().Apisix = ApisixConfig{BaseURL: "http://127.0.0.1:9180", APIKey: "k", TimeoutSec: 5}
	pickGateway = func(ctx context.Context, environmentID, preferRef string) (*facility.Facility, error) {
		return nil, exception.NewBadRequest("环境 %s 未登记可用的公共网关；请到「网关管理」登记一套 share_mode=shared 的 APISIX", environmentID)
	}
	var gotBase string
	newAdminClient = func(ctx context.Context, a gatewayclient.Access) (AdminClient, error) {
		gotBase = a.Endpoint
		return stubAdmin{}, nil
	}

	cli, err := ResolveAdminClient(context.Background(), &RouteContext{EnvironmentId: "env-1"})
	if err != nil {
		t.Fatal(err)
	}
	if cli == nil || gotBase != "http://127.0.0.1:9180" {
		t.Fatalf("cli=%v base=%q", cli, gotBase)
	}
}

func TestResolveAdminClient_NoFallbackWithoutYaml(t *testing.T) {
	oldPick := pickGateway
	oldCfg := GetConfig().Apisix
	t.Cleanup(func() {
		pickGateway = oldPick
		GetConfig().Apisix = oldCfg
	})
	GetConfig().Apisix = ApisixConfig{}
	pickGateway = func(ctx context.Context, environmentID, preferRef string) (*facility.Facility, error) {
		return nil, exception.NewBadRequest("环境 %s 未登记可用的公共网关；请到「网关管理」登记一套 share_mode=shared 的 APISIX", environmentID)
	}
	_, err := ResolveAdminClient(context.Background(), &RouteContext{EnvironmentId: "env-1"})
	if err == nil || !strings.Contains(err.Error(), "未登记公共网关") {
		t.Fatalf("err=%v", err)
	}
}

func TestResolveAdminClient_FacilityWins(t *testing.T) {
	oldPick := pickGateway
	oldLoad := loadGatewayEndpoint
	oldNew := newAdminClient
	t.Cleanup(func() {
		pickGateway = oldPick
		loadGatewayEndpoint = oldLoad
		newAdminClient = oldNew
	})

	pickGateway = func(ctx context.Context, environmentID, preferRef string) (*facility.Facility, error) {
		return &facility.Facility{
			Id: "gw-1",
			CreateFacilitySpec: facility.CreateFacilitySpec{
				Name:          "prod-gw",
				EnvironmentId: environmentID,
				UpdateFacilitySpec: facility.UpdateFacilitySpec{
					ShareMode: facility.SHARE_SHARED,
					Address:   "http://facility:9180",
				},
			},
		}, nil
	}
	loadGatewayEndpoint = func(ctx context.Context, ins *facility.Facility) (string, []byte, error) {
		return "http://facility:9180", []byte("secret"), nil
	}
	var got gatewayclient.Access
	newAdminClient = func(ctx context.Context, a gatewayclient.Access) (AdminClient, error) {
		got = a
		return stubAdmin{}, nil
	}

	_, err := ResolveAdminClient(context.Background(), &RouteContext{
		EnvironmentId: "env-1",
		Namespace:     "ns-a",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Endpoint != "http://facility:9180" || got.APIKey != "secret" {
		t.Fatalf("%+v", got)
	}
}

func TestResolveAdminClient_EmptyFacilityAddressNoYamlFallback(t *testing.T) {
	oldPick := pickGateway
	oldLoad := loadGatewayEndpoint
	oldNew := newAdminClient
	oldCfg := GetConfig().Apisix
	t.Cleanup(func() {
		pickGateway = oldPick
		loadGatewayEndpoint = oldLoad
		newAdminClient = oldNew
		GetConfig().Apisix = oldCfg
	})
	GetConfig().Apisix = ApisixConfig{BaseURL: "http://yaml:9180", APIKey: "k"}
	pickGateway = func(ctx context.Context, environmentID, preferRef string) (*facility.Facility, error) {
		return &facility.Facility{
			Id: "gw-empty",
			CreateFacilitySpec: facility.CreateFacilitySpec{
				Name: "broken-gw",
				UpdateFacilitySpec: facility.UpdateFacilitySpec{
					ShareMode: facility.SHARE_SHARED,
				},
			},
		}, nil
	}
	loadGatewayEndpoint = func(ctx context.Context, ins *facility.Facility) (string, []byte, error) {
		return "", nil, nil
	}
	called := false
	newAdminClient = func(ctx context.Context, a gatewayclient.Access) (AdminClient, error) {
		called = true
		return stubAdmin{}, nil
	}
	_, err := ResolveAdminClient(context.Background(), &RouteContext{EnvironmentId: "env-1"})
	if err == nil || !strings.Contains(err.Error(), "未填写 Admin") {
		t.Fatalf("err=%v", err)
	}
	if called {
		t.Fatal("must not fall back to yaml when facility exists")
	}
}

func TestResolveAdminClient_NamespaceExclusiveRejected(t *testing.T) {
	oldPick := pickGateway
	t.Cleanup(func() { pickGateway = oldPick })
	pickGateway = func(ctx context.Context, environmentID, preferRef string) (*facility.Facility, error) {
		return &facility.Facility{
			Id: "gw-ns",
			CreateFacilitySpec: facility.CreateFacilitySpec{
				Name:      "ns-gw",
				Namespace: "team-a",
				UpdateFacilitySpec: facility.UpdateFacilitySpec{
					ShareMode: facility.SHARE_NAMESPACE,
				},
			},
		}, nil
	}
	_, err := ResolveAdminClient(context.Background(), &RouteContext{
		EnvironmentId:      "env-1",
		Namespace:          "team-b",
		GatewayFacilityRef: "gw-ns",
	})
	if err == nil || !strings.Contains(err.Error(), "仅空间") {
		t.Fatalf("err=%v", err)
	}
}
