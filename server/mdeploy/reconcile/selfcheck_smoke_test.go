package reconcile

import (
	"strings"
	"testing"
)

// 冒烟判定的核心：**401/403 = 路由在且鉴权生效 ✓；404 = 真问题 ✗**。
// 这条判据的价值在于"不需要凭据也能判断路由是否真的存在" ✓
// （阶段 6 我新增 api 包却忘了导入 ⇒ 只有 404 ✗，而日志一片安静 ✗）。
func TestClassifySmokeStatus(t *testing.T) {
	cases := []struct {
		code int
		pass bool
		want string
	}{
		{401, true, "鉴权"},
		{403, true, "鉴权"},
		{404, false, "路由不存在"},
		{200, true, "未鉴权"},
		{500, true, "人工确认"},
	}
	for _, c := range cases {
		ok, why := ClassifySmokeStatus(c.code)
		if ok != c.pass {
			t.Errorf("HTTP %d：期望 pass=%v，got %v（%s）", c.code, c.pass, ok, why)
		}
		if !strings.Contains(why, c.want) {
			t.Errorf("HTTP %d：说明应含 %q，got %q", c.code, c.want, why)
		}
	}
}
