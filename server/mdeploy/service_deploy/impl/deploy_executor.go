package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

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
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_FAILED)
		ins.Message = err.Error()
		ins.FinishedAt = &now
		if saveErr := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; saveErr != nil {
			return saveErr
		}
		i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
		recordServiceDeployEvent(ctx, ins, unit, deployFailEventType(ins), deployFailEventMessage(ins), ins.CreateBy)
		return err
	}

	ins.ApplyCanonicalStatus(res.Status)
	ins.Message = res.Message
	if rem := strings.TrimSpace(ins.Remark); rem != "" && strings.Contains(rem, "蓝绿") {
		if msg := strings.TrimSpace(res.Message); msg != "" && !strings.Contains(msg, rem) {
			ins.Message = rem + " · " + msg
		} else {
			ins.Message = rem
		}
	}
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_RUNNING && ins.StartedAt == nil {
		ins.StartedAt = &now
	}
	if saveErr := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; saveErr != nil {
		return saveErr
	}
	i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
	i.syncUnitInstancesFromK8s(ctx, unit)
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
		i.maybeSyncBlueGreenWeights(ctx, ins)
		i.maybeSyncPreReleaseBackend(ctx, unit)
	}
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
		// 已成功的部署仍可能 Ready 追赶：同步实例后按副本再写权重
		if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
			if unit == nil {
				var err error
				unit, err = deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(ins.DeployUnitId))
				if err == nil {
					i.syncUnitInstancesFromK8s(ctx, unit)
					i.maybeSyncBlueGreenWeights(ctx, ins)
					i.maybeSyncPreReleaseBackend(ctx, unit)
				}
			} else {
				i.syncUnitInstancesFromK8s(ctx, unit)
				i.maybeSyncBlueGreenWeights(ctx, ins)
				i.maybeSyncPreReleaseBackend(ctx, unit)
			}
		}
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
	if res.Status != "" && servicedeploy.StatusForIntent(ins.EffectiveIntent(), res.Status) != ins.Status {
		ins.ApplyCanonicalStatus(res.Status)
		changed = true
	}
	if res.Message != "" && res.Message != ins.Message {
		ins.Message = res.Message
		if rem := strings.TrimSpace(ins.Remark); rem != "" && strings.Contains(rem, "蓝绿") {
			if !strings.Contains(res.Message, rem) {
				ins.Message = rem + " · " + res.Message
			} else {
				ins.Message = rem
			}
		}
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
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_RUNNING && ins.StartedAt == nil {
		ins.StartedAt = &now
		changed = true
	}

	if !changed {
		i.syncUnitInstancesFromK8s(ctx, unit)
		i.maybeSyncBlueGreenWeights(ctx, ins)
		i.maybeSyncPreReleaseBackend(ctx, unit)
		// **成功态也必须补记「配置上线」** ✓✓
		//
		// 为什么（真实 bug ✓）：本函数上面 changed=false 时会**提前返回** ✗，
		// 而"配置上线"的标记在下方的 `changed` 分支里 ✗ ⇒
		// **部署已经处于成功态、没有状态跃迁的场景（系统组件安装正是这种 ✓）永远标记不上** ✗
		// ⇒ UI 一直显示「已发布未上线 / 已改配置未部署」✗（用户实测 ✓）。
		// 该调用是**幂等**的 ✓（MarkLiveRelease 只写 live_release_no/live_at ✓），
		// 因此两个分支都补一次是安全且必要的 ✓。
		if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
			i.markConfigLiveOnSuccess(ctx, ins)
		}
		return ins, nil
	}

	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	i.syncUnitPhaseFromDeploy(ctx, ins.DeployUnitId, ins.Namespace, ins, servicedeploy.CanonicalStatus(res.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS)
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
		i.markConfigLiveOnSuccess(ctx, ins)
		i.syncUnitInstancesFromK8s(ctx, unit)
		i.maybeSyncBlueGreenWeights(ctx, ins)
		i.maybeSyncPreReleaseBackend(ctx, unit)
	}
	recordDeployTerminalEvent(ctx, ins, unit)
	return ins, nil
}

