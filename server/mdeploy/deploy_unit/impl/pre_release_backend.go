package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *DeployUnitServiceImpl) SyncPreReleaseBackend(ctx context.Context, in *deployunit.DescribeDeployUnitRequest) (*deployunit.DeployUnit, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if !deployunit.IsPreReleaseUnit(unit) {
		return unit, nil
	}
	if unit.Platform != deployunit.PLATFORM_K8S {
		return unit, nil
	}
	siblings := i.listServiceEnvUnits(ctx, unit)
	serving := deployunit.PickServingUnit(siblings)
	servingHint := ""
	if serving != nil && serving.TrafficBinding != nil {
		servingHint = serving.TrafficBinding.BackendRef
	}
	backend := ""
	if unit.TrafficBinding != nil {
		backend = strings.TrimSpace(unit.TrafficBinding.BackendRef)
	}
	preferRef := ""
	if unit.TrafficBinding != nil && strings.TrimSpace(unit.TrafficBinding.GatewayFacilityRef) != "" {
		preferRef = unit.TrafficBinding.GatewayFacilityRef
	} else {
		preferRef = deployunit.ServingGatewayRef(serving)
	}
	gatewayInCluster := deployunit.GatewayPlacementInCluster(ctx, unit.EnvironmentId, preferRef)
	if deployunit.PreReleaseExposureNeedsHeal(unit) || backend == "" {
		deployunit.ApplyPreReleaseExposureToUnit(unit, serving, gatewayInCluster)
	}
	if deployunit.PreReleaseNeedsNodePort(servingHint, gatewayInCluster) {
		unit.Exposure.Type = deployunit.EXPOSURE_NODE_PORT
		unit.Exposure.Enabled = true
	}
	yamlText := deployunit.WorkloadServiceYAML(unit)
	if strings.TrimSpace(yamlText) == "" {
		return unit, nil
	}
	cli, err := k8sops.ResolveClient(ctx, unit)
	if err != nil {
		return nil, exception.NewBadRequest("预发 Service 同步失败：%s", err.Error())
	}
	defer cli.Close()
	ns := k8sops.K8sNamespace(unit)
	svc, err := cli.ApplyServiceYAML(ctx, ns, yamlText)
	if err != nil {
		return nil, exception.NewBadRequest("预发 Service 同步失败：%s", err.Error())
	}
	ep := deployunit.ServiceEndpoint{
		Name:      svc.Name,
		Namespace: svc.Namespace,
		Type:      string(svc.Spec.Type),
		ClusterIP: svc.Spec.ClusterIP,
	}
	if len(svc.Spec.Ports) > 0 {
		ep.Port = int(svc.Spec.Ports[0].Port)
		ep.NodePort = int(svc.Spec.Ports[0].NodePort)
	}
	ref := deployunit.BackendRefFromService(ep, servingHint, gatewayInCluster)
	tbChanged := false
	if unit.TrafficBinding == nil {
		tb := deployunit.DefaultTrafficBinding(unit.CapacityClass, unit.ReleaseShape, unit.SlotRole)
		unit.TrafficBinding = &tb
		tbChanged = true
	}
	if ref != "" && strings.TrimSpace(unit.TrafficBinding.BackendRef) != ref {
		unit.TrafficBinding.BackendRef = ref
		tbChanged = true
	}
	if unit.TrafficBinding.Provider != deployunit.TRAFFIC_PROVIDER_APISIX ||
		!unit.TrafficBinding.IsActive ||
		strings.TrimSpace(unit.TrafficBinding.GatewayRef) != "" {
		unit.TrafficBinding.Provider = deployunit.TRAFFIC_PROVIDER_APISIX
		unit.TrafficBinding.IsActive = true
		unit.TrafficBinding.GatewayRef = ""
		tbChanged = true
	}
	if tbChanged {
		now := time.Now()
		unit.UpdateAt = &now
		if err := datasource.DBFromCtx(ctx).Where("id = ?", unit.Id).Save(unit).Error; err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(unit.TrafficBinding.BackendRef) != "" {
		route := traffic.BuildRouteContext(unit.Namespace, unit.ServiceId, unit.EnvironmentId, unit.LaneId, []*deployunit.DeployUnit{unit})
		route.ReleaseTag = apprelease.LookupPreChainTag(ctx, unit.Namespace, unit.ServiceId, unit.EnvironmentId)
		if err := traffic.ExecuteEnsurePreRelease(ctx, route); err != nil {
			return unit, exception.NewBadRequest("预发网关上游同步失败：%s", err.Error())
		}
	}
	return unit, nil
}

func (i *DeployUnitServiceImpl) listServiceEnvUnits(ctx context.Context, unit *deployunit.DeployUnit) []*deployunit.DeployUnit {
	if unit == nil {
		return nil
	}
	var items []*deployunit.DeployUnit
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ?", unit.Namespace, unit.ServiceId, unit.EnvironmentId).
		Limit(50).
		Find(&items).Error
	if err != nil {
		return nil
	}
	return items
}

func serviceEnvQuery(unit *deployunit.DeployUnit) *deployunit.QueryDeployUnitRequest {
	q := deployunit.NewQueryDeployUnitRequest()
	if unit == nil {
		return q
	}
	q.Namespace = unit.Namespace
	q.ServiceId = unit.ServiceId
	q.EnvironmentId = unit.EnvironmentId
	q.PageSize = 50
	return q
}
