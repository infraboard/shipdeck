package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/infraboard/mcube/v2/exception"
)

// assertAgentHardBanRoles：若绑定任一 AI 用途角色，则禁止有效能力含平台硬禁码（G4 服务端 Enforce）。
func assertAgentHardBanRoles(ctx context.Context, roles []*role.Role) error {
	if len(roles) == 0 {
		return nil
	}
	agent := false
	for _, r := range roles {
		if r != nil && permission.IsAgentPurposeRole(r.Name) {
			agent = true
			break
		}
	}
	if !agent {
		return nil
	}
	permSvc := permission.GetService()
	if permSvc == nil {
		return exception.NewInternalServerError("permission service unavailable")
	}
	var all []string
	for _, r := range roles {
		if r == nil || r.Id == 0 {
			continue
		}
		codes, err := permSvc.ListRolePermissions(ctx, permission.NewListRolePermissionsRequest(r.Id))
		if err != nil {
			return err
		}
		all = append(all, codes...)
	}
	hit := permission.IntersectAgentHardBan(all)
	if len(hit) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"项目 AI 服务账号禁止授予硬禁能力：%s（平台完整性；请去掉 Secret / 自管 SA / chat 等）",
		strings.Join(hit, ", "),
	)
}

func assertAgentAllowedPurposes(ctx context.Context, namespace string, roles []*role.Role) error {
	agent := false
	for _, r := range roles {
		if r != nil && permission.IsAgentPurposeRole(r.Name) {
			agent = true
			break
		}
	}
	if !agent {
		return nil
	}
	svc := assistant.TryService()
	if svc == nil {
		return nil
	}
	view, err := svc.GetAgentPolicy(ctx, namespace)
	if err != nil {
		return err
	}
	pol := &assistant.SpaceAgentPolicy{}
	if view != nil && !view.Unrestricted {
		pol.AllowedPurposes = view.AllowedPurposes
	}
	return assistant.AssertAgentPurposesAllowed(pol, roles)
}

func assertAgentDebugBindable(ctx context.Context, roles []*role.Role, hadDebug bool) error {
	will := false
	for _, r := range roles {
		if r != nil && r.Name == role.ROLE_AI_DEBUG {
			will = true
			break
		}
	}
	if !will || hadDebug {
		return nil
	}
	if !authz.AgentDebugEnabled() {
		return exception.NewBadRequest("平台未开启 AI Debug。请在 application.toml 设置 [ai_agent] debug=true 后重启（生产请保持关闭）")
	}
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil || !tk.IsAdmin {
		return exception.NewBadRequest("AI Debug 仅系统管理员可绑定；空间管理员不能开启 Debug 模式")
	}
	return nil
}
