package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployUnitServiceImpl) CreateDeployUnit(ctx context.Context, in *deployunit.CreateDeployUnitRequest) (*deployunit.DeployUnit, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	if err := i.validateCreateRefs(ctx, in); err != nil {
		return nil, err
	}
	if err := i.assertLaneSlotAvailable(ctx, &in.CreateDeployUnitSpec); err != nil {
		return nil, err
	}
	siblings, err := i.listLaneUnits(ctx, &in.CreateDeployUnitSpec)
	if err != nil {
		return nil, err
	}
	if err := deployunit.AssertLaneConsistentWithExisting(&in.CreateDeployUnitSpec, siblings); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&deployunit.DeployUnit{}).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND platform = ? AND kind = ? AND name = ?",
			in.Namespace, in.ServiceId, in.EnvironmentId, in.Platform, in.Kind, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("deploy unit %s already exists", in.Name)
	}

	ins := deployunit.NewDeployUnit(in.CreateDeployUnitSpec)
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}

	// 配置为可选：不强制 EnsureDeployConfig（惰性创建）

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeDeployUnitCreated).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(ins.Name).
		SetMessage("创建部署单元").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelDeployUnitID, ins.Id).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelServiceID, ins.ServiceId).
		SetLabel(event.LabelApplicationID, ins.AppId))

	return ins, nil
}

func (i *DeployUnitServiceImpl) EnsurePreReleaseUnit(ctx context.Context, in *deployunit.EnsurePreReleaseUnitRequest) (*deployunit.EnsurePreReleaseUnitResult, error) {
	return i.ensureFromServing(ctx, in, deployunit.FindPreReleaseUnit, deployunit.BuildPreReleaseSpec,
		"没有正式槽可克隆。请先为这个服务建正式部署单元，再初始化预发",
		"预发槽名称冲突，请到部署单元向导手工补建")
}

func (i *DeployUnitServiceImpl) EnsureGrayUnit(ctx context.Context, in *deployunit.EnsurePreReleaseUnitRequest) (*deployunit.EnsurePreReleaseUnitResult, error) {
	return i.ensureFromServing(ctx, in, deployunit.FindGrayUnit, deployunit.BuildGraySpec,
		"没有正式槽可克隆。请先为这个服务建正式部署单元，再初始化灰度",
		"灰度槽名称冲突，请到部署单元向导手工补建")
}

