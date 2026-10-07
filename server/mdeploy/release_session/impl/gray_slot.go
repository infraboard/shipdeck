package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

// syncGrayTagSlot 规则已生效且临时槽入口可达时，才按本场标签把请求送进临时槽。
// 做不到时请求留在当前线上，原因写在会话上。全链路不走这里。
func (i *ReleaseSessionServiceImpl) syncGrayTagSlot(ctx context.Context, sess *releasesession.ReleaseSession, rule *gateway.AdmitRule) {
	if sess == nil || !sessionInGray(sess) {
		return
	}
	applied := false
	reason := "白名单规则还没生效，流量留在当前线上"
	tag := strings.TrimSpace(sess.Progress.ReleaseTag)
	switch {
	case rule != nil && rule.Status == gateway.AdmitStatusDeleted:
		reason = "灰度规则已删除，带标请求不再进入临时槽"
		_ = i.clearGrayTagSlot(ctx, sess)
	case rule != nil && rule.Desired == gateway.AdmitDesiredDelete:
		reason = "灰度规则还没被插件确认删除，还不能进入正式"
	case rule != nil && rule.Status == gateway.AdmitStatusEffective && tag != "":
		err := mtraffic.GetService().SelectReleaseTagSlot(ctx, &mtraffic.SelectReleaseTagSlotRequest{
			Namespace:        sess.Namespace,
			ServiceId:        sess.ServiceId,
			EnvironmentId:    sess.EnvironmentId,
			LaneId:           sess.LaneId,
			GrayDeployUnitId: sess.Progress.EphemeralGrayUnitId,
			ReleaseTag:       tag,
		})
		if err != nil {
			reason = err.Error()
		} else {
			applied = true
			reason = "规则已生效，命中后按标签进入临时槽"
		}
	}
	recorded := false
	if applied && !sess.Progress.WhitelistApplied {
		recorded = sess.Progress.AddProcessEvent("whitelist_effective", "白名单已生效", reason, time.Now())
	}
	if rule != nil && rule.Status == gateway.AdmitStatusDeleted {
		at := time.Now()
		if rule.DeletedAt != nil && !rule.DeletedAt.IsZero() {
			at = *rule.DeletedAt
		}
		if sess.Progress.AddProcessEvent("whitelist_deleted", "白名单已删除", reason, at) {
			recorded = true
		}
	}
	if sess.Progress.WhitelistApplied == applied && sess.Progress.PhaseHint == reason {
		if recorded {
			_ = i.saveSession(ctx, sess)
		}
		return
	}
	sess.Progress.WhitelistApplied = applied
	sess.Progress.PhaseHint = reason
	sess.Message = reason
	_ = i.saveSession(ctx, sess)
}

func (i *ReleaseSessionServiceImpl) clearGrayTagSlot(ctx context.Context, sess *releasesession.ReleaseSession) error {
	if sess == nil || strings.TrimSpace(sess.LaneId) == "" {
		return nil
	}
	return mtraffic.GetService().SelectReleaseTagSlot(ctx, &mtraffic.SelectReleaseTagSlotRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		GrayDeployUnitId: sess.Progress.EphemeralGrayUnitId,
	})
}

// holdGrayUntilRuleDeleted 完成灰度时标记删除。插件确认已删除之后才允许进入正式，并撤掉按标签选槽的路由。
func (i *ReleaseSessionServiceImpl) holdGrayUntilRuleDeleted(ctx context.Context, sess *releasesession.ReleaseSession) (bool, error) {
	if sess == nil || !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
		return false, nil
	}
	if _, err := i.markDeleteGrayAdmit(ctx, sess); err != nil {
		return false, err
	}
	rule, err := i.sessionAdmitRule(ctx, sess)
	if err != nil {
		return false, err
	}
	if rule == nil || rule.Status == gateway.AdmitStatusDeleted {
		if err := i.clearGrayTagSlot(ctx, sess); err != nil {
			return false, err
		}
		sess.Progress.WhitelistApplied = false
		return false, nil
	}
	sess.Message = "灰度规则还没被插件确认删除，还不能进入正式"
	sess.Progress.PhaseHint = sess.Message
	if err := i.saveSession(ctx, sess); err != nil {
		return false, err
	}
	return true, nil
}

