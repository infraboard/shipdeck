package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ServiceInstanceServiceImpl) SyncServiceInstances(ctx context.Context, in *serviceinstance.SyncServiceInstancesRequest) (*types.Set[*serviceinstance.ServiceInstance], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	descReq := deployunit.NewDescribeDeployUnitRequest(in.DeployUnitId)
	descReq.Namespace = in.Namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		in.Namespace = unit.Namespace
	}

	desired := unit.DesiredReplicas
	if unit.WorkloadSpec.Replicas != nil && *unit.WorkloadSpec.Replicas >= 0 {
		desired = *unit.WorkloadSpec.Replicas
	}
	// Desired 以部署单元期望为准（含 0=已缩空）；禁止用 Pod 数回写 Desired。
	// 若集群 Deployment.spec.replicas 与期望漂移，先把期望推回集群再采 Ready，
	// 否则会出现 Ready 3 / Desired 0 卡死蓝绿门禁，「同步运行态」也解不开。

	kind := defaultInstanceKind(unit)
	syncedLive := false
	if unit.Platform == deployunit.PLATFORM_K8S {
		if rerr := i.reconcileK8sDesiredReplicas(ctx, unit, desired); rerr != nil {
			i.log.Warn().Err(rerr).Str("deploy_unit_id", unit.Id).Msg("reconcile k8s desired replicas failed")
		}
		if n, serr := i.syncK8sPods(ctx, unit); serr != nil {
			i.log.Warn().Msgf("k8s live sync failed, fallback placeholders: %s", serr)
		} else if n > 0 {
			syncedLive = true
		} else {
			i.log.Info().Str("deploy_unit_id", unit.Id).Msg("k8s live sync returned 0 pods")
			syncedLive = true // 0 pods 也是真实态（例如缩到 0），不要再灌占位
		}
	} else {
		i.log.Info().
			Str("deploy_unit_id", in.DeployUnitId).
			Str("platform", string(unit.Platform)).
			Msg("SyncServiceInstances: non-k8s platform uses member placeholders")
	}

	if !syncedLive {
		placeholderDesired := desired
		if placeholderDesired <= 0 {
			placeholderDesired = 0
		}
		if placeholderDesired > 0 {
			if err := i.ensureReplicaPlaceholders(ctx, unit, placeholderDesired, kind); err != nil {
				return nil, err
			}
		}
	}

	set, err := i.queryByUnit(ctx, unit.Id, unit.Namespace)
	if err != nil {
		return nil, err
	}

	ready := 0
	for _, item := range set.Items {
		if item != nil && item.Ready {
			ready++
		}
	}
	i.writeUnitReplicaSummary(ctx, unit, desired, ready)
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(unit.Namespace).
		SetType(event.TypeServiceInstanceSynced).
		SetResourceKind(event.ResourceKindServiceInstance).
		SetResourceName(unit.Name).
		SetMessage(fmt.Sprintf("同步运行实例（%d 个）", len(set.Items))).
		SetOperator(in.Operator).
		SetLabel(event.LabelDeployUnitID, unit.Id).
		SetLabel(event.LabelEnvironmentID, unit.EnvironmentId))
	return set, nil
}

func defaultInstanceKind(unit *deployunit.DeployUnit) serviceinstance.INSTANCE_KIND {
	switch unit.Platform {
	case deployunit.PLATFORM_K8S:
		return serviceinstance.INSTANCE_KIND_POD
	case deployunit.PLATFORM_VM:
		switch unit.Kind {
		case deployunit.KIND_DOCKER_COMPOSE, deployunit.KIND_CONTAINER_GROUP:
			return serviceinstance.INSTANCE_KIND_CONTAINER
		default:
			return serviceinstance.INSTANCE_KIND_VM
		}
	default:
		return serviceinstance.INSTANCE_KIND_CLOUD_RESOURCE
	}
}

