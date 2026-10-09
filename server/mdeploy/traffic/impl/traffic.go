package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/types"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TrafficServiceImpl{})
}

var _ traffic.Service = (*TrafficServiceImpl)(nil)

type TrafficServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *TrafficServiceImpl) Name() string { return traffic.APP_NAME }

func (i *TrafficServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&traffic.TrafficOp{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *TrafficServiceImpl) SwitchTraffic(ctx context.Context, in *traffic.SwitchTrafficRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return nil, exception.NewNotFound("no deploy units in lane %s", in.LaneId)
	}
	var fromRole deployunit.SLOT_ROLE
	for _, u := range units {
		if u.TrafficBinding != nil && u.TrafficBinding.IsActive {
			fromRole = u.SlotRole
			break
		}
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return nil, err
	}
	if err := traffic.AssertServingSwitchTarget(units, in.ToSlotRole); err != nil {
		return nil, err
	}
	executed, err := traffic.ExecuteSwitch(ctx, route, fromRole, in.ToSlotRole)
	if err != nil {
		return nil, wrapAdapterErr("switch", err)
	}
	if err := i.updateLaneActiveSlot(ctx, units, in.ToSlotRole); err != nil {
		return nil, err
	}
	top := traffic.NewTrafficOpFromSwitch(*in, traffic.OP_SWITCH)
	top.FromSlotRole = fromRole
	top.ToSlotRole = in.ToSlotRole
	top.Executed = executed
	if executed {
		top.Message = fmt.Sprintf("adapter: switch active slot %s -> %s via %s", fromRole, in.ToSlotRole, route.Provider)
	} else if in.Remark != "" {
		top.Message = in.Remark
	} else {
		top.Message = fmt.Sprintf("ledger: switch active slot %s -> %s (no adapter execution)", fromRole, in.ToSlotRole)
	}
	if err := datasource.DBFromCtx(ctx).Create(top).Error; err != nil {
		return nil, err
	}
	return top, nil
}

func (i *TrafficServiceImpl) PromoteWeight(ctx context.Context, in *traffic.PromoteWeightRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
	if err != nil {
		return nil, err
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return nil, err
	}
	weights := traffic.BuildWeightSplitForLane(units, in.WeightPercent, deployunit.SLOT_ROLE(in.CandidateSlotRole))
	executed, err := traffic.ExecuteSetWeights(ctx, route, weights)
	if err != nil {
		return nil, wrapAdapterErr("set weights", err)
	}
	top := &traffic.TrafficOp{
		Id:               uuid.NewString(),
		CreateAt:         time.Now(),
		Namespace:        in.Namespace,
		ReleaseSessionId: in.ReleaseSessionId,
		ServiceId:        in.ServiceId,
		EnvironmentId:    in.EnvironmentId,
		LaneId:           in.LaneId,
		Kind:             traffic.OP_PROMOTE,
		WeightPercent:    in.WeightPercent,
		Executed:         executed,
		CreateBy:         in.Operator,
	}
	if executed {
		top.Message = fmt.Sprintf("adapter: promote weight to %d%% via %s", in.WeightPercent, route.Provider)
	} else if in.Remark != "" {
		top.Message = in.Remark
	} else {
		top.Message = fmt.Sprintf("ledger: promote weight to %d%% (no adapter execution)", in.WeightPercent)
	}
	if err := datasource.DBFromCtx(ctx).Create(top).Error; err != nil {
		return nil, err
	}
	return top, nil
}

