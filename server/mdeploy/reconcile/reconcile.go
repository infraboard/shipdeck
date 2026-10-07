// Package reconcile 提供**统一对账框架**：声明态 vs 实际态，产出统一缺口报告。
//
// 为什么要抽出来（本会话的教训）：同一件事被各写了一份实现 ✗ ——
// 副本数回写、系统组件装后对账、密钥完整性巡检、发布槽暴露自愈，
// 每份都是"撞到问题才写"，于是每个新资源都要重新踩一遍"记录对、现实不对" ✗。
//
// 统一后的形状（每种资源只需提供三件事）：
//
//	期望态：由 Reconciler 自己声明（Kind + 判定规则）
//	观测器：Reconciler.Observe——**必须从现实读**（k8s/网关/存储），不能只读平台记录 ✗
//	收敛器：Reconciler.Converge——幂等补齐（可选；不实现则只报告不修 ✓）
//
// 驱动方式：**周期性**（见 StartPeriodic）——不挂事件路径 ✗。
// 本会话两次踩到"把逻辑挂在走不到的路径上"（只在打开会话时跑 / 插在提前 return 之后）✗。
package reconcile

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Finding 一条缺口：统一报告的最小单位。
//
// 与"就绪度诊断"共用同一套语义：Check 是机器可读的判据名，Detail 是给人看的一句话，
// Fatal 表示"该资源不可用"（而非"仅告警"）。
type Finding struct {
	// Kind 资源类型（slot / secret / component / gateway_route …）
	Kind string `json:"kind"`
	// Ref 资源标识（人类可读，便于定位；例如 "demo-payment-prod-gray"）
	Ref string `json:"ref"`
	// Check 判据名（机器可读，例如 "exposure_not_reachable"）
	Check string `json:"check"`
	// Detail 给人看的一句话（必须包含"缺什么"，最好含"怎么办"）
	Detail string `json:"detail"`
	// Fatal 是否导致该资源不可用
	Fatal bool `json:"fatal"`
	// SessionId 相关发布会话（**可下钻** ✓：总览发现缺口后，直接跳到对应会话处理）
	SessionId string `json:"session_id,omitempty"`
	// NextAction 下一步该做什么（给人看；与 Detail 的区别是它只讲动作 ✓）
	NextAction string `json:"next_action,omitempty"`
}

// Result 一次对账的结果。
type Result struct {
	Kind    string    `json:"kind"`
	Checked int       `json:"checked"`
	At      time.Time `json:"at"`
	// Findings 缺口（空 = 一致）
	Findings []Finding `json:"findings"`
	// Unconfirmed 本次**未能确认**的资源数（后端不可用/观测失败）。
	//
	// 必须与"缺口"分开报 ✗：否则基础设施抖动会被误读成"一堆资源坏了"，
	// 真正的缺口就被噪声淹没（真实教训：密钥巡检漏报时我先困惑了一轮 ✗）。
	Unconfirmed int `json:"unconfirmed"`
}

// Ready 是否无致命缺口。
func (r Result) Ready() bool {
	for _, f := range r.Findings {
		if f.Fatal {
			return false
		}
	}
	return true
}

// Summary 一句话摘要（用于日志/告警/界面）。
func (r Result) Summary() string {
	if len(r.Findings) == 0 && r.Unconfirmed == 0 {
		return fmt.Sprintf("%s 对账一致（检查 %d 项）", r.Kind, r.Checked)
	}
	fatal := 0
	refs := make([]string, 0, len(r.Findings))
	for _, f := range r.Findings {
		if f.Fatal {
			fatal++
		}
		refs = append(refs, f.Ref)
	}
	uniq := dedupe(refs)
	head := uniq
	if len(head) > 5 {
		head = head[:5]
	}
	out := fmt.Sprintf("%s 发现 %d 条缺口（%d 条致命）：%s",
		r.Kind, len(r.Findings), fatal, strings.Join(head, "、"))
	if len(uniq) > 5 {
		out += " 等"
	}
	if r.Unconfirmed > 0 {
		out += fmt.Sprintf("；另有 %d 项本次未能确认（不计为缺口）", r.Unconfirmed)
	}
	return out
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// Reconciler 一种资源的对账器：**只做它自己那一类**。
type Reconciler interface {
	// Kind 资源类型名。
	Kind() string
	// Run 跑一轮对账并返回结果（观测 + 判定；**是否收敛由 Converge 决定**）。
	Run(ctx context.Context) (Result, error)
}

// Converger 可选：能自动补齐差异的对账器。
//
// 刻意与 Reconciler 分开 ✗：有的资源只能"报告"（例如需要人工提供密钥值 ✗），
// 有的能"自愈"。分开后，框架不会假装所有差异都能自动修 ✓。
type Converger interface {
	Converge(ctx context.Context, findings []Finding) ([]string, error)
}

var registry = struct {
	sync.Mutex
	items []Reconciler
}{}

// Register 注册一个对账器（通常在 Init 里调用）。
func Register(r Reconciler) {
	if r == nil {
		return
	}
	registry.Lock()
	defer registry.Unlock()
	registry.items = append(registry.items, r)
}

// Registered 已注册的对账器（按 Kind 排序，便于报告稳定）。
func Registered() []Reconciler {
	registry.Lock()
	defer registry.Unlock()
	out := append([]Reconciler(nil), registry.items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Kind() < out[j].Kind() })
	return out
}

// RunOnce 跑一轮**全部**已注册的对账器（单个失败不影响其它 ✓）。
func RunOnce(ctx context.Context) []Result {
	out := []Result{}
	for _, r := range Registered() {
		res, err := r.Run(ctx)
		if err != nil {
			// 观测失败 ⇒ 如实记为"未能确认"，不伪造"一致" ✗
			res = Result{Kind: r.Kind(), At: time.Now(), Unconfirmed: 1}
			res.Findings = append(res.Findings, Finding{
				Kind: r.Kind(), Ref: "-", Check: "observe_failed",
				Detail: "观测失败，无法对账：" + err.Error(), Fatal: false,
			})
		}
		if res.At.IsZero() {
			res.At = time.Now()
		}
		out = append(out, res)
	}
	return out
}
