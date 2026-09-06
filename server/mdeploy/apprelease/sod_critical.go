package apprelease

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	"github.com/infraboard/mcube/v2/exception"
)

// ExtraKeyRequireCriticalSodDisjoint 兼容旧 extras。
const ExtraKeyRequireCriticalSodDisjoint = spacereleasepolicy.ExtraKeyRequireCriticalSodDisjoint

// ParseTruthyExtra 解析常见真值字符串。
func ParseTruthyExtra(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on", "y":
		return true
	default:
		return false
	}
}

// RequireCriticalSodDisjointFromExtras 读取空间开关（兼容）。
func RequireCriticalSodDisjointFromExtras(extras map[string]string) bool {
	if extras == nil {
		return false
	}
	return ParseTruthyExtra(extras[ExtraKeyRequireCriticalSodDisjoint])
}

// ResolveRequireCriticalSodDisjoint 优先空间发版策略表。
func ResolveRequireCriticalSodDisjoint(ctx context.Context, nsCode string) (bool, error) {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	return p.RequireCriticalSodDisjoint, nil
}

// AssertApproverExecutorDisjoint 环境审批/执行角色有效集必须互斥。
func AssertApproverExecutorDisjoint(env *environment.Environment) error {
	if env == nil {
		return nil
	}
	approvers := environment.ResolveApproverRoles(env)
	executors := environment.ResolveExecutorRoles(env)
	overlap := environment.RoleIntersection(approvers, executors)
	if len(overlap) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"SoD: environment %s approver_roles ∩ executor_roles = %v; "+
			"namespace requires empty intersection for critical services — "+
			"adjust env governance roles or disable space release policy require_critical_sod_disjoint",
		strings.TrimSpace(env.Name),
		overlap,
	)
}

// AssertCriticalSodDisjointIfRequired 空间开关开且含 critical 成员时，对环境做互斥校验。
func AssertCriticalSodDisjointIfRequired(
	enabled bool,
	hasCriticalMember bool,
	env *environment.Environment,
	requireApprovalOnly bool,
) error {
	if !enabled || !hasCriticalMember || env == nil {
		return nil
	}
	if requireApprovalOnly && !env.RequireApproval {
		return nil
	}
	return AssertApproverExecutorDisjoint(env)
}
