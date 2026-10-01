package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *ReleaseSessionServiceImpl) DescribeAdmit(ctx context.Context, id, namespace string) (*releasesession.AdmitForm, error) {
	sess, err := i.getByID(ctx, id, namespace)
	if err != nil {
		return nil, err
	}
	return i.admitForm(ctx, sess, nil)
}

func (i *ReleaseSessionServiceImpl) SaveAdmit(ctx context.Context, in *releasesession.SaveAdmitRequest) (*releasesession.AdmitForm, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	sess, err := i.getByID(ctx, in.ReleaseSessionId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if !sessionInGray(sess) {
		return nil, exception.NewBadRequest("只有灰度阶段可以写入白名单")
	}
	tag := strings.TrimSpace(sess.Progress.ReleaseTag)
	if tag == "" {
		return nil, exception.NewBadRequest("这次发版还没有 release_tag")
	}
	gw, route, err := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId)
	if err != nil {
		return nil, err
	}
	saved, err := gateway.GetService().UpsertAdmitRule(ctx, &gateway.UpsertAdmitRuleRequest{
		GatewayId: gw, Namespace: sess.Namespace, RouteId: route,
		Source: gateway.AdmitSourceSession, SourceId: sess.Id,
		Key: in.Key, Values: in.Values, ReleaseTag: tag,
	})
	if err != nil {
		return nil, err
	}
	n := 0
	for _, value := range in.Values {
		if strings.TrimSpace(value) != "" {
			n++
		}
	}
	sess.Progress.AddProcessEvent(
		"whitelist_saved:"+time.Now().Format(time.RFC3339Nano),
		"配置白名单",
		fmt.Sprintf("%s · %d 个放行值", strings.TrimSpace(in.Key), n),
		time.Now(),
	)
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	form, err := i.admitForm(ctx, sess, nil)
	if err != nil {
		return nil, err
	}
	if saved != nil {
		form.Rule = saved.Rule
		form.Warnings = saved.Warnings
		form.SyncMessage = saved.SyncMessage
		form.SyncFailed = saved.SyncFailed
	}
	return form, nil
}

func (i *ReleaseSessionServiceImpl) MarkDeleteAdmit(ctx context.Context, id, namespace string) (*releasesession.AdmitForm, error) {
	sess, err := i.getByID(ctx, id, namespace)
	if err != nil {
		return nil, err
	}
	gw, _, err := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId)
	if err != nil {
		return nil, err
	}
	result, err := gateway.GetService().MarkDeleteAdmitRule(ctx, &gateway.MarkDeleteAdmitRuleRequest{
		GatewayId: gw, Namespace: sess.Namespace,
		Source: gateway.AdmitSourceSession, SourceId: sess.Id,
	})
	if err != nil {
		return nil, err
	}
	form, err := i.admitForm(ctx, sess, nil)
	if err != nil {
		return nil, err
	}
	if result != nil {
		form.SyncMessage = result.SyncMessage
		form.SyncFailed = result.SyncFailed
	}
	return form, nil
}

func (i *ReleaseSessionServiceImpl) admitForm(ctx context.Context, sess *releasesession.ReleaseSession, warnings []gateway.AdmitOverlap) (*releasesession.AdmitForm, error) {
	form := &releasesession.AdmitForm{Keys: []gateway.AdmitKey{}, Warnings: warnings}
	if !sessionInGray(sess) {
		form.BlockReason = "只有灰度阶段可以填写白名单"
		return form, nil
	}
	gw, route, err := gateway.GetService().ResolveAdmitTarget(ctx, sess.Namespace, sess.EnvironmentId, sess.ServiceId, sess.LaneId)
	if err != nil {
		form.BlockReason = err.Error()
		return form, nil
	}
	view, err := gateway.GetService().DescribeAdmit(ctx, gw, sess.Namespace)
	if err != nil {
		return nil, err
	}
	form.GatewayId = gw
	form.RouteId = route
	if view != nil && view.Config != nil {
		form.Mode = view.Config.Mode
		form.Keys = view.Config.Keys
	}
	if view != nil {
		if msg := strings.TrimSpace(view.LastError); msg != "" {
			form.SyncMessage = msg
			form.SyncFailed = true
		} else if view.Syncing {
			form.SyncMessage = "同步进行中，数据面确认前状态不会变成已生效"
		}
	}
	if form.Mode == "" {
		form.BlockReason = "网关还没有启用白名单模式"
	}
	var matched *gateway.AdmitRule
	if view != nil {
		for _, rule := range view.Rules {
			if rule.Source == gateway.AdmitSourceSession && rule.SourceId == sess.Id {
				copied := rule
				form.Rule = &copied
				matched = &copied
				break
			}
		}
	}
	i.syncGrayTagSlot(ctx, sess, matched)
	return form, nil
}

func sessionInGray(sess *releasesession.ReleaseSession) bool {
	if sess == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray")
}

func (i *ReleaseSessionServiceImpl) SyncAdmit(ctx context.Context, id, namespace string) (*gateway.AdmitSyncResult, error) {
	form, err := i.DescribeAdmit(ctx, id, namespace)
	if err != nil {
		return nil, err
	}
	if form == nil || form.GatewayId == "" {
		reason := "没有可同步的网关"
		if form != nil && form.BlockReason != "" {
			reason = form.BlockReason
		}
		return nil, exception.NewBadRequest("%s", reason)
	}
	return gateway.GetService().SyncAdmit(ctx, form.GatewayId, namespace)
}
