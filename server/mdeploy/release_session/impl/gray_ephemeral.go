package impl

import (
	"context"
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	labelEphemeralGray           = "mdeploy.ephemeral_gray"
	labelMdeployReleaseSessionID = "mdeploy.release_session_id"
)

// provisionEphemeralGrayUnit 为灰度发布会话自动创建临时灰度验证槽（办结/取消后释放）。
func (i *ReleaseSessionServiceImpl) provisionEphemeralGrayUnit(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil || sess.SessionType != releasesession.SESSION_GRAY {
		return nil
	}
	if strings.TrimSpace(sess.Progress.EphemeralGrayUnitId) != "" {
		return nil
	}
	laneID := strings.TrimSpace(sess.LaneId)
	if laneID == "" {
		return exception.NewBadRequest("lane_id is required for gray session")
	}
	units, err := i.queryLaneUnits(ctx, sess.Namespace, sess.ServiceId, sess.EnvironmentId, laneID)
	if err != nil {
		return err
	}
	template := pickGrayTemplateUnit(units)
	if template == nil {
		return exception.NewBadRequest("gray session lane requires standard slot_a and slot_b deploy units")
	}

	tpl := template.CreateDeployUnitSpec
	ephemeralLane := fmt.Sprintf("%s-gray-%s", laneID, sess.Id[:8])
	name := fmt.Sprintf("%s-gray-%s", tpl.Name, sess.Id[:8])
	if len(name) > 120 {
		name = name[:120]
	}

	wl := tpl.WorkloadSpec
	one := 1
	if wl.Replicas == nil || *wl.Replicas <= 0 {
		wl.Replicas = &one
	} else if *wl.Replicas > 2 {
		wl.Replicas = &one
	}

	labels := map[string]string{}
	for k, v := range tpl.Labels {
		labels[k] = v
	}
	labels[labelEphemeralGray] = "true"
	labels[labelMdeployReleaseSessionID] = sess.Id

	tb := deployunit.DefaultTrafficBinding(deployunit.CAPACITY_VALIDATION, deployunit.SHAPE_GRAY, deployunit.SLOT_GRAY)
	if template.TrafficBinding != nil {
		if template.TrafficBinding.Provider != "" {
			tb.Provider = template.TrafficBinding.Provider
		}
		tb.GatewayFacilityRef = template.TrafficBinding.GatewayFacilityRef
		tb.GatewayRef = template.TrafficBinding.GatewayRef
		// 白名单灰度路由需要节点；与模板同机房节点，会话侧可再改
		tb.BackendRef = template.TrafficBinding.BackendRef
	}
	if tb.Provider == deployunit.TRAFFIC_PROVIDER_APISIX && strings.TrimSpace(tb.BackendRef) == "" {
		return exception.NewBadRequest("灰度模板单元缺少 traffic_binding.backend_ref（host:port），无法创建临时灰度槽")
	}
	spec := deployunit.CreateDeployUnitSpec{
		Namespace:      tpl.Namespace,
		CreateBy:       operator,
		AppId:          tpl.AppId,
		ServiceId:      tpl.ServiceId,
		EnvironmentId:  tpl.EnvironmentId,
		EnvName:        tpl.EnvName,
		Platform:       tpl.Platform,
		Kind:           tpl.Kind,
		InstanceModel:  tpl.InstanceModel,
		SpecProfile:    tpl.SpecProfile,
		DeploySpecId:   tpl.DeploySpecId,
		Target:         tpl.Target,
		Name:           name,
		WorkloadSpec:   wl,
		Exposure:       tpl.Exposure,
		LaneId:         ephemeralLane,
		CapacityClass:  deployunit.CAPACITY_VALIDATION,
		ReleaseShape:   deployunit.SHAPE_GRAY,
		SlotRole:       deployunit.SLOT_GRAY,
		TrafficBinding: &tb,
		UpdateDeployUnitSpec: deployunit.UpdateDeployUnitSpec{
			Labels:      labels,
			Annotations: tpl.Annotations,
			Description: fmt.Sprintf("灰度发布会话 %s 自动创建的临时验证槽", sess.Id),
		},
	}
	deployunit.ApplyReleaseDefaults(&spec)

	du, err := deployunit.GetService().CreateDeployUnit(ctx, &deployunit.CreateDeployUnitRequest{CreateDeployUnitSpec: spec})
	if err != nil {
		return err
	}
	sess.Progress.EphemeralGrayUnitId = du.Id
	sess.Progress.PhaseHint = "灰度验证单元已就绪"
	sess.Message = "已自动创建灰度验证单元"
	return i.saveSession(ctx, sess)
}

// ReleaseHeldGrayUnit 发版单打开下一阶段时，释放灰度阶段办结后仍留着的临时槽。
func (i *ReleaseSessionServiceImpl) ReleaseHeldGrayUnit(ctx context.Context, namespace, sessionID, operator string) error {
	sess, err := i.getByID(ctx, sessionID, namespace)
	if err != nil || sess == nil {
		return err
	}
	if strings.TrimSpace(sess.Progress.EphemeralGrayUnitId) == "" {
		return nil
	}
	if err := i.releaseEphemeralGrayUnit(ctx, sess, operator); err != nil {
		return err
	}
	return i.saveSession(ctx, sess)
}

// releaseEphemeralGrayUnit 释放灰度旁路与临时单元；失败时保留 EphemeralGrayUnitId 便于重试。
func (i *ReleaseSessionServiceImpl) releaseEphemeralGrayUnit(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil {
		return nil
	}
	unitID := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId)
	if unitID == "" {
		return nil
	}
	if err := mtraffic.GetService().ReleaseGray(ctx, &mtraffic.ReleaseGrayRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		GrayDeployUnitId: unitID,
	}); err != nil {
		return exception.NewInternalServerError("释放灰度路由失败（已保留临时单元 Id，可重试办结/取消）: %v", err)
	}
	if _, err := deployunit.GetService().DeleteDeployUnit(ctx, &deployunit.DeleteDeployUnitRequest{
		DeployUnitId: unitID,
		Namespace:    sess.Namespace,
		Operator:     operator,
	}); err != nil {
		return exception.NewInternalServerError("删除临时灰度单元失败（网关旁路已释放，单元 Id 仍保留）: %v", err)
	}
	sess.Progress.EphemeralGrayUnitId = ""
	return nil
}

func pickGrayTemplateUnit(units []*deployunit.DeployUnit) *deployunit.DeployUnit {
	persistent := releasesession.PersistentStandardLaneUnits(units)
	ab := make([]*deployunit.DeployUnit, 0, 2)
	for _, u := range persistent {
		if u == nil {
			continue
		}
		if u.SlotRole == deployunit.SLOT_A || u.SlotRole == deployunit.SLOT_B {
			ab = append(ab, u)
		}
	}
	if len(ab) == 0 {
		return nil
	}
	// 优先克隆当前承接主流量的 A/B 槽（is_active 或仍有期望副本）
	for _, u := range ab {
		if u.TrafficBinding != nil && u.TrafficBinding.IsActive {
			return u
		}
	}
	for _, u := range ab {
		replicas := 0
		if u.WorkloadSpec.Replicas != nil {
			replicas = *u.WorkloadSpec.Replicas
		}
		if u.DesiredReplicas > 0 || replicas > 0 {
			return u
		}
	}
	for _, u := range ab {
		if u.SlotRole == deployunit.SLOT_A {
			return u
		}
	}
	return ab[0]
}
