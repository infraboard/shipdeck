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

	// ③ 槽级检查（部署单元）：暴露是否对网关可达 + 绑定能不能解析出路由
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = sess.Namespace
	q.ServiceId = sess.ServiceId
	q.EnvironmentId = sess.EnvironmentId
	q.PageSize = 50
	if set, qerr := deployunit.GetService().QueryDeployUnit(ctx, q); qerr == nil && set != nil {
		for _, u := range set.Items {
			if u == nil || !deployunit.IsGrayUnit(u) {
				continue
			}
			exp := strings.ToLower(strings.TrimSpace(string(u.Exposure.Type)))
			switch exp {
			case "node_port", "load_balancer":
				// 网关在集群外也能到达 ✓
			default:
				out.Blockers = append(out.Blockers, "灰度槽「"+u.Name+"」的暴露方式是 "+exp+
					"，集群外网关够不着 ⇒ 平台按设计留在正式槽（点「灰度测试」必然 502）")
				out.Hints = append(out.Hints, "把该槽暴露方式改为 NodePort/LoadBalancer（或重新初始化发布槽）")
			}
			ref := strings.TrimSpace(u.TrafficBindingGatewayRef())
			if ref == "" {
				out.Blockers = append(out.Blockers, "灰度槽「"+u.Name+"」的流量绑定缺 gateway_ref ⇒ 平台解析不出 APISIX 路由")
				out.Hints = append(out.Hints, "把该槽的 gateway_ref 指向 serving 的入口路由（与 serving 单元对齐）")
			}
		}
	}

	// ④ 平台侧未确认时，把原因说清楚
	if !out.PlatformApplied {
		if out.SyncMessage != "" {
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
