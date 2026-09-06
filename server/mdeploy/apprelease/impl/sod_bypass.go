package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// adminBypassForbidSelf 平台超级管理员可自批准入，便于联调/验收（普通用户仍受 SoD 约束）。
func adminBypassForbidSelf(ctx context.Context) bool {
	return authz.IsEffectiveAdmin(ctx, token.GetTokenFromCtx(ctx))
}
