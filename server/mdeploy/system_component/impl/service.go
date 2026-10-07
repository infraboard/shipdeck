package impl

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/types"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

var _ systemcomponent.Service = (*SystemComponentServiceImpl)(nil)

// QueryComponents 返回组件目录。目录是内置数据，不走 DB。
func (i *SystemComponentServiceImpl) QueryComponents(ctx context.Context, in *systemcomponent.QueryComponentsRequest) (*types.Set[*systemcomponent.Component], error) {
	items := systemcomponent.Catalog()
	kw := ""
	if in != nil {
		kw = strings.ToLower(strings.TrimSpace(in.Keywords))
	}
	out := make([]*systemcomponent.Component, 0, len(items))
	for idx := range items {
		c := items[idx]
		if kw != "" && !strings.Contains(strings.ToLower(c.Id+c.Name), kw) {
			continue
		}
		cp := c
		out = append(out, &cp)
	}
	// 统一走 ListSet：total 必须等于实际条数，否则界面显示"0 个组件"却又列出内容
	return systemcomponent.ListSet(out), nil
}

// InstallComponent 安装系统组件。
func (i *SystemComponentServiceImpl) InstallComponent(ctx context.Context, in *systemcomponent.InstallComponentRequest) (*systemcomponent.InstallResultView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	res, err := InstallComponent(ctx, InstallTarget{
		ComponentId:   in.ComponentId,
		Namespace:     in.Namespace,
		EnvironmentId: in.EnvironmentId,
		FacilityRef:   in.FacilityRef,
		Params:        systemcomponent.Params(in.Params),
		Operator:      in.Operator,
	}, InstallOptions{})
	if err != nil {
		return nil, err
	}
	return toInstallResultView(res), nil
}

// QueryInstalls 安装记录。
func (i *SystemComponentServiceImpl) QueryInstalls(ctx context.Context, in *systemcomponent.QueryInstallsRequest) (*types.Set[*systemcomponent.InstallRecord], error) {
	ns := ""
	if in != nil {
		ns = in.Namespace
	}
	items, err := QueryInstalls(ctx, ns)
	if err != nil {
		return nil, err
	}
	return systemcomponent.ListSet(items), nil
}

// InspectDrift 主动巡检：返回当前落后的组件（同一目标只看最新一次成功安装）。
func (i *SystemComponentServiceImpl) InspectDrift(ctx context.Context, in *systemcomponent.InspectDriftRequest) (*types.Set[*systemcomponent.DriftFinding], error) {
	findings, err := InspectDrift(ctx)
	if err != nil {
		return nil, err
	}
	return systemcomponent.ListSet(findings), nil
}

// Rollback 回滚到指定安装记录的内容。
func (i *SystemComponentServiceImpl) Rollback(ctx context.Context, in *systemcomponent.RollbackRequest) (*systemcomponent.InstallResultView, error) {
	if in == nil || strings.TrimSpace(in.InstallId) == "" {
		return nil, exception.NewBadRequest("install_id is required")
	}
	res, err := RollbackComponent(ctx, in.InstallId, InstallOptions{})
	if err != nil {
		return nil, err
	}
	return toInstallResultView(res), nil
}

func toInstallResultView(res *InstallResult) *systemcomponent.InstallResultView {
	if res == nil {
		return nil
	}
	out := &systemcomponent.InstallResultView{
		InstallId:       res.InstallId,
		ComponentId:     res.ComponentId,
		AppId:           res.AppId,
		FacilityId:      res.FacilityId,
		Registered:      res.Registered,
		RegisterMessage: res.RegisterMessage,
		PhaseMs:         res.PhaseMs,
		TotalMs:         res.TotalMs,
		InitSteps:       make([]systemcomponent.InitOutcomeView, 0, len(res.InitSteps)),
		Steps:           make([]systemcomponent.InstallStepView, 0, len(res.Steps)),
	}
	for _, s := range res.Steps {
		out.Steps = append(out.Steps, systemcomponent.InstallStepView{
			UnitName:     s.UnitName,
			UnitId:       s.UnitId,
			DeployId:     s.DeployId,
			DeployStatus: s.DeployStatus,
			Ready:        s.Ready,
			Message:      s.Message,
			DeployMs:     s.DeployMs,
			ReadyMs:      s.ReadyMs,
		})
	}
	for _, it := range res.InitSteps {
		out.InitSteps = append(out.InitSteps, systemcomponent.InitOutcomeView{
			Name:      it.Name,
			Ran:       it.Ran,
			Skipped:   it.Skipped,
			Reason:    it.Reason,
			Persisted: it.Persisted,
			Message:   it.Message,
		})
	}
	return out
}
