package environment

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/role"
)

// DefaultApproverRoles 环境 ApproverRoles 为空时的运行时默认。
func DefaultApproverRoles() []string {
	return []string{role.ROLE_NS_ADMIN, role.ROLE_BIZ_OPS}
}

// DefaultExecutorRoles 环境 ExecutorRoles 为空时的运行时默认。
func DefaultExecutorRoles() []string {
	return []string{role.ROLE_BIZ_DEV, role.ROLE_BIZ_OPS, role.ROLE_NS_ADMIN}
}

// ResolveApproverRoles 返回有效审批角色（空配置用默认）。
func ResolveApproverRoles(env *Environment) []string {
	if env == nil || len(env.ApproverRoles) == 0 {
		return DefaultApproverRoles()
	}
	return append([]string(nil), env.ApproverRoles...)
}

// ResolveExecutorRoles 返回有效执行角色（空配置用默认）。
func ResolveExecutorRoles(env *Environment) []string {
	if env == nil || len(env.ExecutorRoles) == 0 {
		return DefaultExecutorRoles()
	}
	return append([]string(nil), env.ExecutorRoles...)
}

// ResolveForbidSelfApprove 是否禁止创建人自批；默认 true。
func ResolveForbidSelfApprove(env *Environment) bool {
	if env == nil {
		return true
	}
	return env.ForbidSelfApprove
}

// RoleIntersection 返回两端角色交集（用于 SoD 提示）。
func RoleIntersection(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(a))
	for _, x := range a {
		x = strings.TrimSpace(x)
		if x != "" {
			set[x] = struct{}{}
		}
	}
	out := make([]string, 0)
	seen := map[string]struct{}{}
	for _, y := range b {
		y = strings.TrimSpace(y)
		if y == "" {
			continue
		}
		if _, ok := set[y]; !ok {
			continue
		}
		if _, dup := seen[y]; dup {
			continue
		}
		seen[y] = struct{}{}
		out = append(out, y)
	}
	return out
}

func normalizeRoleNameList(items []string) []string {
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
