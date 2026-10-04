package traffic

import (
	"context"
	"fmt"
	"strings"
	"sync"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// Adapter P3 流量执行面：将账本意图下发到 APISIX / Webhook。
type Adapter interface {
	SwitchBlueGreen(ctx context.Context, route *RouteContext, from, to deployunit.SLOT_ROLE) error
	SetWeights(ctx context.Context, route *RouteContext, weights map[string]int) error
	ApplyWhitelist(ctx context.Context, route *RouteContext, policy *deployunit.TrafficPolicy) error
	SyncReleaseTagHeader(ctx context.Context, route *RouteContext, releaseTag string) error
	Observe(ctx context.Context, route *RouteContext) (map[string]int, error)
	ReleaseGray(ctx context.Context, route *RouteContext) error
}

var (
	adapterMu sync.RWMutex
	adapters  = map[deployunit.TRAFFIC_PROVIDER]Adapter{}
)

func init() {
	noop := NoopAdapter{}
	webhook := WebhookAdapter{}
	RegisterAdapter(deployunit.TRAFFIC_PROVIDER_LB, webhook)
	RegisterAdapter(deployunit.TRAFFIC_PROVIDER_MESH, webhook)
	RegisterAdapter(deployunit.TRAFFIC_PROVIDER_INGRESS, noop)
	RegisterAdapter(deployunit.TRAFFIC_PROVIDER_MANUAL, noop)
	RegisterAdapter(deployunit.TRAFFIC_PROVIDER_APISIX, APISIXAdapter{})
}

func RegisterAdapter(provider deployunit.TRAFFIC_PROVIDER, ad Adapter) {
	if ad == nil {
		return
	}
	adapterMu.Lock()
	defer adapterMu.Unlock()
	adapters[provider] = ad
}

func GetAdapter(provider deployunit.TRAFFIC_PROVIDER) (Adapter, bool) {
	adapterMu.RLock()
	defer adapterMu.RUnlock()
	ad, ok := adapters[provider]
	return ad, ok
}

func shouldCallAdapter(route *RouteContext) bool {
	if route == nil {
		return false
	}
	switch route.Provider {
	case deployunit.TRAFFIC_PROVIDER_MANUAL, deployunit.TRAFFIC_PROVIDER_INGRESS:
		return false
	case deployunit.TRAFFIC_PROVIDER_APISIX:
		return true
	case deployunit.TRAFFIC_PROVIDER_LB, deployunit.TRAFFIC_PROVIDER_MESH:
		return strings.TrimSpace(route.WebhookURL) != ""
	default:
		return strings.TrimSpace(route.WebhookURL) != ""
	}
}

func getAdapterOrErr(route *RouteContext) (Adapter, error) {
	ad, ok := GetAdapter(route.Provider)
	if !ok {
		return nil, fmt.Errorf("traffic adapter %s not registered", route.Provider)
	}
	return ad, nil
}

// ExecuteSwitch 先打执行面；provider=apisix 无网关时失败（不要静默当账本）。
func ExecuteSwitch(ctx context.Context, route *RouteContext, from, to deployunit.SLOT_ROLE) (executed bool, err error) {
	if !shouldCallAdapter(route) {
		return false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return false, err
	}
	return true, ad.SwitchBlueGreen(ctx, route, from, to)
}

func ExecuteSetWeights(ctx context.Context, route *RouteContext, weights map[string]int) (executed bool, err error) {
	if route == nil || len(weights) == 0 {
		return false, nil
	}
	if !shouldCallAdapter(route) {
		return false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return false, err
	}
	return true, ad.SetWeights(ctx, route, weights)
}

func ExecuteApplyWhitelist(ctx context.Context, route *RouteContext, policy *deployunit.TrafficPolicy) (executed bool, err error) {
	if route == nil {
		return false, nil
	}
	if !shouldCallAdapter(route) {
		return false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return false, err
	}
	return true, ad.ApplyWhitelist(ctx, route, policy)
}

func ExecuteObserve(ctx context.Context, route *RouteContext) (weights map[string]int, executed bool, err error) {
	if !shouldCallAdapter(route) {
		return map[string]int{}, false, nil
	}
	// Webhook / lb / mesh 无法回读网关权重；勿标 executed=true 造成 UI「已执行但空权重」。
	switch route.Provider {
	case deployunit.TRAFFIC_PROVIDER_LB, deployunit.TRAFFIC_PROVIDER_MESH:
		return map[string]int{}, false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return nil, false, err
	}
	weights, err = ad.Observe(ctx, route)
	if weights == nil {
		weights = map[string]int{}
	}
	return weights, true, err
}

func ExecuteReleaseGray(ctx context.Context, route *RouteContext) (executed bool, err error) {
	if !shouldCallAdapter(route) {
		return false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return false, err
	}
	return true, ad.ReleaseGray(ctx, route)
}

type preReleasePublisher interface {
	EnsurePreRelease(context.Context, *RouteContext) error
	ReleasePreRelease(context.Context, *RouteContext) error
}

func ExecuteEnsurePreRelease(ctx context.Context, route *RouteContext) error {
	if route == nil || !shouldCallAdapter(route) {
		return nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return err
	}
	pub, ok := ad.(preReleasePublisher)
	if !ok {
		return nil
	}
	return pub.EnsurePreRelease(ctx, route)
}

func ExecuteReleasePreRelease(ctx context.Context, route *RouteContext) error {
	if route == nil || !shouldCallAdapter(route) {
		return nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return err
	}
	pub, ok := ad.(preReleasePublisher)
	if !ok {
		return nil
	}
	return pub.ReleasePreRelease(ctx, route)
}

func ExecuteSyncReleaseTagHeader(ctx context.Context, route *RouteContext, releaseTag string) (executed bool, err error) {
	if !shouldCallAdapter(route) {
		return false, nil
	}
	ad, err := getAdapterOrErr(route)
	if err != nil {
		return false, err
	}
	return true, ad.SyncReleaseTagHeader(ctx, route, releaseTag)
}