// attachGrayAdmit 打开灰度会话时刷新规则状态，并按标签检查临时槽。正式阶段不碰这条路由。
func (i *ReleaseSessionServiceImpl) attachGrayAdmit(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil || !sess.Status.IsActive() || !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
		return
	}
	rule, err := i.sessionAdmitRule(ctx, sess)
	if err != nil {
		return
	}
	if rule != nil {
		sess.Progress.AdmitStatus = rule.Status
	}
	// **先确保灰度槽可用**（暴露 + gateway_ref），再按标签选槽 ——
	// 这是链路"自愈"的那一步：槽被改坏/历史数据不对时，同步会先把它修正回来，
	// 而不是等到用户点「灰度测试」拿一个必然的 502（真实事故）。
	if note := i.ensureGraySlotReady(ctx, sess); note != "" {
		sess.Progress.PhaseHint = note
		_ = i.saveSession(ctx, sess)
	}
	i.syncGrayTagSlot(ctx, sess, rule)
}

func (i *ReleaseSessionServiceImpl) lookupSession(ctx context.Context, namespace, sessionID string) *releasesession.ReleaseSession {
	sess, err := i.getByID(ctx, sessionID, namespace)
	if err == nil {
		return sess
	}
	if strings.TrimSpace(namespace) == "" {
		return nil
	}
	sess, err = i.getByID(ctx, sessionID, "")
	if err != nil {
		return nil
	}
	return sess
}

func (i *ReleaseSessionServiceImpl) SyncGraySlotFromAdmit(ctx context.Context, namespace, sessionID string) error {
	sess := i.lookupSession(ctx, namespace, sessionID)
	if sess == nil || !sess.Status.IsActive() || !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
		// 插件确认规则生效后会走这里（周期性）——把"确保槽可用"放在这条路径上，
		// 链路才真正具备自愈能力（挂到只在打开会话时才跑的路径上，等于没接 ✗ 真实踩到）。
		if sess != nil {
			if note := i.ensureGraySlotReady(ctx, sess); note != "" && i.log != nil {
				i.log.Info().Str("note", note).Msg("gray slot auto-aligned")
			}
		}
		return nil
	}
	// **自愈那一步**：先确保灰度槽可用（暴露 + gateway_ref），再谈选槽。
	// 位置很关键：必须在**任何提前 return 之前** —— 上次我挂在某个早退之后，
	// 结果"改坏了也不会修"（真实踩到 ✗）。这条路径由插件 ack 周期性驱动 ⇒ 链路能自愈。
	if note := i.ensureGraySlotReady(ctx, sess); note != "" {
		sess.Progress.PhaseHint = note
		_ = i.saveSession(ctx, sess)
		if i.log != nil {
			i.log.Info().Str("note", note).Msg("gray slot auto-aligned")
		}
	}
	if sess.Progress.WhitelistApplied {
		return nil
	}
	rule, err := i.sessionAdmitRule(ctx, sess)
	if err != nil || rule == nil || rule.Status != gateway.AdmitStatusEffective {
		return nil
	}
	i.syncGrayTagSlot(ctx, sess, rule)
	return nil
}

func (i *ReleaseSessionServiceImpl) ClearGraySlot(ctx context.Context, namespace, sessionID string) error {
	sess := i.lookupSession(ctx, namespace, sessionID)
	if sess == nil {
		return nil
	}
	return i.clearGrayTagSlot(ctx, sess)
}

func (i *ReleaseSessionServiceImpl) sessionAdmitRule(ctx context.Context, sess *releasesession.ReleaseSession) (*gateway.AdmitRule, error) {
	if sess == nil {
		return nil, nil
	}
	gw, _, err := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId)
	if err != nil {
		return nil, nil
	}
	view, err := gateway.GetService().DescribeAdmit(ctx, gw, sess.Namespace)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, nil
	}
	for _, rule := range view.Rules {
		if rule.Source == gateway.AdmitSourceSession && rule.SourceId == sess.Id {
			copied := rule
			return &copied, nil
		}
	}
	return nil, nil
}

func (i *ReleaseSessionServiceImpl) markDeleteGrayAdmit(ctx context.Context, sess *releasesession.ReleaseSession) (*gateway.AdmitRule, error) {
	if sess == nil {
		return nil, nil
	}
	gw, _, err := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId)
	if err != nil {
		return nil, nil
	}
	result, err := gateway.GetService().MarkDeleteAdmitRule(ctx, &gateway.MarkDeleteAdmitRuleRequest{
		GatewayId: gw, Namespace: sess.Namespace,
		Source: gateway.AdmitSourceSession, SourceId: sess.Id,
	})
	if err != nil {
		if exception.IsNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.Rule, nil
}
