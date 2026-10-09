package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// MigrateServiceGateway 把「服务 × 环境」下的部署单元**成组**迁到目标网关设施。
//
// 唯一入口 ✓（与 `docs/APISIX_K8S_MIGRATION.md` 的批量迁移流程同源 ✓）：
//  1. 校验目标设施属于本环境（复用 `validateGatewayFacilityRef` ✓，不新造一套 ✗）；
//  2. 用**目标设施**判定网关是否在集群内 ✓（`GatewayPlacementInCluster` ✓）——
//     用现状判定会把"要搬进集群"误算成"还在集群外" ⇒ 死守 NodePort ✗；
//  3. 纯函数 `PlanGatewayMigration` 给出每个单元的期望暴露/地址 ✓；
//  4. **一个事务**写完整组 ✓ —— 这就是逐个 `UpdateDeployUnit` 做不到的事
//     （同泳道兄弟校验会死锁：改 slot_a 被 slot_b 拒，改 slot_b 被 slot_a 拒 ✗）；
//  5. 明确回**仍需重新部署**的单元：暴露方式变了，Service 必须重建才会丢掉 NodePort ✓。
//
// 不在此处触发部署 ✗：部署是 `deploy.roll` 的职责 ✓（一职责一入口 ✓）。
func (i *DeployUnitServiceImpl) MigrateServiceGateway(ctx context.Context, in *deployunit.MigrateServiceGatewayRequest) (*deployunit.GatewayMigrationPlan, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	target := &deployunit.TrafficBinding{
		Provider:           deployunit.TRAFFIC_PROVIDER_APISIX,
		GatewayFacilityRef: in.GatewayFacilityRef,
	}
	if err := i.validateGatewayFacilityRef(ctx, in.Namespace, in.EnvironmentId, target); err != nil {
		return nil, err
	}

	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = in.Namespace
	q.ServiceId = in.ServiceId
	q.EnvironmentId = in.EnvironmentId
	q.PageSize = 200
	set, err := i.QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return nil, exception.NewNotFound("environment %s 下服务 %s 没有部署单元", in.EnvironmentId, in.ServiceId)
	}
	units := set.Items

	// A40 ✓：算计划**之前**先把「平台自己渲染的 Service」补进记录 ✓。
	// 不补的后果（本轮实测 ✓）：记录里没有 `deployment_name` / 端口 ✗ ⇒ 地址推不出 ✗ ⇒
	// 迁移只能"保留旧 NodePort" ✗ ⇒ 网关上游永远停在 `host.docker.internal:30xxx` ✗
	// ⇒「网关入口不可达」✗。补记录是迁移的内务 ✓，不新开第二个入口 ✗。
	healedIDs := deployunit.HealServiceRecordsFromRender(units)
	healed := make(map[string]bool, len(healedIDs))
	for _, id := range healedIDs {
		healed[id] = true
	}

	// **判据唯一** ✓：网关在哪只由目标设施决定 ✓。
	gatewayInCluster := deployunit.GatewayPlacementInCluster(ctx, in.EnvironmentId, in.GatewayFacilityRef)
	plan := deployunit.PlanGatewayMigration(units, in.GatewayFacilityRef, gatewayInCluster)
	plan.Namespace = in.Namespace
	plan.ServiceId = in.ServiceId
	plan.EnvironmentId = in.EnvironmentId

	pending := plan.PendingItems()

	byID := map[string]*deployunit.DeployUnit{}
	for _, u := range units {
		if u != nil {
			byID[u.Id] = u
		}
	}
	now := time.Now()
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		for _, it := range plan.Items {
			// 记录被补齐（`healed` ✓）也要落库 ✓ —— 地址没变时计划项本身不算改动 ✗，
			// 但补好的名字/端口是后续推导地址的依据 ✓，丢了就白补 ✗。
			if !it.Changed() && !healed[it.UnitId] {
				continue
			}
			u := byID[it.UnitId]
			if u == nil {
				continue
			}
			applyGatewayMigrationItem(u, it)
			u.UpdateAt = &now
			if in.UpdateBy != "" {
				u.UpdateBy = in.UpdateBy
			}
			if err := tx.Where("id = ?", u.Id).Save(u).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, exception.NewInternalServerError("网关迁移落库失败: %s", err.Error())
	}

	for _, it := range pending {
		msg := "网关迁移"
		if it.NeedsRedeploy {
			msg = "网关迁移（需重新部署以重建 Service 并回收 NodePort）"
		}
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(in.Namespace).
			SetType(event.TypeDeployUnitUpdated).
			SetResourceKind(event.ResourceKindDeployUnit).
			SetResourceName(it.Name).
			SetMessage(msg).
			SetOperator(in.GatewayFacilityRef).
			SetLabel(event.LabelDeployUnitID, it.UnitId).
			SetLabel(event.LabelEnvironmentID, in.EnvironmentId))
	}

	// A35 ✓：网关**换了实例**时，把「白名单识别方式」一起搬过去 ✗（规则本身由会话路径重建 ✓）。
	//
	// 不搬的后果（实测现场 ✓）：新网关 `mode=""` ⇒ 规则建不出来 ⇒ 会话只能安全降级成
	// 「流量留在当前线上」 ✓ —— 看似安全，实则**功能静默失效** ✗（A35 ✓）。
	// 失败**不否决**迁移 ✓（记录已改 ✓，回滚记录更糟 ✗）：只把原因透出 ✓，由会话/运维补 ✓。
	plan.AdmitMessage = i.carryAdmitMode(ctx, plan, in.Namespace)
	return plan, nil
}

