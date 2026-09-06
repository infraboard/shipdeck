package servicedeploy

import "strings"

// NormalizeStrategySpec 为策略补齐默认参数
func NormalizeStrategySpec(strategy DEPLOY_STRATEGY, spec *StrategySpec) StrategySpec {
	if spec == nil {
		spec = &StrategySpec{}
	}
	out := *spec
	if out.Params == nil {
		out.Params = map[string]string{}
	}
	switch strategy {
	case STRATEGY_SEQUENTIAL:
		if out.Sequential == nil {
			out.Sequential = &SequentialStrategySpec{}
		}
		if out.Sequential.BatchSize <= 0 {
			out.Sequential.BatchSize = 1
		}
		if out.Sequential.OnFailure == "" {
			out.Sequential.OnFailure = SEQUENTIAL_ON_FAILURE_STOP
		}
		if out.Sequential.TargetInstanceKeys == nil {
			out.Sequential.TargetInstanceKeys = []string{}
		}
	case STRATEGY_BLUE_GREEN:
		if out.BlueGreen == nil {
			out.BlueGreen = &BlueGreenStrategySpec{}
		}
		if out.BlueGreen.ActiveColor == "" {
			out.BlueGreen.ActiveColor = COLOR_BLUE
		}
		if out.BlueGreen.TargetColor == "" {
			if out.BlueGreen.ActiveColor == COLOR_BLUE {
				out.BlueGreen.TargetColor = COLOR_GREEN
			} else {
				out.BlueGreen.TargetColor = COLOR_BLUE
			}
		}
		// 默认切流需确认
		if !out.BlueGreen.SwitchRequiresApprove && out.Params["auto_switch"] != "true" {
			out.BlueGreen.SwitchRequiresApprove = true
		}
	case STRATEGY_CANARY:
		if out.Canary == nil {
			out.Canary = &CanaryStrategySpec{}
		}
		if len(out.Canary.Steps) == 0 {
			out.Canary.Steps = []CanaryStep{
				{WeightPercent: 10},
				{WeightPercent: 50},
				{WeightPercent: 100},
			}
		}
		if !out.Canary.RequiresApprovePerStep && out.Params["auto_promote"] != "true" {
			out.Canary.RequiresApprovePerStep = true
		}
	case STRATEGY_ROLLING:
		if out.Rolling == nil {
			out.Rolling = &RollingStrategySpec{
				MaxUnavailable: "25%",
				MaxSurge:       "25%",
				AutoApprove:    true,
			}
		}
	}
	return out
}

func (s *BlueGreenStrategySpec) IdleColor() DEPLOY_COLOR {
	if s == nil {
		return COLOR_GREEN
	}
	if s.TargetColor != "" {
		return s.TargetColor
	}
	if s.ActiveColor == COLOR_BLUE {
		return COLOR_GREEN
	}
	return COLOR_BLUE
}

func (s *CanaryStrategySpec) StepWeight(wave int) int {
	if s == nil || len(s.Steps) == 0 {
		return 100
	}
	idx := wave - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(s.Steps) {
		idx = len(s.Steps) - 1
	}
	return s.Steps[idx].WeightPercent
}

func StrategyNeedsManualGate(strategy DEPLOY_STRATEGY, spec StrategySpec) bool {
	switch strategy {
	case STRATEGY_BLUE_GREEN:
		return spec.BlueGreen != nil && spec.BlueGreen.SwitchRequiresApprove
	case STRATEGY_CANARY:
		return spec.Canary != nil && spec.Canary.RequiresApprovePerStep
	case STRATEGY_SEQUENTIAL:
		return spec.Sequential != nil && spec.Sequential.PauseBetweenBatches
	default:
		return false
	}
}

func ColorLabel(c string) string {
	c = strings.TrimSpace(c)
	if c == "" {
		return "-"
	}
	return c
}
