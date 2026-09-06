package authz

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/infraboard/mcube/v2/exception"
)

// ValidateScopesSubset 校验 scopes ⊆ 主体在指定空间的有效能力。
// 供 api 层创建 PAT / API Key 时调用；impl 不做平台 RBAC。
func ValidateScopesSubset(ctx context.Context, subjectUserId uint64, subjectUserName, ns string, scopes []string) error {
	if subjectUserId == 0 {
		return exception.NewBadRequest("subject_user_id is required")
	}
	cleaned := make([]string, 0, len(scopes))
	for _, s := range scopes {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		cleaned = append(cleaned, s)
	}
	if len(cleaned) == 0 {
		return nil
	}
	ns = strings.TrimSpace(ns)
	fakeTk := &token.Token{
		UserId:        subjectUserId,
		UserName:      subjectUserName,
		IsAdmin:       false,
		NamespaceName: ns,
	}
	eff, err := ResolveEffectiveAuthz(ctx, fakeTk, ns)
	if err != nil {
		return err
	}
	for _, s := range cleaned {
		if !HasPermission(eff.Permissions, s) {
			return exception.NewBadRequest("scope %s 超出主体有效权限", s)
		}
	}
	return nil
}
