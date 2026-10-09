package releasesession

import "fmt"

// GRAY_SELF_TEST_EXPECT 自测用例的期望路由。
type GRAY_SELF_TEST_EXPECT string

const (
	// GRAY_EXPECT_GRAY 名单内的 uid ⇒ 期望把请求交给**灰度槽**。
	GRAY_EXPECT_GRAY GRAY_SELF_TEST_EXPECT = "gray"
	// GRAY_EXPECT_SERVE 名单外的 uid ⇒ 期望留在**正式槽**。
	GRAY_EXPECT_SERVE GRAY_SELF_TEST_EXPECT = "serve"
)

// GraySelfTestCase 一次自测的观测。
//
// 字段刻意只要"判定真的需要"的东西：**路由去向**（HitGray）与状态码分开 ——
// 因为"路由对不对"和"那个槽现在有没有实例"是两件事，
// 混在一起就会出现"正式槽 0 副本导致 502，被误判成灰度链路故障"（真实困惑）。
type GraySelfTestCase struct {
	Name string
	// Expect 期望路由。
	Expect GRAY_SELF_TEST_EXPECT
	// Identity 这次用的身份（uid / 标记），仅用于报告。
	Identity string
	// StatusCode 实际状态码。
	StatusCode int
	// HitGray 实际是否被交给了灰度上游（由网关日志的上游地址或响应版本指纹判定）。
	HitGray bool
	// ServeEmptyAllowed 本阶段是否允许正式槽为空（首次发布 ⇒ 允许）。
	ServeEmptyAllowed bool
}

// GraySelfTestResult 一条自测结论。
type GraySelfTestResult struct {
	Name   string
	OK     bool
	Expect string
	Actual string
	Detail string
	// Note 与"路由正确性"无关的补充（例如"正式槽当前无实例，属首次发布预期"）。
	Note string
}

// EvaluateGraySelfTest 判定自测结果（纯函数）。
//
// 判定只针对**路由去向**是否与期望一致；状态码只用来补充说明。
// 这样"正式槽 0 副本"（首次发布的预期态）不会被误报成灰度链路故障，
// 而"名单内却走了正式"（真故障）和"名单外却进了灰度"（可能的安全问题）都会被指出。
func EvaluateGraySelfTest(cases []GraySelfTestCase) []GraySelfTestResult {
	out := make([]GraySelfTestResult, 0, len(cases))
	for _, c := range cases {
		actual := "serve"
		if c.HitGray {
			actual = "gray"
		}
		r := GraySelfTestResult{
			Name:   c.Name,
			Expect: string(c.Expect),
			Actual: actual,
			OK:     actual == string(c.Expect),
		}
		switch {
		case c.Expect == GRAY_EXPECT_GRAY && c.HitGray:
			if c.StatusCode < 200 || c.StatusCode >= 300 {
				r.Detail = fmt.Sprintf("已按标记进入灰度槽，但响应 %d：查灰度槽实例与探活", c.StatusCode)
				r.OK = false
			} else {
				r.Detail = "名单内请求按标记进入灰度槽"
			}
		case c.Expect == GRAY_EXPECT_GRAY && !c.HitGray:
			r.Detail = fmt.Sprintf("**白名单命中却走了正式槽**（响应 %d）：检查入口路由是否挂 admit 插件、以及 `-gray` 路由/上游是否存在", c.StatusCode)
		case c.Expect == GRAY_EXPECT_SERVE && c.HitGray:
			r.Detail = "**未命中白名单却进了灰度白名单验证槽**：检查透传信任边界（可信网段是否过宽、标记是否被伪造）"
		default: // 期望正式，实际正式
			r.Detail = "名单外请求留在正式槽"
			if c.StatusCode < 200 || c.StatusCode >= 300 {
				if c.ServeEmptyAllowed {
					r.Note = fmt.Sprintf("正式槽当前无实例（响应 %d）：首次发布阶段属预期，不影响灰度白名单链路结论", c.StatusCode)
				} else {
					r.Detail = fmt.Sprintf("正式槽无实例（响应 %d）且本阶段不允许：线上服务中断，属故障", c.StatusCode)
					r.OK = false
				}
			}
		}
		out = append(out, r)
	}
	return out
}

// GraySelfTestPassed 全部用例的路由判定都正确。
func GraySelfTestPassed(results []GraySelfTestResult) bool {
	for _, r := range results {
		if !r.OK {
			return false
		}
	}
	return true
}
