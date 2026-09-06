package apprelease

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"
)

// ExtraKeyDefaultPromoteTemplateID 兼容旧 extras（迁移后只读回落，由 space_release_policy 包清理）。
const ExtraKeyDefaultPromoteTemplateID = spacereleasepolicy.ExtraKeyDefaultPromoteTemplateID

// DefaultPromoteTemplateIDFromExtras 从 Namespace.Extras 读取默认晋升模板 Id（兼容）。
func DefaultPromoteTemplateIDFromExtras(extras map[string]string) string {
	if extras == nil {
		return ""
	}
	return strings.TrimSpace(extras[ExtraKeyDefaultPromoteTemplateID])
}

// ResolveDefaultPromoteTemplateID 优先空间发版策略表，回落 extras。
func ResolveDefaultPromoteTemplateID(ctx context.Context, nsCode string) (string, error) {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	if id := strings.TrimSpace(p.DefaultPromoteTemplateID); id != "" {
		return id, nil
	}
	// 策略表空时再读 extras（Describe 已可能迁移；此处双保险）
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return "", nil
	}
	svc := namespace.GetService()
	if svc == nil {
		return "", nil
	}
	q := namespace.NewQueryNamespaceRequest()
	q.PageSize = 1
	q.PageNumber = 1
	q.AddCodes(nsCode)
	set, err := svc.QueryNamespace(ctx, q)
	if err != nil {
		return "", err
	}
	if set == nil || len(set.Items) == 0 || set.Items[0] == nil {
		return "", nil
	}
	return DefaultPromoteTemplateIDFromExtras(set.Items[0].Extras), nil
}
