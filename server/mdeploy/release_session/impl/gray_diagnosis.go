package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// InspectGrayLink 诊断会话的灰度链路（只读）。
func (i *ReleaseSessionServiceImpl) InspectGrayLink(ctx context.Context, sessionID, namespace string) (*releasesession.GrayLinkDiagnosis, error) {
	sess, err := i.getByID(ctx, sessionID, namespace)
	if err != nil {
		return nil, err
	}
	out := &releasesession.GrayLinkDiagnosis{
		SessionId:       sess.Id,
		AdmitStatus:     sess.Progress.AdmitStatus,
		ReleaseTag:      sess.Progress.ReleaseTag,
		PlatformApplied: sess.Progress.WhitelistApplied,
		Blockers:        []string{},
		Hints:           []string{},
	}
	// ① 判据与「确认验证」保持一致
	dpEffective := strings.EqualFold(strings.TrimSpace(sess.Progress.AdmitStatus), string(gateway.AdmitStatusEffective))
	out.DataplaneEffective = dpEffective
	out.Ready = sess.Progress.WhitelistApplied || dpEffective

	// ② 平台侧同步的最近错误（vault 路径不存在 / 资源不属于 mdeploy …）
	if gw, _, gerr := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId); gerr == nil && gw != "" {
		if view, verr := gateway.GetService().DescribeAdmit(ctx, gw, sess.Namespace); verr == nil && view != nil {
			if msg := strings.TrimSpace(view.LastError); msg != "" {
				out.SyncMessage = msg
				out.SyncFailed = true
			}
		}
	}

	// ③ 槽级检查（部署单元）：暴露是否对**网关所在位置**可达 + 绑定能不能解析出路由
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = sess.Namespace
	q.ServiceId = sess.ServiceId
	q.EnvironmentId = sess.EnvironmentId
	q.PageSize = 50
	if set, qerr := deployunit.GetService().QueryDeployUnit(ctx, q); qerr == nil && set != nil {
		// 判据只有一个：**网关在哪**（复用 `GatewayPlacementInCluster` / `ExposureReachableFromGateway` ✓）。
		// 曾经这里写死"集群外网关"✗ ⇒ 网关在集群内时把本来正确的 ClusterIP 槽报成不可达 ✗
		//（平台自己刚建好的 .svc 形态被自己否定 ⇒ 用户按提示改回 NodePort ⇒ 端口漂移 502 ✗）。
		gwInCluster := deployunit.GatewayPlacementInCluster(ctx, sess.EnvironmentId,
			deployunit.ServingGatewayRef(deployunit.PickServingUnit(set.Items)))
		for _, u := range set.Items {
			if u == nil || !deployunit.IsGrayUnit(u) {
				continue
			}
			exp := strings.ToLower(strings.TrimSpace(string(u.Exposure.Type)))
			if !deployunit.ExposureReachableFromGateway(u.Exposure.Type, gwInCluster) {
				where := "集群外"
				fix := "把该槽暴露方式改为 NodePort/LoadBalancer（或重新初始化发布槽）"
				if gwInCluster {
					where = "集群内"
					fix = "把该槽暴露方式改回 ClusterIP（网关与槽同集群 ⇒ 环境内 DNS 就是正常形态）"
				}
				out.Blockers = append(out.Blockers, "灰度槽「"+u.Name+"」的暴露方式是 "+exp+
					"，"+where+"网关够不着 ⇒ 平台按设计留在正式槽（点「灰度白名单测试」必然 502）")
				out.Hints = append(out.Hints, fix)
			}
			ref := strings.TrimSpace(u.TrafficBindingGatewayRef())
			if ref == "" {
				out.Blockers = append(out.Blockers, "灰度槽「"+u.Name+"」的流量绑定缺 gateway_ref ⇒ 平台解析不出 APISIX 路由")
				out.Hints = append(out.Hints, "把该槽的 gateway_ref 指向 serving 的入口路由（与 serving 单元对齐）")
			}
		}
	}

	// ④ 平台侧未确认时，把原因说清楚 —— **先判"灰度阶段还在不在"** ✓。
	//
	// 真实踩到（2026-10-08 ✓）：会话已推进到**正式**（离开灰度时白名单被按设计清理，
	// `admit_status=deleted` ✓），`gray_link` 却仍报「白名单规则尚未在数据面生效（插件还没确认）」
	// ✗ ⇒ 用户据此以为"插件坏了 / 灰度没配好"，反复排查一个**本来就该关闭**的链路 ✗。
	if !out.PlatformApplied {
		if phaseMsg := grayLinkPhaseMessage(sess.ReleasePhase, sess.Progress.RequiredPhases, sess.Progress.FinishedPhases); phaseMsg != "" {
			out.Blockers = append(out.Blockers, phaseMsg)
			out.Hints = append(out.Hints, "如需再测灰度，请回发版单重开灰度阶段或新建灰度会话")
		} else if out.SyncMessage != "" {
			out.Blockers = append(out.Blockers, "平台侧同步失败："+out.SyncMessage)
			out.Hints = append(out.Hints, "这是「确认验证」被拦的直接原因；修掉同步错误后点「重试同步」")
		} else if !dpEffective {
			out.Blockers = append(out.Blockers, "白名单规则尚未在数据面生效（插件还没确认）")
			out.Hints = append(out.Hints, "确认网关已挂 admit 插件并保存过白名单规则")
		}
	}
	if hint := strings.TrimSpace(sess.Progress.PhaseHint); hint != "" && !out.PlatformApplied {
		out.Hints = append(out.Hints, "平台最近一次判定："+hint)
	}
	return out, nil
}

// grayLinkPhaseMessage 说明"为什么当前没有可测的灰度链路"（纯函数 ✓，便于单测 ✓）。
//
// 返回空串 = 会话**正在灰度阶段**（或阶段信息不足 ⇒ 不据此下结论 ✗），
// 调用方继续按原有判据（同步错误 / 插件确认）判断 ✓。
//
// 判据只有一条：**当前阶段是不是 gray** ✓ —— 白名单的生命周期与灰度阶段绑定
// （进入灰度才配、离开灰度即清理 ✓，见 `session_guard.go` 的 `sessionInGray` ✓）。
func grayLinkPhaseMessage(phase string, required, finished []string) string {
	phase = strings.TrimSpace(phase)
	// 旧会话没记阶段 ⇒ 不据此下结论（宁可沿用原有判据，也不误报"没有灰度" ✗）。
	if phase == "" || strings.EqualFold(phase, "gray") {
		return ""
	}
	if !phaseIn(required, "gray") {
		return "本场发布没有灰度阶段（当前阶段 " + phase + "）⇒ 没有灰度白名单可测，灰度链路不适用"
	}
	if phaseIn(finished, "gray") {
		return "灰度阶段已结束（当前阶段 " + phase + "）⇒ 白名单按设计已清理，灰度链路不再适用"
	}
	return "尚未进入灰度阶段（当前阶段 " + phase + "）⇒ 灰度白名单还不适用"
}

// phaseIn 阶段列表里是否含某阶段（大小写/空白不敏感）。
func phaseIn(phases []string, want string) bool {
	for _, p := range phases {
		if strings.EqualFold(strings.TrimSpace(p), want) {
			return true
		}
	}
	return false
}