func (i *TrafficServiceImpl) SyncBlueGreenFromReady(ctx context.Context, in *traffic.SyncBlueGreenFromReadyRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
	if err != nil {
		return nil, err
	}
	primary, opposite := traffic.PickBlueGreenSides(units, in.PrimarySlotRole, in.OppositeSlotRole)
	if primary == nil || opposite == nil {
		return nil, exception.NewBadRequest("蓝绿泳道需要两个 serving 槽才能按副本同步权重")
	}
	wOpp, wPri := traffic.BlueGreenWeightsFromReady(opposite.ReadyReplicas, primary.ReadyReplicas)
	weights := map[string]int{
		string(opposite.SlotRole): wOpp,
		string(primary.SlotRole):  wPri,
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return nil, err
	}
	executed, err := traffic.ExecuteSetWeights(ctx, route, weights)
	if err != nil {
		return nil, wrapAdapterErr("sync blue_green weights", err)
	}
	activeRole := primary.SlotRole
	if wOpp > wPri {
		activeRole = opposite.SlotRole
	} else if wOpp == wPri && opposite.TrafficBinding != nil && opposite.TrafficBinding.IsActive {
		activeRole = opposite.SlotRole
	}
	if err := i.updateLaneActiveSlot(ctx, units, activeRole); err != nil {
		return nil, err
	}
	top := &traffic.TrafficOp{
		Id:               uuid.NewString(),
		CreateAt:         time.Now(),
		Namespace:        in.Namespace,
		ReleaseSessionId: in.ReleaseSessionId,
		ServiceId:        in.ServiceId,
		EnvironmentId:    in.EnvironmentId,
		LaneId:           in.LaneId,
		Kind:             traffic.OP_PROMOTE,
		WeightPercent:    wOpp,
		Executed:         executed,
		CreateBy:         in.Operator,
	}
	msg := fmt.Sprintf("副本驱动权重：%s=%d%%（ready %d）· %s=%d%%（ready %d）",
		opposite.SlotRole, wOpp, opposite.ReadyReplicas, primary.SlotRole, wPri, primary.ReadyReplicas)
	if in.Remark != "" {
		msg = in.Remark + "；" + msg
	}
	if executed {
		top.Message = "adapter: " + msg
	} else {
		top.Message = "ledger: " + msg + " (no adapter execution)"
	}
	if err := datasource.DBFromCtx(ctx).Create(top).Error; err != nil {
		return nil, err
	}
	return top, nil
}

func (i *TrafficServiceImpl) ApplyWhitelist(ctx context.Context, in *traffic.ApplyWhitelistRequest) (*traffic.TrafficOp, error) {
	_, _ = ctx, in
	return nil, exception.NewBadRequest("直送临时槽已停用。命中只盖 x-release-tag，再按本场标签选择临时槽")
}

func (i *TrafficServiceImpl) SelectReleaseTagSlot(ctx context.Context, in *traffic.SelectReleaseTagSlotRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	units, err := i.loadLaneUnitsWithGray(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, in.GrayDeployUnitId)
	if err != nil {
		return err
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return err
	}
	if route.Provider != "" && route.Provider != deployunit.TRAFFIC_PROVIDER_APISIX {
		return exception.NewBadRequest("当前入口不能按标签选择临时槽，流量留在当前线上")
	}
	return traffic.APISIXAdapter{}.SelectReleaseTagSlot(ctx, route, in.ReleaseTag)
}

func (i *TrafficServiceImpl) InstallAdmitPlugin(ctx context.Context, in *traffic.InstallAdmitPluginRequest) error {
	if in == nil || len(in.Plugin) == 0 {
		return exception.NewBadRequest("白名单插件配置为空")
	}
	route, err := i.admitRouteContext(ctx, in)
	if err != nil {
		return err
	}
	if route.Provider != "" && route.Provider != deployunit.TRAFFIC_PROVIDER_APISIX {
		return exception.NewBadRequest("当前入口不是 APISIX，白名单插件挂不上去")
	}
	return traffic.APISIXAdapter{}.InstallAdmitPlugin(ctx, route, in.Plugin)
}

