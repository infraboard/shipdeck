package traffic

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/gatewayclient"

	"github.com/infraboard/mcube/v2/exception"
)

// AdminClient APISIX Admin 子集，便于单测注入。
type AdminClient interface {
	GetRoute(ctx context.Context, id string) (*apisix.Route, error)
	PutRoute(ctx context.Context, id string, in *apisix.Route) (*apisix.Route, error)
	PatchRoute(ctx context.Context, id string, patch map[string]any) (*apisix.Route, error)
	DeleteRoute(ctx context.Context, id string) error
	ListRoutes(ctx context.Context) ([]apisix.Route, error)
	GetUpstream(ctx context.Context, id string) (*apisix.Upstream, error)
	PutUpstream(ctx context.Context, id string, in *apisix.Upstream) (*apisix.Upstream, error)
	SetUpstreamNodes(ctx context.Context, id string, nodes apisix.Nodes) (*apisix.Upstream, error)
	SetUpstreamChecks(ctx context.Context, id string, checks *apisix.UpstreamChecks) (*apisix.Upstream, error)
	DeleteUpstream(ctx context.Context, id string) error
}

// newAdminClient 是**唯一**的 Admin 客户端构造接缝 ✓ ——
// "直连还是经集群 agent" 由 `gatewayclient` 按**地址形态**决定 ✓（见其包注释 ✓），
// 这里**不再**自己拼 `apisix.Config` ✗（否则又会多出一处"怎么到达网关"的规则 ✗）。
var newAdminClient = func(ctx context.Context, a gatewayclient.Access) (AdminClient, error) {
	return gatewayclient.New(ctx, a)
}

var resolveAdminClient = ResolveAdminClient

var pickGateway = facility.PickGateway

var loadGatewayEndpoint = func(ctx context.Context, ins *facility.Facility) (string, []byte, error) {
	endpoint, apiKey, _, err := facility.ResolveGatewayAccess(ctx, ins.EnvironmentId, ins.Id)
	return endpoint, apiKey, err
}

// ResolveAdminClient 优先环境网关设施；仅当 0 套 shared 且 yaml 配了 base_url 才 fallback。
func ResolveAdminClient(ctx context.Context, route *RouteContext) (AdminClient, error) {
	if route == nil {
		return nil, exception.NewBadRequest("route context is required")
	}
	cfg := GetConfig().Apisix
	prefer := strings.TrimSpace(route.GatewayFacilityRef)

	ins, err := pickGateway(ctx, route.EnvironmentId, prefer)
	if err != nil {
		if prefer == "" && yamlFallbackAvailable(cfg) && facility.IsNoSharedGateway(err) {
			return newAdminClient(ctx, gatewayclient.Access{
				EnvironmentID: route.EnvironmentId,
				Endpoint:      strings.TrimSpace(cfg.BaseURL),
				APIKey:        strings.TrimSpace(cfg.APIKey),
				Timeout:       time.Duration(cfg.TimeoutSec) * time.Second,
			})
		}
		if prefer == "" && facility.IsNoSharedGateway(err) {
			return nil, exception.NewBadRequest("provider=apisix 但环境未登记公共网关，且未配置本地 fallback；请到「网关管理」登记或填写 gateway_facility_ref")
		}
		return nil, err
	}
	if err := facility.AssertGatewayAllowsNamespace(ins, route.Namespace); err != nil {
		return nil, err
	}
	endpoint, apiKey, err := loadGatewayEndpoint(ctx, ins)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(endpoint) == "" {
		// 已选中设施则禁止 yaml fallback，避免误打到本地 Admin。
		return nil, exception.NewBadRequest("网关设施 %s 未填写 Admin 地址", ins.Name)
	}
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	return newAdminClient(ctx, gatewayclient.Access{
		EnvironmentID: ins.EnvironmentId,
		Endpoint:      endpoint,
		APIKey:        strings.TrimSpace(string(apiKey)),
		Timeout:       timeout,
	})
}

func facilityEndpoint(ctx context.Context, ins *facility.Facility) (string, []byte, error) {
	return loadGatewayEndpoint(ctx, ins)
}

func yamlFallbackAvailable(cfg ApisixConfig) bool {
	return strings.TrimSpace(cfg.BaseURL) != ""
}
