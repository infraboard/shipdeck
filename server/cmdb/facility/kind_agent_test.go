package facility

import "testing"

// agent 是**合法**设施类型 ✓，且必须出现在目录里 ✓。
//
// 为什么要有这两条：
//   - 合法性（isValidKind）决定系统组件安装后**能不能登记** kind=agent 设施 ✗；
//   - 目录（DefaultFacilityCatalog）决定界面能否给它一个**中文标签**、表单能否选到它 ✗。
//     只加枚举忘了目录，前端 `isFacilityKind` 会判它非法 ⇒ 编辑既有设施时被拦 ✗。
func TestFacilityKindAgentIsValidAndCataloged(t *testing.T) {
	if !isValidKind(KIND_AGENT) {
		t.Fatalf("kind=agent 必须合法（否则组件安装登记会被拒）")
	}

	cat := DefaultFacilityCatalog()
	found := false
	for _, o := range cat.Kinds {
		if o != nil && o.Value == string(KIND_AGENT) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("kind=agent 必须出现在目录 kinds 里（前端 isFacilityKind 依赖它）")
	}

	// 归类：应落在「平台托管」组，而不是被当成手工登记项混进推荐/可选
	groupKey := ""
	for _, g := range cat.KindGroups {
		for _, o := range g.Options {
			if o != nil && o.Value == string(KIND_AGENT) {
				groupKey = g.Key
			}
		}
	}
	if groupKey != "platform" {
		t.Fatalf("agent 应归入 platform 组（平台托管），got %q", groupKey)
	}
	for _, k := range cat.RecommendedKinds {
		if k == string(KIND_AGENT) {
			t.Fatal("agent 不应计入建设完整度（recommended_kinds）")
		}
	}
}
