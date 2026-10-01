package apprelease

import "strings"

// FirstStage 路径上顺序最靠前的环境。制品只在这里选定。
func FirstStage(rel *ApplicationRelease) *ReleaseStage {
	if rel == nil || len(rel.Stages) == 0 {
		return nil
	}
	best := 0
	for i := range rel.Stages {
		if stageBefore(&rel.Stages[i], &rel.Stages[best]) {
			best = i
		}
	}
	return &rel.Stages[best]
}

func stageBefore(a, b *ReleaseStage) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	if a.Order != b.Order {
		return a.Order < b.Order
	}
	return strings.TrimSpace(a.StageKey) < strings.TrimSpace(b.StageKey)
}

// ArtifactSelectionBlock 说明为什么现在不能选或换制品。空字符串表示可以。
// 只允许路径起点，且该环境还停在 pending/ready（含阶段打回之后）。
// 基线只服务「回上一版」，不锁制品。后面的环境只能接收上一环境晋升来的同一制品。
func ArtifactSelectionBlock(rel *ApplicationRelease, stage *ReleaseStage) string {
	if rel == nil || stage == nil {
		return "无法确定发版阶段"
	}
	first := FirstStage(rel)
	if first == nil || strings.TrimSpace(first.StageKey) != strings.TrimSpace(stage.StageKey) {
		return "后续环境的制品只能由上一环境晋升而来，不能在这里更换"
	}
	switch stage.Status {
	case "", STAGE_STATUS_PENDING, STAGE_STATUS_READY:
		return ""
	default:
		return "这一版正在发布，不能中途更换。把本环境打回就绪后，才能再选制品"
	}
}