// admitRouteContext 解析白名单该挂到哪条入口路由。
// 调用方钉了 DeployUnitId 就用它：无泳道的正式入口 lane_id 为空、route id 来自 gateway_ref，
// 按泳道解析拿不到节点，会把插件挂空。没钉才退回按泳道解析（老路径）。
func (i *TrafficServiceImpl) admitRouteContext(ctx context.Context, in *traffic.InstallAdmitPluginRequest) (*traffic.RouteContext, error) {
	if unitID := strings.TrimSpace(in.DeployUnitId); unitID != "" {
		desc := deployunit.NewDescribeDeployUnitRequest(unitID)
		desc.Namespace = in.Namespace
		unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
		if err != nil {
			return nil, err
		}
		if unit == nil {
			return nil, exception.NewBadRequest("入口部署单元不存在，白名单插件挂不上去")
		}
		namespace := strings.TrimSpace(unit.Namespace)
		if namespace == "" {
			namespace = in.Namespace
		}
		return traffic.BuildRouteContext(namespace, unit.ServiceId, unit.EnvironmentId,
			unit.LaneId, []*deployunit.DeployUnit{unit}), nil
	}
	units, err := i.loadLaneUnitsWithGray(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, "")
	if err != nil {
		return nil, err
	}
	return i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
}

func (i *TrafficServiceImpl) SyncGatewayReleaseTag(ctx context.Context, in *traffic.SyncGatewayReleaseTagRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
	if err != nil {
		return nil, err
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return nil, err
	}
	tag := strings.TrimSpace(in.ReleaseTag)
	if in.Clear {
		tag = ""
	} else {
		tag, err = traffic.ApplyEntryDye(route, in.Dye, tag)
		if err != nil {
			return nil, err
		}
	}
	executed, err := traffic.ExecuteSyncReleaseTagHeader(ctx, route, tag)
	if err != nil {
		return nil, wrapAdapterErr("sync gateway release tag", err)
	}
	top := &traffic.TrafficOp{
		Id:               uuid.NewString(),
		CreateAt:         time.Now(),
		Namespace:        in.Namespace,
		ReleaseSessionId: in.ReleaseSessionId,
		ServiceId:        in.ServiceId,
		EnvironmentId:    in.EnvironmentId,
		LaneId:           in.LaneId,
		Kind:             traffic.OP_GATEWAY_TAG,
		ReleaseTag:       tag,
		Executed:         executed,
		CreateBy:         in.Operator,
	}
	if executed {
		if tag == "" {
			top.Message = fmt.Sprintf("adapter: cleared %s on serving route via %s", traffic.ReleaseTagHeaderName, route.Provider)
		} else if route.Dye != nil {
			top.Message = fmt.Sprintf("adapter: %s=%s after dye admit via %s", traffic.ReleaseTagHeaderName, tag, route.Provider)
		} else {
			top.Message = fmt.Sprintf("adapter: set %s=%s on serving route via %s", traffic.ReleaseTagHeaderName, tag, route.Provider)
		}
	} else if in.Remark != "" {
		top.Message = in.Remark
	} else if tag == "" {
		top.Message = "ledger: gateway release tag cleared (no adapter execution)"
	} else {
		top.Message = fmt.Sprintf("ledger: gateway release tag %s (no adapter execution)", tag)
	}
	if err := datasource.DBFromCtx(ctx).Create(top).Error; err != nil {
		return nil, err
	}
	return top, nil
}

func (i *TrafficServiceImpl) ObserveTraffic(ctx context.Context, in *traffic.ObserveTrafficRequest) (*traffic.ObserveResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
	if err != nil {
		return nil, err
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return nil, err
	}
	routeID, _ := traffic.RouteID(route)
	weights, executed, err := traffic.ExecuteObserve(ctx, route)
	if err != nil {
		return nil, wrapAdapterErr("observe", err)
	}
	out := &traffic.ObserveResult{
		Provider:           string(route.Provider),
		RouteId:            routeID,
		GatewayFacilityRef: route.GatewayFacilityRef,
		Weights:            weights,
		Executed:           executed,
	}
	if out.GatewayFacilityRef == "" && route.Provider == deployunit.TRAFFIC_PROVIDER_APISIX {
		if ins, err := facility.PickGateway(ctx, route.EnvironmentId, ""); err == nil && ins != nil {
			out.GatewayFacilityRef = ins.Id
		}
	}
	if !executed {
		switch route.Provider {
		case deployunit.TRAFFIC_PROVIDER_LB, deployunit.TRAFFIC_PROVIDER_MESH:
			out.Message = "Webhook 执行面不支持权重观测，请到外部控制器查看"
		default:
			out.Message = "ledger-only（未调用执行面）"
		}
	}
	return out, nil
}

