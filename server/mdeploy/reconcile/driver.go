package reconcile

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/rs/zerolog"
)

// SlotReadinessReconciler 发布槽就绪度：**观测现实**（真拨一次 TCP），而不是只读平台记录 ✗。
//
// 这是统一对账框架的第一个实例。它直接对应本会话最痛的故障：
// 平台记录已改成 node_port ✓，但集群里 Service 仍是 ClusterIP ✗ ⇒
// 平台判"临时槽入口不可达"⇒ 白名单永远不生效 ⇒ 确认验证永远 400 ✗。
type SlotReadinessReconciler struct {
	// DialTimeout 单次探测超时（默认 2s；探测是逐槽的，别设太长）
	DialTimeout time.Duration
}

func (r SlotReadinessReconciler) Kind() string { return "slot" }

// ReconciledShapes 对账覆盖的发布形态（**唯一出处** ✓ —— 改范围只改这里 ✓，且有用例钉住 ✓）。
//
// # 为什么是这两个（2026-10-08 全量普查后拍板 ✓，OPEN_ITEMS A56）
//
// 灰度 ✓ 与预发 ✓ 是**会话管理的临时槽**：同一类"记录 vs 集群"漂移在两者上都会出现 ✓
// （实测预发槽有 6 条 `NodePort` ✗），且它们的期望形态都由**同一个判据**决定
// （网关在哪 ✓：集群内 ⇒ ClusterIP ✓）⇒ 判据是**同一句** ✓，不是两份 ✗。
//
// **标准槽 / blue-green 仍**不在**范围内** ✗（A8 未定：它们的暴露是否必须 `node_port` ✓）——
// 在那里判据还没拍板 ⇒ 扩进去只会造出"判了但无解"的红线 ✗
// （纪律：对账一旦误报就失去信任，比不报更糟 ✗）。等 A8 定了一起改 ✓。
//
// 范围**必须**与"能不能修"同步 ✓：这两个形态现在都有平台认可的重新部署入口
// （灰度 `deploy.roll` ✓ / 预发 `POST /deploy_unit/{id}/redeploy` ✓ —— A56 新增 ✓）
// ⇒ 报出的缺口**都有出路** ✓。
func ReconciledShapes() []string {
	return []string{string(deployunit.SHAPE_GRAY), string(deployunit.SHAPE_PRE_RELEASE)}
}

func (r SlotReadinessReconciler) Run(ctx context.Context) (Result, error) {
	units := []deployunit.DeployUnit{}
	// 覆盖灰度 + 预发（唯一出处见 `ReconciledShapes` ✓）；标准槽/blue-green 见 A8。
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("release_shape IN ?", ReconciledShapes()).Find(&units).Error; err != nil {
		return Result{}, err
	}
	timeout := r.DialTimeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	// 服务 + 阶段 → 进行中的会话（供缺口**下钻** ✓：总览发现缺口后能直接跳到会话处理）
	//
	// 按 (service_id, release_phase) 记账 ✓：预发槽必须跳到 **`pre` 阶段**的会话 ✓，
	// 拿灰度的会话去顶是错的 ✗（虽然只是跳转提示 ✓，但误导比没有更糟 ✗）。
	sessions := map[string]string{}
	{
		type srow struct {
			Id           string
			ServiceId    string
			ReleasePhase string
		}
		rows := []srow{}
		if err := datasource.DBFromCtx(ctx).Table("mdeploy_release_sessions").
			Select("id, service_id, release_phase").
			Where("release_phase IN ?", []string{"pre", "gray"}).Find(&rows).Error; err == nil {
			for _, it := range rows {
				key := it.ServiceId + "/" + it.ReleasePhase
				if _, ok := sessions[key]; !ok {
					sessions[key] = it.Id
				}
			}
		}
	}

	res := Result{Kind: r.Kind(), At: time.Now(), Checked: len(units), Findings: []Finding{}}
	for i := range units {
		in := SlotReadinessFromUnit(&units[i])
		in.SessionId = sessions[in.Service+"/"+SessionPhaseHintForUnit(&units[i])]
		// **判据只有一个：网关在哪** ✓（与建设/修复走同一个 `GatewayPlacementInCluster` ✓）。
		serving := findServingFor(ctx, &units[i])
		in.GatewayInCluster = deployunit.GatewayPlacementInCluster(
			ctx, units[i].EnvironmentId, deployunit.ServingGatewayRef(serving))
		// **从现实读 Service 形态** ✓（A40：账本收敛 ≠ 数据面收敛 ✗）——
		// 只读记录查不出"记录已 ClusterIP、集群仍 NodePort" ✗（本会话的"假绿" ✗）。
		// 读不到（无凭据/通道不可用 ✗）⇒ `ServiceObserved=false` ⇒ 判定里**不判真假** ✓，
		// 与 TCP 探测的 `ReachVerified` 同一纪律 ✓。
		if in.ExposureEnabled {
			if shape, serr := SlotServiceShapeFunc(ctx, &units[i]); serr == nil {
				in.ServiceObserved = true
				in.ServiceAbsent = shape.Absent
				in.ActualK8sServiceType = shape.Type
			}
		}
		// 空地址本身就是缺口（由 EvaluateSlotReadiness 报 missing_backend），
		// 但要探测就得有地址 —— 没有则跳过探测，**仍走判定**（第一版在这里 continue ✗，
		// 结果 7 个槽全被算成"未能确认"、一条缺口都不报 ⇒ 对账形同失效 ✗）
		if strings.TrimSpace(in.BackendRef) != "" {
			// **唯一入口** ✓（A27 ✓）：集群内地址由集群内视角判定 ✓，
			// 第二个返回值告诉上层"这个结论可不可信" ✓（不可信 ⇒ 只记未确认 ✗）。
			in.ReachErr, in.ReachVerified = traffic.ProbeBackendRef(ctx, in.EnvironmentId, in.BackendRef, timeout)
		}
		findings, unconfirmed := EvaluateSlotReadiness(in)
		res.Findings = append(res.Findings, findings...)
		if unconfirmed {
			res.Unconfirmed++
		}
	}
	return res, nil
}

