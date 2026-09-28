package authz

import (
	"slices"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

// HasAgentDebug 配置已开且当前有效角色含 ai_debug。配置关闭时即使残留角色也不生效。
func HasAgentDebug(eff *EffectiveAuthz) bool {
	if !AgentDebugEnabled() {
		return false
	}
	if eff == nil {
		return false
	}
	return slices.Contains(eff.Roles, role.ROLE_AI_DEBUG)
}

// APIKeyDebugOpensRoute Debug 模式下 API Key 可越过 open_to_api_key（硬禁能力除外）。
// RequiredPerm 仍走 CheckPerm；高危 required_approval 不变。
func APIKeyDebugOpensRoute(eff *EffectiveAuthz, perm string) bool {
	if !HasAgentDebug(eff) {
		return false
	}
	if permission.IsAgentHardBanPerm(perm) {
		return false
	}
	return true
}

func applyAgentDebugExtras(eff *EffectiveAuthz) {
	if !HasAgentDebug(eff) {
		return
	}
	seen := make(map[string]struct{}, len(eff.Permissions)+4)
	for _, p := range eff.Permissions {
		seen[p] = struct{}{}
	}
	for _, p := range permission.AgentDebugExtraPerms() {
		if _, ok := seen[p]; ok {
			continue
		}
		eff.Permissions = append(eff.Permissions, p)
	}
}
