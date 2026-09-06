package blueprint

import (
	"fmt"
	"strings"
)

// 发布阶段键。
const (
	StageDev  = "dev"
	StageTest = "test"
	StageProd = "prod"
)

// 发布类型（与 input_params.publish_type 一致）。
const (
	PublishTypeRegular  = "1"
	PublishTypeHotfix   = "2"
	PublishTypeTestFree = "4"
)

// ReleaseStages 常规完整三阶段。
var ReleaseStages = []string{StageDev, StageTest, StageProd}

// ReleaseStagesForPublishType 按发布类型返回默认阶段列表。
func ReleaseStagesForPublishType(publishType string) []string {
	switch strings.TrimSpace(publishType) {
	case PublishTypeHotfix:
		return []string{StageTest, StageProd}
	case PublishTypeTestFree:
		return []string{StageDev, StageProd}
	default:
		return append([]string(nil), ReleaseStages...)
	}
}

// StageTitle 阶段中文名。
func StageTitle(stage string) string {
	switch strings.TrimSpace(stage) {
	case StageDev:
		return "开发"
	case StageTest:
		return "提测"
	case StageProd:
		return "生产"
	default:
		return stage
	}
}

// StageTitleFromSpecs 优先从 StageSpec 取标题。
func StageTitleFromSpecs(specs []StageSpec, stage string) string {
	if s := FindStageSpec(specs, stage); s != nil && strings.TrimSpace(s.Title) != "" {
		return s.Title
	}
	return StageTitle(stage)
}

// AppEnvFieldForStage apps 项中按 stage 的环境字段名。
func AppEnvFieldForStage(stage string) string {
	switch strings.TrimSpace(stage) {
	case StageDev:
		return "dev_env"
	case StageTest:
		return "test_env"
	case StageProd:
		return "prod_env"
	default:
		return ""
	}
}

// PreviousStageAmong 在给定阶段序列中取上一阶段。
func PreviousStageAmong(stage string, stages []string) string {
	stage = strings.TrimSpace(stage)
	for i, s := range stages {
		if strings.TrimSpace(s) == stage && i > 0 {
			return strings.TrimSpace(stages[i-1])
		}
	}
	return ""
}

// PreviousReleaseStage 上一阶段（完整三阶段序列）；首阶段空。
func PreviousReleaseStage(stage string) string {
	return PreviousStageAmong(stage, ReleaseStages)
}

// HasExplicitStages input_params 是否显式声明 stages。
func HasExplicitStages(input map[string]any) bool {
	if input == nil {
		return false
	}
	raw, ok := input["stages"]
	if !ok || raw == nil {
		return false
	}
	list, err := coerceStringSlice(raw)
	return err == nil && len(normalizeStages(list)) > 0
}

// ScenarioNameEnablesStages 场景是否默认启用阶段模型。
func ScenarioNameEnablesStages(name string) bool {
	switch strings.TrimSpace(name) {
	case ScenarioMultiApp:
		return true
	default:
		return ContractForScenario(name).SupportsStages
	}
}

// ParseStagesFromInput 从 input_params.stages 或 publish_type 解析阶段列表。
func ParseStagesFromInput(input map[string]any) ([]string, error) {
	if input == nil {
		return nil, nil
	}
	if raw, ok := input["stages"]; ok && raw != nil {
		list, err := coerceStringSlice(raw)
		if err != nil {
			return nil, fmt.Errorf("input_params.stages: %w", err)
		}
		out := normalizeStages(list)
		if len(out) > 0 {
			return out, nil
		}
	}
	pt := StringParam(input, "publish_type")
	if pt == "" {
		return nil, nil
	}
	return ReleaseStagesForPublishType(pt), nil
}

// ResolveStages 优先显式 stages 列，否则从 input 解析。
func ResolveStages(input map[string]any, explicit []string) ([]string, error) {
	if len(explicit) > 0 {
		return normalizeStages(explicit), nil
	}
	return ParseStagesFromInput(input)
}

// EnsureStagesInInput 回写 stages 到 input_params。
func EnsureStagesInInput(input map[string]any, stages []string) map[string]any {
	if input == nil {
		input = map[string]any{}
	}
	if len(stages) == 0 {
		return input
	}
	cp := make(map[string]any, len(input)+1)
	for k, v := range input {
		cp[k] = v
	}
	arr := make([]any, len(stages))
	for i, s := range stages {
		arr[i] = s
	}
	cp["stages"] = arr
	return cp
}

// StagesNeedDevBranch 阶段路径是否需要 dev_branch。
func StagesNeedDevBranch(stages []string) bool {
	for _, s := range stages {
		if strings.TrimSpace(s) == StageDev {
			return true
		}
	}
	return false
}

// BuildPlanKey 构造 {entity}@{stage}；admission 加后缀。
func BuildPlanKey(entity, stage string, admission bool) string {
	entity = strings.TrimSpace(entity)
	stage = strings.TrimSpace(stage)
	key := entity
	if stage != "" {
		if key == "" {
			key = stage
		} else {
			key = entity + "@" + stage
		}
	}
	if admission {
		key = key + "-admission"
	}
	return key
}

func normalizeStages(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func coerceStringSlice(raw any) ([]string, error) {
	switch v := raw.(type) {
	case []string:
		return append([]string(nil), v...), nil
	case []any:
		out := make([]string, 0, len(v))
		for i, elem := range v {
			s := strings.TrimSpace(fmt.Sprint(elem))
			if s == "" || s == "<nil>" {
				return nil, fmt.Errorf("[%d] empty", i)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("须为字符串数组")
	}
}
