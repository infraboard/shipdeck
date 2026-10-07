package releasesession

import "testing"

// 自测判定的核心：**路由去向**与"那个槽有没有实例"必须分开判。
// 用真实环境的数据：灰度槽 30106（200）、正式槽 30100（0 副本 ⇒ 502）。
func TestEvaluateGraySelfTestOnRealEnvironment(t *testing.T) {
	cases := []GraySelfTestCase{
		{Name: "名单内 → 灰度", Expect: GRAY_EXPECT_GRAY, Identity: "X-Gray-Uid: user-id-01", StatusCode: 200, HitGray: true},
		{Name: "名单外 → 正式", Expect: GRAY_EXPECT_SERVE, Identity: "无 uid", StatusCode: 502, HitGray: false, ServeEmptyAllowed: true},
	}
	results := EvaluateGraySelfTest(cases)
	if !GraySelfTestPassed(results) {
		t.Fatalf("该环境的路由是正确的，必须判为通过：%+v", results)
	}
	// 名单外那条应带"正式槽无实例（首次发布预期）"的说明，而不是被判成故障
	if results[1].Note == "" {
		t.Errorf("正式槽 0 副本必须给出「属预期」的说明，got %+v", results[1])
	}
	if results[1].OK != true {
		t.Errorf("路由正确即应 OK（状态码另附说明），got %+v", results[1])
	}
}

// 反例一：白名单命中却走了正式槽 —— 必须判失败并指出查什么（这就是用户遇到的"配了没用"）。
func TestGraySelfTestCatchesWhitelistNotEffective(t *testing.T) {
	results := EvaluateGraySelfTest([]GraySelfTestCase{
		{Name: "名单内 → 灰度", Expect: GRAY_EXPECT_GRAY, StatusCode: 502, HitGray: false},
	})
	if GraySelfTestPassed(results) {
		t.Fatal("白名单命中却走正式槽必须判失败")
	}
	if results[0].Detail == "" {
		t.Fatal("必须给出排查方向")
	}
}

// 反例二：名单外却进了灰度 —— 这是**安全问题**（信任边界过宽/标记被伪造），必须判失败。
func TestGraySelfTestCatchesUntrustedGray(t *testing.T) {
	results := EvaluateGraySelfTest([]GraySelfTestCase{
		{Name: "名单外 → 正式", Expect: GRAY_EXPECT_SERVE, StatusCode: 200, HitGray: true},
	})
	if GraySelfTestPassed(results) {
		t.Fatal("名单外进入灰度必须判失败（信任边界问题）")
	}
}

// 升级阶段：正式槽无实例是**故障**（线上中断），不能按"预期"放过。
func TestServeEmptyIsFaultOnUpgradeInSelfTest(t *testing.T) {
	results := EvaluateGraySelfTest([]GraySelfTestCase{
		{Name: "名单外 → 正式", Expect: GRAY_EXPECT_SERVE, StatusCode: 502, HitGray: false, ServeEmptyAllowed: false},
	})
	if GraySelfTestPassed(results) {
		t.Fatal("升级阶段正式槽无实例必须判失败")
	}
}