func (i *DeployUnitServiceImpl) ensureFromServing(
	ctx context.Context,
	in *deployunit.EnsurePreReleaseUnitRequest,
	find func([]*deployunit.DeployUnit) *deployunit.DeployUnit,
	build func(*deployunit.DeployUnit, bool) deployunit.CreateDeployUnitSpec,
	missingServing, nameConflict string,
) (*deployunit.EnsurePreReleaseUnitResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Namespace == "" || in.ServiceId == "" || in.EnvironmentId == "" {
		return nil, exception.NewBadRequest("namespace、service_id、environment_id 都要有")
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = in.Namespace
	q.ServiceId = in.ServiceId
	q.EnvironmentId = in.EnvironmentId
	q.PageSize = 50
	set, err := i.QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	var units []*deployunit.DeployUnit
	if set != nil {
		units = set.Items
	}
	serving := deployunit.PickServingUnit(units)
	gatewayInCluster := deployunit.GatewayPlacementInCluster(ctx, in.EnvironmentId, deployunit.ServingGatewayRef(serving))
	if existing := find(units); existing != nil {
		// 暴露方式由**网关位置**决定 ✓（见 deploy_unit/slot_exposure.go ✓）：
		// 网关在集群内 ⇒ 槽用 ClusterIP + Service DNS ✓；仅遗留集群外网关才用 NodePort ✓。
		if serving != nil && deployunit.SlotExposureNeedsHeal(existing, serving, gatewayInCluster) {
			deployunit.ApplySlotExposureToUnit(existing, serving, gatewayInCluster)
			now := time.Now()
			existing.UpdateAt = &now
			if err := datasource.DBFromCtx(ctx).Where("id = ?", existing.Id).Save(existing).Error; err != nil {
				return nil, err
			}
		}
		if deployunit.IsPreReleaseUnit(existing) && deployunit.PreReleaseExposureNeedsHeal(existing) {
			if serving != nil {
				deployunit.ApplyPreReleaseExposureToUnit(existing, serving, gatewayInCluster)
				now := time.Now()
				existing.UpdateAt = &now
				if err := datasource.DBFromCtx(ctx).Where("id = ?", existing.Id).Save(existing).Error; err != nil {
					return nil, err
				}
			}
		}
		return &deployunit.EnsurePreReleaseUnitResult{Unit: existing, Created: false}, nil
	}
	if serving == nil {
		return nil, exception.NewBadRequest("%s", missingServing)
	}
	spec := build(serving, gatewayInCluster)
	if in.CreateBy != "" {
		spec.CreateBy = in.CreateBy
	}
	baseName := spec.Name
	for n := 0; n < 8; n++ {
		if n > 0 {
			spec.Name = fmt.Sprintf("%s-%d", baseName, n+1)
			if spec.WorkloadSpec.KindSpec == nil {
				spec.WorkloadSpec.KindSpec = map[string]any{}
			}
			spec.WorkloadSpec.KindSpec[deployunit.KindSpecDeploymentName] = spec.Name
		}
		created, cerr := i.CreateDeployUnit(ctx, &deployunit.CreateDeployUnitRequest{CreateDeployUnitSpec: spec})
		if cerr == nil {
			return &deployunit.EnsurePreReleaseUnitResult{Unit: created, Created: true}, nil
		}
		msg := strings.ToLower(cerr.Error())
		if strings.Contains(msg, "already exists") || strings.Contains(msg, "conflict") {
			continue
		}
		return nil, cerr
	}
	return nil, exception.NewConflict("%s", nameConflict)
}

func (i *DeployUnitServiceImpl) UpdateDeployUnit(ctx context.Context, in *deployunit.UpdateDeployUnitRequest) (*deployunit.DeployUnit, error) {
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
	prevPhase := ins.Phase

	ins.UpdateDeployUnitSpec = mergeUpdateSpec(ins.UpdateDeployUnitSpec, in.UpdateDeployUnitSpec)
	if in.WorkloadSpec != nil {
		ins.WorkloadSpec = *in.WorkloadSpec
	}
	if in.Target != nil {
		// 落点（含 k8s 命名空间）必须可更新：否则已有的单元会一直带着旧落点，
		// 平台认知与清单不一致（真实踩到：Service 被建到 default）。
		in.Target.Normalize()
		ins.Target = *in.Target
	}
	if in.Exposure != nil {
		in.Exposure.Normalize()
		ins.Exposure = *in.Exposure
	}
	if in.TrafficBinding != nil {
		in.TrafficBinding.Normalize()
		if err := i.validateGatewayFacilityRef(ctx, ins.Namespace, ins.EnvironmentId, in.TrafficBinding); err != nil {
			return nil, err
		}
		if strings.TrimSpace(ins.LaneId) != "" {
			siblings, err := i.listLaneUnits(ctx, &ins.CreateDeployUnitSpec)
			if err != nil {
				return nil, err
			}
			patched := *ins
			patched.TrafficBinding = in.TrafficBinding
			if err := deployunit.AssertLaneConsistentWithExisting(&patched.CreateDeployUnitSpec, filterSiblingsExcept(siblings, ins.Id)); err != nil {
				return nil, err
			}
		}
		ins.TrafficBinding = in.TrafficBinding
	}
	if in.RegistryBinding != nil {
		in.RegistryBinding.Normalize()
		if err := i.validateRegistryFacilityRef(ctx, ins.EnvironmentId, in.RegistryBinding); err != nil {
			return nil, err
		}
		ins.RegistryBinding = in.RegistryBinding
	}
	if in.Status != "" {
		ins.Status = in.Status
		switch in.Status {
		case deployunit.UNIT_STATUS_DISABLED:
			ins.Phase = deployunit.PHASE_SUSPENDED
			if ins.PhaseMessage == "" {
				ins.PhaseMessage = "管理态已停用"
			}
		case deployunit.UNIT_STATUS_ACTIVE:
			if ins.Phase == deployunit.PHASE_SUSPENDED {
				ins.Phase = deployunit.DerivePhaseFromReplicas(ins.ReadyReplicas, ins.DesiredReplicas, ins.ObservedGeneration > 0)
				ins.PhaseMessage = "已重新启用"
			}
		case deployunit.UNIT_STATUS_DELETING:
			// 保留当前 phase；管理态已标明删除中
		}
	}
	if p := strings.TrimSpace(in.SpecProfile); p != "" {
		ins.SpecProfile = strings.ToLower(p)
	}
	if id := strings.TrimSpace(in.DeploySpecId); id != "" {
		ins.DeploySpecId = id
	}
	if v := strings.TrimSpace(in.IntendedSessionType); v != "" {
		ins.IntendedSessionType = strings.ToLower(v)
		if err := deployunit.ValidateReleaseProfile(&ins.CreateDeployUnitSpec); err != nil {
			return nil, err
		}
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	spec := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeDeployUnitUpdated).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(ins.Name).
		SetMessage("更新部署单元").
		SetOperator(ins.UpdateBy).
		SetLabel(event.LabelDeployUnitID, ins.Id).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId)
	if prevPhase != ins.Phase {
		spec.SetType(event.TypeDeployUnitPhaseChanged).
			SetMessage("更新部署单元（运行态 " + string(prevPhase) + " → " + string(ins.Phase) + ")")
	}
	event.Record(ctx, spec)
	return ins, nil
}

func (i *DeployUnitServiceImpl) PatchRuntime(ctx context.Context, in *deployunit.PatchDeployUnitRuntimeRequest) (*deployunit.DeployUnit, error) {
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
	prevPhase := ins.Phase
	// 管理停用时不允许被发布回写覆盖为 running 等；仅允许保持 suspended
	if ins.Status == deployunit.UNIT_STATUS_DISABLED {
		ins.Phase = deployunit.PHASE_SUSPENDED
	} else if in.Phase != "" {
		ins.Phase = deployunit.NormalizePhase(string(in.Phase))
	}
	if in.ClearPhaseMessage {
		ins.PhaseMessage = ""
	} else if in.PhaseMessage != "" {
		ins.PhaseMessage = in.PhaseMessage
		if len(ins.PhaseMessage) > 512 {
			ins.PhaseMessage = ins.PhaseMessage[:512]
		}
	}
	if in.ReadyReplicas != nil {
		ins.ReadyReplicas = *in.ReadyReplicas
	}
	if in.DesiredReplicas != nil {
		ins.DesiredReplicas = *in.DesiredReplicas
	}
	// 「平台渲染真相」回写 ✓（`SyncServiceRecordFromRender` 是唯一来源 ✓）：
	// 部署路径把**刚应用出去**的 Service 名字/端口记进单元 ✓ ⇒ `UnitServiceEndpoint` 才能推出地址 ✓。
	if in.WorkloadName != "" {
		deployunit.SetWorkloadName(ins, in.WorkloadName)
	}
	if len(in.ServicePorts) > 0 {
		ins.Exposure.Ports = append([]deployunit.ExposurePort(nil), in.ServicePorts...)
	}
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	if prevPhase != ins.Phase {
		msg := "运行态 " + string(prevPhase) + " → " + string(ins.Phase)
		if ins.PhaseMessage != "" {
			msg = msg + "：" + ins.PhaseMessage
		}
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(ins.Namespace).
			SetType(event.TypeDeployUnitPhaseChanged).
			SetResourceKind(event.ResourceKindDeployUnit).
			SetResourceName(ins.Name).
			SetMessage(msg).
			SetOperator("system").
			SetLabel(event.LabelDeployUnitID, ins.Id).
			SetLabel(event.LabelEnvironmentID, ins.EnvironmentId))
	}
	return ins, nil
}

