package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ServiceDeployServiceImpl) CreateServiceDeploy(ctx context.Context, in *servicedeploy.CreateServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	descReq := deployunit.NewDescribeDeployUnitRequest(in.DeployUnitId)
	descReq.Namespace = in.Namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" && unit.Namespace != ns {
		return nil, exception.NewNotFound("deploy unit %s not found", in.DeployUnitId)
	}
	if in.Namespace == "" {
		in.Namespace = unit.Namespace
	}
	if in.ArtifactRef == "" {
		in.ArtifactRef = unit.WorkloadSpec.ArtifactRef
	}

	if in.RollbackFromDeployId != "" {
		in.DeployIntent = servicedeploy.DEPLOY_INTENT_ROLLBACK
		in.DeploySource = string(deploycontrol.DEPLOY_SOURCE_ROLLBACK)
	}

	artDigest, artPlatform, artVariant, artSlot, targetArch, err := i.resolveArtifactSelection(ctx, unit, in)
	if err != nil {
		return nil, err
	}
	if in.DeployIntent == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		if pinned := strings.TrimSpace(in.PinArtifactDigest); pinned != "" {
			artDigest = pinned
		} else {
			return nil, exception.NewBadRequest("该记录没有钉住的制品 digest，不能作为回滚目标")
		}
	}
	if in.DeployIntent != servicedeploy.DEPLOY_INTENT_ROLLBACK && !in.IsScaleOnly() {
		if err := i.requireArtifactQualityGate(ctx, unit, in); err != nil {
			return nil, err
		}
	}

	if err := i.requireDeployableEnvironment(ctx, unit); err != nil {
		return nil, err
	}
	if err := i.requireDeployControl(ctx, unit, in); err != nil {
		return nil, err
	}
	if in.DeployIntent != servicedeploy.DEPLOY_INTENT_ROLLBACK && !in.IsScaleOnly() {
		if err := i.requireConfigPolicy(ctx, unit, in); err != nil {
			return nil, err
		}
	}
	if err := i.requireNoActiveDeployOnUnit(ctx, unit.Id); err != nil {
		return nil, err
	}

	if in.DeployIntent != servicedeploy.DEPLOY_INTENT_ROLLBACK && !in.IsScaleOnly() {
		if rev := i.tryLoadConfigReleaseNo(ctx, in.DeployUnitId, in.Namespace); rev != nil {
			in.ConfigReleaseNo = rev
			in.ConfigRevision = rev
		}
	}

	in.StrategySpec = servicedeploy.NormalizeStrategySpec(in.Strategy, &in.StrategySpec)

	ins := servicedeploy.NewServiceDeploy(in.CreateServiceDeploySpec)
	copyDeployDims(ins, unit)
	ins.SpecSnapshot = map[string]any{
		"strategy":           in.Strategy,
		"strategy_spec":      in.StrategySpec,
		"artifact_id":        in.ArtifactId,
		"artifact_ref":       in.ArtifactRef,
		"artifact_tag":       in.ArtifactTag,
		"artifact_digest":    artDigest,
		"artifact_platform":  artPlatform,
		"artifact_variant":   artVariant,
		"artifact_slot":      artSlot,
		"target_platform":    targetArch,
		"platform":           unit.Platform,
		"kind":               unit.Kind,
		"env_name":           unit.EnvName,
		"exposure":           unit.Exposure,
		"deploy_source":      in.DeploySource,
		"blueprint_run_id":   in.BlueprintRunId,
		"breakglass_reason":  in.BreakglassReason,
		"release_session_id": in.ReleaseSessionId,
	}
	if in.ScaleOnly {
		ins.SpecSnapshot[servicedeploy.SpecKeyScaleOnly] = true
	}
	if in.DeployIntent == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		// 回滚禁止用 live 预览填 ConfigSnapshot（空 Pin 也不回落 live）
		if len(in.PinConfigSnapshot) > 0 {
			ins.ConfigSnapshot = cloneMapAny(in.PinConfigSnapshot)
		} else {
			ins.ConfigSnapshot = map[string]any{}
		}
		if in.ConfigReleaseNo != nil {
			ins.ConfigSnapshot["release_no"] = *in.ConfigReleaseNo
		}
	} else {
		ins.ConfigSnapshot = i.buildConfigSnapshot(ctx, in.DeployUnitId, in.Namespace, in.ConfigRevision)
	}
	ins.Progress = i.initProgress(ctx, unit, in)
	ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PENDING)

	templateID := servicedeploy.ResolvePipelineTemplateID(unit, in.Strategy, in.PipelineId)
	path, pipelineTpl := executor.ResolveExecutionPath(unit, in.Strategy, in.PipelineId, templateID)
	switch path {
	case executor.PathNative:
		ins.Message = "awaiting native executor"
	case executor.PathPipeline:
		ins.Message = "awaiting pipeline"
		ins.PipelineId = pipelineTpl
	default:
		ins.Message = "no execution path available"
	}

	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}

	i.patchUnitWorkload(ctx, unit, in)
	i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)

	recordServiceDeployEvent(ctx, ins, unit, deployCreateEventType(ins), deployCreateEventMessage(ins), in.CreateBy)

	switch path {
	case executor.PathNative:
		if err := i.runNativeExecutor(ctx, ins, unit); err != nil {
			return ins, nil
		}
		// **原生执行器成功：统一在此标记配置上线** ✓✓
		//
		// 为什么放在这里（真实 bug + 设计收口 ✓）：
		//  · 原来只有**状态推进回调**里才标记 ✗ ⇒ "创建即成功/无状态跃迁"的调用方
		//    （系统组件安装 ✓ 正是）永远标记不上 ⇒ `live_release_no` 恒为 0 ✗
		//    ⇒ UI 长期显示「已发布未上线 / 已改配置未部署」✗（用户实测 ✓）；
		//  · 而且**部署入口只有这一个** ✓ ⇒ 逻辑放这里，所有调用方自动一致 ✓，
		//    不必（也不该 ✗）让组件安装再写一份 ✓。
		i.markConfigLiveOnSuccess(ctx, ins)
		return ins, nil
	case executor.PathPipeline:
		if pipelineTpl == "" {
			ins.Message = "pipeline execution requested but no template resolved; set pipeline_id or annotation mdeploy.io/pipeline_template_id"
			i.applyManualStrategyGate(ins)
			_ = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error
			i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
			return ins, nil
		}
		if err := i.bindAndRunPipeline(ctx, ins, unit); err != nil {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_FAILED)
			ins.Message = err.Error()
			now := time.Now()
			ins.FinishedAt = &now
			ins.UpdateAt = &now
			_ = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error
			i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
			recordServiceDeployEvent(ctx, ins, unit, deployFailEventType(ins), deployFailEventMessage(ins), in.CreateBy)
			return ins, nil
		}
		i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
		return ins, nil
	default:
		ins.Message = "no native executor and no pipeline template; for k8s/deployment configure kubernetes facility or set mdeploy.io/pipeline_template_id"
		i.applyManualStrategyGate(ins)
		_ = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error
		i.syncUnitPhaseFromDeploy(ctx, unit.Id, unit.Namespace, ins, false)
		return ins, nil
	}
}