func (i *TrafficServiceImpl) ReleaseGray(ctx context.Context, in *traffic.ReleaseGrayRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return err
	}
	units, err := i.loadLaneUnitsWithGray(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, in.GrayDeployUnitId)
	if err != nil {
		return err
	}
	route, err := i.buildLaneRoute(in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, units)
	if err != nil {
		return err
	}
	_, err = traffic.ExecuteReleaseGray(ctx, route)
	if err != nil {
		return wrapAdapterErr("release gray", err)
	}
	return nil
}

func (i *TrafficServiceImpl) buildLaneRoute(namespace, serviceID, envID, laneID string, units []*deployunit.DeployUnit) (*traffic.RouteContext, error) {
	if err := traffic.AssertLaneTrafficBindingConsistent(units); err != nil {
		return nil, err
	}
	return traffic.BuildRouteContext(namespace, serviceID, envID, laneID, units), nil
}

func (i *TrafficServiceImpl) listLaneUnits(ctx context.Context, namespace, serviceID, envID, laneID string) ([]*deployunit.DeployUnit, error) {
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = namespace
	req.ServiceId = serviceID
	req.EnvironmentId = envID
	req.LaneId = laneID
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	return set.Items, nil
}

func (i *TrafficServiceImpl) loadLaneUnitsWithGray(ctx context.Context, namespace, serviceID, envID, laneID, grayID string) ([]*deployunit.DeployUnit, error) {
	units, err := i.listLaneUnits(ctx, namespace, serviceID, envID, laneID)
	if err != nil {
		return nil, err
	}
	grayID = strings.TrimSpace(grayID)
	if grayID == "" {
		return units, nil
	}
	for _, u := range units {
		if u != nil && u.Id == grayID {
			return units, nil
		}
	}
	desc := deployunit.NewDescribeDeployUnitRequest(grayID)
	desc.Namespace = namespace
	du, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil {
		return nil, err
	}
	if du != nil {
		du.Namespace = namespace
		units = append(units, du)
	}
	return units, nil
}

func (i *TrafficServiceImpl) updateLaneActiveSlot(ctx context.Context, units []*deployunit.DeployUnit, active deployunit.SLOT_ROLE) error {
	for _, u := range units {
		if u == nil {
			continue
		}
		tb := u.TrafficBinding
		if tb == nil {
			tb = &deployunit.TrafficBinding{}
		}
		tb.IsActive = u.SlotRole == active
		tb.Normalize()
		u.TrafficBinding = tb
		if err := i.patchTrafficBinding(ctx, u.Id, tb); err != nil {
			return err
		}
	}
	return nil
}

func (i *TrafficServiceImpl) patchTrafficBinding(ctx context.Context, unitID string, tb *deployunit.TrafficBinding) error {
	patch := &deployunit.DeployUnit{}
	patch.Id = unitID
	patch.TrafficBinding = tb
	return datasource.DBFromCtx(ctx).Model(patch).
		Select("TrafficBinding").
		Updates(patch).Error
}

