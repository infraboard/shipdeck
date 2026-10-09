package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
)

// ============================ 会话关闭 · 资源回收 ============================
//
// 单一入口 ✓：办结 / 取消 / 失败 / 办结后回滚 都只调 `reclaimSessionResources`，
// 不再各自散着写 `markDeleteGrayAdmit + clearGrayTagSlot + releaseEphemeralGrayUnit` ✗
// （旧实现三份拷贝 ⇒ 改一处不生效，正是"一职责一入口"要消灭的形态）。
//
// 关键约束：
//   - **只在关闭时回收** ✓：阶段推进（pre → gray → formal）不再动白名单、不再缩槽；
//   - **幂等** ✓：资源已回收的条目直接跳过，可重复调用；
//   - **失败不清场** ✗：回收失败写进 BlockReason 供重试，但**不阻断会话关闭**
//     （否则用户卡在一个关不掉的会话上，比留一条待撤规则更糟）。

// buildReclaimPlan 读时计算回收清单：把会话、单元、网关的事实收敛成 ReclaimFacts，
// 再交给纯函数 BuildReclaimPlan 拼清单（纯函数可单测，见 reclaim_plan_test.go）。
func (i *ReleaseSessionServiceImpl) buildReclaimPlan(ctx context.Context, sess *releasesession.ReleaseSession) *releasesession.ReclaimPlan {
	if sess == nil {
		return &releasesession.ReclaimPlan{}
	}
	facts := releasesession.ReclaimFacts{
		GatewayTagSynced: sess.Progress.GatewayTagSynced,
	}

	// 白名单规则：会话自己那条（Source=session, SourceId=sess.Id）。读接口失败当"没有"，
	// 回收清单宁可少列一条，也不猜一条不存在的规则（猜错会让用户以为删了其实没删 ✗）。
	if rule, err := i.sessionAdmitRule(ctx, sess); err == nil && rule != nil {
		switch {
		case rule.Status == gateway.AdmitStatusDeleted:
			// 插件已确认删除：带标路由已由 ClearGraySlot 撤掉，没有可回收的。
		case rule.Desired == gateway.AdmitDesiredDelete:
			facts.WhitelistRulePresent = true
			facts.WhitelistDeletionPending = true
		default:
			facts.WhitelistRulePresent = true
		}
	}

	// 灰度验证槽：会话持有的那个（灰度阶段挂的 `EphemeralGrayUnitId`）。
	// 历史命名遗留：字段叫 Ephemeral，实际多数指**持久**灰度槽 ⇒ 按单元标签判断真实形态。
	if id := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId); id != "" {
		if unit := i.describeUnit(ctx, id, sess.Namespace); unit != nil {
			facts.GraySlotID = unit.Id
			facts.GraySlotName = unit.Name
			facts.GraySlotEphemeral = deployunit.IsEphemeralGrayUnit(unit)
			facts.GraySlotReplicas = unit.DesiredReplicas
		}
	}

	return releasesession.BuildReclaimPlan(facts)
}

// reclaimSessionResources 执行回收清单。返回回收过程中的**非致命**问题清单（给日志与提示用）。
//
// 不返回 error 是刻意的 ✓：会话关闭是用户意图，不该被"某条规则插件还没确认删除"挡住 ✗。
// 真正致命的是流量收回（`restoreServingOnAbort`），那一步由调用方在关闭前先做且会硬失败。
func (i *ReleaseSessionServiceImpl) reclaimSessionResources(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	operator, reason string,
) []string {
	if sess == nil {
		return nil
	}
	var problems []string
	log := func(msg string) {
		problems = append(problems, msg)
		if i.log != nil {
			i.log.Warn().Str("session_id", sess.Id).Str("reason", reason).Msg(msg)
		}
	}

	plan := i.buildReclaimPlan(ctx, sess)

	// ① 白名单规则：标记删除 + 撤带标路由。插件确认删除后 ClearGraySlot 会再撤一次（幂等）。
	if plan.HasKind(releasesession.ReclaimGrayWhitelist) {
		if _, err := i.markDeleteGrayAdmit(ctx, sess); err != nil {
			log("撤灰度白名单规则失败（Id 已保留，可重试）: " + err.Error())
		} else if err := i.clearGrayTagSlot(ctx, sess); err != nil {
			log("撤灰度带标路由失败（Id 已保留，可重试）: " + err.Error())
		} else {
			sess.Progress.WhitelistApplied = false
			_ = sess.Progress.AddProcessEvent("whitelist_released", "撤灰度白名单规则",
				"会话关闭：规则已标记删除，带标请求不再进入验证槽", time.Now())
		}
	}

	// ② 灰度验证槽：临时槽删、持久槽缩到 0。释放算力但保留档案（下次 deploy.roll 自动拉起）。
	for _, item := range plan.Items {
		if item.Kind != releasesession.ReclaimGraySlot {
			continue
		}
		switch item.Action {
		case releasesession.ReclaimDelete:
			if _, err := deployunit.GetService().DeleteDeployUnit(ctx, &deployunit.DeleteDeployUnitRequest{
				DeployUnitId: item.TargetId,
				Namespace:    sess.Namespace,
				Operator:     operator,
			}); err != nil {
				log("删除临时灰度验证槽失败（Id 已保留，可重试）: " + err.Error())
				continue
			}
			sess.Progress.EphemeralGrayUnitId = ""
			_ = sess.Progress.AddProcessEvent("gray_slot_deleted", "删除临时灰度验证槽",
				fmt.Sprintf("会话关闭：临时槽「%s」已删除", item.Name), time.Now())
		case releasesession.ReclaimScaleZero:
			if _, err := deployunit.GetService().SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
				DeployUnitId: item.TargetId,
				Namespace:    sess.Namespace,
				Replicas:     0,
				UpdateBy:     operator,
			}); err != nil {
				log("灰度验证槽缩到 0 失败（可重试）: " + err.Error())
				continue
			}
			// 期望副本改完必须让实例账本跟上 ✓，否则界面上仍显示 Running 实例（真实踩到）。
			if _, err := serviceinstance.GetService().SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
				DeployUnitId: item.TargetId,
				Namespace:    sess.Namespace,
				Operator:     operator,
			}); err != nil {
				log("灰度验证槽实例账本同步失败（可重试）: " + err.Error())
			}
			_ = sess.Progress.AddProcessEvent("gray_slot_scaled_zero", "灰度验证槽缩到 0",
				fmt.Sprintf("会话关闭：验证槽「%s」缩到 0 释放算力（档案保留）", item.Name), time.Now())
		}
	}

	// ③ 网关染色：摘掉全链路 x-release-tag 注入。
	if plan.HasKind(releasesession.ReclaimGatewayTag) {
		i.clearGatewayReleaseTag(ctx, sess, operator)
	}

	const dirtyPrefix = "有资源没回收干净"
	if len(problems) > 0 {
		sess.Progress.BlockReason = dirtyPrefix + "（可重试）：" + strings.Join(problems, "；")
	} else if strings.HasPrefix(sess.Progress.BlockReason, dirtyPrefix) {
		sess.Progress.BlockReason = ""
	}
	return problems
}

// describeUnit 读一个部署单元；读不到返回 nil（回收清单宁可少列，不猜）。
func (i *ReleaseSessionServiceImpl) describeUnit(ctx context.Context, unitID, namespace string) *deployunit.DeployUnit {
	unitID = strings.TrimSpace(unitID)
	if unitID == "" {
		return nil
	}
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil || unit == nil || strings.TrimSpace(unit.Id) == "" {
		return nil
	}
	return unit
}
