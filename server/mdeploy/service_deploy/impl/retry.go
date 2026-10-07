package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceDeployServiceImpl) RetryServiceDeploy(ctx context.Context, in *servicedeploy.RetryServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	ins, err := i.getById(ctx, in.ServiceDeployId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return nil, exception.NewBadRequest("回滚失败请重新发起回滚，不能改写本条记录")
	}
	if servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_FAILED {
		return nil, exception.NewBadRequest("only failed deploy can be retried, current status: %s", ins.Status)
	}
	if strings.TrimSpace(ins.PipelineTaskId) != "" {
		return nil, exception.NewBadRequest("pipeline deploy cannot be retried on the same record; create a new deploy from release session")
	}

	unit, err := i.describeUnitForDeploy(ctx, ins)
	if err != nil {
		return nil, err
	}
	if executor.Get(unit, ins.Strategy) == nil {
		return nil, exception.NewBadRequest("no native executor available for retry")
	}

	now := time.Now()
	ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PENDING)
	ins.Message = "retrying native executor"
	ins.FinishedAt = nil
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
	recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployCreated, "重试部署", in.Operator)

	if err := i.runNativeExecutor(ctx, ins, unit); err != nil {
		refreshed, rerr := i.getById(ctx, ins.Id, ins.Namespace)
		if rerr == nil {
			return refreshed, nil
		}
		return ins, nil
	}
	return i.getById(ctx, ins.Id, ins.Namespace)
}
