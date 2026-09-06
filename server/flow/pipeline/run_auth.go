package pipeline

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/infraboard/mcube/v2/exception"
)

// TemplateRunPolicy 模板运行鉴权输入（由调用方从 template 转换，避免 pipeline↔template 循环依赖）。
type TemplateRunPolicy struct {
	Enabled    bool
	RunRoles   []string
	AuditRoles []string
}

// RequiresRunRolesAuth 手动/API 入口需校验模板 run_roles；系统触发器（cron/webhook/deploy/blueprint）跳过。
func RequiresRunRolesAuth(src TRIGGER_SOURCE) bool {
	switch NormalizeTriggerSource(src) {
	case TRIGGER_SOURCE_MANUAL, TRIGGER_SOURCE_API:
		return true
	default:
		return false
	}
}

// AuthorizeTemplateRun 校验模板 enabled 与 run_roles（空则仅要求已通过 Namespace 成员路由）。
// 人机入口须由 **api 层** 调用；系统触发器通过 RequiresRunRolesAuth 跳过角色校验。
// impl.RunPipeline 仅保留 enabled 校验，不再读 Token 判 run_roles。
func AuthorizeTemplateRun(ctx context.Context, pol TemplateRunPolicy, src TRIGGER_SOURCE) error {
	if !pol.Enabled {
		return exception.NewBadRequest("template is disabled")
	}
	if !RequiresRunRolesAuth(src) {
		return nil
	}
	return authorizeAnyRole(ctx, pol.RunRoles, "无权运行该流水线，需要角色：%s")
}

// EffectiveAuditRoles 人审角色：配置了 audit_roles 则用其；否则回退 run_roles（与「谁能跑」同权面）。
func EffectiveAuditRoles(auditRoles, runRoles []string) []string {
	if a := normalizeRunRoleNames(auditRoles); len(a) > 0 {
		return a
	}
	return normalizeRunRoleNames(runRoles)
}

// AuthorizePipelineAudit 人工审核（放行/重试/终止）：audit_roles 优先，空则回退 run_roles。
func AuthorizePipelineAudit(ctx context.Context, auditRoles, runRoles []string) error {
	return authorizeAnyRole(ctx, EffectiveAuditRoles(auditRoles, runRoles), "无权审核该流水线步骤，需要角色：%s")
}

// AuthorizePipelineOperate 手动唤醒等待中等运行态操作：仅 run_roles（与「谁能跑」一致）。
func AuthorizePipelineOperate(ctx context.Context, runRoles []string) error {
	return authorizeAnyRole(ctx, runRoles, "无权操作该流水线步骤，需要角色：%s")
}

func authorizeAnyRole(ctx context.Context, roles []string, denyFmt string) error {
	allowed := normalizeRunRoleNames(roles)
	if len(allowed) == 0 {
		return nil
	}
	ok, err := authz.UserHasAnyRole(ctx, token.GetTokenFromCtx(ctx), allowed...)
	if err != nil {
		return err
	}
	if !ok {
		return exception.NewPermissionDeny(denyFmt, strings.Join(allowed, ", "))
	}
	return nil
}

// SnapshotRunRoles 运行落库时快照 run_roles，供 Cancel/Sync 在模板删除后仍按发起时规则鉴权。
func SnapshotRunRoles(roles []string) []string {
	return snapshotRoleList(roles)
}

// SnapshotAuditRoles 运行落库时快照 audit_roles（可空；鉴权时再与 run_roles 合成）。
func SnapshotAuditRoles(roles []string) []string {
	return snapshotRoleList(roles)
}

func snapshotRoleList(roles []string) []string {
	normalized := normalizeRunRoleNames(roles)
	if len(normalized) == 0 {
		return []string{}
	}
	out := make([]string, len(normalized))
	copy(out, normalized)
	return out
}

func normalizeRunRoleNames(roles []string) []string {
	if len(roles) == 0 {
		return nil
	}
	out := make([]string, 0, len(roles))
	seen := map[string]struct{}{}
	for _, r := range roles {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	return out
}
