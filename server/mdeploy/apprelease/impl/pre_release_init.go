package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func stageWantsPhase(stage *apprelease.ReleaseStage, phase string) bool {
	if stage == nil {
		return false
	}
	phase = strings.ToLower(strings.TrimSpace(phase))
	for _, p := range stage.RequiredPhases {
		if strings.EqualFold(strings.TrimSpace(p), phase) {
			return true
		}
	}
	for i := range stage.Phases {
		if strings.EqualFold(strings.TrimSpace(stage.Phases[i].Phase), phase) {
			return true
		}
	}
	return false
}

func (i *ApplicationReleaseServiceImpl) InitStagePreRelease(ctx context.Context, in *apprelease.InitStagePreReleaseRequest) (*apprelease.InitStagePreReleaseResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ApplicationReleaseId = strings.TrimSpace(in.ApplicationReleaseId)
	in.StageKey = strings.TrimSpace(in.StageKey)
	in.ServiceId = strings.TrimSpace(in.ServiceId)
	if in.ApplicationReleaseId == "" || in.StageKey == "" {
		return nil, exception.NewBadRequest("发版单和环境都要指定")
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("只有进行中的发版单才能初始化发布槽")
	}
	if rel.CurrentStageKey != "" && rel.CurrentStageKey != in.StageKey {
		return nil, exception.NewBadRequest("只能给当前焦点环境初始化发布槽")
	}
	_, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	wantPre := stageWantsPhase(stage, "pre")
	wantGray := stageWantsPhase(stage, "gray")
	if !wantPre && !wantGray {
		return nil, exception.NewBadRequest("这个环境只有正式阶段，正式槽在部署单元里准备，不用在这里初始化")
	}
	want := map[string]struct{}{}
	if in.ServiceId != "" {
		want[in.ServiceId] = struct{}{}
	}
	du := deployunit.GetService()
	out := &apprelease.InitStagePreReleaseResult{Items: []apprelease.InitPreReleaseMemberResult{}}
	req := func(sid string) *deployunit.EnsurePreReleaseUnitRequest {
		return &deployunit.EnsurePreReleaseUnitRequest{
			Namespace:     rel.Namespace,
			ServiceId:     sid,
			EnvironmentId: stage.EnvironmentId,
			CreateBy:      in.Operator,
		}
	}
	appendItem := func(item apprelease.InitPreReleaseMemberResult) {
		if item.Error != "" {
			out.Failed++
		} else if item.Created {
			out.Created++
		} else {
			out.Existed++
		}
		out.Items = append(out.Items, item)
	}
	ensureKind := func(sid, kind string, run func() (*deployunit.EnsurePreReleaseUnitResult, error)) {
		item := apprelease.InitPreReleaseMemberResult{ServiceId: sid, Kind: kind}
		res, eerr := run()
		if eerr != nil {
			item.Error = eerr.Error()
			appendItem(item)
			return
		}
		if res != nil && res.Unit != nil {
			item.DeployUnitId = res.Unit.Id
			item.Name = res.Unit.Name
			item.Created = res.Created
		}
		appendItem(item)
	}

	for _, member := range rel.Members {
		sid := strings.TrimSpace(member.ServiceId)
		if sid == "" {
			continue
		}
		if len(want) > 0 {
			if _, ok := want[sid]; !ok {
				continue
			}
		}
		q := deployunit.NewQueryDeployUnitRequest()
		q.Namespace = rel.Namespace
		q.ServiceId = sid
		q.EnvironmentId = stage.EnvironmentId
		q.PageSize = 50
		set, qerr := du.QueryDeployUnit(ctx, q)
		servingItem := apprelease.InitPreReleaseMemberResult{ServiceId: sid, Kind: "serving"}
		if qerr != nil {
			servingItem.Error = qerr.Error()
			appendItem(servingItem)
			continue
		}
		var units []*deployunit.DeployUnit
		if set != nil {
			units = set.Items
		}
		serving := deployunit.PickServingUnit(units)
		if serving == nil {
			servingItem.Error = "没有正式槽。请先到部署单元向导建正式槽，再初始化预发和灰度白名单验证槽"
			appendItem(servingItem)
			continue
		}
		servingItem.DeployUnitId = serving.Id
		servingItem.Name = serving.Name
		appendItem(servingItem)
		if wantPre {
			ensureKind(sid, "pre", func() (*deployunit.EnsurePreReleaseUnitResult, error) {
				return du.EnsurePreReleaseUnit(ctx, req(sid))
			})
		}
		if wantGray {
			ensureKind(sid, "gray", func() (*deployunit.EnsurePreReleaseUnitResult, error) {
				return du.EnsureGrayUnit(ctx, req(sid))
			})
		}
	}
	if len(out.Items) == 0 {
		return nil, exception.NewBadRequest("没有需要初始化的服务")
	}
	if out.Created > 0 {
		apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeReleaseSlotsInited,
			fmt.Sprintf("初始化发布槽：新建 %d，已有 %d，失败 %d", out.Created, out.Existed, out.Failed),
			in.Operator, nil)
	}
	return out, nil
}