func mergeUpdateSpec(old, patch deployunit.UpdateDeployUnitSpec) deployunit.UpdateDeployUnitSpec {
	out := old
	out.Description = patch.Description
	if patch.UpdateBy != "" {
		out.UpdateBy = patch.UpdateBy
	}
	if patch.Labels != nil {
		out.Labels = patch.Labels
	}
	if patch.Annotations != nil {
		out.Annotations = patch.Annotations
	}
	if out.Labels == nil {
		out.Labels = map[string]string{}
	}
	if out.Annotations == nil {
		out.Annotations = map[string]string{}
	}
	return out
}

func (i *DeployUnitServiceImpl) QueryDeployUnit(ctx context.Context, in *deployunit.QueryDeployUnitRequest) (*types.Set[*deployunit.DeployUnit], error) {
	if in == nil {
		in = deployunit.NewQueryDeployUnitRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deployunit.NewQueryDeployUnitRequest().PageRequest
	}
	// 读请求内同一「过滤条件 + 分页」只查一次 ✓（发版单详情会反复问同一个泳道/单元列表 ✗）。
	// 返回的集合与单元在请求内共享，**调用方必须只读** ✓。
	return reqcache.Memo(ctx, queryDeployUnitCacheKey(in), func() (*types.Set[*deployunit.DeployUnit], error) {
		return i.queryDeployUnit(ctx, in)
	})
}

