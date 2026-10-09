package reconcile

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"context"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// 判据名（机器可读；界面/告警按它分类）
const (
	CHECK_EXPOSURE_NOT_REACHABLE = "exposure_not_reachable"
	CHECK_BACKEND_UNREACHABLE    = "backend_unreachable"
	CHECK_MISSING_GATEWAY_REF    = "missing_gateway_ref"
	CHECK_OBSERVE_FAILED         = "observe_failed"
	// CHECK_MISSING_BACKEND 槽没有可路由的地址（网关无处可发）——
	// **这是缺口，不是"未能确认"** ✗（真实教训：我第一版把空 backend_ref 记成未能确认，
	// 结果 7 个槽全被算成"未能确认"、一条缺口都不报 ✗，等于对账失效）。
	CHECK_MISSING_BACKEND = "missing_backend"
	// CHECK_EXPOSURE_DRIFT 集群里 Service 的 `spec.type` 与记录推出的**期望形态**不一致
	// （**本会话"假绿"的根因** ✗：只读记录 ⇒ "记录已是 ClusterIP、集群还是 NodePort"
	// 也被报成"对账一致" ✗ ⇒ 用户以为修好了、界面却仍然 502 ✗）。
	CHECK_EXPOSURE_DRIFT = "exposure_drift"
	// CHECK_EXPOSURE_ABSENT 记录说这个槽存在，集群里却**没有对应的 Service** ✗
	// ⇒ 该槽从未真正部署到集群（与"存在但形态不对"是两回事 ⇒ 修法不同，判据也不合并 ✗）。
	CHECK_EXPOSURE_ABSENT = "exposure_absent"
)

// SlotReadinessInput 一个发布槽的"期望态 vs 实际态"。
//
// 期望态来自平台记录（暴露方式、绑定）；**实际态必须来自现实**（真拨一次）——
// 本会话最痛的教训就是"平台记录已对、集群里 Service 还是 ClusterIP" ✗，
// 于是 `whitelist_applied` 永远不写、确认验证永远 400 ✗。
type SlotReadinessInput struct {
	Service string
	Slot    string
	// EnvironmentId 该槽所在环境（集群内探测要按它解析集群身份 ✓）
	EnvironmentId string
	// GatewayInCluster **唯一判据 = 网关在哪** ✓（由 `deployunit.GatewayPlacementInCluster` 给出 ✓）。
	// 判"暴露是否可达"必须用它，**不能**判"是不是 node_port" ✗（见 A13 ✓）。
	GatewayInCluster bool
	// ExposureType 平台记录里的暴露方式
	ExposureType string
	// BackendRef 平台记录里网关用的地址（host:port）
	BackendRef string
	// GatewayRef 平台记录里的入口路由 id（解析 APISIX 路由用）
	GatewayRef string
	// SessionId 相关会话（可下钻 ✓）
	SessionId string
	// ReachErr 实际拨测结果；nil 表示探测成功
	ReachErr error
	// ReachVerified 这次探测的结论**是否可信** ✓（来自 `traffic.ProbeBackendRef` 的第二个返回值 ✓）：
	//   - 外部地址 ⇒ 平台本机可判 ✓
	//   - 集群内地址 ⇒ 由集群内视角判定 ✓；无在线 agent / 通道不可用 ⇒ **不可信** ✗
	// 不可信时上层必须"保持现状"（既不判不可达 ✗ 也不报缺口 ✗）。
	ReachVerified bool
	// ExposureEnabled 该槽是否渲染 Service（`Exposure.Enabled` ✓）。
	// 关闭时集群里**本来就没有** Service ⇒ 不得据此报"缺失" ✗。
	ExposureEnabled bool
	// PreRelease 是否预发槽 ✓（`deployunit.IsPreReleaseUnit` ✓，**唯一判据** ✓）。
	//
	// 为什么对账要区分它 ✗→✓（2026-10-08 扩范围时实测到的**假阳性** ✗）：
	// 预发槽**按设计就没有** `gateway_ref` ✓ —— 它走**自己的**预发路由 + `pre.` Host 隔离 ✓，
	// 不接正式槽的入口路由 ✓（`BuildPreReleaseSpec` / `ApplyPreReleaseExposureToUnit`
	// 都**显式把 `GatewayRef` 清空** ✓）。若照灰度那套判"缺 gateway_ref"✗ ⇒
	// 6 个预发槽全被误报**致命**缺口 ✗（正是纪律里说的"对账一旦误报就失去信任，比不报更糟"✗）。
	PreRelease bool
	// SupposedPresent 该单元**本应存在**工作负载/Service ✓。
	//
	// 复用**既有唯一判据** `deployunit.ListHealthFromStored(u) != WORKLOAD_HEALTH_ABSENT`
	// ✓（`list_health.go` ✓ —— 它已经把 `pending / released / stopped / suspended` 归为
	// "按设计不存在" ✓）。**不新写一份 phase 判据** ✗（两份判据必然漂移 ✗）。
	//
	// 为什么必须有这道闸（2026-10-08 全量普查 ✓）：`phase=stopped` / `desired_replicas=0` 的
	// 槽（实测 6 个：`demo-worker-prod` / `slot-b` ×4 / `order-prod-green` ✓）**本来就没有** Service
	// ✗ ⇒ 若据"记录在、集群无"报缺口 ⇐ **假阳性** ✗（对账一旦误报就失去信任，比不报更糟 ✗）。
	SupposedPresent bool
	// ExpectedK8sServiceType 由平台记录推出的**期望** Service `spec.type`
	// （ClusterIP / NodePort / LoadBalancer ✓），与部署渲染**共用同一个纯函数** ✓
	// （`deployunit.K8sServiceTypeForExposure` ✓）——**不要在这里另写一份映射** ✗
	// （两份映射一旦漂移 ⇒ 对账判据与真正渲染出来的对象对不上 ✗）。
	ExpectedK8sServiceType string
	// ServiceObserved 是否**真的读到了**集群里 Service 的形态 ✓。
	// 读不到（无凭据 / 通道不可用 / 单元未落集群 ✗）⇒ **不判真假** ✗，
	// 与 `ReachVerified` 同一纪律 ✓：平台无权下结论就保持现状 ✓。
	ServiceObserved bool
	// ServiceAbsent 集群里没有该 Service ⇒ 该槽尚未真正部署 ✗。
	ServiceAbsent bool
	// ActualK8sServiceType 集群里 Service 的**实际** `spec.type`（**从现实读** ✓）。
	ActualK8sServiceType string
}