func deployCreateEventType(ins *servicedeploy.ServiceDeploy) string {
	if ins != nil && ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return event.TypeServiceDeployRollback
	}
	return event.TypeServiceDeployCreated
}

func deployCreateEventMessage(ins *servicedeploy.ServiceDeploy) string {
	if ins != nil && ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return "发起部署回滚"
	}
	return "发起部署"
}

func deployFailEventType(ins *servicedeploy.ServiceDeploy) string {
	if ins != nil && ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return event.TypeServiceDeployRollbackFailed
	}
	return event.TypeServiceDeployFailed
}

func deployFailEventMessage(ins *servicedeploy.ServiceDeploy) string {
	if ins != nil && ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		return "回滚启动失败"
	}
	return "部署启动失败"
}

func cloneMapAny(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

func recordDeployTerminalEvent(ctx context.Context, ins *servicedeploy.ServiceDeploy, unit *deployunit.DeployUnit) {
	if ins == nil || !isTerminalDeployStatus(ins.Status) {
		return
	}
	rb := ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK
	switch servicedeploy.CanonicalStatus(ins.Status) {
	case servicedeploy.DEPLOY_STATUS_SUCCESS:
		if rb {
			recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployRollbackSucceeded, "回滚成功", "")
			return
		}
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeploySucceeded, "部署成功", "")
	case servicedeploy.DEPLOY_STATUS_FAILED:
		if rb {
			recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployRollbackFailed, "回滚失败", "")
			return
		}
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployFailed, "部署失败", "")
	case servicedeploy.DEPLOY_STATUS_CANCELLED:
		if rb {
			recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployRollbackCancelled, "回滚已取消", "")
			return
		}
		recordServiceDeployEvent(ctx, ins, unit, event.TypeServiceDeployCancelled, "部署已取消", "")
	}
}

func recordServiceDeployEvent(ctx context.Context, ins *servicedeploy.ServiceDeploy, unit *deployunit.DeployUnit, typ, msg, operator string) {
	if ins == nil {
		return
	}
	name := ins.Id
	ns := ins.Namespace
	unitID := ins.DeployUnitId
	envID := ""
	if unit != nil {
		if unit.Name != "" {
			name = unit.Name
		}
		if ns == "" {
			ns = unit.Namespace
		}
		if unitID == "" {
			unitID = unit.Id
		}
		envID = unit.EnvironmentId
	}
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType(typ).
		SetResourceKind(event.ResourceKindServiceDeploy).
		SetResourceName(name).
		SetMessage(msg).
		SetOperator(operator).
		SetLabel(event.LabelDeployUnitID, unitID).
		SetLabel(event.LabelServiceDeployID, ins.Id)
	if envID != "" {
		spec.SetLabel(event.LabelEnvironmentID, envID)
	}
	event.Record(ctx, spec)
}

func (i *ServiceDeployServiceImpl) bindAndRunPipeline(ctx context.Context, ins *servicedeploy.ServiceDeploy, unit *deployunit.DeployUnit) error {
	tpl, err := template.GetService().DescribeTemplate(ctx, template.NewDescribeTemplateRequest(ins.PipelineId))
	if err != nil {
		return fmt.Errorf("describe pipeline template %s: %w", ins.PipelineId, err)
	}

	digest := ""
	if ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
		digest = ins.SnapshotDigest()
	}
	paramOverlay := map[string]any{
		"artifact_id":       ins.ArtifactId,
		"artifact_ref":      ins.ArtifactRef,
		"artifact_tag":      ins.ArtifactTag,
		"artifact_digest":   ins.SpecSnapshot["artifact_digest"],
		"artifact_platform": ins.SpecSnapshot["artifact_platform"],
		"target_platform":   ins.SpecSnapshot["target_platform"],
		"deploy_unit_id":    ins.DeployUnitId,
		"service_deploy_id": ins.Id,
		"strategy":          string(ins.Strategy),
		"env_name":          unit.EnvName,
		"platform":          string(unit.Platform),
		"kind":              string(unit.Kind),
		"image":             executor.PinnedImage(ins.ArtifactRef, ins.ArtifactTag, digest),
	}
	if ins.ConfigReleaseNo != nil {
		paramOverlay["config_release_no"] = deployconfig.FormatReleaseNo(ins.ConfigReleaseNo)
	}
	if ins.ConfigRevision != nil {
		paramOverlay["config_revision"] = deployconfig.FormatRevision(ins.ConfigRevision)
	}
	previewReq := &deployconfig.PreviewEffectiveConfigRequest{
		DeployUnitId: ins.DeployUnitId,
		Namespace:    ins.Namespace,
		MaskSecret:   false,
	}
	skipLiveConfig := ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK &&
		(ins.ConfigReleaseNo == nil || *ins.ConfigReleaseNo == 0)
	if !skipLiveConfig {
		if ins.ConfigReleaseNo != nil && *ins.ConfigReleaseNo > 0 {
			relNo := *ins.ConfigReleaseNo
			previewReq.ReleaseNo = &relNo
		}
		eff, err := deployconfig.GetService().PreviewEffectiveConfig(ctx, previewReq)
		if err == nil && eff != nil {
			for k, v := range eff.PipelineInjectParams() {
				paramOverlay[k] = v
			}
		}
	}
	for k, v := range unit.Exposure.PipelineInjectParams() {
		paramOverlay[k] = v
	}
	if unit.Target.K8sNamespace != "" {
		paramOverlay["k8s_namespace"] = unit.Target.K8sNamespace
	}
	unit.Target.Normalize()
	if ref := unit.Target.EffectiveFacilityRef(); ref != "" {
		paramOverlay["facility_ref"] = ref
		paramOverlay["cluster_ref"] = ref // 兼容旧 Pipeline Job
	}
	if pool := unit.Target.EffectiveFacilityPool(); pool != "" {
		paramOverlay["facility_pool"] = pool
		paramOverlay["cluster_pool"] = pool
	}

	agentLabel := map[string]string{}
	if unit.EnvName != "" {
		agentLabel["env_name"] = unit.EnvName
	}

	runReq, err := template.ExpandToRunPipelineRequest(ctx, tpl, &template.ExpandOptions{
		ParamOverlay: paramOverlay,
		LabelOverlay: map[string]string{
			"service_deploy_id": ins.Id,
			"deploy_unit_id":    ins.DeployUnitId,
			"strategy":          string(ins.Strategy),
		},
		Namespace:   ins.Namespace,
		Description: fmt.Sprintf("deploy %s → %s", unit.Name, ins.ArtifactTag),
		AgentLabel:  agentLabel,
	})
	if err != nil {
		return fmt.Errorf("expand pipeline template: %w", err)
	}
	runReq.TriggerSource = pipeline.TRIGGER_SOURCE_DEPLOY
	runReq.TriggerRefId = ins.Id

	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return fmt.Errorf("run pipeline: %w", err)
	}

	now := time.Now()
	ins.PipelineTaskId = pt.Id
	ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_RUNNING)
	ins.StartedAt = &now
	ins.UpdateAt = &now
	ins.Message = "pipeline started"

	// 蓝绿：闲置色已开始发布，若需确认切流则进入 paused（wave=1）
	if ins.Strategy == servicedeploy.STRATEGY_BLUE_GREEN {
		ins.Progress.CurrentWave = 1
		ins.Message = "idle color publishing via pipeline"
		if ins.StrategySpec.BlueGreen != nil && ins.StrategySpec.BlueGreen.SwitchRequiresApprove {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
			ins.Message = "awaiting traffic switch approval (advance: switch_traffic)"
		}
	}
	// 金丝雀：启动后进入第一步，若需逐步确认则 paused
	if ins.Strategy == servicedeploy.STRATEGY_CANARY {
		ins.Progress.CurrentWave = 1
		weight := 10
		if ins.StrategySpec.Canary != nil {
			weight = ins.StrategySpec.Canary.StepWeight(1)
		}
		ins.Progress.CanaryWeight = weight
		ins.Message = fmt.Sprintf("canary step 1 weight=%d%%", weight)
		if ins.StrategySpec.Canary != nil && ins.StrategySpec.Canary.RequiresApprovePerStep {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
			ins.Message = fmt.Sprintf("awaiting canary promote (weight=%d%%)", weight)
		}
	}
	// sequential：批次间暂停则等人工推进
	if ins.Strategy == servicedeploy.STRATEGY_SEQUENTIAL &&
		ins.StrategySpec.Sequential != nil &&
		ins.StrategySpec.Sequential.PauseBetweenBatches {
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
		ins.Message = "awaiting first batch advance (continue_batch)"
	}

	return datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error
}