func (i *DeployUnitServiceImpl) queryDeployUnit(ctx context.Context, in *deployunit.QueryDeployUnitRequest) (*types.Set[*deployunit.DeployUnit], error) {
	set := types.New[*deployunit.DeployUnit]()
	query := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}
	if v := strings.TrimSpace(in.AppId); v != "" {
		query = query.Where("app_id = ?", v)
	}
	if v := strings.TrimSpace(in.ServiceId); v != "" {
		query = query.Where("service_id = ?", v)
	}
	if v := strings.TrimSpace(in.EnvironmentId); v != "" {
		query = query.Where("environment_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.Platform)); v != "" {
		query = query.Where("platform = ?", v)
	}
	if v := strings.TrimSpace(string(in.Kind)); v != "" {
		query = query.Where("kind = ?", v)
	}
	if v := strings.TrimSpace(string(in.Status)); v != "" {
		query = query.Where("status = ?", v)
	}
	if v := strings.TrimSpace(string(in.Phase)); v != "" {
		query = query.Where("phase = ?", v)
	}
	if v := strings.TrimSpace(in.LaneId); v != "" {
		query = query.Where("lane_id = ?", v)
	}
	// gateway_ref 存在 traffic_binding JSON 里；白名单挂插件按入口路由 id 反查正式入口单元时用。
	if v := strings.TrimSpace(in.GatewayRef); v != "" {
		query = query.Where("traffic_binding->>'$.gateway_ref' = ?", v)
	}
	if v := strings.TrimSpace(string(in.CapacityClass)); v != "" {
		query = query.Where("capacity_class = ?", v)
	}
	if v := strings.TrimSpace(string(in.ReleaseShape)); v != "" {
		query = query.Where("release_shape = ?", v)
	}
	if v := strings.TrimSpace(string(in.SlotRole)); v != "" {
		query = query.Where("slot_role = ?", v)
	}
	if in.Unhealthy {
		phases := make([]string, 0, 3)
		for _, p := range deployunit.UnhealthyListPhases() {
			phases = append(phases, string(p))
		}
		query = query.Where(
			"phase IN ? OR phase = '' OR phase IS NULL OR (phase = ? AND desired_replicas > 0 AND ready_replicas < desired_replicas)",
			phases,
			string(deployunit.PHASE_RUNNING),
		)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	if err != nil {
		return nil, err
	}
	i.enrichLaneIntegrityBatch(ctx, set.Items)
	i.enrichLastReleaseBatch(ctx, set.Items)
	i.enrichAccessBatch(ctx, set.Items)
	for _, ins := range set.Items {
		if ins == nil {
			continue
		}
		ins.Health = deployunit.ListHealthFromStored(ins)
	}
	return set, nil
}

func (i *DeployUnitServiceImpl) DescribeDeployUnit(ctx context.Context, in *deployunit.DescribeDeployUnitRequest) (*deployunit.DeployUnit, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	// 读请求内同一 (id, namespace) 只水合一次 ✓（发版单详情一次 36 次 ✗）。
	return reqcache.Memo(ctx, describeDeployUnitCacheKey(in), func() (*deployunit.DeployUnit, error) {
		ins, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
		if err != nil {
			return nil, err
		}
		i.enrichLaneIntegrity(ctx, ins)
		i.enrichLastReleaseAndAccess(ctx, ins)
		return ins, nil
	})
}

// enrichLaneIntegrity 同泳道单元聚合后附加 lane_integrity（不落库）。
func (i *DeployUnitServiceImpl) enrichLaneIntegrity(ctx context.Context, ins *deployunit.DeployUnit) {
	if ins == nil || strings.TrimSpace(ins.LaneId) == "" {
		return
	}
	units, err := i.listLaneUnits(ctx, &ins.CreateDeployUnitSpec)
	if err != nil || len(units) == 0 {
		return
	}
	i.attachLaneIntegrity(ins, units)
}

// enrichLaneIntegrityBatch 列表页批量附加泳道完整性（同泳道只查一次）。
func (i *DeployUnitServiceImpl) enrichLaneIntegrityBatch(ctx context.Context, items []*deployunit.DeployUnit) {
	type laneKey struct {
		ns, svc, env, lane string
	}
	cache := map[laneKey][]*deployunit.DeployUnit{}
	for _, ins := range items {
		if ins == nil || strings.TrimSpace(ins.LaneId) == "" {
			continue
		}
		k := laneKey{ins.Namespace, ins.ServiceId, ins.EnvironmentId, ins.LaneId}
		if _, ok := cache[k]; ok {
			continue
		}
		units, err := i.listLaneUnits(ctx, &ins.CreateDeployUnitSpec)
		if err != nil {
			cache[k] = nil
			continue
		}
		cache[k] = units
	}
	for _, ins := range items {
		if ins == nil || strings.TrimSpace(ins.LaneId) == "" {
			continue
		}
		k := laneKey{ins.Namespace, ins.ServiceId, ins.EnvironmentId, ins.LaneId}
		i.attachLaneIntegrity(ins, cache[k])
	}
}

func (i *DeployUnitServiceImpl) attachLaneIntegrity(ins *deployunit.DeployUnit, units []*deployunit.DeployUnit) {
	if ins == nil || len(units) == 0 {
		return
	}
	ids := make([]string, 0, len(units))
	for _, u := range units {
		if u == nil {
			continue
		}
		deployunit.ApplyReleaseDefaults(&u.CreateDeployUnitSpec)
		ids = append(ids, u.Id)
	}
	view := deployunit.AssessLaneIntegrity(ins.ReleaseShape, units)
	if view == nil {
		return
	}
	view.LaneId = ins.LaneId
	view.SiblingIds = ids
	view.Siblings = deployunit.LaneSiblingsFromUnits(units)
	ins.LaneIntegrity = view
}

func (i *DeployUnitServiceImpl) DeleteDeployUnit(ctx context.Context, in *deployunit.DeleteDeployUnitRequest) (*deployunit.DeployUnit, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ins, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := deployconfig.GetService().DeleteByDeployUnit(ctx, &deployconfig.DeleteByDeployUnitRequest{
		DeployUnitId: ins.Id,
		Namespace:    ins.Namespace,
		Operator:     in.Operator,
	}); err != nil {
		return nil, err
	}
	if deployunit.IsPreReleaseUnit(ins) {
		route := traffic.BuildRouteContext(ins.Namespace, ins.ServiceId, ins.EnvironmentId, ins.LaneId, []*deployunit.DeployUnit{ins})
		_ = traffic.ExecuteReleasePreRelease(ctx, route)
	}
	now := time.Now()
	ins.Status = deployunit.UNIT_STATUS_DELETING
	ins.UpdateAt = &now
	_ = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deployunit.DeployUnit{}).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeDeployUnitDeleted).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(ins.Name).
		SetMessage("删除部署单元").
		SetOperator(in.Operator).
		SetLabel(event.LabelDeployUnitID, ins.Id).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId))
	return ins, nil
}

func (i *DeployUnitServiceImpl) MarkReleased(ctx context.Context, in *deployunit.MarkReleasedRequest) (*deployunit.DeployUnit, error) {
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
	if ins.Status == deployunit.UNIT_STATUS_DELETING {
		return nil, exception.NewBadRequest("deploy unit is deleting")
	}
	msg := in.Message
	if msg == "" {
		msg = "目标侧工作负载/实例已释放；部署单元与部署记录仍保留"
	}
	if len(msg) > 512 {
		msg = msg[:512]
	}
	now := time.Now()
	ins.Phase = deployunit.PHASE_RELEASED
	ins.PhaseMessage = msg
	ins.ReadyReplicas = 0
	// DesiredReplicas 保留配置期望，便于再次部署；运行面已无实例
	ins.UpdateAt = &now
	if in.UpdateBy != "" {
		ins.UpdateBy = in.UpdateBy
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeDeployUnitReleased).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(ins.Name).
		SetMessage(msg).
		SetOperator(ins.UpdateBy).
		SetLabel(event.LabelDeployUnitID, ins.Id).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId))
	return ins, nil
}

func (i *DeployUnitServiceImpl) validateCreateRefs(ctx context.Context, in *deployunit.CreateDeployUnitRequest) error {
	envReq := environment.NewDescribeEnvironmentRequest(in.EnvironmentId)
	env, err := environment.GetService().DescribeEnvironment(ctx, envReq)
	if err != nil {
		return exception.NewBadRequest("environment %s: %s", in.EnvironmentId, err)
	}
	if strings.TrimSpace(in.EnvName) == "" {
		in.EnvName = env.Name
	}

	appReq := application.NewDescribeApplicationRequest(in.AppId)
	appReq.Namespace = in.Namespace
	if _, err := application.GetService().DescribeApplication(ctx, appReq); err != nil {
		return exception.NewBadRequest("application %s: %s", in.AppId, err)
	}

	svcReq := application.NewDescribeServiceRequest(in.AppId, in.ServiceId)
	svcReq.Namespace = in.Namespace
	if _, err := application.GetService().DescribeService(ctx, svcReq); err != nil {
		return exception.NewBadRequest("service %s: %s", in.ServiceId, err)
	}
	if err := i.validateGatewayFacilityRef(ctx, in.Namespace, in.EnvironmentId, in.TrafficBinding); err != nil {
		return err
	}
	return i.validateRegistryFacilityRef(ctx, in.EnvironmentId, in.RegistryBinding)
}