func (i *TrafficServiceImpl) QueryTrafficOp(ctx context.Context, in *traffic.QueryTrafficOpRequest) (*types.Set[*traffic.TrafficOp], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	set := types.New[*traffic.TrafficOp]()
	query := datasource.DBFromCtx(ctx).Model(&traffic.TrafficOp{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.ReleaseSessionId); v != "" {
		query = query.Where("release_session_id = ?", v)
	}
	if v := strings.TrimSpace(in.ServiceId); v != "" {
		query = query.Where("service_id = ?", v)
	}
	if v := strings.TrimSpace(in.EnvironmentId); v != "" {
		query = query.Where("environment_id = ?", v)
	}
	if v := strings.TrimSpace(in.LaneId); v != "" {
		query = query.Where("lane_id = ?", v)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").Offset(int(in.Page.ComputeOffset())).Limit(int(in.Page.PageSize)).Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *TrafficServiceImpl) DescribeTrafficOp(ctx context.Context, in *traffic.DescribeTrafficOpRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.TrafficOpId == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	out := &traffic.TrafficOp{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", in.TrafficOpId)
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(out).Error; err != nil {
		return nil, exception.NewNotFound("traffic op %s not found", in.TrafficOpId)
	}
	return out, nil
}

func (i *TrafficServiceImpl) RestoreBaselineServing(ctx context.Context, in *traffic.RestoreServingRequest) (*traffic.TrafficOp, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	units, err := i.listServiceEnvUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId)
	if err != nil {
		return nil, err
	}
	if lid := strings.TrimSpace(in.LaneId); lid != "" {
		filtered := make([]*deployunit.DeployUnit, 0, len(units))
		for _, u := range units {
			if u != nil && strings.TrimSpace(u.LaneId) == lid {
				filtered = append(filtered, u)
			}
		}
		if len(filtered) > 0 {
			units = filtered
		}
	}
	plan := traffic.PlanRestoreServing(units, in.BaselineSlotRole, in.PreferSwitchToBaseline)
	switch plan.Kind {
	case traffic.RestorePromoteZero:
		top, err := i.PromoteWeight(ctx, &traffic.PromoteWeightRequest{
			Namespace:        in.Namespace,
			ServiceId:        in.ServiceId,
			EnvironmentId:    in.EnvironmentId,
			LaneId:           plan.LaneId,
			WeightPercent:    0,
			ReleaseSessionId: in.ReleaseSessionId,
			Operator:         in.Operator,
			Remark:           in.Remark,
		})
		if err != nil {
			return nil, err
		}
		// 金丝雀收回后主槽（slot_a）接流；对齐 is_active，避免 UI/账本停在中间态
		laneUnits, lerr := i.listLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, plan.LaneId)
		if lerr == nil {
			if stable, _ := traffic.FindMultiSlotCanaryPair(laneUnits); stable != nil {
				if uerr := i.updateLaneActiveSlot(ctx, laneUnits, stable.SlotRole); uerr != nil {
					i.log.Warn().Err(uerr).Str("lane_id", plan.LaneId).Msg("restore baseline: update is_active failed")
				}
			}
		}
		return top, nil
	case traffic.RestoreSwitchSlot:
		return i.SwitchTraffic(ctx, &traffic.SwitchTrafficRequest{
			Namespace:        in.Namespace,
			ServiceId:        in.ServiceId,
			EnvironmentId:    in.EnvironmentId,
			LaneId:           plan.LaneId,
			ToSlotRole:       plan.ToSlotRole,
			ReleaseSessionId: in.ReleaseSessionId,
			Operator:         in.Operator,
			Remark:           in.Remark,
		})
	default:
		return nil, nil
	}
}

func (i *TrafficServiceImpl) listServiceEnvUnits(ctx context.Context, namespace, serviceID, envID string) ([]*deployunit.DeployUnit, error) {
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = namespace
	req.ServiceId = serviceID
	req.EnvironmentId = envID
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	return set.Items, nil
}

func wrapAdapterErr(op string, err error) error {
	if err == nil {
		return nil
	}
	var api *exception.ApiException
	if errors.As(err, &api) {
		return api
	}
	return exception.NewInternalServerError("traffic adapter %s failed: %v", op, err)
}