// EvaluateSlotReadiness 判定一个槽的就绪度（纯函数，便于单测与回放）。
func EvaluateSlotReadiness(in SlotReadinessInput) ([]Finding, bool /*unconfirmed*/) {
	findings := []Finding{}
	ref := strings.TrimSpace(in.Slot)
	add := func(check, detail, next string) {
		findings = append(findings, Finding{
			Kind: "slot", Ref: ref, Check: check, Detail: detail, Fatal: true,
			NextAction: next, SessionId: in.SessionId,
		})
	}
	// ① 记录层：暴露方式必须能被**网关所在位置**到达 ✓（判据唯一 = 网关在哪 ✓，见 A13 ✓）
	if !deployunit.ExposureReachableFromGateway(deployunit.EXPOSURE_TYPE(in.ExposureType), in.GatewayInCluster) {
		if in.GatewayInCluster {
			add(CHECK_EXPOSURE_NOT_REACHABLE, fmt.Sprintf(
				"槽「%s」的暴露方式是 %s，而网关在**集群内** ⇒ 网关按设计只走集群网络、够不着集群外的暴露方式。\n"+
					"期望形态是 **ClusterIP**（网关同集群 ⇒ `<svc>.<ns>.svc:<port>` ✓，不再需要 NodePort ✗）",
				ref, in.ExposureType), "点「一键修复」或重新部署该槽（平台会按网关位置建成 ClusterIP）")
		} else {
			add(CHECK_EXPOSURE_NOT_REACHABLE, fmt.Sprintf(
				"槽「%s」的暴露方式是 %s，集群外网关够不着 ⇒ 平台会按设计留在正式槽（点「灰度白名单测试」必然 502）",
				ref, in.ExposureType), "点「一键修复」或重新部署该槽（平台会按网关可达规则建成 node_port）")
		}
	}
	// ② 记录层：必须能解析出入口路由
	//
	// ⚠️ **预发槽不适用** ✗→✓（扩范围时实测的假阳性 ✗）：预发按设计走**自己的**路由 +
	// `pre.` Host 隔离 ✓，`gateway_ref` **本就该是空的** ✓（`BuildPreReleaseSpec` 显式清空 ✓）
	// ⇒ 拿灰度那套判它"缺 gateway_ref"= **误报致命缺口** ✗。
	if !in.PreRelease && strings.TrimSpace(in.GatewayRef) == "" {
		add(CHECK_MISSING_GATEWAY_REF, fmt.Sprintf(
			"槽「%s」的流量绑定缺 gateway_ref ⇒ 平台解析不出 APISIX 路由（报 route id is empty）"+
				"⇒ 永远选不中这个槽 ⇒ 白名单永远不生效", ref), "点「一键修复」（会把正式槽的入口路由补到该槽）")
	}
	// ③ 记录层：必须有一个可路由的地址
	if strings.TrimSpace(in.BackendRef) == "" {
		add(CHECK_MISSING_BACKEND, fmt.Sprintf(
			"槽「%s」没有 backend_ref（网关无处可发）⇒ 平台无法把它挂上上游",
			ref), "在界面重新部署该槽（平台无法凭空补地址）")
	}
	// ④ **现实层**：真拨一次
	//
	// "结论是否可信"由**地址形态**给出 ✓（外部 ⇒ 平台本机可判 ✓；集群内 ⇒ 集群内视角 ✓，
	// 无在线 agent ⇒ 不可信 ✗）。**不再靠错误文案猜** ✗（A27 收口 ✓）。
	unconfirmed := false
	if in.ReachErr != nil {
		if !in.ReachVerified {
			// 平台**无权下结论** ✗ ⇒ 不算缺口（既不误杀可用槽 ✗ 也不假装验过 ✗）
			unconfirmed = true
		} else {
			// **降级为疑似（非致命）** —— 阶段复盘的自我纠错 ✗✓：
			// traffic_binding.backend_ref **不是权威来源** ✗（实测 order：记录仍指 30104 ✗，
			// k8s 实际 NodePort 已是 30938 ✓，而该槽**是能用的** ✓）。
			// 当致命缺口 ⇒ 假阳性 ✗（对账一旦误报就失去信任，比不报更糟 ✗）。
			// 记录层的错误（暴露不可达 / 缺 gateway_ref）判致命 ✓；现实层探测失败只报疑似 ✓。
			findings = append(findings, Finding{
				Kind: "slot", Ref: ref, Check: CHECK_BACKEND_UNREACHABLE, Fatal: false,
				Detail: fmt.Sprintf(
					"槽「%s」按平台记录的地址 %s（%s）探测不通：%v。"+
						"注意：该地址**可能已过期**（记录不等于权威来源 ✗），请以网关实际路由/集群实际端口为准；"+
						"若确实没暴露，改法是重新部署该槽",
					ref, in.BackendRef, in.ExposureType, in.ReachErr),
			})
		}
	}
	// ⑤ **现实层**：集群里 Service 的**实际**形态必须与记录推出的期望形态一致 ✓
	//
	// 这是本会话"假绿"的根因 ✗（A40：把**账本收敛**当成**数据面收敛** ✗）：
	// `Converge` 只改记录 ✗，而 Service 的 `spec.type` 只在**渲染清单时**生效可 ✗
	// ⇒ "记录已 ClusterIP、集群仍 NodePort" 被报成"对账一致" ✗ ⇒ 用户以为修好了、界面仍 502 ✗。
	// **只读记录永远查不出这种漂移** ✗ —— 必须从集群读 ✓。
	//
	// ⚠️ 只在"该槽本应存在"时才判 ✓（`SupposedPresent` ✓）：`phase=stopped` 的槽
	// **按设计就没有** Service ✗ ⇒ 报缺口 = 假阳性 ✗（实测 6 个 ✓）。
	if in.SupposedPresent && in.ServiceObserved && in.ExposureEnabled {
		switch {
		case in.ServiceAbsent:
			add(CHECK_EXPOSURE_ABSENT, fmt.Sprintf(
				"槽「%s」在平台记录里存在（暴露方式 %s ⇒ 期望集群里是 %s），"+
					"但集群里**没有对应的 Service** ⇒ 该槽尚未真正部署到集群",
				ref, in.ExposureType, in.ExpectedK8sServiceType), "在界面重新部署该槽")
		case in.ExpectedK8sServiceType != "" &&
			!strings.EqualFold(strings.TrimSpace(in.ActualK8sServiceType), in.ExpectedK8sServiceType):
			add(CHECK_EXPOSURE_DRIFT, fmt.Sprintf(
				"槽「%s」平台记录已是 %s（期望集群 Service 形态 %s），但集群里 Service 的实际 type 仍是 %s "+
					"⇒ **记录与集群不一致**（只改记录不会重建 Service ✗）",
				ref, in.ExposureType, in.ExpectedK8sServiceType, in.ActualK8sServiceType),
				"在界面重新部署该槽（只有部署路径会重建 Service）")
		}
	}
	sort.SliceStable(findings, func(i, j int) bool { return findings[i].Check < findings[j].Check })
	return findings, unconfirmed
}