// StartPeriodic 启动周期对账（**不挂事件路径** ✗ —— 本会话两次踩到"挂在走不到的路径上" ✗）。
//
// 每个对账器独立跑；有致命缺口时记 ERROR 日志 + 写事件（可被界面/告警消费 ✓）。
func StartPeriodic(ctx context.Context, interval time.Duration, log *zerolog.Logger) {
	if interval <= 0 {
		interval = 2 * time.Minute
	}
	reconcilers := Registered()
	if len(reconcilers) == 0 {
		return
	}
	if log != nil {
		kinds := make([]string, 0, len(reconcilers))
		for _, r := range reconcilers {
			kinds = append(kinds, r.Kind())
		}
		log.Info().Strs("kinds", kinds).Dur("interval", interval).Msg("reconcile loop started")
	}
	go func() {
		// 起步稍等，避开启动竞争
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
		// **启动自检**（放在循环里跑第一次 ⇒ 此时所有 ioc 对象的 Init 都已完成 ✓）：
		// 把"关键 API 未注册 ⇒ 路由静默 404"变成一条明确的 ERROR ✗→✓。
		if msg := MissingAPIsMessage(); msg != "" && log != nil {
			log.Error().Msg("startup self-check: " + msg)
		} else if log != nil {
			log.Info().Msg("startup self-check: 关键 API 均已在位 ✓")
		}
		// 自检结果**写入 Store** ⇒ 就绪度接口一处可见 ✓（不在请求路径里做自调用 ✗）
		DefaultStore().SaveSelfCheck(MissingAPIs(), SmokeCheck(3*time.Second))
		// 冒烟自检（**注册 ≠ 可用** ✗）：无凭据探测关键路由，404 即真问题 ✓
		if msg := SmokeCheckMessage(); msg != "" {
			if log != nil {
				log.Error().Msg("startup self-check: " + msg)
			}
		} else if log != nil {
			log.Info().Msg("startup self-check: 关键路由冒烟通过 ✓（401/403 表示存在且已鉴权）")
		}
		for {
			runCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			for _, res := range RunOnce(runCtx) {
				// 写入存储，供接口/界面查询（**不再只活在日志里** ✗ —— 本会话的痛点）
				DefaultStore().Save(res)
				if log == nil {
					continue
				}
				evt := log.Info()
				if !res.Ready() {
					evt = log.Error()
				}
				evt.Int("checked", res.Checked).Int("gaps", len(res.Findings)).
					Int("unconfirmed", res.Unconfirmed).Str("kind", res.Kind).
					Str("summary", res.Summary()).Msg("reconcile")
				for _, f := range res.Findings {
					if !f.Fatal {
						continue
					}
					event.Record(runCtx, event.NewEventSpec().
						SetType("reconcile."+f.Kind+"."+f.Check).
						SetResourceKind(f.Kind).
						SetResourceName(f.Ref).
						SetMessage(f.Detail))
				}
			}
			cancel()
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}
	}()
}

