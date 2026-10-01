package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *ReleaseProgramServiceImpl) DescribeAdmit(ctx context.Context, id, namespace string) (*releaseprogram.AdmitForm, error) {
	program, err := i.getByID(ctx, id, namespace)
	if err != nil {
		return nil, err
	}
	return i.programAdmitForm(ctx, program)
}

func (i *ReleaseProgramServiceImpl) SaveAdmit(ctx context.Context, in *releaseprogram.SaveAdmitRequest) (*releaseprogram.AdmitForm, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if program.Status.IsTerminal() {
		return nil, exception.NewBadRequest("全链路已结束，不能再改白名单")
	}
	tag := strings.TrimSpace(program.ReleaseTag)
	if tag == "" {
		return nil, exception.NewBadRequest("这次全链路还没有 release_tag")
	}
	gw, route, err := i.programAdmitTarget(ctx, program)
	if err != nil {
		return nil, err
	}
	saved, err := gateway.GetService().UpsertAdmitRule(ctx, &gateway.UpsertAdmitRuleRequest{
		GatewayId: gw, Namespace: program.Namespace, RouteId: route,
		Source: gateway.AdmitSourceProgram, SourceId: program.Id,
		Key: in.Key, Values: in.Values, ReleaseTag: tag,
	})
	if err != nil {
		return nil, err
	}
	form, err := i.programAdmitForm(ctx, program)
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

// retireProgramAdmit 办结或取消时标记删除入口规则。没有入口或还没写过规则则跳过。
// 这条规则只盖入口，不给下游再装一份白名单，也不把流量送进灰度临时槽。
func (i *ReleaseProgramServiceImpl) retireProgramAdmit(ctx context.Context, program *releaseprogram.ReleaseProgram) error {
	if program == nil {
		return nil
	}
	gw, _, err := i.programAdmitTarget(ctx, program)
	if err != nil {
		return nil
	}
	_, err = gateway.GetService().MarkDeleteAdmitRule(ctx, &gateway.MarkDeleteAdmitRuleRequest{
		GatewayId: gw, Namespace: program.Namespace,
		Source: gateway.AdmitSourceProgram, SourceId: program.Id,
	})
	if err != nil && !exception.IsNotFoundError(err) {
		return err
	}
	return nil
}

func (i *ReleaseProgramServiceImpl) MarkDeleteAdmit(ctx context.Context, id, namespace string) (*releaseprogram.AdmitForm, error) {
	program, err := i.getByID(ctx, id, namespace)
	if err != nil {
		return nil, err
	}
	gw, _, err := i.programAdmitTarget(ctx, program)
	if err != nil {
		return nil, err
	}
	result, err := gateway.GetService().MarkDeleteAdmitRule(ctx, &gateway.MarkDeleteAdmitRuleRequest{
		GatewayId: gw, Namespace: program.Namespace,
		Source: gateway.AdmitSourceProgram, SourceId: program.Id,
	})
	if err != nil {
		return nil, err
	}
	form, err := i.programAdmitForm(ctx, program)
	if err != nil {
		return nil, err
	}
	if result != nil {
		form.SyncMessage = result.SyncMessage
		form.SyncFailed = result.SyncFailed
	}
	return form, nil
}

func (i *ReleaseProgramServiceImpl) programAdmitTarget(ctx context.Context, program *releaseprogram.ReleaseProgram) (string, string, error) {
	if program == nil || strings.TrimSpace(program.EntryServiceId) == "" || strings.TrimSpace(program.EntryLaneId) == "" {
		return "", "", exception.NewBadRequest("请先指定入口服务和入口泳道")
	}
	return gateway.GetService().ResolveAdmitTarget(ctx, program.Namespace, program.EnvironmentId, program.EntryServiceId, program.EntryLaneId)
}

func (i *ReleaseProgramServiceImpl) programAdmitForm(ctx context.Context, program *releaseprogram.ReleaseProgram) (*releaseprogram.AdmitForm, error) {
	form := &releaseprogram.AdmitForm{Keys: []gateway.AdmitKey{}}
	if program.Status.IsTerminal() {
		form.BlockReason = "全链路已结束，不能再改白名单"
		return form, nil
	}
	gw, route, err := i.programAdmitTarget(ctx, program)
	if err != nil {
		form.BlockReason = err.Error()
		return form, nil
	}
	view, err := gateway.GetService().DescribeAdmit(ctx, gw, program.Namespace)
	if err != nil {
		return nil, err
	}
	form.GatewayId = gw
	form.RouteId = route
	if view != nil && view.Config != nil {
		form.Mode = view.Config.Mode
		form.Keys = view.Config.Keys
		for _, rule := range view.Rules {
			if rule.Source == gateway.AdmitSourceProgram && rule.SourceId == program.Id {
				copied := rule
				form.Rule = &copied
				break
			}
		}
	}
	if form.Mode == "" && form.BlockReason == "" {
		form.BlockReason = "网关还没有启用白名单模式"
	}
	return form, nil
}

// attachEntryAdmit 用入口规则的同步状态覆盖摘要。旧的无条件盖标标志不再表示这条规则。
func (i *ReleaseProgramServiceImpl) attachEntryAdmit(ctx context.Context, detail *releaseprogram.ReleaseProgramDetail) *releaseprogram.ReleaseProgramDetail {
	if detail == nil || detail.ReleaseProgram == nil || strings.TrimSpace(detail.EntryServiceId) == "" {
		return detail
	}
	form, err := i.programAdmitForm(ctx, detail.ReleaseProgram)
	if err != nil || form == nil || form.Rule == nil {
		return detail
	}
	status := form.Rule.Status
	detail.Summary.AdmitStatus = status
	detail.Summary.AdmitKey = strings.TrimSpace(form.Rule.Key)
	detail.Summary.AdmitValueCount = len(form.Rule.Values)
	detail.Summary.EntryGatewaySynced = status == gateway.AdmitStatusEffective
	for n := range detail.Members {
		if detail.Members[n].ServiceId != detail.EntryServiceId || detail.Members[n].LaneId != detail.EntryLaneId {
			continue
		}
		detail.Members[n].AdmitStatus = status
		detail.Members[n].NextHint = releaseprogram.ComputeMemberNextHint(detail.Members[n], true)
	}
	return detail
}

func (i *ReleaseProgramServiceImpl) SyncAdmit(ctx context.Context, id, namespace string) (*gateway.AdmitSyncResult, error) {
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