func (i *ServiceDeployServiceImpl) buildConfigSnapshot(ctx context.Context, deployUnitId, ns string, rev *uint64) map[string]any {
	out := map[string]any{}
	if rev != nil {
		out["revision"] = *rev
	}
	eff, err := deployconfig.GetService().PreviewEffectiveConfig(ctx, &deployconfig.PreviewEffectiveConfigRequest{
		DeployUnitId: deployUnitId,
		Namespace:    ns,
		MaskSecret:   true,
	})
	if err != nil || eff == nil {
		out["preview_error"] = "unavailable"
		return out
	}
	out["env"] = eff.Env
	files := map[string]int{}
	for path, blob := range eff.Files {
		n := 0
		if blob != nil {
			n = len(blob.Content)
			if n == 0 {
				n = len(blob.ContentText)
			}
		}
		files[path] = n
	}
	out["files"] = files
	out["secret_env_keys"] = eff.SecretEnvKeys
	return out
}

func (i *ServiceDeployServiceImpl) initProgress(ctx context.Context, unit *deployunit.DeployUnit, in *servicedeploy.CreateServiceDeployRequest) servicedeploy.DeployProgress {
	progress := servicedeploy.DeployProgress{
		CompletedKeys: []string{},
		FailedKeys:    []string{},
		PendingKeys:   []string{},
	}

	keys := i.listInstanceKeys(ctx, unit.Id, unit.Namespace)
	if len(keys) == 0 {
		// 无实例时用期望副本占位 key，便于 sequential 账本
		n := 1
		if unit.WorkloadSpec.Replicas != nil && *unit.WorkloadSpec.Replicas > 0 {
			n = *unit.WorkloadSpec.Replicas
		} else if unit.DesiredReplicas > 0 {
			n = unit.DesiredReplicas
		}
		for idx := 0; idx < n; idx++ {
			keys = append(keys, fmt.Sprintf("replica-%d", idx))
		}
	}

	switch in.Strategy {
	case servicedeploy.STRATEGY_SEQUENTIAL:
		batch := 1
		if in.StrategySpec.Sequential != nil && in.StrategySpec.Sequential.BatchSize > 0 {
			batch = in.StrategySpec.Sequential.BatchSize
		}
		if targets := in.StrategySpec.Sequential; targets != nil && len(targets.TargetInstanceKeys) > 0 {
			keys = append([]string{}, targets.TargetInstanceKeys...)
		}
		progress.PendingKeys = keys
		progress.TotalWaves = int(math.Ceil(float64(len(keys)) / float64(batch)))
		progress.CurrentWave = 0
	case servicedeploy.STRATEGY_BLUE_GREEN:
		bg := in.StrategySpec.BlueGreen
		progress.CurrentColor = string(servicedeploy.COLOR_BLUE)
		progress.TargetColor = string(servicedeploy.COLOR_GREEN)
		if bg != nil {
			if bg.ActiveColor != "" {
				progress.CurrentColor = bg.ActiveColor.String()
			}
			progress.TargetColor = bg.IdleColor().String()
		}
		progress.PendingKeys = keys
		progress.TotalWaves = 2 // 1=发布闲置色 2=切流
		progress.CurrentWave = 0
	case servicedeploy.STRATEGY_CANARY:
		steps := 1
		if in.StrategySpec.Canary != nil && len(in.StrategySpec.Canary.Steps) > 0 {
			steps = len(in.StrategySpec.Canary.Steps)
		}
		progress.PendingKeys = keys
		progress.TotalWaves = steps
		progress.CurrentWave = 0
		progress.CanaryWeight = 0
	default: // rolling / recreate / custom
		progress.PendingKeys = keys
		progress.TotalWaves = 1
		progress.CurrentWave = 1
	}
	return progress
}

func (i *ServiceDeployServiceImpl) applyManualStrategyGate(ins *servicedeploy.ServiceDeploy) {
	switch ins.Strategy {
	case servicedeploy.STRATEGY_BLUE_GREEN:
		ins.Progress.CurrentWave = 1
		if ins.StrategySpec.BlueGreen != nil && ins.StrategySpec.BlueGreen.SwitchRequiresApprove {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
			ins.Message = ins.Message + "; awaiting traffic switch"
		}
	case servicedeploy.STRATEGY_CANARY:
		ins.Progress.CurrentWave = 1
		weight := 10
		if ins.StrategySpec.Canary != nil {
			weight = ins.StrategySpec.Canary.StepWeight(1)
		}
		ins.Progress.CanaryWeight = weight
		if ins.StrategySpec.Canary != nil && ins.StrategySpec.Canary.RequiresApprovePerStep {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
			ins.Message = fmt.Sprintf("%s; awaiting canary promote (weight=%d%%)", ins.Message, weight)
		}
	case servicedeploy.STRATEGY_SEQUENTIAL:
		if ins.StrategySpec.Sequential != nil && ins.StrategySpec.Sequential.PauseBetweenBatches {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
			ins.Message = ins.Message + "; awaiting batch advance"
		}
	}
}

