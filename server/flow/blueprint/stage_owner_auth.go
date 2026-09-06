package blueprint

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// StageActor 写操作主体（由 API 从 Token 填充）。
type StageActor struct {
	Email          string
	IsAdmin        bool
	NamespaceRoles []string // 可选；空则跳过角色兜底
}

// OwnerCandidateChecker 校验邮箱是否可被指派为负责人（对接 mcenter；nil=仅校验非空）。
type OwnerCandidateChecker func(ctx context.Context, namespace string, roles []string, email string) (bool, error)

// AuthorizeStageAction 配置类写操作鉴权。
func AuthorizeStageAction(rec *Blueprint, contract ScenarioContract, stage string, action StageAction, actor StageActor) error {
	if rec == nil {
		return exception.NewBadRequest("blueprint is nil")
	}
	if actor.IsAdmin {
		return nil
	}
	if action == StageActionRevokeRollback {
		return exception.NewPermissionDeny("仅平台管理员可撤销打回")
	}
	spec, err := ResolveStageOwnerSpec(rec, contract, stage)
	if err != nil {
		return exception.NewPermissionDeny("%s", err.Error())
	}
	if allowCreator(spec) && strings.EqualFold(strings.TrimSpace(actor.Email), strings.TrimSpace(rec.Creator)) {
		return nil
	}
	owners := ResolveStageOwnerEmails(rec.InputParams, spec)
	if EmailInOwners(actor.Email, owners) {
		return nil
	}
	if len(actor.NamespaceRoles) > 0 && hasAnyRole(actor.NamespaceRoles, spec.NamespaceRoles) {
		return nil
	}
	return exception.NewPermissionDeny("无权对阶段「%s」执行配置操作", StageTitleFromSpecs(rec.EffectiveStageSpecs(), stage))
}

// AuthorizeAnyStageOwner 任一 stage 负责人 / Creator / ADMIN 可编辑蓝图。
func AuthorizeAnyStageOwner(rec *Blueprint, contract ScenarioContract, actor StageActor) error {
	if rec == nil {
		return exception.NewBadRequest("blueprint is nil")
	}
	if actor.IsAdmin {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(actor.Email), strings.TrimSpace(rec.Creator)) {
		return nil
	}
	for _, s := range rec.EffectiveStageSpecs() {
		if err := AuthorizeStageAction(rec, contract, s.Code, StageActionEditBlueprint, actor); err == nil {
			return nil
		}
	}
	for stage := range contract.StageOwners {
		if err := AuthorizeStageAction(rec, contract, stage, StageActionEditBlueprint, actor); err == nil {
			return nil
		}
	}
	return exception.NewPermissionDeny("无权编辑蓝图")
}

// ValidateStageOwnerAssignments 校验各 stage owner 邮箱非空且（可选）在候选池内。
func ValidateStageOwnerAssignments(ctx context.Context, namespace string, contract ScenarioContract, input map[string]any, checker OwnerCandidateChecker) error {
	_ = ctx
	for stage, spec := range contract.StageOwners {
		if strings.TrimSpace(spec.OwnerParam) == "" || input == nil {
			continue
		}
		raw, present := input[spec.OwnerParam]
		if !present || raw == nil {
			continue
		}
		// 显式写入空串 / 空白视为无效
		if s, ok := raw.(string); ok && strings.TrimSpace(s) == "" {
			return exception.NewBadRequest("阶段「%s」负责人邮箱无效", StageTitle(stage))
		}
		emails := ResolveStageOwnerEmails(input, spec)
		if len(emails) == 0 {
			return exception.NewBadRequest("阶段「%s」负责人邮箱无效", StageTitle(stage))
		}
		roles := EffectiveOwnerCandidateRoles(spec)
		for _, email := range emails {
			if strings.TrimSpace(email) == "" {
				return exception.NewBadRequest("阶段「%s」负责人邮箱无效", StageTitle(stage))
			}
			if checker == nil || len(roles) == 0 {
				continue
			}
			ok, err := checker(ctx, namespace, roles, email)
			if err != nil {
				return err
			}
			if !ok {
				return exception.NewBadRequest("「%s」不是阶段「%s」允许的负责人（需具备 %v 角色）", email, StageTitle(stage), roles)
			}
		}
	}
	return nil
}

func allowCreator(spec StageOwnerSpec) bool {
	if spec.AllowCreator == nil {
		return true
	}
	return *spec.AllowCreator
}

func hasAnyRole(have, want []string) bool {
	set := map[string]struct{}{}
	for _, r := range have {
		set[strings.ToUpper(strings.TrimSpace(r))] = struct{}{}
	}
	for _, r := range want {
		if _, ok := set[strings.ToUpper(strings.TrimSpace(r))]; ok {
			return true
		}
	}
	return false
}

// DiffTouchedStages 粗略：input 变更时视为触及全部已声明 stage（MVP）。
func DiffTouchedStages(contract ScenarioContract, oldInput, newInput map[string]any) []string {
	_ = oldInput
	_ = newInput
	out := make([]string, 0, len(contract.StageOwners))
	for stage := range contract.StageOwners {
		out = append(out, stage)
	}
	if len(out) == 0 {
		return append([]string(nil), contract.Stages...)
	}
	return out
}

// ActorFromFields 构造 StageActor。
func ActorFromFields(email string, isAdmin bool, roles []string) StageActor {
	return StageActor{
		Email:          strings.TrimSpace(email),
		IsAdmin:        isAdmin,
		NamespaceRoles: roles,
	}
}

// RequireAdmin 平台管理员。
func RequireAdmin(actor StageActor, format string, a ...any) error {
	if actor.IsAdmin {
		return nil
	}
	if format == "" {
		return exception.NewPermissionDeny("需要管理员权限")
	}
	return exception.NewPermissionDeny("%s", fmt.Sprintf(format, a...))
}