func (i *ServiceDeployServiceImpl) maybeSyncBlueGreenWeights(ctx context.Context, ins *servicedeploy.ServiceDeploy) {
	if ins == nil || servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_SUCCESS {
		return
	}
	sid := strings.TrimSpace(ins.ReleaseSessionId)
	if sid == "" {
		return
	}
	if err := releasesession.GetService().SyncBlueGreenWeightsAfterDeploy(ctx, ins.Namespace, sid, ins.CreateBy); err != nil {
		i.log.Warn().Err(err).Str("deploy_id", ins.Id).Msg("sync blue_green weights after deploy")
	}
}

func (i *ServiceDeployServiceImpl) maybeSyncPreReleaseBackend(ctx context.Context, unit *deployunit.DeployUnit) {
	if unit == nil || !deployunit.IsPreReleaseUnit(unit) {
		return
	}
	synced, err := deployunit.GetService().SyncPreReleaseBackend(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	})
	if err != nil {
		i.log.Warn().Err(err).Str("unit_id", unit.Id).Msg("sync pre-release backend_ref")
		return
	}
	if synced != nil {
		unit = synced
	}
	i.maybePublishPreReleaseRoute(ctx, unit)
}

func (i *ServiceDeployServiceImpl) maybePublishPreReleaseRoute(ctx context.Context, unit *deployunit.DeployUnit) {
	if unit == nil || !deployunit.IsPreReleaseUnit(unit) {
		return
	}
	if unit.TrafficBinding == nil || strings.TrimSpace(unit.TrafficBinding.BackendRef) == "" {
		return
	}
	route := traffic.BuildRouteContext(unit.Namespace, unit.ServiceId, unit.EnvironmentId, unit.LaneId, []*deployunit.DeployUnit{unit})
	route.ReleaseTag = apprelease.LookupPreChainTag(ctx, unit.Namespace, unit.ServiceId, unit.EnvironmentId)
	if err := traffic.ExecuteEnsurePreRelease(ctx, route); err != nil {
		i.log.Warn().Err(err).Str("unit_id", unit.Id).Msg("publish pre-release gateway route")
	}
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
	if servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_PENDING && servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_RUNNING {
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
		sess = apprelease.RefreshPreSessionReleaseTag(ctx, sess)
	}
	env, err := discovery.BuildInjectEnv(ctx, unit, sess)
	if err != nil {
		return nil, err
	}
	return mergeEffectiveConfigEnv(ctx, ins, env)
}

func mergeEffectiveConfigEnv(ctx context.Context, ins *servicedeploy.ServiceDeploy, env map[string]string) (map[string]string, error) {
	if ins == nil {
		return env, nil
	}
	// 回滚且无配置发布号：不叠 live 配置，只用目标快照已注入的环境。
	if ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK &&
		(ins.ConfigReleaseNo == nil || *ins.ConfigReleaseNo == 0) {
		return env, nil
	}
	req := &deployconfig.PreviewEffectiveConfigRequest{
		DeployUnitId: ins.DeployUnitId,
		Namespace:    ins.Namespace,
		MaskSecret:   false,
	}
	if ins.ConfigReleaseNo != nil && *ins.ConfigReleaseNo > 0 {
		relNo := *ins.ConfigReleaseNo
		req.ReleaseNo = &relNo
	}
	eff, err := deployconfig.GetService().PreviewEffectiveConfig(ctx, req)
	if err != nil {
		return nil, err
	}
	if eff == nil || len(eff.Env) == 0 {
		return env, nil
	}
	if env == nil {
		env = map[string]string{}
	}
	for k, v := range eff.Env {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		env[key] = v
	}
	return env, nil
}

func (i *ServiceDeployServiceImpl) describeUnitForDeploy(ctx context.Context, ins *servicedeploy.ServiceDeploy) (*deployunit.DeployUnit, error) {
	req := deployunit.NewDescribeDeployUnitRequest(ins.DeployUnitId)
	req.Namespace = ins.Namespace
	return deployunit.GetService().DescribeDeployUnit(ctx, req)
}