func (i *ServiceDeployServiceImpl) listInstanceKeys(ctx context.Context, deployUnitId, ns string) []string {
	req := serviceinstance.NewQueryServiceInstanceRequest()
	req.DeployUnitId = deployUnitId
	req.Namespace = ns
	req.PageRequest.PageSize = 500
	req.PageRequest.PageNumber = 1
	set, err := serviceinstance.GetService().QueryServiceInstance(ctx, req)
	if err != nil || set == nil {
		return nil
	}
	keys := make([]string, 0, len(set.Items))
	for _, item := range set.Items {
		if item == nil {
			continue
		}
		keys = append(keys, item.InstanceKey)
	}
	return keys
}

func (i *ServiceDeployServiceImpl) patchUnitWorkload(ctx context.Context, unit *deployunit.DeployUnit, in *servicedeploy.CreateServiceDeployRequest) {
	if unit == nil || in == nil || in.IsConfigOnlyDeploy() || in.IsScaleOnly() {
		return
	}
	ws := unit.WorkloadSpec
	ws.ArtifactId = in.ArtifactId
	ws.ArtifactRef = in.ArtifactRef
	ws.ArtifactTag = in.ArtifactTag
	unit.WorkloadSpec = ws
	raw, err := json.Marshal(ws)
	if err != nil {
		i.log.Warn().Msgf("patch unit workload marshal failed: %s", err)
		return
	}
	now := time.Now()
	err = datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("id = ?", unit.Id).
		Updates(map[string]any{
			"workload_spec": string(raw),
			"update_at":     &now,
			"update_by":     in.CreateBy,
		}).Error
	if err != nil {
		i.log.Warn().Msgf("patch unit workload failed: %s", err)
	}
}

// resolveArtifactSelection 展开 artifact_id，并按目标架构校验（vm 强制）。
func (i *ServiceDeployServiceImpl) resolveArtifactSelection(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	in *servicedeploy.CreateServiceDeployRequest,
) (digest, artPlatform, variant, slot, targetArch string, err error) {
	unit.Target.Normalize()
	targetArch = strings.TrimSpace(unit.Target.CpuArch)

	if unit.Platform == deployunit.PLATFORM_VM && targetArch == "" {
		return "", "", "", "", "", exception.NewBadRequest("vm 部署单元未配置目标架构 (target.cpu_arch)，无法选择制品；请先在部署单元投放目标中填写架构")
	}

	if in.IsConfigOnlyDeploy() {
		ws := unit.WorkloadSpec
		if strings.TrimSpace(in.ArtifactId) == "" {
			in.ArtifactId = ws.ArtifactId
			in.ArtifactRef = ws.ArtifactRef
			in.ArtifactTag = ws.ArtifactTag
		}
		if strings.TrimSpace(in.ArtifactId) == "" && strings.TrimSpace(in.ArtifactTag) == "" {
			return "", "", "", "", "", exception.NewBadRequest("config-only deploy requires unit workload_spec to have a live artifact")
		}
	}

	if in.IsScaleOnly() {
		// 仅扩缩：不解析/不更换制品
		return "", "", "", "", targetArch, nil
	}

	if aid := strings.TrimSpace(in.ArtifactId); aid != "" {
		art, e := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(aid))
		if e != nil {
			return "", "", "", "", "", exception.NewBadRequest("artifact %s: %s", aid, e)
		}
		if art.ServiceId != unit.ServiceId {
			return "", "", "", "", "", exception.NewBadRequest("artifact service_id mismatch: artifact=%s unit=%s", art.ServiceId, unit.ServiceId)
		}
		if art.EnvironmentId != unit.EnvironmentId {
			return "", "", "", "", "", exception.NewBadRequest("artifact environment_id mismatch: artifact=%s unit=%s", art.EnvironmentId, unit.EnvironmentId)
		}
		if !artifact.IsDeployable(art) {
			return "", "", "", "", "", exception.NewBadRequest("artifact %s is not deployable (status=%s digest=%s)", art.Id, art.Status, art.Digest)
		}
		if targetArch != "" && !artifactPlatformMatch(art.Platform, targetArch) {
			return "", "", "", "", "", exception.NewBadRequest("artifact platform %q does not match target arch %q", art.Platform, targetArch)
		}
		in.ArtifactId = art.Id
		// 有制品 Id 时以 URI 为准拼仓库路径；短 repository 会丢掉 registry 主机导致 ErrImagePull。
		if repo := executor.ArtifactRepository(art.URI, art.Repository); repo != "" {
			in.ArtifactRef = repo
		}
		if in.ArtifactTag == "" {
			in.ArtifactTag = art.Tag
		}
		if in.ArtifactTag == "" && art.Digest != "" {
			in.ArtifactTag = art.Digest
		}
		now := time.Now()
		_ = datasource.DBFromCtx(ctx).Model(&artifact.AppArtifact{}).Where("id = ?", art.Id).
			Updates(map[string]any{"last_selected_at": &now}).Error
		return art.Digest, art.Platform, art.Variant, art.Slot, targetArch, nil
	}

	if strings.TrimSpace(in.ArtifactTag) == "" {
		return "", "", "", "", "", exception.NewBadRequest("artifact_tag or artifact_id is required")
	}
	return "", "", "", "", targetArch, nil
}

func artifactPlatformMatch(artPlatform, required string) bool {
	artPlatform = strings.TrimSpace(artPlatform)
	required = strings.TrimSpace(required)
	if required == "" {
		return true
	}
	// 目标为 multi：任意具体架构或 multi 均可
	if strings.EqualFold(required, artifact.PLATFORM_MULTI) {
		return artPlatform != ""
	}
	if artPlatform == "" {
		return false
	}
	if artPlatform == artifact.PLATFORM_MULTI {
		return true
	}
	return strings.EqualFold(artPlatform, required)
}

// requireArtifactQualityGate 环境 on_fail=block 且评估未通过时拒绝创建部署。
// 仅有 artifact_id 时评估；纯 tag 旧路径跳过（无法绑定证据）。
func (i *ServiceDeployServiceImpl) requireArtifactQualityGate(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	in *servicedeploy.CreateServiceDeployRequest,
) error {
	if unit == nil || in == nil {
		return nil
	}
	aid := strings.TrimSpace(in.ArtifactId)
	if aid == "" {
		return nil
	}
	eval, err := artifact.GetService().EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
		ArtifactId:    aid,
		EnvironmentId: unit.EnvironmentId,
		Namespace:     unit.Namespace,
	})
	if err != nil {
		return exception.NewBadRequest("质量门禁评估失败: %s", err)
	}
	if eval == nil || !eval.Blocked {
		return nil
	}
	return exception.NewBadRequest("%s", formatQualityGateBlockMessage(eval))
}