func (i *DeployUnitServiceImpl) validateRegistryFacilityRef(ctx context.Context, environmentID string, rb *deployunit.RegistryBinding) error {
	if rb == nil {
		return nil
	}
	rb.Normalize()
	ref := strings.TrimSpace(rb.FacilityRef)
	if ref == "" {
		return nil
	}
	access, err := facility.ResolveServiceRegistryAccess(ctx, ref)
	if err != nil {
		return exception.NewBadRequest("registry_facility_ref %s: %s", ref, err)
	}
	if env := strings.TrimSpace(environmentID); env != "" && access.Facility != nil && access.Facility.EnvironmentId != env {
		return exception.NewBadRequest("registry_facility_ref %s 不属于当前环境", ref)
	}
	return nil
}

func (i *DeployUnitServiceImpl) validateGatewayFacilityRef(ctx context.Context, namespace, environmentID string, tb *deployunit.TrafficBinding) error {
	if tb == nil {
		return nil
	}
	tb.Normalize()
	if tb.Provider != deployunit.TRAFFIC_PROVIDER_APISIX {
		return nil
	}
	ref := strings.TrimSpace(tb.GatewayFacilityRef)
	if ref == "" {
		return nil
	}
	f, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(ref))
	if err != nil {
		return exception.NewBadRequest("gateway_facility_ref %s: %s", ref, err)
	}
	if f.Kind != facility.KIND_GATEWAY {
		return exception.NewBadRequest("gateway_facility_ref %s 不是网关设施", ref)
	}
	if env := strings.TrimSpace(environmentID); env != "" && f.EnvironmentId != env {
		return exception.NewBadRequest("gateway_facility_ref %s 不属于当前环境", ref)
	}
	return facility.AssertGatewayAllowsNamespace(f, namespace)
}

func (i *DeployUnitServiceImpl) getById(ctx context.Context, id, ns string) (*deployunit.DeployUnit, error) {
	ins := &deployunit.DeployUnit{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	err := query.First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("deploy unit %s not found", id)
		}
		return nil, err
	}
	ins.Target.Normalize()
	deployunit.ApplyReleaseDefaults(&ins.CreateDeployUnitSpec)
	return ins, nil
}

func (i *DeployUnitServiceImpl) listLaneUnits(ctx context.Context, spec *deployunit.CreateDeployUnitSpec) ([]*deployunit.DeployUnit, error) {
	if spec == nil || strings.TrimSpace(spec.LaneId) == "" {
		return nil, nil
	}
	// 读请求内同一泳道只查一次 ✓（发版单详情 lane 维度实测 130 次 / 去重后仅个位数 ✗）。
	return reqcache.Memo(ctx, laneUnitsCacheKey(spec), func() ([]*deployunit.DeployUnit, error) {
		var items []*deployunit.DeployUnit
		err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
			Where("namespace = ? AND service_id = ? AND environment_id = ? AND lane_id = ?",
				spec.Namespace, spec.ServiceId, spec.EnvironmentId, spec.LaneId).
			Find(&items).Error
		return items, err
	})
}

func (i *DeployUnitServiceImpl) assertLaneSlotAvailable(ctx context.Context, spec *deployunit.CreateDeployUnitSpec) error {
	if spec == nil || strings.TrimSpace(spec.LaneId) == "" {
		return nil
	}
	var count int64
	err := datasource.DBFromCtx(ctx).Model(&deployunit.DeployUnit{}).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND lane_id = ? AND slot_role = ?",
			spec.Namespace, spec.ServiceId, spec.EnvironmentId, spec.LaneId, spec.SlotRole).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("lane slot %s|%s already exists", spec.LaneId, spec.SlotRole)
	}
	return nil
}

func filterSiblingsExcept(units []*deployunit.DeployUnit, selfID string) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0, len(units))
	for _, u := range units {
		if u == nil || u.Id == selfID {
			continue
		}
		out = append(out, u)
	}
	return out
}

func (i *DeployUnitServiceImpl) enrichLastReleaseAndAccess(ctx context.Context, ins *deployunit.DeployUnit) {
	if ins == nil {
		return
	}
	i.ensurePreReleaseBackendOnRead(ctx, ins)
	ins.Access = accessForUnit(ctx, ins, nil)

	sessCand := lastReleaseFromSessions(ctx, ins)
	deployCand := lastReleaseFromDeploys(ctx, ins)
	ins.LastRelease = deployunit.ChooseLastRelease(sessCand, deployCand)
	if ins.LastRelease == nil {
		return
	}
	if strings.TrimSpace(ins.LastRelease.ApplicationReleaseId) == "" && sessCand != nil && sessCand.View != nil {
		ins.LastRelease.ApplicationReleaseId = sessCand.View.ApplicationReleaseId
	}
}

