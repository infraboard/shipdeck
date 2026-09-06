package blueprint

import (
	"fmt"
	"strings"
)

// StageAction 需 stage owner 鉴权的配置/治理动作（Run 不走此鉴权）。
type StageAction string

const (
	StageActionEditBlueprint  StageAction = "edit_blueprint"
	StageActionPatchParams    StageAction = "patch_stage_params"
	StageActionPatchEnv       StageAction = "patch_stage_env"
	StageActionRollbackFrom   StageAction = "rollback_from"
	StageActionRollbackUnwind StageAction = "rollback_unwind"
	StageActionRevokeRollback StageAction = "revoke_rollback"
	StageActionConfirmComplete StageAction = "confirm_complete"
)

// ResolveStageOwnerEmails 从 input_params 解析负责人列表；[0] 为主负责人。
func ResolveStageOwnerEmails(input map[string]any, spec StageOwnerSpec) []string {
	if input == nil || strings.TrimSpace(spec.OwnerParam) == "" {
		return nil
	}
	raw, ok := input[spec.OwnerParam]
	if !ok || raw == nil {
		return nil
	}
	var parts []string
	switch v := raw.(type) {
	case string:
		for _, p := range strings.Split(v, ",") {
			if e := strings.TrimSpace(p); e != "" {
				parts = append(parts, e)
			}
		}
	case []string:
		for _, p := range v {
			if e := strings.TrimSpace(p); e != "" {
				parts = append(parts, e)
			}
		}
	case []any:
		for _, elem := range v {
			if e := strings.TrimSpace(fmt.Sprint(elem)); e != "" && e != "<nil>" {
				parts = append(parts, e)
			}
		}
	default:
		if e := strings.TrimSpace(fmt.Sprint(v)); e != "" && e != "<nil>" {
			parts = append(parts, e)
		}
	}
	return parts
}

// PrimaryStageOwnerEmail 主负责人。
func PrimaryStageOwnerEmail(input map[string]any, spec StageOwnerSpec) string {
	list := ResolveStageOwnerEmails(input, spec)
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

// RequireStageOwnerSpec 场景未配置则报错（配置类写操作硬约束）。
func RequireStageOwnerSpec(c ScenarioContract, stage string) (StageOwnerSpec, error) {
	stage = strings.TrimSpace(stage)
	if stage == "" {
		return StageOwnerSpec{}, fmt.Errorf("stage 必填")
	}
	spec, ok := c.StageOwners[stage]
	if !ok || strings.TrimSpace(spec.OwnerParam) == "" {
		return StageOwnerSpec{}, fmt.Errorf("场景未配置阶段「%s」负责人", StageTitle(stage))
	}
	return spec, nil
}

// ResolveStageOwnerSpec 优先 Blueprint.StageSpecs.Owner，否则回退场景契约。
func ResolveStageOwnerSpec(rec *Blueprint, c ScenarioContract, stage string) (StageOwnerSpec, error) {
	stage = strings.TrimSpace(stage)
	if rec != nil {
		if s := FindStageSpec(rec.EffectiveStageSpecs(), stage); s != nil && s.Owner != nil {
			if strings.TrimSpace(s.Owner.OwnerParam) != "" {
				return *s.Owner, nil
			}
		}
	}
	return RequireStageOwnerSpec(c, stage)
}

// EmailInOwners 当前邮箱是否在负责人列表中。
func EmailInOwners(email string, owners []string) bool {
	email = strings.TrimSpace(email)
	if email == "" {
		return false
	}
	for _, o := range owners {
		if strings.EqualFold(email, strings.TrimSpace(o)) {
			return true
		}
	}
	return false
}
