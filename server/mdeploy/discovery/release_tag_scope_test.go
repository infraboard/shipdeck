package discovery

import "testing"

// 全链路灰度的前提：**同一发版单内所有服务在同一阶段拿到同一个标记**。
// 用时间戳生成时这一点必然被破坏（各服务各生成一次，值都不同），
// 真实现象就是 api 用 rs-5315652c…、web 用 rs-e8c4a7a1…，两边 -gray 路由各认各的。
func TestGenerateReleaseTagForScopeIsSharedWithinOrder(t *testing.T) {
	order := "5315652c-10c5-4438-9359-bbe6fa83ded8"
	tagAPI := GenerateReleaseTagForScope(ReleaseTagScope("sess-api", order), "pre")
	tagWEB := GenerateReleaseTagForScope(ReleaseTagScope("sess-web", order), "pre")
	if tagAPI != tagWEB {
		t.Fatalf("同一发版单内两个服务必须共用标记，got %s vs %s", tagAPI, tagWEB)
	}
	if len(tagAPI) < 6 || tagAPI[:3] != "rs-" {
		t.Fatalf("标记格式不对: %s", tagAPI)
	}
	// 确定性：同输入必须同输出（便于排障复算）
	if again := GenerateReleaseTagForScope(ReleaseTagScope("sess-api", order), "pre"); again != tagAPI {
		t.Fatalf("同输入必须同输出，got %s vs %s", again, tagAPI)
	}
	// 确定性与"同发版单"必须同时成立：不同发版单不能撞标记
	other := GenerateReleaseTagForScope(ReleaseTagScope("sess-api", "another-order"), "pre")
	if other == tagAPI {
		t.Fatal("不同发版单不应得到同一标记")
	}
}

// 预发与灰度必须轮换（预发车道与灰度车道不能共用标记），
// 且轮换后仍要**发版单内统一** —— 这是"各会话各自随机轮换"会踩的坑。
func TestReleaseTagRotatesByPhaseButStaysShared(t *testing.T) {
	order := "5315652c-10c5-4438-9359-bbe6fa83ded8"
	pre := GenerateReleaseTagForScope(ReleaseTagScope("sess-api", order), "pre")
	grayAPI := GenerateReleaseTagForScope(ReleaseTagScope("sess-api", order), "gray")
	grayWEB := GenerateReleaseTagForScope(ReleaseTagScope("sess-web", order), "gray")
	if pre == grayAPI {
		t.Fatal("阶段推进必须轮换标记（预发与灰度不能共用）")
	}
	if grayAPI != grayWEB {
		t.Fatalf("轮换后仍必须发版单内统一，got %s vs %s", grayAPI, grayWEB)
	}
}

// 没有发版单的自由会话退化为会话自身归属（保持既有行为可用）。
func TestReleaseTagScopeFallsBackToSession(t *testing.T) {
	if got := ReleaseTagScope("sess-1", ""); got != "sess-1" {
		t.Fatalf("无发版单时应退化为会话归属，got %q", got)
	}
	if got := ReleaseTagScope("sess-1", " order-1 "); got != "order-1" {
		t.Fatalf("有发版单时必须用发版单，got %q", got)
	}
	if got := GenerateReleaseTagForScope("", "pre"); got == "" || got[:3] != "rs-" {
		t.Fatalf("空归属必须仍产出合法标记，got %q", got)
	}
}
