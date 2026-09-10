package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"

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
