package blueprint

import "strings"

// ScenarioContract 场景契约：展开 / 门禁 / 负责人 / 打回编辑白名单。
type ScenarioContract struct {
	SupportsStages bool     `json:"supports_stages,omitempty"`
	Stages         []string `json:"stages,omitempty"`
	// StageOwners 按 stage key 声明负责人来源。
	StageOwners map[string]StageOwnerSpec `json:"stage_owners,omitempty" description:"StageOwners 按 stage key 声明负责人来源"`
	// StageParamKeys 参数归属：global / dev / test / prod。
	StageParamKeys map[string][]string `json:"stage_param_keys,omitempty" description:"StageParamKeys 参数归属：global / dev / test / prod"`
	// PerPlanParamKeys 写入 pipeline_plans[].params 的键。
	PerPlanParamKeys []string `json:"per_plan_param_keys,omitempty" description:"PerPlanParamKeys 写入 pipeline_plans[].params 的键"`
	// StageFreeze 已开始后整段冻结的 stage（可选；默认不冻结）。
	StageFreeze []string `json:"stage_freeze,omitempty" description:"StageFreeze 已开始后整段冻结的 stage（可选；默认不冻结）"`
	// RollbackResolvePolicy branch_head | use_stored_only。
	RollbackResolvePolicy string `json:"rollback_resolve_policy,omitempty"`
	// StageCompletionDefault 确认完成默认策略。
	StageCompletionDefault *StageCompletionPolicy `json:"stage_completion_default,omitempty" description:"StageCompletionDefault 确认完成默认策略"`
	// StageAdmissionPolicy 各 stage 准入模板策略。
	StageAdmissionPolicy map[string]StageAdmissionPolicy `json:"stage_admission_policy,omitempty" description:"StageAdmissionPolicy 各 stage 准入模板策略"`
}

// StageOwnerSpec 某 stage 的负责人定义。
type StageOwnerSpec struct {
	// OwnerParam input_params 中负责人键（支持多人：逗号分隔或数组；首个为主负责人）。
	OwnerParam string `json:"owner_param,omitempty" description:"OwnerParam input_params 中负责人键（支持多人：逗号分隔或数组；首个为主负责人）"`
	// NamespaceRoles 命名空间内角色 OR（操作鉴权兜底）。
	NamespaceRoles []string `json:"namespace_roles,omitempty" description:"NamespaceRoles 命名空间内角色 OR（操作鉴权兜底）"`
	// OwnerCandidateRoles 可被指派为负责人的角色白名单；缺省 = NamespaceRoles。
	OwnerCandidateRoles []string `json:"owner_candidate_roles,omitempty" description:"OwnerCandidateRoles 可被指派为负责人的角色白名单；缺省 = NamespaceRoles"`
	AllowCreator        *bool    `json:"allow_creator,omitempty" description:"allow creator"`
}

// StageCompletionPolicy 阶段完成确认。
type StageCompletionPolicy struct {
	Mode         string `json:"mode,omitempty" description:"mode"`          // manual | auto（首期仅 manual）
	Authorize    string `json:"authorize,omitempty" description:"authorize"`     // stage_owner
	DocRequired  bool   `json:"doc_required,omitempty" description:"doc required"`
}

// StageAdmissionPolicy 准入模板策略。
type StageAdmissionPolicy struct {
	Enabled  bool `json:"enabled" description:"是否启用"`
	Required bool `json:"required" description:"required"`
}

// DefaultMultiAppContract multi_app 默认契约。
func DefaultMultiAppContract() ScenarioContract {
	allow := true
	return ScenarioContract{
		SupportsStages: true,
		Stages:         append([]string(nil), ReleaseStages...),
		StageOwners: map[string]StageOwnerSpec{
			StageDev:  {OwnerParam: "dev_owner", NamespaceRoles: []string{"DEV"}, OwnerCandidateRoles: []string{"DEV"}, AllowCreator: &allow},
			StageTest: {OwnerParam: "test_owner", NamespaceRoles: []string{"TEST"}, OwnerCandidateRoles: []string{"TEST"}, AllowCreator: &allow},
			StageProd: {OwnerParam: "ops_owner", NamespaceRoles: []string{"OPS"}, OwnerCandidateRoles: []string{"OPS"}, AllowCreator: &allow},
		},
		StageParamKeys: map[string][]string{
			"global": {"publish_type", "online_time", "jira_version", "dev_owner", "test_owner", "ops_owner"},
			StageDev: {"dev_branch", "stage_templates.dev"},
			StageTest: {"test_branch"},
			StageProd: {"test_branch"},
		},
		PerPlanParamKeys:      []string{"app_id", "app_name", "git_branch", "git_commit", "env_name", "stage"},
		StageFreeze:           []string{},
		RollbackResolvePolicy: "branch_head",
		StageCompletionDefault: &StageCompletionPolicy{
			Mode:      "manual",
			Authorize: "stage_owner",
		},
		StageAdmissionPolicy: map[string]StageAdmissionPolicy{
			StageDev:  {Enabled: false},
			StageTest: {Enabled: true, Required: false},
			StageProd: {Enabled: true, Required: true},
		},
	}
}

// ContractForScenario 返回场景契约；未知场景给 multi_app 默认（supports_stages 视名称）。
func ContractForScenario(name string) ScenarioContract {
	switch strings.TrimSpace(name) {
	case "", ScenarioMultiApp:
		return DefaultMultiAppContract()
	default:
		c := DefaultMultiAppContract()
		c.SupportsStages = true
		return c
	}
}

// EffectiveOwnerCandidateRoles 缺省回退 NamespaceRoles。
func EffectiveOwnerCandidateRoles(spec StageOwnerSpec) []string {
	if len(spec.OwnerCandidateRoles) > 0 {
		return append([]string(nil), spec.OwnerCandidateRoles...)
	}
	return append([]string(nil), spec.NamespaceRoles...)
}

// StageUsesFreeze 是否对该 stage 启用整段冻结。
func StageUsesFreeze(c ScenarioContract, stage string) bool {
	stage = strings.TrimSpace(stage)
	for _, s := range c.StageFreeze {
		if strings.TrimSpace(s) == stage {
			return true
		}
	}
	return false
}