func formatQualityGateBlockMessage(eval *artifact.ArtifactQualityEval) string {
	var b strings.Builder
	b.WriteString("质量门禁阻断部署")
	if eval.Criticality != "" {
		fmt.Fprintf(&b, "（档位=%s", eval.Criticality)
		if eval.ProfileName != "" {
			fmt.Fprintf(&b, " · %s", eval.ProfileName)
		}
		b.WriteString("）")
	}
	b.WriteString("：")
	if len(eval.Reasons) == 0 {
		b.WriteString("未通过阈值校验")
		return b.String()
	}
	parts := make([]string, 0, len(eval.Reasons))
	for _, r := range eval.Reasons {
		p := string(r.Kind)
		if r.Message != "" {
			p += "=" + r.Message
		}
		if r.Actual != "" && r.Expected != "" {
			p += fmt.Sprintf("（实际 %s / 期望 %s）", r.Actual, r.Expected)
		}
		parts = append(parts, p)
	}
	b.WriteString(strings.Join(parts, "; "))
	return b.String()
}

func (i *ServiceDeployServiceImpl) AdvanceServiceDeploy(ctx context.Context, in *servicedeploy.AdvanceServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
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
	if servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_PAUSED && servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_RUNNING {
		return nil, exception.NewBadRequest("deploy %s is not paused or running", ins.Id)
	}

	switch in.Action {
	case servicedeploy.ADVANCE_SWITCH_TRAFFIC:
		return nil, exception.NewBadRequest("switch_traffic is deprecated on ServiceDeploy; use ReleaseSession action switch_traffic")
	case servicedeploy.ADVANCE_PROMOTE_CANARY:
		return nil, exception.NewBadRequest("promote_canary is deprecated on ServiceDeploy; use ReleaseSession action promote_weight")
	case servicedeploy.ADVANCE_CONTINUE_BATCH, servicedeploy.ADVANCE_RESUME:
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_RUNNING)
		if ins.StartedAt == nil {
			now := time.Now()
			ins.StartedAt = &now
		}
		if ins.Strategy == servicedeploy.STRATEGY_SEQUENTIAL {
			i.advanceSequentialBatch(ins)
		}
	default:
		return nil, exception.NewBadRequest("unsupported advance action: %s", in.Action)
	}

	if remark := strings.TrimSpace(in.Remark); remark != "" {
		ins.Message = remark
	}
	now := time.Now()
	ins.UpdateAt = &now

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ServiceDeployServiceImpl) advanceSequentialBatch(ins *servicedeploy.ServiceDeploy) {
	batch := 1
	pause := false
	if ins.StrategySpec.Sequential != nil {
		if ins.StrategySpec.Sequential.BatchSize > 0 {
			batch = ins.StrategySpec.Sequential.BatchSize
		}
		pause = ins.StrategySpec.Sequential.PauseBetweenBatches
	}
	pending := ins.Progress.PendingKeys
	if len(pending) == 0 {
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
		now := time.Now()
		ins.FinishedAt = &now
		ins.Message = "all batches completed"
		return
	}
	n := batch
	if n > len(pending) {
		n = len(pending)
	}
	moved := pending[:n]
	ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, moved...)
	ins.Progress.PendingKeys = pending[n:]
	ins.Progress.CurrentWave++
	if len(ins.Progress.PendingKeys) == 0 {
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
		now := time.Now()
		ins.FinishedAt = &now
		ins.Message = "all batches completed"
		return
	}
	if pause {
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
		ins.Message = fmt.Sprintf("paused after wave %d", ins.Progress.CurrentWave)
	}
}

func (i *ServiceDeployServiceImpl) advanceCanaryStep(ins *servicedeploy.ServiceDeploy) {
	next := ins.Progress.CurrentWave + 1
	if next > ins.Progress.TotalWaves {
		ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, ins.Progress.PendingKeys...)
		ins.Progress.PendingKeys = []string{}
		ins.Progress.CanaryWeight = 100
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
		now := time.Now()
		ins.FinishedAt = &now
		ins.Message = "canary completed (100%)"
		return
	}
	ins.Progress.CurrentWave = next
	weight := 100
	if ins.StrategySpec.Canary != nil {
		weight = ins.StrategySpec.Canary.StepWeight(next)
	}
	ins.Progress.CanaryWeight = weight
	ins.Message = fmt.Sprintf("canary promoted to weight=%d%% (step %d/%d)",
		weight, next, ins.Progress.TotalWaves)
	if next >= ins.Progress.TotalWaves {
		ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, ins.Progress.PendingKeys...)
		ins.Progress.PendingKeys = []string{}
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
		now := time.Now()
		ins.FinishedAt = &now
		ins.Message = "canary completed"
		return
	}
	if ins.StrategySpec.Canary != nil && ins.StrategySpec.Canary.RequiresApprovePerStep {
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_PAUSED)
		ins.Message = fmt.Sprintf("awaiting next canary promote (current weight=%d%%)", weight)
	}
}

func (i *ServiceDeployServiceImpl) advanceBlueGreenSwitch(ins *servicedeploy.ServiceDeploy) {
	old := strings.TrimSpace(ins.Progress.CurrentColor)
	target := i.nextTrafficColor(ins)
	ins.Progress.CurrentColor = target
	ins.Progress.TargetColor = old
	ins.Progress.CurrentWave = 2
	ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, ins.Progress.PendingKeys...)
	ins.Progress.PendingKeys = []string{}
	ins.Message = "traffic switched to " + target
	if ins.StrategySpec.BlueGreen != nil {
		ins.StrategySpec.BlueGreen.ActiveColor = servicedeploy.DEPLOY_COLOR(target)
		ins.StrategySpec.BlueGreen.TargetColor = servicedeploy.DEPLOY_COLOR(old)
	}
	ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
	now := time.Now()
	ins.FinishedAt = &now
	if ins.StrategySpec.BlueGreen != nil && ins.StrategySpec.BlueGreen.AutoRetireOld {
		ins.Message = ins.Message + "; old color marked for retire"
	}
}

func (i *ServiceDeployServiceImpl) CancelServiceDeploy(ctx context.Context, in *servicedeploy.CancelServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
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
	if isTerminalDeployStatus(ins.Status) {
		return nil, exception.NewBadRequest("deploy %s is already terminal", ins.Id)
	}

	ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_CANCELLED)
	if remark := strings.TrimSpace(in.Remark); remark != "" {
		ins.Message = remark
	} else {
		ins.Message = "cancelled"
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.FinishedAt = &now

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	i.syncUnitPhaseFromDeploy(ctx, ins.DeployUnitId, ins.Namespace, ins, false)
	recordDeployTerminalEvent(ctx, ins, nil)
	return ins, nil
}

func (i *ServiceDeployServiceImpl) RollbackServiceDeploy(ctx context.Context, in *servicedeploy.RollbackServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
	return nil, exception.NewBadRequest("RollbackServiceDeploy 已废弃：请使用 RollbackDeployUnit（POST /deploy_unit/{id}/rollback）")
}

func (i *ServiceDeployServiceImpl) QueryServiceDeploy(ctx context.Context, in *servicedeploy.QueryServiceDeployRequest) (*types.Set[*servicedeploy.ServiceDeploy], error) {
	if in == nil {
		in = servicedeploy.NewQueryServiceDeployRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = servicedeploy.NewQueryServiceDeployRequest().PageRequest
	}
	// 读请求内同一「过滤条件 + 分页」只查一次 ✓（发版单详情会反复问同一个单元/会话的部署 ✗）。
	return reqcache.Memo(ctx, queryServiceDeployCacheKey(in), func() (*types.Set[*servicedeploy.ServiceDeploy], error) {
		return i.queryServiceDeploy(ctx, in)
	})
}

