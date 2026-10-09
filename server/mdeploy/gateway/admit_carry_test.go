package gateway

import "testing"

// TestPlanAdmitModeCarryMovesRecognition A35 纯规则 ✓：网关换了实例时，识别方式（mode/keys ✓）
// 必须能跟过去 ✓ —— 这是"灰度规则建不出来 ⇒ 静默失效"✗ 的唯一防线 ✓。
func TestPlanAdmitModeCarryMovesRecognition(t *testing.T) {
	carry, reason := PlanAdmitModeCarry(
		&AdmitConfig{Mode: AdmitModeHeader, Keys: []AdmitKey{{Name: "X-Gray-Uid", Default: true}}},
		nil,
	)
	if !carry || reason != "" {
		t.Fatalf("目标没模式时应搬运，got carry=%v reason=%q", carry, reason)
	}
}

// TestPlanAdmitModeCarryEmptyDriftIsSafe 目标只有**空壳**行（mode 为空 ✓，历史迁移留下的 ✓）
// 也要当成"没启用"⇒ 必须搬 ✓（不能因为有一行就以为配好了 ✗）。
func TestPlanAdmitModeCarryEmptyDriftIsSafe(t *testing.T) {
	carry, _ := PlanAdmitModeCarry(&AdmitConfig{Mode: AdmitModeJWT}, &AdmitConfig{Mode: ""})
	if !carry {
		t.Fatal("目标 mode 为空应视为未启用，仍需搬运")
	}
}

func TestPlanAdmitModeCarrySkipsWhenSourceEmpty(t *testing.T) {
	carry, reason := PlanAdmitModeCarry(&AdmitConfig{Mode: ""}, nil)
	if carry || reason == "" {
		t.Fatalf("来源没启用时不应搬运且要给原因，got carry=%v reason=%q", carry, reason)
	}
}

func TestPlanAdmitModeCarryIdempotentWhenSameMode(t *testing.T) {
	carry, reason := PlanAdmitModeCarry(&AdmitConfig{Mode: AdmitModeHeader}, &AdmitConfig{Mode: AdmitModeHeader})
	if carry || reason == "" {
		t.Fatalf("同模式应幂等跳过且给原因，got carry=%v reason=%q", carry, reason)
	}
}

// TestPlanAdmitModeCarryNeverOverwritesDifferentMode 保守规则 ✓：目标已启用**别的**识别方式 ⇒
// **不覆盖** ✗（一次网关迁移不得顺手改掉人工配置 ✓），只回原因要求人工确认 ✓。
func TestPlanAdmitModeCarryNeverOverwritesDifferentMode(t *testing.T) {
	carry, reason := PlanAdmitModeCarry(&AdmitConfig{Mode: AdmitModeHeader}, &AdmitConfig{Mode: AdmitModeUserCenter})
	if carry || reason == "" {
		t.Fatalf("不同模式不得覆盖且要给原因，got carry=%v reason=%q", carry, reason)
	}
}