func (i *ServiceInstanceServiceImpl) ensureReplicaPlaceholders(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	desired int,
	kind serviceinstance.INSTANCE_KIND,
) error {
	existing, err := i.queryByUnit(ctx, unit.Id, unit.Namespace)
	if err != nil {
		return err
	}
	byKey := map[string]*serviceinstance.ServiceInstance{}
	for _, item := range existing.Items {
		if item == nil {
			continue
		}
		byKey[item.InstanceKey] = item
	}

	for idx := 0; idx < desired; idx++ {
		key := fmt.Sprintf("replica-%d", idx)
		if _, ok := byKey[key]; ok {
			continue
		}
		_, err := i.UpsertServiceInstance(ctx, &serviceinstance.UpsertServiceInstanceRequest{
			CreateServiceInstanceSpec: serviceinstance.CreateServiceInstanceSpec{
				Namespace:    unit.Namespace,
				DeployUnitId: unit.Id,
				InstanceKey:  key,
				Kind:         kind,
				Location: serviceinstance.InstanceLocation{
					NodeName: unit.Target.K8sNamespace,
					Hostname: key,
				},
				Runtime: serviceinstance.InstanceRuntime{
					ArtifactRef: unit.WorkloadSpec.ArtifactRef,
					ArtifactTag: unit.WorkloadSpec.ArtifactTag,
					Image:       unit.WorkloadSpec.ArtifactRef,
				},
			},
			ServiceInstanceStatus: serviceinstance.ServiceInstanceStatus{
				Status:  serviceinstance.INSTANCE_STATUS_PENDING,
				Ready:   false,
				Phase:   "Pending",
				Message: "placeholder from sync (awaiting runtime)",
				Extras:  map[string]string{"source": "mdeploy_sync"},
			},
		})
		if err != nil {
			return err
		}
	}

	// 缩容：删除多余 placeholder（仅 source=mdeploy_sync）
	for key, item := range byKey {
		if !strings.HasPrefix(key, "replica-") {
			continue
		}
		var idx int
		if _, err := fmt.Sscanf(key, "replica-%d", &idx); err != nil {
			continue
		}
		if idx < desired {
			continue
		}
		if item.Extras != nil && item.Extras["source"] == "mdeploy_sync" {
			_ = deleteServiceInstanceCascade(ctx, item.Id)
		}
	}
	return nil
}

func (i *ServiceInstanceServiceImpl) queryByUnit(ctx context.Context, deployUnitId, ns string) (*types.Set[*serviceinstance.ServiceInstance], error) {
	req := serviceinstance.NewQueryServiceInstanceRequest()
	req.DeployUnitId = deployUnitId
	req.Namespace = ns
	req.PageRequest.PageSize = 500
	req.PageRequest.PageNumber = 1
	return i.QueryServiceInstance(ctx, req)
}

func (i *ServiceInstanceServiceImpl) writeUnitReplicaSummary(ctx context.Context, unit *deployunit.DeployUnit, desired, ready int) {
	db := datasource.DBFromCtx(ctx)
	now := time.Now()
	err := db.Model(&deployunit.DeployUnit{}).
		Where("id = ?", unit.Id).
		Updates(map[string]any{
			"desired_replicas": desired,
			"ready_replicas":   ready,
			"update_at":        &now,
		}).Error
	if err != nil {
		i.log.Warn().Msgf("write unit replica summary failed: %s", err)
	}
}

func (i *ServiceInstanceServiceImpl) UpsertServiceInstance(ctx context.Context, in *serviceinstance.UpsertServiceInstanceRequest) (*serviceinstance.ServiceInstance, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	db := datasource.DBFromCtx(ctx)
	existing := &serviceinstance.ServiceInstance{}
	err := db.Where("deploy_unit_id = ? AND instance_key = ?", in.DeployUnitId, in.InstanceKey).
		First(existing).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	now := time.Now()
	if err == gorm.ErrRecordNotFound {
		ins := serviceinstance.NewServiceInstance(in.CreateServiceInstanceSpec)
		ins.ServiceInstanceStatus = in.ServiceInstanceStatus
		if ins.Status == "" {
			ins.Status = serviceinstance.INSTANCE_STATUS_UNKNOWN
		}
		if ins.Extras == nil {
			ins.Extras = map[string]string{}
		}
		if err := db.Create(ins).Error; err != nil {
			return nil, err
		}
		return ins, nil
	}

	if ns := strings.TrimSpace(in.Namespace); ns != "" && existing.Namespace != ns {
		return nil, exception.NewNotFound("service instance not found")
	}

	// 启动/就绪时间必须**先合并再覆盖** ✓：k8s 同步在 Pending / CrashLoopBackOff（Waiting 态）
	// 取不到 `state.running.startedAt` ✗，照原样覆盖会让实例列表的「启动时间」闪成 `-` ✗。
	// 合并规则只有一处实现（`serviceinstance.MergeInstanceTimes` ✓）。
	times := serviceinstance.MergeInstanceTimes(in.ServiceInstanceStatus, existing.Times(), now)

	prevObservedAt := existing.ObservedAt
	existing.CreateServiceInstanceSpec = in.CreateServiceInstanceSpec
	existing.ServiceInstanceStatus = in.ServiceInstanceStatus
	// 通用 upsert 未带 observed_at 时保留已有观测时间；只有 k8s sync 显式传入才更新。
	if existing.ObservedAt == nil {
		existing.ObservedAt = prevObservedAt
	}
	existing.StartedAt = times.StartedAt
	existing.ReadyAt = times.ReadyAt
	if existing.Extras == nil {
		existing.Extras = map[string]string{}
	}
	existing.UpdateAt = &now

	if err := db.Where("id = ?", existing.Id).Save(existing).Error; err != nil {
		return nil, err
	}
	return existing, nil
}