// isTransientProbeErr 已删除 ✗（A27 收口 ✓）：
// "结论是否可信"由**地址形态**统一给出 ✓（`traffic.ProbeBackendRef` 的第二个返回值 ✓），
// 不再靠错误文案猜 ✗ —— 见 `SlotReadinessInput.ReachVerified` ✓。

// SlotReadinessFromUnit 把部署单元映射成对账输入（观测器的一半：平台记录侧）。
//
// ⚠️ `GatewayInCluster` 需要 `ctx` 才能判定（网关设施的地址形态 ✓）⇒ 由调用方
// （`SlotReadinessReconciler.Run` ✓）用 `deployunit.GatewayPlacementInCluster` 填 ✓，
// 本函数只做**不依赖现实**的映射 ✓（保持纯函数 ✓）。
func SlotReadinessFromUnit(u *deployunit.DeployUnit) SlotReadinessInput {
	if u == nil {
		return SlotReadinessInput{}
	}
	in := SlotReadinessInput{
		Service:         strings.TrimSpace(u.ServiceId),
		Slot:            strings.TrimSpace(u.Name),
		EnvironmentId:   strings.TrimSpace(u.EnvironmentId),
		ExposureType:    strings.TrimSpace(string(u.Exposure.Type)),
		ExposureEnabled: u.Exposure.Enabled,
		GatewayRef:      u.TrafficBindingGatewayRef(),
	}
	// 期望形态与部署渲染**同源** ✓（同一个纯函数 ✓）：调用方（`Run` ✓）再从集群读**实际**形态 ✓，
	// 两者一比就是"记录 vs 现实"的漂移 ✓ —— **不要**在这里再推一遍 Service 类型映射 ✗。
	if in.ExposureEnabled {
		in.ExpectedK8sServiceType = deployunit.K8sServiceTypeForExposure(u.Exposure.Type)
	}
	// "本应存在"复用既有健康判定 ✓（`ListHealthFromStored` ✓ 已把 pending/released/stopped/suspended
	// 归为按设计不存在 ✓）—— 别在这里另写一份 phase 列表 ✗。
	in.SupposedPresent = deployunit.ListHealthFromStored(u) != deployunit.WORKLOAD_HEALTH_ABSENT
	// 预发判据复用 `deployunit.IsPreReleaseUnit` ✓（**唯一出处** ✓）—— 别在这里自己判
	// `release_shape == "pre_release"` ✗（两份判据必然漂移 ✗）。
	in.PreRelease = deployunit.IsPreReleaseUnit(u)
	if u.TrafficBinding != nil {
		in.BackendRef = strings.TrimSpace(u.TrafficBinding.BackendRef)
	}
	return in
}