// carryAdmitMode 搬运白名单识别方式（A35 ✓）。返回人话结果 ✓（无论成败 ✓）。
func (i *DeployUnitServiceImpl) carryAdmitMode(ctx context.Context, plan *deployunit.GatewayMigrationPlan, namespace string) string {
	if !plan.NeedsAdmitCarry() {
		return ""
	}
	src := plan.SingleSourceFacility()
	if src == "" {
		return "未搬运白名单识别方式：来源网关设施不唯一或缺失（拒绝猜测）"
	}
	res, err := gateway.GetService().CopyAdmitMode(ctx, &gateway.CopyAdmitModeRequest{
		Namespace:     namespace,
		FromGatewayId: src,
		ToGatewayId:   plan.TargetFacility,
	})
	if err != nil {
		i.log.Warn().
			Str("from", src).
			Str("to", plan.TargetFacility).
			Err(err).
			Msg("白名单识别方式搬运失败（不否决迁移）")
		return fmt.Sprintf("白名单识别方式搬运失败: %s", err.Error())
	}
	if res == nil {
		return ""
	}
	if res.Carried {
		i.log.Info().
			Str("from", src).
			Str("to", plan.TargetFacility).
			Str("mode", res.Mode).
			Int("keys", res.Keys).
			Msg("已搬运白名单识别方式")
	}
	return res.Reason
}

// applyGatewayMigrationItem 把纯函数算出的期望值落到单元上（只碰迁移涉及的字段 ✓）。
func applyGatewayMigrationItem(u *deployunit.DeployUnit, it deployunit.GatewayMigrationItem) {
	if u == nil {
		return
	}
	u.Exposure.Type = it.ExposureType
	tb := deployunit.TrafficBinding{Provider: deployunit.TRAFFIC_PROVIDER_APISIX, IsActive: true}
	if u.TrafficBinding != nil {
		tb = *u.TrafficBinding
	}
	tb.Provider = deployunit.TRAFFIC_PROVIDER_APISIX
	tb.IsActive = true
	tb.GatewayFacilityRef = strings.TrimSpace(it.FacilityRef)
	if ref := strings.TrimSpace(it.BackendRef); ref != "" {
		tb.BackendRef = ref
	}
	u.TrafficBinding = &tb
}
