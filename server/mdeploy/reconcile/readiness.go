package reconcile

import (
	"fmt"
	"strings"
	"time"
)

// Readiness 就绪度总览（供接口/界面消费的领域视图）。
type Readiness struct {
	Results []Result `json:"results"`
	// Ready 是否**确认**全部就绪。
	//
	// 语义要点（阶段 2 复盘修正 ✗）：**没有结果 ≠ 就绪**。
	// 我第一版直接按"致命缺口数==0"判定 ⇒ 服务刚启动、对账还没跑时，
	// 接口会返回 `ready=true` ✗ —— 这是**假就绪** ✗，比不报更危险（运维会以为一切正常 ✓）。
	Ready bool `json:"ready"`
	// Known 是否已有可用结论（false ⇒ 结果为空或已过期，Ready 必为 false）
	Known bool `json:"known"`
	// Note 未能确认就绪时的原因（给人看）
	Note           string `json:"note,omitempty"`
	FatalCount     int    `json:"fatal_count"`
	SuspectedCount int    `json:"suspected_count"`
	// UnconfirmedCount 本次未能确认（观测失败/后端不可用；**与缺口分开** ✓）
	UnconfirmedCount int       `json:"unconfirmed_count"`
	LastRunAt        time.Time `json:"last_run_at,omitempty"`
	// SelfCheckOK 启动自检是否通过（关键 API 对象都在位 ✓）
	//
	// 并入就绪度接口的原因（阶段 4 复盘）：自检此前只写日志 ✗ ⇒
	// 看板用户看不到"有接口根本没注册"这类问题 ✓。**一处可见**是本轮的目标 ✓。
	SelfCheckOK bool `json:"self_check_ok"`
	// MissingAPIs 未注册的关键 API（对应路由会静默 404 ✗）
	MissingAPIs []string `json:"missing_apis,omitempty"`
	// SmokeOK 关键路由**冒烟**是否通过（无凭据探测：401/403 表示存在且已鉴权 ✓，404 表示缺失 ✗）
	SmokeOK bool `json:"smoke_ok"`
	// SmokeFailed 冒烟失败明细（每条形如「/路径 → HTTP 404：路由不存在 ✗」）
	SmokeFailed []string `json:"smoke_failed,omitempty"`
	// SelfCheckAt 自检快照时间（零值 = 尚未跑过 ✓）
	SelfCheckAt time.Time `json:"self_check_at,omitempty"`
}

// DefaultStaleAfter 对账结果超过该时长即视为过期（默认 10 分钟 ≈ 5 个周期）。
const DefaultStaleAfter = 10 * time.Minute

// EvaluateReadiness 由对账结果算就绪度（纯函数，便于单测）。
func EvaluateReadiness(results []Result, lastRunAt time.Time, now time.Time, staleAfter time.Duration) Readiness {
	return EvaluateReadinessWithSelfCheck(results, lastRunAt, now, staleAfter, nil)
}

// EvaluateReadinessWithSelfCheck 同上，但**自检结果由调用方传入** ✓。
//
// 阶段 5 复盘（用例当场抓到 ✗）：我第一版直接在纯函数里调 `MissingAPIs()`（读全局 ioc 状态 ✗），
// 使"纯判定"变成依赖环境 ⇒ 单元测试与生产行为不一致 ✗（测试环境没有 ioc 注册 ⇒ 判定全变 ✗）。
// **纯函数必须保持纯净** ✓：能做到 IO/全局状态的，一律由调用方注入。
func EvaluateReadinessWithSelfCheck(results []Result, lastRunAt time.Time, now time.Time,
	staleAfter time.Duration, missingAPIs []string) Readiness {
	if staleAfter <= 0 {
		staleAfter = DefaultStaleAfter
	}
	out := Readiness{Results: results, LastRunAt: lastRunAt}
	for _, res := range results {
		out.UnconfirmedCount += res.Unconfirmed
		for _, f := range res.Findings {
			if f.Fatal {
				out.FatalCount++
			} else {
				out.SuspectedCount++
			}
		}
	}
	switch {
	case len(results) == 0:
		out.Known = false
		out.Note = "尚未运行过对账：结论未知，**不代表就绪**（下一轮对账后会刷新）"
	case !lastRunAt.IsZero() && now.Sub(lastRunAt) > staleAfter:
		out.Known = false
		out.Note = fmt.Sprintf("对账结果已过期（最近一次 %s）：结论不可用，**不代表就绪**",
			lastRunAt.Format("2006-01-02 15:04:05"))
	default:
		out.Known = true
	}
	// 启动自检并入（缺失关键 API ⇒ 接口会静默 404 ✗ ⇒ 同样不能算就绪 ✓）
	out.MissingAPIs = missingAPIs
	out.SelfCheckOK = len(missingAPIs) == 0
	out.Ready = out.Known && out.FatalCount == 0 && out.SelfCheckOK
	if !out.SelfCheckOK && out.Known {
		out.Note = "关键 API 未注册（对应路由会静默 404）：" + strings.Join(out.MissingAPIs, "、")
	}
	return out
}