// SessionPhaseHintForUnit 该单元对应的**会话阶段**（供对账下钻 ✓）。
//
// 预发槽 ⇒ `pre` ✓；其余（灰度 ✓ / 标准槽 ✓）⇒ `gray` ✓。
// 为什么要有它：下钻提示必须指向**同形态**的会话 ✓ —— 拿灰度的会话去顶预发槽是误导 ✗。
func SessionPhaseHintForUnit(u *deployunit.DeployUnit) string {
	if deployunit.IsPreReleaseUnit(u) {
		return "pre"
	}
	return "gray"
}

// Converge 实施自动修复（实现 Converger ✓）：**按缺口逐项修**，修不成的**如实说清楚** ✓。
//
// 阶段 3 复盘的直接产物（实测抓到"假成功" ✗）：
//   - 原实现只在"暴露需要 heal"时才补绑定 ⇒ 暴露已对、绑定缺失的槽**永远补不上** ✗，
//     却返回"已修复" ✗ —— **修复的成功判据是缺口消失**，不是"调用没报错" ✗；
//   - `missing_backend` 表示该槽**从未真正部署** ⇒ 平台无法凭空补 ✓，必须明说"需先部署该槽" ✗，
//     绝不能和"已修复"混在一起 ✗。
//
// **A40 收口（2026-10-08 ✓）**：`UpdateDeployUnit` **只落记录** ✗，不重建集群 Service ✗ ——
// 原先返回"已修复并应用到集群" ✗ 是**假话** ✗（用户按它判断"修好了"，集群里还是 NodePort ✗）。
// 现在如实说"**记录已对齐，需重新部署该槽才落到集群**" ✓，并把现实层漂移
// （`exposure_drift` / `exposure_absent` ✓）明列为**未修复** ✓。
func (r SlotReadinessReconciler) Converge(ctx context.Context, findings []Finding) ([]string, error) {
	want := map[string]map[string]bool{}     // 槽名 → 需要修的**记录层**判据
	redeploy := map[string]map[string]bool{} // 槽名 → 只能**重新部署**才能消解的现实层判据
	for _, f := range findings {
		if !f.Fatal {
			continue
		}
		ref := strings.TrimSpace(f.Ref)
		if ref == "" {
			continue
		}
		switch f.Check {
		case CHECK_EXPOSURE_NOT_REACHABLE, CHECK_MISSING_GATEWAY_REF, CHECK_MISSING_BACKEND:
			if want[ref] == nil {
				want[ref] = map[string]bool{}
			}
			want[ref][f.Check] = true
		case CHECK_EXPOSURE_DRIFT, CHECK_EXPOSURE_ABSENT:
			// 记录层已对齐、**现实层**没跟上 ⇒ 平台**修不了** ✗（只有部署路径会重建 Service ✗）
			if redeploy[ref] == nil {
				redeploy[ref] = map[string]bool{}
			}
			redeploy[ref][f.Check] = true
		default:
			continue
		}
	}
	if len(want) == 0 && len(redeploy) == 0 {
		return nil, nil
	}
	union := map[string]bool{}
	for n := range want {
		union[n] = true
	}
	for n := range redeploy {
		union[n] = true
	}
	names := make([]string, 0, len(union))
	for n := range union {
		names = append(names, n)
	}
	sort.Strings(names)

	actions := []string{}
	for _, name := range names {
		unfixable := []string{}
		// 现实层漂移：**先如实登记"修不了、要重新部署"** ✗（不得被后面的"已对齐"掩盖 ✗）
		expected := ""
		if redeploy[name] != nil {
			unit := &deployunit.DeployUnit{}
			if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
				Where("name = ?", name).First(unit).Error; err == nil {
				expected = deployunit.K8sServiceTypeForExposure(unit.Exposure.Type)
			}
			if redeploy[name][CHECK_EXPOSURE_ABSENT] {
				unfixable = append(unfixable, "集群里没有该槽的 Service（尚未真正部署）⇒ 请在界面重新部署该槽")
			}
			if redeploy[name][CHECK_EXPOSURE_DRIFT] {
				unfixable = append(unfixable, fmt.Sprintf(
					"记录已对齐（期望集群 %s）但集群 Service 形态不一致 ⇒ 只改记录**不会**重建 Service ✗，"+
						"请在界面重新部署该槽", expected))
			}
		}
		// 记录层没有可修项 ⇒ 直接输出上面登记的"未修复"
		if want[name] == nil {
			for _, u := range unfixable {
				actions = append(actions, fmt.Sprintf("槽「%s」**未修复**：%s", name, u))
			}
			continue
		}

		unit := &deployunit.DeployUnit{}
		if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
			Where("name = ?", name).First(unit).Error; err != nil {
			actions = append(actions, fmt.Sprintf("槽「%s」修复失败（读记录）：%v", name, err))
			continue
		}
		// ⚠️ **预发槽的记录层修复不在这里** ✗（A56 扩范围时同步钉住 ✔）：
		//
		// 预发走的是**自己的** apply 路径 `ApplyPreReleaseExposureToUnit` ✓
		// （`isStandardSlotUnit` 也据此把预发排除在 `ApplySlotExposureToUnit` 之外 ✓ —— 一职责一入口 ✓）。
		// 若在下面用 `ApplySlotExposureToUnit` 顶替，它会**把 Host 覆盖成正式 Host** ✗
		// ⇒ **丢掉 `pre.` 隔离** ✗（预发直接撞正式入口 ✗，后果比漂移本身严重得多 ✗）。
		//
		// 而那条 apply 还会**清 `gateway_ref`** ✓，本收敛器的写路径只带 `Exposure` ✗
		// ⇒ 半应用会把记录改成"四不像" ✗ ⇒ 本轮**特意不半写它** ✓，只如实给出**可执行的出路** ✓。
		if deployunit.IsPreReleaseUnit(unit) {
			for _, u := range unfixable {
				actions = append(actions, fmt.Sprintf("槽「%s」**未修复**：%s", name, u))
			}
			actions = append(actions, fmt.Sprintf(
				"槽「%s」是**预发槽**：其暴露有自己的 Host 隔离规则（`ApplyPreReleaseExposureToUnit`），"+
					"记录层不在本收敛器里自动改写 ⇒ 请用**重新部署**把期望态重新落到集群："+
					"`POST /deploy_unit/%s/redeploy`", name, unit.Id))
			continue
		}
		serving := findServingFor(ctx, unit)
		if serving == nil {
			actions = append(actions, fmt.Sprintf("槽「%s」修复失败：找不到可对齐的正式槽", name))
			continue
		}
		before := string(unit.Exposure.Type) + "/" + unit.TrafficBindingGatewayRef()
		changed := false

		// ① 暴露方式按**网关位置**对齐 ✓（集群内 ⇒ ClusterIP；集群外 ⇒ NodePort ✓）
		gwInCluster := deployunit.GatewayPlacementInCluster(ctx, unit.EnvironmentId, deployunit.ServingGatewayRef(serving))
		if want[name][CHECK_EXPOSURE_NOT_REACHABLE] || deployunit.SlotExposureNeedsHeal(unit, serving, gwInCluster) {
			deployunit.ApplySlotExposureToUnit(unit, serving, gwInCluster)
			changed = true
		}
		// ② 缺 gateway_ref ⇒ **无条件补**（这是原实现漏掉的分支 ✗）
		if want[name][CHECK_MISSING_GATEWAY_REF] && strings.TrimSpace(unit.TrafficBindingGatewayRef()) == "" {
			if ref := serving.TrafficBindingGatewayRef(); ref != "" {
				if unit.TrafficBinding == nil {
					unit.TrafficBinding = &deployunit.TrafficBinding{}
				}
				unit.TrafficBinding.GatewayRef = ref
				changed = true
			} else {
				unfixable = append(unfixable, "缺 gateway_ref 且正式槽也没有该绑定（需先修正式槽的路由绑定）")
			}
		}
		// ③ 缺 backend_ref ⇒ 平台**无法凭空补**（该槽从未真正部署）⇒ 必须明说 ✗
		if want[name][CHECK_MISSING_BACKEND] {
			unfixable = append(unfixable, "缺 backend_ref：该槽尚未真正部署，请在界面重新部署该槽")
		}

		if changed {
			now := time.Now()
			unit.UpdateAt = &now
			if err := datasource.DBFromCtx(ctx).Where("id = ?", unit.Id).Save(unit).Error; err != nil {
				actions = append(actions, fmt.Sprintf("槽「%s」修复失败（写记录）：%v", name, err))
			} else {
				exposure := unit.Exposure
				if _, err := deployunit.GetService().UpdateDeployUnit(ctx, &deployunit.UpdateDeployUnitRequest{
					DeployUnitId: unit.Id, Namespace: unit.Namespace, Exposure: &exposure,
				}); err != nil {
					actions = append(actions, fmt.Sprintf(
						"槽「%s」记录已修正（%s → %s/%s），但**写记录失败**：%v —— 请在界面重新部署该槽",
						name, before, string(unit.Exposure.Type), unit.TrafficBindingGatewayRef(), err))
				} else {
					// **如实说明** ✓：`UpdateDeployUnit` 只落记录 ✗，集群 Service 要重新部署才更新 ✗
					actions = append(actions, fmt.Sprintf(
						"槽「%s」记录已对齐（%s → %s/%s），但**集群 Service 不会被这一步更新** ⇒ "+
							"请重新部署该槽才会落到集群",
						name, before, string(unit.Exposure.Type), unit.TrafficBindingGatewayRef()))
				}
			}
		}
		// **修不成的必须单独说清楚** ✗ —— 不得混进"已修复" ✗（阶段 3 假成功的根因）
		for _, u := range unfixable {
			actions = append(actions, fmt.Sprintf("槽「%s」**未修复**：%s", name, u))
		}
		if !changed && len(unfixable) == 0 {
			actions = append(actions, fmt.Sprintf("槽「%s」无需改动", name))
		}
	}
	return actions, nil
}