func lastReleaseFromSessions(ctx context.Context, ins *deployunit.DeployUnit) *deployunit.LastReleaseCandidate {
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = ins.Namespace
	q.ServiceId = ins.ServiceId
	q.EnvironmentId = ins.EnvironmentId
	q.PageSize = 20
	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 {
		return nil
	}
	var picked *releasesession.ReleaseSession
	for _, s := range set.Items {
		if s == nil {
			continue
		}
		if strings.TrimSpace(ins.LaneId) != "" && strings.TrimSpace(s.LaneId) != "" && s.LaneId != ins.LaneId {
			continue
		}
		if strings.TrimSpace(s.DeployUnitId) != "" && s.DeployUnitId != ins.Id && strings.TrimSpace(ins.LaneId) == "" {
			continue
		}
		picked = s
		break
	}
	if picked == nil {
		return nil
	}
	completed := ""
	at := deployunit.LastReleaseAt(picked.UpdateAt, nil, picked.CreateAt)
	if !at.IsZero() {
		completed = at.UTC().Format(time.RFC3339)
	}
	art := strings.TrimSpace(picked.ArtifactTag)
	if art == "" {
		art = strings.TrimSpace(picked.ArtifactRef)
	}
	reason := strings.TrimSpace(picked.Message)
	if reason == "" {
		reason = strings.TrimSpace(picked.Remark)
	}
	return &deployunit.LastReleaseCandidate{
		At: at,
		View: &deployunit.LastReleaseView{
			Outcome:              deployunit.LastReleaseOutcome(string(picked.Status)),
			ApplicationReleaseId: picked.ApplicationReleaseId,
			ReleaseSessionId:     picked.Id,
			ArtifactRef:          art,
			Reason:               reason,
			CompletedAt:          completed,
		},
	}
}

func lastReleaseFromDeploys(ctx context.Context, ins *deployunit.DeployUnit) *deployunit.LastReleaseCandidate {
	ids := []string{ins.Id}
	if ins.LaneIntegrity != nil {
		for _, id := range ins.LaneIntegrity.SiblingIds {
			id = strings.TrimSpace(id)
			if id == "" || id == ins.Id {
				continue
			}
			ids = append(ids, id)
		}
	}
	sdSvc := servicedeploy.GetService()
	var best *servicedeploy.ServiceDeploy
	var bestAt time.Time
	for _, uid := range ids {
		q := servicedeploy.NewQueryServiceDeployRequest()
		q.Namespace = ins.Namespace
		q.DeployUnitId = uid
		q.PageSize = 8
		set, err := sdSvc.QueryServiceDeploy(ctx, q)
		if err != nil || set == nil {
			continue
		}
		for _, d := range set.Items {
			if d == nil {
				continue
			}
			at := deployunit.LastReleaseAt(d.UpdateAt, d.FinishedAt, d.CreateAt)
			if best == nil || at.After(bestAt) {
				best = d
				bestAt = at
			}
		}
	}
	if best == nil {
		return nil
	}
	return lastReleaseCandidateFromDeploy(best)
}

func lastReleaseCandidateFromDeploy(best *servicedeploy.ServiceDeploy) *deployunit.LastReleaseCandidate {
	if best == nil {
		return nil
	}
	art := strings.TrimSpace(best.ArtifactTag)
	if art == "" {
		art = strings.TrimSpace(best.ArtifactRef)
	}
	reason := strings.TrimSpace(best.Message)
	if reason == "" {
		reason = strings.TrimSpace(best.Remark)
	}
	outcome := deployunit.LastReleaseOutcomeFromDeploy(string(best.Status), best.RollbackFromDeployId)
	if outcome == deployunit.LAST_RELEASE_ROLLED_BACK && reason == "" {
		reason = "已回滚到基线"
	}
	bestAt := deployunit.LastReleaseAt(best.UpdateAt, best.FinishedAt, best.CreateAt)
	completed := ""
	if !bestAt.IsZero() {
		completed = bestAt.UTC().Format(time.RFC3339)
	}
	return &deployunit.LastReleaseCandidate{
		At: bestAt,
		View: &deployunit.LastReleaseView{
			Outcome:              outcome,
			ApplicationReleaseId: deployunit.ParseRemarkLabeledID(best.Remark, "application_release"),
			ReleaseSessionId:     strings.TrimSpace(best.ReleaseSessionId),
			ServiceDeployId:      best.Id,
			ArtifactRef:          art,
			Reason:               reason,
			CompletedAt:          completed,
		},
	}
}

