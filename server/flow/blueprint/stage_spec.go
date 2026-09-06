package blueprint

import (
	"strings"
)

// StageSpec 蓝图内嵌阶段核心配置（比 Stages []string 更厚）。
type StageSpec struct {
	Code       string                 `json:"code" description:"结果码"`
	Title      string                 `json:"title,omitempty" description:"标题"`
	Order      int                    `json:"order,omitempty" description:"order"`
	EnvField   string                 `json:"env_field,omitempty" description:"env field"`
	Owner      *StageOwnerSpec        `json:"owner,omitempty" description:"owner"`
	Completion *StageCompletionPolicy `json:"completion,omitempty" description:"completion"`
	Admission  *StageAdmissionPolicy  `json:"admission,omitempty" description:"admission"`
	Freeze     bool                   `json:"freeze,omitempty" description:"freeze"`
	ParamKeys  []string               `json:"param_keys,omitempty" description:"param keys"`
	Extras     map[string]any         `json:"extras,omitempty" description:"extras"`
}

// EffectiveStageSpecs 优先 StageSpecs；否则由 Stages / input_params / 契约派生。
func (b *Blueprint) EffectiveStageSpecs() []StageSpec {
	if b == nil {
		return nil
	}
	return ResolveEffectiveStageSpecs(b.StageSpecs, b.Stages, b.InputParams, b.ScenarioName)
}

// ResolveEffectiveStageSpecs 统一解析阶段规格。
func ResolveEffectiveStageSpecs(specs []StageSpec, stages []string, input map[string]any, scenario string) []StageSpec {
	if len(specs) > 0 {
		out := make([]StageSpec, 0, len(specs))
		for i, s := range specs {
			cp := s
			cp.Code = strings.TrimSpace(cp.Code)
			if cp.Code == "" {
				continue
			}
			if cp.Order == 0 {
				cp.Order = i + 1
			}
			if cp.Title == "" {
				cp.Title = StageTitle(cp.Code)
			}
			if cp.EnvField == "" {
				cp.EnvField = AppEnvFieldForStage(cp.Code)
			}
			out = append(out, cp)
		}
		if len(out) > 0 {
			return out
		}
	}

	codes := normalizeStages(stages)
	if len(codes) == 0 {
		parsed, _ := ParseStagesFromInput(input)
		codes = parsed
	}
	if len(codes) == 0 {
		return nil
	}

	contract := ContractForScenario(scenario)
	out := make([]StageSpec, 0, len(codes))
	for i, code := range codes {
		spec := StageSpec{
			Code:     code,
			Title:    StageTitle(code),
			Order:    i + 1,
			EnvField: AppEnvFieldForStage(code),
		}
		if contract.StageOwners != nil {
			if ow, ok := contract.StageOwners[code]; ok {
				cp := ow
				spec.Owner = &cp
			}
		}
		if contract.StageParamKeys != nil {
			spec.ParamKeys = append([]string(nil), contract.StageParamKeys[code]...)
		}
		for _, f := range contract.StageFreeze {
			if strings.TrimSpace(f) == code {
				spec.Freeze = true
				break
			}
		}
		if contract.StageCompletionDefault != nil {
			cp := *contract.StageCompletionDefault
			spec.Completion = &cp
		}
		if contract.StageAdmissionPolicy != nil {
			if ap, ok := contract.StageAdmissionPolicy[code]; ok {
				cp := ap
				spec.Admission = &cp
			}
		}
		out = append(out, spec)
	}
	return out
}

// StageCodesFromSpecs 从 StageSpec 提取 code 列表。
func StageCodesFromSpecs(specs []StageSpec) []string {
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		c := strings.TrimSpace(s.Code)
		if c == "" {
			continue
		}
		out = append(out, c)
	}
	return out
}

// HydrateStageSpecsOnWrite 写路径：有 StageSpecs 则反写 Stages；仅有 Stages 则派生 StageSpecs。
func HydrateStageSpecsOnWrite(spec *BlueprintSpec) {
	if spec == nil {
		return
	}
	if len(spec.StageSpecs) > 0 {
		spec.Stages = StageCodesFromSpecs(spec.StageSpecs)
		// 补全缺省字段
		spec.StageSpecs = ResolveEffectiveStageSpecs(spec.StageSpecs, spec.Stages, spec.InputParams, spec.ScenarioName)
		return
	}
	if len(spec.Stages) > 0 || HasExplicitStages(spec.InputParams) {
		spec.StageSpecs = ResolveEffectiveStageSpecs(nil, spec.Stages, spec.InputParams, spec.ScenarioName)
		if len(spec.Stages) == 0 {
			spec.Stages = StageCodesFromSpecs(spec.StageSpecs)
		}
	}
}

// FindStageSpec 按 code 查找。
func FindStageSpec(specs []StageSpec, code string) *StageSpec {
	code = strings.TrimSpace(code)
	for i := range specs {
		if strings.TrimSpace(specs[i].Code) == code {
			return &specs[i]
		}
	}
	return nil
}