func (i *ServiceInstanceServiceImpl) UpdateServiceInstanceStatus(ctx context.Context, in *serviceinstance.UpdateServiceInstanceStatusRequest) (*serviceinstance.ServiceInstance, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	ins, err := i.getById(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	// 与 Upsert 走同一条合并规则 ✓（这里也曾直接把 nil 覆盖上去 ⇒ 会把已记录的启动时间抹掉 ✗）
	times := serviceinstance.MergeInstanceTimes(in.ServiceInstanceStatus, ins.Times(), now)

	ins.Status = in.Status
	ins.Ready = in.Ready
	ins.Phase = in.Phase
	ins.Message = in.Message
	ins.StartedAt = times.StartedAt
	ins.ReadyAt = times.ReadyAt
	ins.HeartbeatAt = in.HeartbeatAt
	if in.Extras != nil {
		ins.Extras = in.Extras
	}
	ins.UpdateAt = &now

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeServiceInstanceUpdated).
		SetResourceKind(event.ResourceKindServiceInstance).
		SetResourceName(ins.InstanceKey).
		SetMessage("更新运行实例状态").
		SetOperator("").
		SetLabel(event.LabelDeployUnitID, ins.DeployUnitId).
		SetLabel(event.LabelServiceInstanceID, ins.Id))
	return ins, nil
}

func (i *ServiceInstanceServiceImpl) QueryServiceInstance(ctx context.Context, in *serviceinstance.QueryServiceInstanceRequest) (*types.Set[*serviceinstance.ServiceInstance], error) {
	if in == nil {
		in = serviceinstance.NewQueryServiceInstanceRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = serviceinstance.NewQueryServiceInstanceRequest().PageRequest
	}

	set := types.New[*serviceinstance.ServiceInstance]()
	query := datasource.DBFromCtx(ctx).Model(&serviceinstance.ServiceInstance{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.DeployUnitId); v != "" {
		query = query.Where("deploy_unit_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.Kind)); v != "" {
		query = query.Where("kind = ?", v)
	}
	if v := strings.TrimSpace(string(in.Status)); v != "" {
		query = query.Where("status = ?", v)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		query = query.Where("instance_key LIKE ?", "%"+kw+"%")
	}
	if in.Ready != nil {
		query = query.Where("ready = ?", *in.Ready)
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

func (i *ServiceInstanceServiceImpl) DescribeServiceInstance(ctx context.Context, in *serviceinstance.DescribeServiceInstanceRequest) (*serviceinstance.ServiceInstance, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	return i.getById(ctx, in.ServiceInstanceId, in.Namespace)
}

func (i *ServiceInstanceServiceImpl) DeleteServiceInstance(ctx context.Context, in *serviceinstance.DeleteServiceInstanceRequest) (*serviceinstance.ServiceInstance, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ins, err := i.getById(ctx, in.ServiceInstanceId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := deleteServiceInstanceCascade(ctx, ins.Id); err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeServiceInstanceDeleted).
		SetResourceKind(event.ResourceKindServiceInstance).
		SetResourceName(ins.InstanceKey).
		SetMessage("删除运行实例").
		SetOperator(in.Operator).
		SetLabel(event.LabelDeployUnitID, ins.DeployUnitId).
		SetLabel(event.LabelServiceInstanceID, ins.Id))
	return ins, nil
}

func (i *ServiceInstanceServiceImpl) getById(ctx context.Context, id, ns string) (*serviceinstance.ServiceInstance, error) {
	ins := &serviceinstance.ServiceInstance{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	err := query.First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("service instance %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}
