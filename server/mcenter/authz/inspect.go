package authz

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// CanInspectNamespace 是否允许查看指定空间的「自己的」有效授权（/authz/me?namespace=）。
// 仅限制窥探他人空间成员身份的能力投影；结果仍是调用者本人在该空间的有效集。
func CanInspectNamespace(ctx context.Context, tk *token.Token, ns string) bool {
	if tk == nil {
		return false
	}
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return true
	}
	if tk.IsAdmin {
		return true
	}
	if ns == tk.CurrentNamespace() {
		return true
	}
	if ns == namespace.DEFAULT_NS_NAME || ns == namespace.SYSTEM_NS_CODE {
		return true
	}
	if IsEffectiveAdmin(ctx, tk) {
		return true
	}

	q := namespace.NewQueryNamespaceRequest()
	q.OwnerUserId = tk.UserId
	q.PageSize = 200
	if set, err := namespace.GetService().QueryNamespace(ctx, q); err == nil {
		for _, item := range set.Items {
			if item != nil && item.Code == ns {
				return true
			}
		}
	}

	pq := policy.NewQueryPolicyRequest().AddUserId(tk.UserId).SetEnabled(true)
	pq.PageSize = 500
	set, err := policy.GetService().QueryPolicy(ctx, pq)
	if err != nil || set == nil {
		return false
	}
	for _, p := range set.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		if p.Namespace == ns {
			return true
		}
	}
	return false
}