func (i *ServiceDeployServiceImpl) queryServiceDeploy(ctx context.Context, in *servicedeploy.QueryServiceDeployRequest) (*types.Set[*servicedeploy.ServiceDeploy], error) {
	set := types.New[*servicedeploy.ServiceDeploy]()
	query := datasource.DBFromCtx(ctx).Model(&servicedeploy.ServiceDeploy{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.DeployUnitId); v != "" {
		query = query.Where("deploy_unit_id = ?", v)
	}
	if len(in.DeployUnitIds) > 0 {
		query = query.Where("deploy_unit_id IN ?", in.DeployUnitIds)
	}
	if v := strings.TrimSpace(in.ReleaseSessionId); v != "" {
		query = query.Where("release_session_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.Status)); v != "" {
		query = query.Where("status = ?", v)
	}
	if v := strings.TrimSpace(string(in.Strategy)); v != "" {
		query = query.Where("strategy = ?", v)
	}
	if v := strings.TrimSpace(in.CreateBy); v != "" {
		query = query.Where("create_by = ?", v)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("artifact_tag LIKE ? OR artifact_ref LIKE ? OR remark LIKE ?", like, like, like)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	return set, err
}

func (i *ServiceDeployServiceImpl) DescribeServiceDeploy(ctx context.Context, in *servicedeploy.DescribeServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	// 读请求内同一服务部署只查一次 ✓（发版单详情实测 64 次 / 去重后 11 个 ✗）。
	// 返回的部署在请求内共享，**调用方必须只读** ✓。
	return reqcache.Memo(ctx, describeServiceDeployCacheKey(in), func() (*servicedeploy.ServiceDeploy, error) {
		ins, err := i.getById(ctx, in.ServiceDeployId, in.Namespace)
		if err != nil {
			return nil, err
		}
		if in.SyncPipeline {
			synced, syncErr := i.syncFromPipeline(ctx, ins)
			if syncErr != nil {
				i.log.Warn().Msgf("sync pipeline for deploy %s: %s", ins.Id, syncErr)
				return ins, nil
			}
			return synced, nil
		}
		return ins, nil
	})
}

func (i *ServiceDeployServiceImpl) SyncServiceDeploy(ctx context.Context, in *servicedeploy.SyncServiceDeployRequest) (*servicedeploy.ServiceDeploy, error) {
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
	unit, uerr := i.describeUnitForDeploy(ctx, ins)
	if uerr != nil {
		return nil, uerr
	}
	if i.shouldUseNativeExecutor(ins, unit) {
		if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_PENDING {
			if err := i.runNativeExecutor(ctx, ins, unit); err != nil {
				return ins, nil
			}
		}
		return i.syncFromExecutor(ctx, ins, unit)
	}
	return i.syncFromPipeline(ctx, ins)
}

func (i *ServiceDeployServiceImpl) syncFromPipeline(ctx context.Context, ins *servicedeploy.ServiceDeploy) (*servicedeploy.ServiceDeploy, error) {
	if ins == nil {
		return nil, exception.NewBadRequest("deploy is required")
	}
	if isTerminalDeployStatus(ins.Status) {
		return ins, nil
	}
	taskID := strings.TrimSpace(ins.PipelineTaskId)
	if taskID == "" {
		return ins, nil
	}

	pt, err := pipeline.GetService().DescribePipelineTask(ctx, pipeline.NewDescribePipelineTask(taskID))
	if err != nil {
		return nil, err
	}
	if pt == nil || pt.PipelineTaskStatus == nil {
		return ins, nil
	}

	changed := false
	now := time.Now()
	switch pt.Status {
	case pipeline.STATUS_SUCCESS:
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_SUCCESS)
		ins.Message = "pipeline succeeded"
		if pt.Message != "" {
			ins.Message = pt.Message
		}
		ins.FinishedAt = &now
		if len(ins.Progress.PendingKeys) > 0 {
			ins.Progress.CompletedKeys = append(ins.Progress.CompletedKeys, ins.Progress.PendingKeys...)
			ins.Progress.PendingKeys = []string{}
		}
		if ins.Progress.TotalWaves > 0 {
			ins.Progress.CurrentWave = ins.Progress.TotalWaves
		}
		changed = true
		i.markInstancesReady(ctx, ins)
	case pipeline.STATUS_FAILED:
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_FAILED)
		ins.Message = pt.Message
		if ins.Message == "" {
			ins.Message = "pipeline failed"
		}
		ins.FinishedAt = &now
		changed = true
	case pipeline.STATUS_CANCELED:
		ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_CANCELLED)
		ins.Message = pt.Message
		if ins.Message == "" {
			ins.Message = "pipeline canceled"
		}
		ins.FinishedAt = &now
		changed = true
	case pipeline.STATUS_RUNNING, pipeline.STATUS_PENDDING:
		if servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_RUNNING && servicedeploy.CanonicalStatus(ins.Status) != servicedeploy.DEPLOY_STATUS_PAUSED {
			ins.ApplyCanonicalStatus(servicedeploy.DEPLOY_STATUS_RUNNING)
			if ins.StartedAt == nil {
				ins.StartedAt = &now
			}
			changed = true
		}
		msg := "pipeline " + string(pt.Status)
		if pt.Message != "" {
			msg = pt.Message
		}
		if ins.Message != msg {
			ins.Message = msg
			changed = true
		}
	}

	if !changed {
		return ins, nil
	}
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	i.syncUnitPhaseFromDeploy(ctx, ins.DeployUnitId, ins.Namespace, ins, false)
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
		i.markConfigLiveOnSuccess(ctx, ins)
		if unit, err := deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(ins.DeployUnitId)); err == nil {
			i.maybeSyncPreReleaseBackend(ctx, unit)
		}
	}
	recordDeployTerminalEvent(ctx, ins, nil)
	return ins, nil
}

func (i *ServiceDeployServiceImpl) markInstancesReady(ctx context.Context, ins *servicedeploy.ServiceDeploy) {
	req := serviceinstance.NewQueryServiceInstanceRequest()
	req.DeployUnitId = ins.DeployUnitId
	req.Namespace = ins.Namespace
	req.PageRequest.PageSize = 500
	req.PageRequest.PageNumber = 1
	set, err := serviceinstance.GetService().QueryServiceInstance(ctx, req)
	if err != nil || set == nil {
		return
	}
	now := time.Now()
	ready := 0
	for _, item := range set.Items {
		if item == nil {
			continue
		}
		item.Status = serviceinstance.INSTANCE_STATUS_RUNNING
		item.Ready = true
		item.Phase = "Running"
		item.Message = "marked ready after deploy " + ins.Id
		item.UpdateAt = &now
		_ = datasource.DBFromCtx(ctx).Where("id = ?", item.Id).Save(item).Error
		ready++
	}
	_ = datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("id = ?", ins.DeployUnitId).
		Updates(map[string]any{
			"ready_replicas":   ready,
			"desired_replicas": ready,
			"update_at":        &now,
		}).Error
	i.syncUnitPhaseFromDeploy(ctx, ins.DeployUnitId, ins.Namespace, ins, true)
}

