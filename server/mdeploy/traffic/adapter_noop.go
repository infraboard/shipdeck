package traffic

import (
	"context"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// NoopAdapter 手动/未配置 Webhook 时跳过执行面，仅保留账本。
type NoopAdapter struct{}

func (NoopAdapter) SwitchBlueGreen(ctx context.Context, route *RouteContext, from, to deployunit.SLOT_ROLE) error {
	return nil
}

func (NoopAdapter) SetWeights(ctx context.Context, route *RouteContext, weights map[string]int) error {
	return nil
}

func (NoopAdapter) ApplyWhitelist(ctx context.Context, route *RouteContext, policy *deployunit.TrafficPolicy) error {
	return nil
}

func (NoopAdapter) SyncReleaseTagHeader(ctx context.Context, route *RouteContext, releaseTag string) error {
	return nil
}

func (NoopAdapter) Observe(ctx context.Context, route *RouteContext) (map[string]int, error) {
	return map[string]int{}, nil
}

func (NoopAdapter) ReleaseGray(ctx context.Context, route *RouteContext) error {
	return nil
}
