package reconcile

import (
	"fmt"
	"net"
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
)

// SlotReadinessInput 一个发布槽的"期望态 vs 实际态"。
//
// 期望态来自平台记录（暴露方式、绑定）；**实际态必须来自现实**（真拨一次 TCP）——
// 本会话最痛的教训就是"平台记录已对、集群里 Service 还是 ClusterIP" ✗，
// 于是 `whitelist_applied` 永远不写、确认验证永远 400 ✗。
type SlotReadinessInput struct {
	Service string
	Slot    string
	// ExposureType 平台记录里的暴露方式
	ExposureType string
	// BackendRef 平台记录里网关用的地址（host:port）
	BackendRef string
	// GatewayRef 平台记录里的入口路由 id（解析 APISIX 路由用）
	GatewayRef string
	// SessionId 相关会话（可下钻 ✓）
	SessionId string
	// Reachable 实际拨测结果；nil 表示探测成功
	ReachErr error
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
	// ① 记录层：暴露方式必须对**集群外网关**可达
	switch strings.ToLower(strings.TrimSpace(in.ExposureType)) {
	case "node_port", "load_balancer":
	default:
		add(CHECK_EXPOSURE_NOT_REACHABLE, fmt.Sprintf(
			"槽「%s」的暴露方式是 %s，集群外网关够不着 ⇒ 平台会按设计留在正式槽（点灰度测试必然 502）",
			ref, in.ExposureType), "点「一键修复」或重新部署该槽（平台会按网关可达规则建成 node_port）")
	}
	// ② 记录层：必须能解析出入口路由
	if strings.TrimSpace(in.GatewayRef) == "" {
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
	unconfirmed := false
	if in.ReachErr != nil {
		if isTransientProbeErr(in.ReachErr) {
			// 超时/DNS 之类 ⇒ 基础设施问题，**不算缺口**（避免抖动刷屏淹没真问题 ✗）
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
	sort.SliceStable(findings, func(i, j int) bool { return findings[i].Check < findings[j].Check })
	return findings, unconfirmed
}

// isTransientProbeErr 探测错误是"基础设施抖动"还是"资源确实不对"。
//
// connection refused / no route ⇒ 端口没人监听 ⇒ **资源不对** ✓（要报缺口）
// timeout / DNS 解析失败 ⇒ 环境问题 ⇒ 只记"未能确认" ✓（不报缺口）
func isTransientProbeErr(err error) bool {
	if err == nil {
		return false
	}
	// **超时也是缺口，不是"未能确认"** ✗（阶段复盘的修正）：
	// 对发布槽来说，"拨号超时"最常见的含义就是"那个端口后面没人"——
	// 把它归为未能确认 ⇒ 真实故障被静默成"环境抖动" ⇒ 又回到了"平台知道却不说" ✗。
	// 只有**名字解析不了**才说明是环境/DNS 问题（与槽自身无关）✓。
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"no such host", "server misbehaving", "temporary failure in name resolution"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// ProbeBackendTCP 真拨一次（与平台既有探测同语义，见 traffic/backend_probe.go）。
//
// 刻意自己写而不是复用：那是未导出函数，且此处只需"通/不通 + 错误原因" ✓。
func ProbeBackendTCP(addr string, timeout time.Duration) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("backend_ref 为空，无法探测")
	}
	conn, err := net.DialTimeout("tcp", NormalizeProbeAddr(addr), timeout)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

// SlotReadinessFromUnit 把部署单元映射成对账输入（观测器的一半：平台记录侧）。
func SlotReadinessFromUnit(u *deployunit.DeployUnit) SlotReadinessInput {
	if u == nil {
		return SlotReadinessInput{}
	}
	in := SlotReadinessInput{
		Service:      strings.TrimSpace(u.ServiceId),
		Slot:         strings.TrimSpace(u.Name),
		ExposureType: strings.TrimSpace(string(u.Exposure.Type)),
		GatewayRef:   u.TrafficBindingGatewayRef(),
	}
	if u.TrafficBinding != nil {
		in.BackendRef = strings.TrimSpace(u.TrafficBinding.BackendRef)
	}
	return in
}

// NormalizeProbeAddr 把"容器内专用地址"规范化为主机可达地址。
//
// 真实教训（阶段复盘）：探测地址取自平台记录 `traffic_binding.backend_ref`，
// 而它写成 `host.docker.internal:30104` —— 这个名字**只在容器内可解析** ✓（网关就在容器里 ✓），
// 但**从主机上的平台进程解析失败** ✗（gaierror）⇒ 我把 6 个槽全判成"未能确认" ✗、
// 一条真缺口都不报 ✗。规范化后：这些地址实测为 Connection refused ⇒ **正确报成缺口** ✓
// （即"记录说可达、端口后面没人"✗，正是本会话最痛的那类漂移）。
func NormalizeProbeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	for _, host := range []string{"host.docker.internal", "gateway.docker.internal"} {
		if strings.HasPrefix(strings.ToLower(addr), host+":") {
			return "127.0.0.1:" + addr[len(host)+1:]
		}
	}
	return addr
}

// Converge 实施自动修复（实现 Converger ✓）：**按缺口逐项修**，修不成的**如实说清楚** ✓。
//
// 阶段 3 复盘的直接产物（实测抓到"假成功" ✗）：
//   - 原实现只在"暴露需要 heal"时才补绑定 ⇒ 暴露已对、绑定缺失的槽**永远补不上** ✗，
//     却返回"已修复" ✗ —— **修复的成功判据是缺口消失**，不是"调用没报错" ✗；
//   - `missing_backend` 表示该槽**从未真正部署** ⇒ 平台无法凭空补 ✓，必须明说"需先部署该槽" ✗，
//     绝不能和"已修复"混在一起 ✗。
func (r SlotReadinessReconciler) Converge(ctx context.Context, findings []Finding) ([]string, error) {
	want := map[string]map[string]bool{} // 槽名 → 需要修的判据集合
	for _, f := range findings {
		if !f.Fatal {
			continue
		}
		switch f.Check {
		case CHECK_EXPOSURE_NOT_REACHABLE, CHECK_MISSING_GATEWAY_REF, CHECK_MISSING_BACKEND:
		default:
			continue
		}
		ref := strings.TrimSpace(f.Ref)
		if ref == "" {
			continue
		}
		if want[ref] == nil {
			want[ref] = map[string]bool{}
		}
		want[ref][f.Check] = true
	}
	if len(want) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)

	actions := []string{}
	for _, name := range names {
		unit := &deployunit.DeployUnit{}
		if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
			Where("name = ?", name).First(unit).Error; err != nil {
			actions = append(actions, fmt.Sprintf("槽「%s」修复失败（读记录）：%v", name, err))
			continue
		}
		serving := findServingFor(ctx, unit)
		if serving == nil {
			actions = append(actions, fmt.Sprintf("槽「%s」修复失败：找不到可对齐的正式槽", name))
			continue
		}
		before := string(unit.Exposure.Type) + "/" + unit.TrafficBindingGatewayRef()
		changed := false
		unfixable := []string{}

		// ① 暴露不可外部到达 ⇒ 按"网关可达"规则对齐
		if want[name][CHECK_EXPOSURE_NOT_REACHABLE] || deployunit.SlotExposureNeedsHeal(unit, serving) {
			deployunit.ApplySlotExposureToUnit(unit, serving)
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
				continue
			}
			exposure := unit.Exposure
			if _, err := deployunit.GetService().UpdateDeployUnit(ctx, &deployunit.UpdateDeployUnitRequest{
				DeployUnitId: unit.Id, Namespace: unit.Namespace, Exposure: &exposure,
			}); err != nil {
				actions = append(actions, fmt.Sprintf(
					"槽「%s」记录已修正（%s → %s/%s），但**应用到集群失败**：%v —— 请在界面重新部署该槽",
					name, before, string(unit.Exposure.Type), unit.TrafficBindingGatewayRef(), err))
				continue
			}
			actions = append(actions, fmt.Sprintf("槽「%s」已修复并应用到集群（%s → %s/%s）",
				name, before, string(unit.Exposure.Type), unit.TrafficBindingGatewayRef()))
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
func findServingFor(ctx context.Context, unit *deployunit.DeployUnit) *deployunit.DeployUnit {
	serving := &deployunit.DeployUnit{}
	name := strings.TrimSuffix(strings.TrimSpace(unit.Name), "-gray") + "-serving"
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("name = ?", name).First(serving).Error; err == nil {
		return serving
	}
	units := []deployunit.DeployUnit{}
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("service_id = ?", unit.ServiceId).Find(&units).Error; err != nil {
		return nil
	}
	return deployunit.PickServingUnit(ptrUnits(units))
}

func ptrUnits(in []deployunit.DeployUnit) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0, len(in))
	for i := range in {
		out = append(out, &in[i])
	}
	return out
}
