package apprelease

import (
	"context"
	"strings"

	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"
)

// loadSpaceReleasePolicy 优先读类型化策略表（含 extras 自动迁移）。
func loadSpaceReleasePolicy(ctx context.Context, nsCode string) *spacereleasepolicy.SpaceReleasePolicy {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return spacereleasepolicy.NewEmptyPolicy("")
	}
	svc := trySpaceReleasePolicyService()
	if svc == nil {
		return spacereleasepolicy.NewEmptyPolicy(nsCode)
	}
	p, err := svc.DescribeByNamespace(ctx, nsCode)
	if err != nil || p == nil {
		return spacereleasepolicy.NewEmptyPolicy(nsCode)
	}
	return p
}

func trySpaceReleasePolicyService() spacereleasepolicy.Service {
	defer func() { _ = recover() }()
	return spacereleasepolicy.GetService()
}

// LoadSpaceReleasePolicy 供 impl / API 读取空间发版策略。
func LoadSpaceReleasePolicy(ctx context.Context, nsCode string) *spacereleasepolicy.SpaceReleasePolicy {
	return loadSpaceReleasePolicy(ctx, nsCode)
}
