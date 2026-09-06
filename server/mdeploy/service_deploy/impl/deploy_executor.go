package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceDeployServiceImpl) runNativeExecutor(
	ctx context.Context,
	ins *servicedeploy.ServiceDeploy,
	unit *deployunit.DeployUnit,
) error {
	extraEnv, err := i.buildDiscoveryEnv(ctx, unit, ins)
	if err != nil {
		return err
	}
	res, err := executor.Execute(ctx, &executor.ExecContext{Unit: unit, Deploy: ins, ExtraEnv: extraEnv})
	now := time.Now()
	ins.UpdateAt = &now
	if ins.SpecSnapshot == nil {
		ins.SpecSnapshot = map[string]any{}
	}
	ins.SpecSnapshot[servicedeploy.SpecKeyExecutionMode] = servicedeploy.ExecutionModeNative
	if ex := executor.Get(unit, ins.Strategy); ex != nil {
		ins.SpecSnapshot[servicedeploy.SpecKeyExecutionExecutor] = ex.Name()
	}

	if err != nil {
		ins.Status = servicedeploy.DEPLOY_STATUS_FAILED
		ins.Message = err.Error()
		ins.FinishedAt = &now
		if saveErr := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; saveErr != nil {
			return saveErr
		}
		i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployFailed, "原生执行器启动失败", ins.CreateBy)
		return err
	}

	ins.Status = res.Status
	ins.Message = res.Message
	if ins.Status == servicedeploy.DEPLOY_STATUS_RUNNING && ins.StartedAt == nil {
		ins.StartedAt = &now
	}
	if saveErr := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; saveErr != nil {
		return saveErr
	}
	i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
	i.syncUnitInstancesFromK8s(ctx, unit)
	return nil
}

func (i *ServiceDeployServiceImpl) syncFromExecutor(
	ctx context.Context,
	ins *servicedeploy.ServiceDeploy,
	unit *deployunit.DeployUnit,
) (*servicedeploy.ServiceDeploy, error) {
	if ins == nil {
		return nil, nil
	}
	if isTerminalDeployStatus(ins.Status) {
		return ins, nil
	}
	if unit == nil {
		var err error
		unit, err = deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(ins.DeployUnitId))
		if err != nil {
			return ins, err
		}
	}

	res, err := executor.Sync(ctx, &executor.ExecContext{Unit: unit, Deploy: ins})
	if err != nil {
		return nil, err
	}

	changed := false
	now := time.Now()
	if res.Status != "" && res.Status != ins.Status {
		ins.Status = res.Status
		changed = true
	}
	if res.Message != "" && res.Message != ins.Message {
		ins.Message = res.Message
		changed = true
	}
	if res.Done {
		ins.FinishedAt = &now
		if len(ins.Progress.PendingKeys) > 0 {
			ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, ins.Progress.PendingKeys...)
			ins.Progress.PendingKeys = []string{}
		}
		if ins.Progress.TotalWaves > 0 {
			ins.Progress.CurrentWave = ins.Progress.TotalWaves
		}
		changed = true
	}
	if ins.Status == servicedeploy.DEPLOY_STATUS_RUNNING && ins.StartedAt == nil {
		ins.StartedAt = &now
		changed = true
	}

	if !changed {
		i.syncUnitInstancesFromK8s(ctx, unit)
		return ins, nil
	}

	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	i.syncUnitPhaseFromDeploy(ctx, ins.DeployUnitId, ins.Namespace, ins, res.Status == servicedeploy.DEPLOY_STATUS_SUCCESS)
	switch ins.Status {
	case servicedeploy.DEPLOY_STATUS_SUCCESS:
		i.markConfigLiveOnSuccess(ctx, ins)
		i.syncUnitInstancesFromK8s(ctx, unit)
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeploySucceeded, "部署成功", "")
	case servicedeploy.DEPLOY_STATUS_FAILED:
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployFailed, "部署失败", "")
	}
	return ins, nil
}

func (i *ServiceDeployServiceImpl) syncUnitInstancesFromK8s(ctx context.Context, unit *deployunit.DeployUnit) {
	if unit == nil || unit.Platform != deployunit.PLATFORM_K8S {
		return
	}
	_, err := serviceinstance.GetService().SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	})
	if err != nil {
		i.log.Warn().Msgf("sync k8s instances for unit %s: %s", unit.Id, err)
	}
}

func (i *ServiceDeployServiceImpl) shouldUseNativeExecutor(
	ins *servicedeploy.ServiceDeploy,
	unit *deployunit.DeployUnit,
) bool {
	if ins == nil {
		return false
	}
	if ins.IsNativeExecution() {
		return true
	}
	if strings.TrimSpace(ins.PipelineTaskId) != "" {
		return false
	}
	if ins.Status != servicedeploy.DEPLOY_STATUS_PENDING && ins.Status != servicedeploy.DEPLOY_STATUS_RUNNING {
		return false
	}
	return executor.Get(unit, ins.Strategy) != nil
}

func (i *ServiceDeployServiceImpl) buildDiscoveryEnv(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	ins *servicedeploy.ServiceDeploy,
) (map[string]string, error) {
	if unit == nil {
		return nil, nil
	}
	var sess *releasesession.ReleaseSession
	if sid := strings.TrimSpace(ins.ReleaseSessionId); sid != "" {
		var err error
		sess, err = releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        ins.Namespace,
		})
		if err != nil {
			return nil, err
		}
	}
	return discovery.BuildInjectEnv(ctx, unit, sess)
}

func (i *ServiceDeployServiceImpl) describeUnitForDeploy(ctx context.Context, ins *servicedeploy.ServiceDeploy) (*deployunit.DeployUnit, error) {
	req := deployunit.NewDescribeDeployUnitRequest(ins.DeployUnitId)
	req.Namespace = ins.Namespace
	return deployunit.GetService().DescribeDeployUnit(ctx, req)
}
