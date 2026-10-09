package impl

import (
	"context"
	"fmt"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *DeployUnitServiceImpl) SetDesiredReplicas(ctx context.Context, in *deployunit.SetDesiredReplicasRequest) (*deployunit.DeployUnit, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ins, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	prev := ins.DesiredReplicas
	deployunit.ApplyDesiredReplicasToSpec(ins, in.Replicas)
	// 相位由纯函数决定 ✓（缩到 0 ⇒ 已停止 ✓；见 `ScaleNextPhase` ✓）。
	next := deployunit.ScaleNextPhase(ins.Phase, ins.ReadyReplicas, in.Replicas)
	switch {
	case next == deployunit.PHASE_DEPLOYING:
		ins.Phase = next
		ins.PhaseMessage = deployunit.ScalePhaseMessage(in.Replicas)
	case next != ins.Phase:
		ins.Phase = next
		// 换相位时清掉上一次的调整说明 ✓（否则会留着"正在调整副本至 0"✗）。
		ins.PhaseMessage = ""
	}
	now := time.Now()
	ins.UpdateAt = &now
	if in.UpdateBy != "" {
		ins.UpdateBy = in.UpdateBy
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeDeployUnitUpdated).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(ins.Name).
		SetMessage(fmt.Sprintf("调整副本 %d → %d", prev, in.Replicas)).
		SetOperator(ins.UpdateBy).
		SetLabel(event.LabelDeployUnitID, ins.Id).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId))
	return ins, nil
}