func (i *DeployUnitServiceImpl) enrichLastReleaseBatch(ctx context.Context, items []*deployunit.DeployUnit) {
	if len(items) == 0 {
		return
	}
	ids := make([]string, 0, len(items))
	ns := ""
	seen := map[string]struct{}{}
	for _, ins := range items {
		if ins == nil || strings.TrimSpace(ins.Id) == "" {
			continue
		}
		if _, ok := seen[ins.Id]; ok {
			continue
		}
		seen[ins.Id] = struct{}{}
		ids = append(ids, ins.Id)
		if ns == "" {
			ns = ins.Namespace
		}
	}
	if len(ids) == 0 {
		return
	}
	db := datasource.DBFromCtx(ctx)
	sub := db.Model(&servicedeploy.ServiceDeploy{}).
		Select("deploy_unit_id, MAX(create_at) as max_at").
		Where("namespace = ? AND deploy_unit_id IN ?", ns, ids).
		Group("deploy_unit_id")
	var rows []*servicedeploy.ServiceDeploy
	err := db.Table("mdeploy_service_deploys AS d").
		Joins("INNER JOIN (?) AS t ON d.deploy_unit_id = t.deploy_unit_id AND d.create_at = t.max_at", sub).
		Where("d.namespace = ? AND d.deploy_unit_id IN ?", ns, ids).
		Find(&rows).Error
	if err != nil {
		return
	}
	latest := map[string]*servicedeploy.ServiceDeploy{}
	for _, d := range rows {
		if d == nil {
			continue
		}
		prev := latest[d.DeployUnitId]
		if prev == nil || d.CreateAt.After(prev.CreateAt) {
			latest[d.DeployUnitId] = d
		}
	}
	arBySess := map[string]string{}
	sessIDs := make([]string, 0)
	seenSess := map[string]struct{}{}
	for _, d := range latest {
		if d == nil {
			continue
		}
		sid := strings.TrimSpace(d.ReleaseSessionId)
		if sid == "" {
			continue
		}
		if _, ok := seenSess[sid]; ok {
			continue
		}
		seenSess[sid] = struct{}{}
		sessIDs = append(sessIDs, sid)
	}
	if len(sessIDs) > 0 {
		var sessRows []*releasesession.ReleaseSession
		_ = db.Model(&releasesession.ReleaseSession{}).
			Select("id, application_release_id").
			Where("namespace = ? AND id IN ?", ns, sessIDs).
			Find(&sessRows).Error
		for _, s := range sessRows {
			if s == nil {
				continue
			}
			if ar := strings.TrimSpace(s.ApplicationReleaseId); ar != "" {
				arBySess[s.Id] = ar
			}
		}
	}
	for _, ins := range items {
		if ins == nil {
			continue
		}
		cand := lastReleaseCandidateFromDeploy(latest[ins.Id])
		if cand != nil && cand.View != nil {
			if strings.TrimSpace(cand.View.ApplicationReleaseId) == "" && cand.View.ReleaseSessionId != "" {
				if ar := arBySess[cand.View.ReleaseSessionId]; ar != "" {
					cand.View.ApplicationReleaseId = ar
				}
			}
			ins.LastRelease = cand.View
		}
	}
}

func (i *DeployUnitServiceImpl) enrichAccessBatch(ctx context.Context, items []*deployunit.DeployUnit) {
	if len(items) == 0 {
		return
	}
	healthBySvc := map[string]string{}
	gwByKey := map[string][2]string{}
	for _, ins := range items {
		if ins == nil {
			continue
		}
		i.ensurePreReleaseBackendOnRead(ctx, ins)
		ins.Access = accessForUnit(ctx, ins, &accessLookup{
			healthBySvc: healthBySvc,
			gwByKey:     gwByKey,
		})
	}
}

type accessLookup struct {
	healthBySvc map[string]string
	gwByKey     map[string][2]string
}

func (i *DeployUnitServiceImpl) ensurePreReleaseBackendOnRead(ctx context.Context, ins *deployunit.DeployUnit) {
	if ins == nil || !deployunit.IsPreReleaseUnit(ins) {
		return
	}
	if ins.TrafficBinding != nil && strings.TrimSpace(ins.TrafficBinding.BackendRef) != "" {
		return
	}
	synced, err := i.SyncPreReleaseBackend(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: ins.Id,
		Namespace:    ins.Namespace,
	})
	if err != nil || synced == nil {
		return
	}
	ins.TrafficBinding = synced.TrafficBinding
	ins.Exposure = synced.Exposure
}

func accessForUnit(ctx context.Context, ins *deployunit.DeployUnit, cache *accessLookup) *deployunit.AccessView {
	if ins == nil {
		return nil
	}
	serving := deployunit.LooksLikeServing(ins.Exposure, ins.TrafficBinding)
	url, gwID := resolveGatewayCached(ctx, ins, cache)
	// **展示入口**与**可达性判据入口**必须分开取 ✓（见 `deployunit.ComposeEntry` 的说明 ✓）：
	// 展示串会把 host 换成 Exposure Host（业务 Host ✓，为了按 Host 路由），
	// 而"平台与浏览器到不到得了"只能由**地址来源**回答 ✓（见下方 `entryJudgeURL` ✓）。
	// 灰度槽的入口 = **共享入口 + 灰度头** ✓ ⇒ 不改写 host ✓（改写会指向没有路由的 `pre.` 域名 ✗）。
	acc, entryJudgeURL := deployunit.ComposeEntry(ins.Exposure, url, serving, !deployunit.IsGrayUnit(ins))
	acc.GatewayFacilityID = gwID
	probe := deployunit.ResolveProbePath(deployunit.UnitExplicitProbePath(ins), serviceHealthCached(ctx, ins.ServiceId, cache))
	// ⚠️ 探测地址与连通测试地址都取 `origin = entryJudgeURL`（**地址来源** ✓），
	// 不取上面改写后的展示串 ✗（展示 host 是业务 `Host` ✓，不是"连到哪" ✓，见 A52 ✓）。
	// 传进来的 `acc.Host` 仍是业务 Host ✓ ⇒ `Host` 头照带 ✓、根路由回落判据照成立 ✓，两件事不混 ✓。
	deployunit.AttachProbe(&acc, probe, entryJudgeURL)
	route := deployunit.PublishedRouteURI(ins.Exposure, acc.URL)
	// 选探测路径必须**和真正发请求时一样知道 Host** ✓：根路由 `/*` 且不带 Host 时，
	// 平台约定的裸 `/version` 会和别的服务的路由撞车 ✗ 并回 200（假绿 ✗，见 A49 ✓）。
	// 派生入口收口在**纯函数** `ComposeCheckURL` ✓（唯一入口 ✓：`gateway_check` 不再自己算一遍 ✗）。
	acc.GatewayCheckURL = deployunit.ComposeCheckURL(entryJudgeURL, route, acc.ProbePath, deployunit.GatewayCheckHost(ins, &acc))
	// **灰度槽不改写显示 host** ✓ 已收口在 `deployunit.ComposeEntry` 里 ✓（`rewriteHost=!IsGrayUnit`）：
	// 灰度入口就是**共享入口**（网关正式入口 + 服务路径），靠**灰度头**命中灰度路由 ✓，
	// 不靠该槽自己的域名。而灰度槽的 hosts 常是从预发槽克隆来的 ✗
	//（实测 7 个里 6 个带 `pre.` 域名 ✗）⇒ 若改写，界面会把 `http://pre.xxx.local:19080/payments`
	// 显示成"灰度入口" ✗ —— 那个域名**没有对应路由** ✗，会把人指向错误的测试地址 ✗。
	if deployunit.IsPreReleaseUnit(ins) {
		if ins.TrafficBinding == nil || strings.TrimSpace(ins.TrafficBinding.BackendRef) == "" {
			acc.CheckBlocked = "预发还没有上游节点，需要把预发 Service 暴露给集群外网关（通常是 NodePort）"
		}
	}
	// 对外入口必须与该环境的网关归属一致 ✓（§10.0 ✓）：被接入环境**不许**把环境内地址
	// 当成用户入口 ✗（真实症状：地址能点、点了没反应 ✗，见 A43 ✓）。
	// 标记与判据都收口在 `gateway.EntryProblemForEnv` ✓（一处实现 ✓），这里只负责取值 ✓。
	//
	// ⚠️ **判的对象是 `entryJudgeURL`（地址来源 ✓），不是上面改写后的展示串** ✗（真实踩到 ✓）：
	// 展示串改成业务 Host 之后，`demo-worker-prod.local`（**两段** ⇒ 长得像 `<svc>.<ns>` ✓）
	// 会被误判成"环境内 DNS" ✗，而 `pre.demo-worker-prod.local`（**三段** ✓）同样打不开却**漏判** ✗
	// ⇒ 同一个网关、同一套数据面，一张页面上三张卡口径不一 ✗。
	// 判据必须与被判对象**同源** ✓：可达性由网关数据面地址决定 ✓，业务 Host 只决定"发什么 Host" ✓。
	// 读路径拿不到"声明的暴露方式" ⇒ 只走地址判据 ✓（`.svc` 这类**可证明**的形态 ✓）。
	acc.EntryUnreachable = gateway.EntryProblemForEnv(ctx, ins.EnvironmentId, entryJudgeURL, false)
	return &acc
}

