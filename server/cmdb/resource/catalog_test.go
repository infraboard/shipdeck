package resource

import "testing"

func TestDefaultResourceCatalog(t *testing.T) {
	c := DefaultResourceCatalog()
	if len(c.Vendors) == 0 || len(c.Phases) == 0 || len(c.Types) == 0 {
		t.Fatal("catalog incomplete")
	}
	if LabelOf(c.Phases, string(PHASE_RUNNING), "") != "运行中" {
		t.Fatalf("phase label=%q", LabelOf(c.Phases, string(PHASE_RUNNING), ""))
	}
	if LabelOf(c.ChargeTypes, string(CHARGE_PREPAID), "") != "预付费" {
		t.Fatalf("charge label wrong")
	}
	// 与封闭枚举数量对齐（防漏项）
	if len(c.Phases) != len(knownPhases) {
		t.Fatalf("phases=%d known=%d", len(c.Phases), len(knownPhases))
	}
	if c.PhaseTooltip == "" {
		t.Fatal("phase_tooltip empty")
	}
	for _, p := range c.Phases {
		if p == nil || p.Hint == "" || p.Detail == "" {
			t.Fatalf("phase %q missing hint/detail", p.Value)
		}
	}
}