// findServingFor 找该槽可对齐的正式槽（先按 <name>-serving，再按服务内 serving 单元）。
//
// ⚠️ 两条路径都**必须限定同环境** ✗→✓ —— 判据见 `pickServingInEnvironment` ✓。
func findServingFor(ctx context.Context, unit *deployunit.DeployUnit) *deployunit.DeployUnit {
	if unit == nil {
		return nil
	}
	serving := &deployunit.DeployUnit{}
	name := strings.TrimSuffix(strings.TrimSpace(unit.Name), "-gray") + "-serving"
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("name = ?", name).First(serving).Error; err == nil {
		if strings.TrimSpace(serving.EnvironmentId) == strings.TrimSpace(unit.EnvironmentId) {
			return serving
		}
	}
	units := []deployunit.DeployUnit{}
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("service_id = ?", unit.ServiceId).Find(&units).Error; err != nil {
		return nil
	}
	return pickServingInEnvironment(unit, ptrUnits(units))
}

// pickServingInEnvironment 在**同环境**的单元里挑可对齐的正式槽（纯函数 ✓，便于单测 ✓）。
//
// 为什么必须同环境（真实踩到 2026-10-08 ✓）：候选里混着 dev/test/prod —— 同一服务名
// 各环境各一套单元 ✓。拿**别的环境**的槽去对齐 ⇒ 取到的是那个环境的
// `gateway_facility_ref` ⇒ `PickGateway` 直接报"设施不属于环境" ⇒ 回落地址形态也失败 ⇒
// `GatewayPlacementInCluster` 判**网关在集群外** ✗ ⇒ 该槽的真实缺口
// （如 node_port 未收敛成 ClusterIP ✓）被**静默漏报** ✗
// （`demo-payment-prod-gray` 就是这样从对账结果里消失的 ✓）。
func pickServingInEnvironment(target *deployunit.DeployUnit, units []*deployunit.DeployUnit) *deployunit.DeployUnit {
	if target == nil {
		return nil
	}
	env := strings.TrimSpace(target.EnvironmentId)
	same := make([]*deployunit.DeployUnit, 0, len(units))
	for _, u := range units {
		if u == nil || strings.TrimSpace(u.EnvironmentId) != env {
			continue
		}
		same = append(same, u)
	}
	return deployunit.PickServingUnit(same)
}

func ptrUnits(in []deployunit.DeployUnit) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0, len(in))
	for i := range in {
		out = append(out, &in[i])
	}
	return out
}