func serviceHealthCached(ctx context.Context, serviceID string, cache *accessLookup) string {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return ""
	}
	if cache != nil {
		if v, ok := cache.healthBySvc[serviceID]; ok {
			return v
		}
	}
	hc := serviceHealthCheck(ctx, serviceID)
	if cache != nil {
		cache.healthBySvc[serviceID] = hc
	}
	return hc
}

func serviceHealthCheck(ctx context.Context, serviceID string) string {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return ""
	}
	// 读请求内同一服务只查一次 ✓（发版单详情实测 103 次 / 去重后仅 7 个服务 ✗）。
	hc, _ := reqcache.Memo(ctx, serviceHealthCacheKey(serviceID), func() (string, error) {
		var row application.AppService
		if err := datasource.DBFromCtx(ctx).Select("health_check").Where("id = ?", serviceID).Take(&row).Error; err != nil {
			return "", nil
		}
		return strings.TrimSpace(row.HealthCheck), nil
	})
	return hc
}

func resolveGatewayCached(ctx context.Context, ins *deployunit.DeployUnit, cache *accessLookup) (string, string) {
	if ins == nil {
		return "", ""
	}
	ref := ""
	if ins.TrafficBinding != nil {
		ref = strings.TrimSpace(ins.TrafficBinding.GatewayFacilityRef)
	}
	key := ins.Namespace + "|" + ins.EnvironmentId + "|" + ref
	if cache != nil {
		if v, ok := cache.gwByKey[key]; ok {
			return v[0], v[1]
		}
	}
	url, id := resolveGatewayForUnit(ctx, ins)
	if cache != nil {
		cache.gwByKey[key] = [2]string{url, id}
	}
	return url, id
}

func resolveGatewayForUnit(ctx context.Context, ins *deployunit.DeployUnit) (dataplaneURL, facilityID string) {
	if ins == nil {
		return "", ""
	}
	gwSvc := gateway.GetService()
	ref := ""
	if ins.TrafficBinding != nil {
		ref = strings.TrimSpace(ins.TrafficBinding.GatewayFacilityRef)
	}
	// 只读设施上的数据面地址。不能走 DescribeGateway：它会再查本环境部署单元，列表水合访问入口时会套娃。
	if ref != "" {
		fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(ref))
		if err == nil && fac != nil && fac.Kind == facility.KIND_GATEWAY {
			if gateway.AssertVisibleInNamespace(gateway.FromFacility(fac), ins.Namespace) == nil {
				return strings.TrimSpace(fac.DataplaneURL), strings.TrimSpace(fac.Id)
			}
		}
		return "", ref
	}
	q := gateway.NewQueryGatewayRequest()
	q.Namespace = ins.Namespace
	q.EnvironmentId = ins.EnvironmentId
	q.PageSize = 5
	set, err := gwSvc.QueryGateway(ctx, q)
	if err != nil || set == nil {
		return "", ""
	}
	for _, gw := range set.Items {
		if gw == nil {
			continue
		}
		if u := strings.TrimSpace(gw.DataplaneURL); u != "" {
			return u, strings.TrimSpace(gw.FacilityId)
		}
	}
	return "", ""
}

func dataplaneURLForUnit(ctx context.Context, ins *deployunit.DeployUnit) string {
	u, _ := resolveGatewayForUnit(ctx, ins)
	return u
}
