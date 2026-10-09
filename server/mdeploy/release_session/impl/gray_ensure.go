package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// ensureGraySlotReady 确保灰度槽**可被网关使用**：暴露方式对集群外网关可达、且绑定能解析出路由。
//
// 为什么必须有这一步（而不是只靠物化时的 heal）：
//   - 物化（初始化发布槽）只在建槽时跑一次；槽的暴露/绑定之后可能被改坏，
//     或者**历史数据本来就不对**（真实事故：整组槽是 ingress、灰度槽还没有 gateway_ref ✗）；
//   - 那时表现为：灰度测试必然 502 / 点确认验证被 400 拦，而原因散落在四处 ✗。
//
// 放进**灰度同步路径**后，链路就具备**自愈**能力：每次同步先确保槽可用，再按标签选槽。
// 幂等：已就绪时什么都不做；返回空串表示无需处理，非空串是"这次做了什么/为什么没做成"。
func (i *ReleaseSessionServiceImpl) ensureGraySlotReady(ctx context.Context, sess *releasesession.ReleaseSession) string {
	if sess == nil {
		return ""
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = sess.Namespace
	q.ServiceId = sess.ServiceId
	q.EnvironmentId = sess.EnvironmentId
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil || set == nil {
		return "查询部署单元失败，无法确认灰度槽可用性"
	}
	serving := deployunit.PickServingUnit(set.Items)
	if serving == nil {
		return "找不到 serving 单元，无法对齐灰度槽暴露"
	}
	gwInCluster := deployunit.GatewayPlacementInCluster(ctx, sess.EnvironmentId, deployunit.ServingGatewayRef(serving))
	for _, u := range set.Items {
		if u == nil || !deployunit.IsGrayUnit(u) {
			continue
		}
		// **缺 gateway_ref 也必须修** ✓（原实现只在"暴露需要 heal"时才进 ⇒ 暴露已对、
		// 绑定缺失的槽**永远补不上** ✗ ⇒ 白名单永远不生效 ✗，真实事故 A49① ✓）。
		missingRef := strings.TrimSpace(u.TrafficBindingGatewayRef()) == ""
		if !deployunit.SlotExposureNeedsHeal(u, serving, gwInCluster) && !missingRef {
			return "" // 已就绪，幂等返回
		}
		// 正式槽自己就解析不出入口路由（没有暴露 / 没有 gateway_ref-lane_id）时，
		// **如实说清楚** ✓：这时把正式槽的空绑定抄过来只会"看起来对齐了" ✗。
		entryRoute := deployunit.ServingEntryRouteID(set.Items)
		if entryRoute == "" {
			return "灰度槽「" + u.Name + "」缺入口路由，但" + deployunit.ServingEntryRouteProblem(set.Items)
		}
		before := string(u.Exposure.Type) + "/" + u.TrafficBindingGatewayRef()
		deployunit.ApplySlotExposureToUnit(u, serving, gwInCluster)
		now := time.Now()
		u.UpdateAt = &now
		if err := datasource.DBFromCtx(ctx).Where("id = ?", u.Id).Save(u).Error; err != nil {
			return "对齐灰度槽暴露/绑定失败：" + err.Error()
		}
		// **关键：把修正"应用"到集群，而不只是改记录。**
		//
		// 真实教训：我改完平台记录后，k8s 里的 Service 仍是 ClusterIP ✗（端口无人监听 ✗），
		// 平台因此判"临时槽入口不可达"⇒ 白名单永远不生效 ⇒ 确认验证 400。
		// 走平台自己的 UpdateDeployUnit（与界面「快速部署」同一条路径）才能真正重建 Service ✓。
		exposure := u.Exposure
		if _, err := deployunit.GetService().UpdateDeployUnit(ctx, &deployunit.UpdateDeployUnitRequest{
			DeployUnitId: u.Id,
			Namespace:    u.Namespace,
			Exposure:     &exposure,
		}); err != nil {
			// 记录已修正（下次同步仍会尝试），但集群尚未应用 —— 如实报告，不假装成功
			return fmt.Sprintf("已修正灰度槽「%s」的记录（%s → %s/%s），但应用到集群失败：%s",
				u.Name, before, string(u.Exposure.Type), u.TrafficBindingGatewayRef(), err.Error())
		}
		return fmt.Sprintf("已自动对齐灰度槽「%s」的暴露与路由绑定并应用到集群（%s → %s/%s）—— 网关现在能到达它",
			u.Name, before, string(u.Exposure.Type), u.TrafficBindingGatewayRef())
	}
	return "没有灰度槽，无法对齐"
}