// syncUnitPhaseFromDeploy 将部署记录状态映射为部署单元运行态（K8s Deployment 统一抽象）。
func (i *ServiceDeployServiceImpl) syncUnitPhaseFromDeploy(
	ctx context.Context,
	deployUnitId, namespace string,
	ins *servicedeploy.ServiceDeploy,
	afterSuccessMark bool,
) {
	if ins == nil || strings.TrimSpace(deployUnitId) == "" {
		return
	}
	phase := deployunit.PHASE_DEPLOYING
	msg := strings.TrimSpace(ins.Message)
	rb := ins.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK
	switch servicedeploy.CanonicalStatus(ins.Status) {
	case servicedeploy.DEPLOY_STATUS_PENDING, servicedeploy.DEPLOY_STATUS_RUNNING:
		if rb {
			phase = deployunit.PHASE_ROLLING_BACK
			if msg == "" {
				msg = "回滚进行中"
			}
		} else {
			phase = deployunit.PHASE_DEPLOYING
			if msg == "" {
				msg = "部署进行中"
			}
		}
	case servicedeploy.DEPLOY_STATUS_PAUSED:
		phase = deployunit.PHASE_PAUSED
		if msg == "" {
			if rb {
				msg = "回滚暂停，等待推进"
			} else {
				msg = "发布暂停，等待推进"
			}
		}
	case servicedeploy.DEPLOY_STATUS_SUCCESS:
		phase = deployunit.PHASE_RUNNING
		if msg == "" {
			if rb {
				msg = "回滚成功"
			} else {
				msg = "部署成功，正常运行"
			}
		}
	case servicedeploy.DEPLOY_STATUS_FAILED:
		unit, err := deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(deployUnitId))
		if err == nil && unit != nil && unit.ReadyReplicas > 0 {
			phase = deployunit.PHASE_DEGRADED
			if msg == "" {
				if rb {
					msg = "回滚失败，旧版本降级运行"
				} else {
					msg = "部署失败，旧版本降级运行"
				}
			}
		} else {
			phase = deployunit.PHASE_FAILED
			if msg == "" {
				if rb {
					msg = "回滚失败"
				} else {
					msg = "部署失败"
				}
			}
		}
	case servicedeploy.DEPLOY_STATUS_CANCELLED:
		unit, err := deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(deployUnitId))
		if err == nil && unit != nil {
			phase = deployunit.DerivePhaseFromReplicas(unit.ReadyReplicas, unit.DesiredReplicas, unit.ObservedGeneration > 0 || unit.Phase == deployunit.PHASE_RUNNING || unit.Phase == deployunit.PHASE_DEGRADED)
		} else {
			phase = deployunit.PHASE_UNKNOWN
		}
		if msg == "" {
			if rb {
				msg = "回滚已取消"
			} else {
				msg = "部署已取消"
			}
		}
	default:
		phase = deployunit.PHASE_UNKNOWN
	}

	req := deployunit.NewPatchDeployUnitRuntimeRequest(deployUnitId)
	req.Namespace = namespace
	req.Phase = phase
	req.PhaseMessage = msg
	// 「平台渲染真相」回写 ✓（一处入口 ✓：部署记录 → 单元记录只走这次 `PatchRuntime` ✓）。
	//
	// 为什么只在这两个状态（PENDING/RUNNING 里的 RUNNING ✓ + SUCCESS ✓）：`RUNNING` 起
	// 说明原生执行器**已经真的 apply 过** Deployment + Service ✓ ⇒ 记下来的就是**已发布的事实** ✓；
	// 在 PENDING/FAILED 阶段回写会把"还没落地的渲染结果"当成事实 ✗
	// ⇒ 网关可能先指过去 ⇒ 502 ✗（A33 最痛的教训 ✓）。
	//
	// 幂等 ✓（`SyncServiceRecordFromRender` 比对后才改 ✓）⇒ 每次 sync 都调也**不产生写放大** ✓。
	if servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_RUNNING ||
		servicedeploy.CanonicalStatus(ins.Status) == servicedeploy.DEPLOY_STATUS_SUCCESS {
		if u, uerr := deployunit.GetService().DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(deployUnitId)); uerr == nil && u != nil {
			if deployunit.SyncServiceRecordFromRender(u) {
				req.WorkloadName = deployunit.WorkloadName(u)
				req.ServicePorts = append([]deployunit.ExposurePort(nil), u.Exposure.Ports...)
			}
		}
	}
	if afterSuccessMark {
		// 成功后抬升 generation，供「曾成功部署」判断
		_ = datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
			Where("id = ?", deployUnitId).
			UpdateColumn("observed_generation", gorm.Expr("observed_generation + 1")).Error
	}
	if _, err := deployunit.GetService().PatchRuntime(ctx, req); err != nil {
		i.log.Warn().Msgf("sync unit phase failed: %s", err)
	}
	i.touchUnitLastDeploy(ctx, deployUnitId, ins)
}

func copyDeployDims(ins *servicedeploy.ServiceDeploy, unit *deployunit.DeployUnit) {
	if ins == nil || unit == nil {
		return
	}
	ins.EnvironmentId = strings.TrimSpace(unit.EnvironmentId)
	ins.AppId = strings.TrimSpace(unit.AppId)
	ins.ServiceId = strings.TrimSpace(unit.ServiceId)
	ins.EnvName = strings.TrimSpace(unit.EnvName)
	ins.Platform = string(unit.Platform)
	ins.Kind = string(unit.Kind)
	ins.ReleaseShape = string(unit.ReleaseShape)
}

func (i *ServiceDeployServiceImpl) touchUnitLastDeploy(ctx context.Context, deployUnitId string, ins *servicedeploy.ServiceDeploy) {
	if ins == nil || strings.TrimSpace(deployUnitId) == "" || !ins.Status.IsTerminal() || ins.FinishedAt == nil {
		return
	}
	updates := map[string]any{
		"last_deploy_finished_at": ins.FinishedAt,
		"last_deploy_intent":      string(ins.EffectiveIntent()),
		"last_deploy_status":      string(ins.Status),
	}
	if ins.Status.IsSelectableTarget() {
		updates["last_success_finished_at"] = ins.FinishedAt
	}
	if err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("id = ?", deployUnitId).
		Updates(updates).Error; err != nil {
		i.log.Warn().Err(err).Str("deploy_unit_id", deployUnitId).Msg("touch unit last_deploy failed")
	}
	invalidateDeployStats(ctx, ins.EnvironmentId, ins.Namespace)
}

func invalidateDeployStats(ctx context.Context, envId, ns string) {
	defer func() { _ = recover() }()
	deploystats.GetService().Invalidate(ctx, envId, ns)
}

