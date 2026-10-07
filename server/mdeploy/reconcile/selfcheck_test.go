package reconcile

import (
	"strings"
	"testing"
)

// 自检的核心价值：**发现"静默不存在"**（本会话真实踩到：api 包未导入 ⇒ 路由 404 且无任何日志 ✗）。
func TestCheckExpectedAPIsDetectsMissing(t *testing.T) {
	registered := map[string]bool{"release_session": true, "gateway": true}
	missing := CheckExpectedAPIs(func(n string) bool { return registered[n] }, expectedAPIs)
	if len(missing) != 2 {
		t.Fatalf("应报出 2 个未注册对象，got %v", missing)
	}
	if missing[0] != "deploy_unit" || missing[1] != "reconcile" {
		t.Fatalf("应按名排序输出，got %v", missing)
	}
	// 全都在 ⇒ 无缺失（不得误报 ✗ —— 否则自检会变成噪声 ✓）
	all := func(string) bool { return true }
	if got := CheckExpectedAPIs(all, expectedAPIs); len(got) != 0 {
		t.Fatalf("全部注册时不得报缺失，got %v", got)
	}
	// 未注入检查函数 ⇒ 不猜（返回空 ✓）
	if got := CheckExpectedAPIs(nil, expectedAPIs); got != nil {
		t.Fatalf("无检查函数时不应报警，got %v", got)
	}
	if !strings.Contains("x", "x") { // 保持 strings 依赖，便于将来扩展文案
		t.Fatal("unreachable")
	}
}