// IntervalFromEnv 对账周期（环境变量 RECONCILE_INTERVAL，默认 2 分钟）。
//
// 做成配置项是对既有遗留的收口：组件对账周期此前**硬编码 2 分钟** ✗（OPEN_ITEMS B3）。
func IntervalFromEnv() time.Duration {
	if v := strings.TrimSpace(os.Getenv("RECONCILE_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 10*time.Second {
			return d
		}
	}
	return 2 * time.Minute
}

// RegisterSlotReadiness 注册发布槽就绪度对账器（幂等）。
func RegisterSlotReadiness() {
	if len(Registered()) > 0 {
		return
	}
	Register(SlotReadinessReconciler{})
}

// _ 避免 fmt 未使用（Summary 里用了，这里保留以便扩展）
var _ = fmt.Sprintf

// ConvergeOutcome 一次收敛的结果 —— **含强制复核** ✓。
//
// 阶段 3 复盘产物：修复类动作的唯一成功判据是**缺口消失** ✗→✓，
// 不是"调用没报错" ✗。因此框架在收敛后**再跑一次 Run** 并对比缺口数 ✓，
// 实现者无法"自称修好了" ✗。
type ConvergeOutcome struct {
	Actions []string `json:"actions,omitempty"`
	// Failed 未能执行（对账失败/收敛报错）
	Failed string `json:"failed,omitempty"`
	// FatalBefore / FatalAfter 致命缺口数（收敛前/复核后）
	FatalBefore int `json:"fatal_before"`
	FatalAfter  int `json:"fatal_after"`
	// Verified 复核后致命缺口是否减少（false ⇒ **修复未生效**，必须当失败看待 ✗）
	Verified bool `json:"verified"`
	// Note 复核结论（给人看）
	Note string `json:"note,omitempty"`
}

// ConvergeAll 对**所有实现了 Converger 的对账器**跑一次收敛，并**强制复核** ✓。
func ConvergeAll(ctx context.Context) map[string]ConvergeOutcome {
	out := map[string]ConvergeOutcome{}
	for _, r := range Registered() {
		c, ok := r.(Converger)
		if !ok {
			continue
		}
		before, err := r.Run(ctx)
		if err != nil {
			out[r.Kind()] = ConvergeOutcome{Failed: "对账失败，未执行修复：" + err.Error()}
			continue
		}
		actions, cerr := c.Converge(ctx, before.Findings)
		oc := ConvergeOutcome{Actions: actions, FatalBefore: fatalCount(before)}
		if cerr != nil {
			oc.Failed = cerr.Error()
			out[r.Kind()] = oc
			continue
		}
		// **强制复核**：收敛后再观测一次 ✓ —— 只说"我调用了修复"不算完成 ✗
		after, aerr := r.Run(ctx)
		if aerr != nil {
			oc.Note = "收敛后复核失败（无法确认是否生效）：" + aerr.Error()
			out[r.Kind()] = oc
			continue
		}
		oc.FatalAfter = fatalCount(after)
		oc.Verified = oc.FatalAfter < oc.FatalBefore
		switch {
		case oc.FatalBefore == 0:
			oc.Note = "无致命缺口，无需修复"
		case oc.Verified:
			oc.Note = fmt.Sprintf("已复核：致命缺口 %d → %d ✓", oc.FatalBefore, oc.FatalAfter)
		default:
			oc.Note = fmt.Sprintf("**修复未生效**：致命缺口仍为 %d（收敛前 %d）—— 见 actions 里的「未修复」说明",
				oc.FatalAfter, oc.FatalBefore)
		}
		out[r.Kind()] = oc
	}
	return out
}

func fatalCount(res Result) int {
	n := 0
	for _, f := range res.Findings {
		if f.Fatal {
			n++
		}
	}
	return n
}