func (i *ServiceDeployServiceImpl) getById(ctx context.Context, id, ns string) (*servicedeploy.ServiceDeploy, error) {
	ins := &servicedeploy.ServiceDeploy{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	err := query.First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("service deploy %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

func (i *ServiceDeployServiceImpl) tryLoadConfigReleaseNo(ctx context.Context, deployUnitId, ns string) *uint64 {
	defer func() {
		_ = recover()
	}()
	cfg, err := deployconfig.GetService().DescribeByDeployUnit(ctx, &deployconfig.DescribeByDeployUnitRequest{
		DeployUnitId: deployUnitId,
		Namespace:    ns,
	})
	if err != nil || cfg == nil {
		return nil
	}
	if cfg.ReleaseStatus != deployconfig.RELEASE_STATUS_PUBLISHED || cfg.CurrentReleaseNo == 0 {
		return nil
	}
	rev := cfg.CurrentReleaseNo
	return &rev
}

func (i *ServiceDeployServiceImpl) requireConfigPolicy(ctx context.Context, unit *deployunit.DeployUnit, in *servicedeploy.CreateServiceDeployRequest) error {
	cfg, err := deployconfig.GetService().DescribeByDeployUnit(ctx, &deployconfig.DescribeByDeployUnitRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	})
	if err != nil {
		// 无配置根：允许空配置部署
		return nil
	}
	if cfg == nil {
		return nil
	}
	// 无关联也允许
	atts, qerr := deployconfig.GetService().QueryAttachments(ctx, &deployconfig.QueryAttachmentsRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	})
	if qerr == nil && (atts == nil || atts.Total == 0) {
		return nil
	}
	if cfg.ReleaseStatus == deployconfig.RELEASE_STATUS_DRAFT {
		policy, perr := deployconfig.GetService().DescribeEffectiveConfigPolicy(ctx, &deployconfig.DescribeEffectiveConfigPolicyRequest{
			EnvironmentId: unit.EnvironmentId,
			Namespace:     unit.Namespace,
		})
		if perr != nil {
			return perr
		}
		if policy != nil && !policy.AllowDeployUnpublished {
			return exception.NewBadRequest("本环境禁止部署未发布（draft）配置，请先 Publish")
		}
	}
	return nil
}

func (i *ServiceDeployServiceImpl) requireNoActiveDeployOnUnit(ctx context.Context, deployUnitID string) error {
	deployUnitID = strings.TrimSpace(deployUnitID)
	if deployUnitID == "" {
		return nil
	}
	var count int64
	active := servicedeploy.InFlightStatuses()
	if err := datasource.DBFromCtx(ctx).Model(&servicedeploy.ServiceDeploy{}).
		Where("deploy_unit_id = ? AND status IN ?", deployUnitID, active).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("deploy unit %s has an active deploy in progress", deployUnitID)
	}
	return nil
}

func (i *ServiceDeployServiceImpl) markConfigLiveOnSuccess(ctx context.Context, ins *servicedeploy.ServiceDeploy) {
	if ins == nil || ins.ConfigReleaseNo == nil || *ins.ConfigReleaseNo == 0 {
		return
	}
	if _, err := deployconfig.GetService().MarkLiveRelease(ctx, &deployconfig.MarkLiveReleaseRequest{
		DeployUnitId:    ins.DeployUnitId,
		Namespace:       ins.Namespace,
		ConfigReleaseNo: *ins.ConfigReleaseNo,
		ServiceDeployId: ins.Id,
	}); err != nil {
		// **不再吞错误** ✓：静默失败会让 UI 长期停在"已发布未上线"✗ 且无从排查 ✗
		i.log.Error().Err(err).
			Str("deploy_unit_id", ins.DeployUnitId).
			Str("service_deploy_id", ins.Id).
			Uint64("config_release_no", *ins.ConfigReleaseNo).
			Msg("标记配置上线失败（MarkLiveRelease）")
	}
}

func (i *ServiceDeployServiceImpl) copyArtifactFromSnapshot(from *servicedeploy.ServiceDeploy, spec *servicedeploy.CreateServiceDeploySpec) {
	if from.SpecSnapshot == nil {
		return
	}
	if v, ok := from.SpecSnapshot["artifact_id"].(string); ok && strings.TrimSpace(v) != "" {
		spec.ArtifactId = v
	}
	if v, ok := from.SpecSnapshot["artifact_ref"].(string); ok && strings.TrimSpace(v) != "" {
		spec.ArtifactRef = v
	}
	if v, ok := from.SpecSnapshot["artifact_tag"].(string); ok && strings.TrimSpace(v) != "" {
		spec.ArtifactTag = v
	}
}

func (i *ServiceDeployServiceImpl) nextTrafficColor(ins *servicedeploy.ServiceDeploy) string {
	if ins.StrategySpec.BlueGreen != nil && ins.StrategySpec.BlueGreen.TargetColor != "" {
		return ins.StrategySpec.BlueGreen.TargetColor.String()
	}
	current := strings.TrimSpace(ins.Progress.CurrentColor)
	if current == string(servicedeploy.COLOR_BLUE) {
		return string(servicedeploy.COLOR_GREEN)
	}
	return string(servicedeploy.COLOR_BLUE)
}

func isTerminalDeployStatus(status servicedeploy.DEPLOY_STATUS) bool {
	return status.IsTerminal()
}

func (i *ServiceDeployServiceImpl) requireDeployableEnvironment(ctx context.Context, unit *deployunit.DeployUnit) error {
	if unit == nil {
		return exception.NewBadRequest("deploy unit is required")
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(unit.EnvironmentId))
	if err != nil {
		return exception.NewBadRequest("environment: %s", err)
	}
	if env.BlocksDeploy() {
		return exception.NewBadRequest("环境 %s 当前状态不允许部署 (%s)", env.Name, env.Status)
	}
	return nil
}

func (i *ServiceDeployServiceImpl) requireDeployControl(ctx context.Context, unit *deployunit.DeployUnit, in *servicedeploy.CreateServiceDeployRequest) error {
	if unit == nil || in == nil {
		return exception.NewBadRequest("deploy request is required")
	}
	evalReq := &deploycontrol.EvaluateRequest{
		Namespace:        unit.Namespace,
		DeployUnitId:     unit.Id,
		EnvironmentId:    unit.EnvironmentId,
		Strategy:         string(in.Strategy),
		Source:           deploycontrol.DEPLOY_SOURCE(in.DeploySource),
		BlueprintRunId:   in.BlueprintRunId,
		BreakglassReason: in.BreakglassReason,
		Operator:         in.CreateBy,
		RecordBreakglass: true,
	}
	result, err := deploycontrol.GetService().Evaluate(ctx, evalReq)
	if err != nil {
		return err
	}
	if result == nil || result.Allowed {
		return nil
	}
	msg := result.Reason
	if msg == "" {
		msg = string(result.Code)
	}
	if result.Code != "" {
		return exception.NewBadRequest("[%s] %s", result.Code, msg)
	}
	return exception.NewBadRequest("%s", msg)
}
