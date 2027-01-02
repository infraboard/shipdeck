package impl

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func describeEnvType(ctx context.Context, environmentID string) string {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return ""
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
	if err != nil || env == nil {
		return ""
	}
	return string(env.Type)
}

func (i *ApplicationReleaseServiceImpl) CreateApplicationRelease(ctx context.Context, in *apprelease.CreateApplicationReleaseRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	members, primaryApp, err := enrichReleaseMembers(ctx, in.Namespace, in.Members)
	if err != nil {
		return nil, err
	}
	in.Members = members
	if strings.TrimSpace(in.ApplicationId) == "" {
		in.ApplicationId = primaryApp
	} else if !memberAppsContain(members, in.ApplicationId) {
		return nil, exception.NewBadRequest("application_id must be one of the member applications")
	}

	ins := apprelease.NewApplicationRelease(in.CreateApplicationReleaseSpec)
	if strings.TrimSpace(ins.Name) == "" {
		ins.Name = defaultReleaseName(ins)
	}
	ins.Members = append([]apprelease.ReleaseMember(nil), members...)
	ins.Stages = i.withDefaultTracks(ctx, ins.PathProfile, ins.Namespace, ins.Members, expandTargetPath(in.TargetPath))
	ins.Status = apprelease.RELEASE_STATUS_DRAFT

	patterns, err := apprelease.ResolveAllowedChangeRefPatterns(ctx, ins.Namespace)
	if err != nil {
		return nil, err
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns(ins.ChangeRef, patterns, false); err != nil {
		return nil, err
	}

	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, ins, apprelease.EventTypeCreated, "application release created", ins.CreateBy, nil)
	return ins, nil
}

func (i *ApplicationReleaseServiceImpl) QueryApplicationRelease(ctx context.Context, in *apprelease.QueryApplicationReleaseRequest) (*types.Set[*apprelease.ApplicationRelease], error) {
	if in == nil {
		in = apprelease.NewQueryApplicationReleaseRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = request.NewDefaultPageRequest()
	}

	set := types.New[*apprelease.ApplicationRelease]()
	query := datasource.DBFromCtx(ctx).Model(&apprelease.ApplicationRelease{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.ApplicationId); v != "" {
		query = query.Where("application_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.PathProfile)); v != "" {
		query = query.Where("path_profile = ?", v)
	}
	if len(in.Status) > 0 {
		statuses := make([]string, 0, len(in.Status))
		for _, s := range in.Status {
			if v := strings.TrimSpace(string(s)); v != "" {
				statuses = append(statuses, v)
			}
		}
		if len(statuses) > 0 {
			query = query.Where("status IN ?", statuses)
		}
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ?", like)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *ApplicationReleaseServiceImpl) StartApplicationRelease(ctx context.Context, in *apprelease.StartApplicationReleaseRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_DRAFT {
		return nil, exception.NewBadRequest("application release %s is not draft (status=%s)", rel.Id, rel.Status)
	}
	if len(rel.Stages) == 0 {
		return nil, exception.NewBadRequest("application release %s has no stages", rel.Id)
	}

	patterns, err := apprelease.ResolveAllowedChangeRefPatterns(ctx, rel.Namespace)
	if err != nil {
		return nil, err
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns(rel.ChangeRef, patterns, true); err != nil {
		return nil, err
	}
	if err := apprelease.ValidateConfigOnlyMembers(rel.ChangeKind, rel.Members); err != nil {
		return nil, err
	}
	if err := i.assertCriticalSodForReleasePath(ctx, rel); err != nil {
		return nil, err
	}

	sort.SliceStable(rel.Stages, func(a, b int) bool { return rel.Stages[a].Order < rel.Stages[b].Order })
	first := &rel.Stages[0]
	rel.CurrentStageKey = first.StageKey
	if len(first.Bindings) > 0 {
		first.Status = apprelease.STAGE_STATUS_READY
	} else {
		first.Status = apprelease.STAGE_STATUS_PENDING
	}
	if err := i.applyStageAdmissionPolicy(ctx, rel.Namespace, first); err != nil {
		return nil, err
	}
	if err := i.ensurePendingAdmissionTicket(ctx, rel, first, in.Operator); err != nil {
		return nil, err
	}
	rel.Stages[0] = *first
	rel.Status = apprelease.RELEASE_STATUS_IN_PROGRESS
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStarted, "application release started", in.Operator, nil)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) UpdateApplicationRelease(ctx context.Context, in *apprelease.UpdateApplicationReleaseRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}

	isDraft := rel.Status == apprelease.RELEASE_STATUS_DRAFT
	if !isDraft && rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("application release %s is not editable (status=%s)", rel.Id, rel.Status)
	}
	if !isDraft && (in.Members != nil || in.TargetPath != nil || in.PathProfile != nil || in.ChangeKind != nil) {
		return nil, exception.NewBadRequest("members/target_path/path_profile/change_kind can only be updated in draft")
	}

	if in.Name != nil {
		rel.Name = strings.TrimSpace(*in.Name)
	}
	if in.ReleaseVersion != nil {
		rel.ReleaseVersion = strings.TrimSpace(*in.ReleaseVersion)
	}
	if in.ChangeRef != nil {
		rel.ChangeRef = strings.TrimSpace(*in.ChangeRef)
	}
	if in.ChangeKind != nil {
		kind := *in.ChangeKind
		if err := apprelease.NormalizeChangeKind(&kind); err != nil {
			return nil, err
		}
		rel.ChangeKind = kind
	}
	if in.Remark != nil {
		rel.Remark = strings.TrimSpace(*in.Remark)
	}
	if in.IncidentRef != nil {
		rel.IncidentRef = strings.TrimSpace(*in.IncidentRef)
	}
	if in.PathProfile != nil {
		rel.PathProfile = *in.PathProfile
		if rel.PathProfile == "" {
			rel.PathProfile = apprelease.PATH_PROFILE_STANDARD
		}
	}
	if isDraft && in.Members != nil {
		members, primaryApp, err := enrichReleaseMembers(ctx, rel.Namespace, *in.Members)
		if err != nil {
			return nil, err
		}
		rel.Members = members
		rel.CreateApplicationReleaseSpec.Members = members
		if strings.TrimSpace(rel.ApplicationId) == "" {
			rel.ApplicationId = primaryApp
		} else if !memberAppsContain(members, rel.ApplicationId) {
			rel.ApplicationId = primaryApp
		}
	}
	if isDraft && in.TargetPath != nil {
		rel.Stages = i.withDefaultTracks(ctx, rel.PathProfile, rel.Namespace, rel.Members, expandTargetPath(*in.TargetPath))
		rel.CurrentStageKey = ""
		rel.CreateApplicationReleaseSpec.TargetPath = append([]apprelease.TargetPathItem(nil), (*in.TargetPath)...)
	}

	// hotfix 原因校验（与创建一致）
	if rel.PathProfile == apprelease.PATH_PROFILE_HOTFIX &&
		strings.TrimSpace(rel.IncidentRef) == "" && strings.TrimSpace(rel.Remark) == "" {
		return nil, exception.NewBadRequest("hotfix requires incident_ref or remark")
	}

	patterns, err := apprelease.ResolveAllowedChangeRefPatterns(ctx, rel.Namespace)
	if err != nil {
		return nil, err
	}
	if err := apprelease.ValidateChangeRefAgainstPatterns(rel.ChangeRef, patterns, false); err != nil {
		return nil, err
	}

	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) BindStageArtifacts(ctx context.Context, in *apprelease.BindStageArtifactsRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if msg := apprelease.ArtifactSelectionBlock(rel, stage); msg != "" {
		return nil, exception.NewBadRequest("%s", msg)
	}

	artSvc := artifact.GetService()
	var bindings []apprelease.ServiceBinding
	serviceID := strings.TrimSpace(in.ServiceId)

	switch {
	case serviceID != "":
		var one apprelease.ServiceBinding
		if in.AutoLatest {
			one, err = resolveLatestAvailableBindingForService(ctx, artSvc, rel, stage, serviceID)
			if err != nil {
				return nil, err
			}
		} else {
			var found bool
			for _, b := range in.Bindings {
				if strings.TrimSpace(b.ServiceId) == serviceID {
					one = b
					found = true
					break
				}
			}
			if !found {
				return nil, exception.NewBadRequest("bindings must include service_id=%s", serviceID)
			}
			one.ServiceId = serviceID
			one.ArtifactId = strings.TrimSpace(one.ArtifactId)
			one.DeployUnitId = strings.TrimSpace(one.DeployUnitId)
			if one.ArtifactId == "" {
				return nil, exception.NewBadRequest("binding.artifact_id is required for service %s", serviceID)
			}
			art, err := artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
				ArtifactId: one.ArtifactId,
				Namespace:  rel.Namespace,
			})
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(art.EnvironmentId) != strings.TrimSpace(stage.EnvironmentId) {
				return nil, exception.NewBadRequest(
					"artifact %s environment_id=%s does not match stage environment_id=%s",
					one.ArtifactId, art.EnvironmentId, stage.EnvironmentId,
				)
			}
		}
		bindings = mergeServiceBinding(stage.Bindings, one)
	case in.AutoLatest:
		latest, err := resolveLatestAvailableBindings(ctx, artSvc, rel, stage)
		if err != nil {
			return nil, err
		}
		bindings = apprelease.MergeAutoLatestBindings(stage.Bindings, latest)
	default:
		bindings = make([]apprelease.ServiceBinding, 0, len(in.Bindings))
		for _, b := range in.Bindings {
			b.ServiceId = strings.TrimSpace(b.ServiceId)
			b.ArtifactId = strings.TrimSpace(b.ArtifactId)
			b.DeployUnitId = strings.TrimSpace(b.DeployUnitId)
			if b.ServiceId == "" {
				return nil, exception.NewBadRequest("binding.service_id is required")
			}
			if b.ArtifactId == "" {
				return nil, exception.NewBadRequest("binding.artifact_id is required for service %s", b.ServiceId)
			}
			art, err := artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
				ArtifactId: b.ArtifactId,
				Namespace:  rel.Namespace,
			})
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(art.EnvironmentId) != strings.TrimSpace(stage.EnvironmentId) {
				return nil, exception.NewBadRequest(
					"artifact %s environment_id=%s does not match stage environment_id=%s",
					b.ArtifactId, art.EnvironmentId, stage.EnvironmentId,
				)
			}
			bindings = append(bindings, b)
		}
	}

	changed := apprelease.BindingArtifactChanged(stage.Bindings, bindings)
	stage.Bindings = bindings
	applyBindStageStatus(rel, stage, bindings)
	if changed {
		apprelease.InvalidateVerificationAfterArtifactChange(stage)
	}
	snap, err := i.evaluateStageGates(ctx, rel, stage, bindings)
	if err != nil {
		return nil, err
	}
	stage.GateSnapshot = snap
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

// applyBindStageStatus：制品未齐→pending；齐且未进入执行→ready（不回退 releasing+）。
func applyBindStageStatus(rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, bindings []apprelease.ServiceBinding) {
	if stage == nil {
		return
	}
	switch stage.Status {
	case apprelease.STAGE_STATUS_RELEASING, apprelease.STAGE_STATUS_VERIFIED,
		apprelease.STAGE_STATUS_PASSED, apprelease.STAGE_STATUS_FAILED,
		apprelease.STAGE_STATUS_SKIPPED, apprelease.STAGE_STATUS_ROLLING_BACK:
		return
	}
	if allMembersBound(rel, bindings) {
		stage.Status = apprelease.STAGE_STATUS_READY
		return
	}
	stage.Status = apprelease.STAGE_STATUS_PENDING
}

func allMembersBound(rel *apprelease.ApplicationRelease, bindings []apprelease.ServiceBinding) bool {
	if rel == nil || len(rel.Members) == 0 {
		return false
	}
	bySvc := map[string]string{}
	for _, b := range bindings {
		sid := strings.TrimSpace(b.ServiceId)
		aid := strings.TrimSpace(b.ArtifactId)
		if sid != "" && aid != "" {
			bySvc[sid] = aid
		}
	}
	for _, m := range rel.Members {
		sid := strings.TrimSpace(m.ServiceId)
		if sid == "" {
			continue
		}
		if bySvc[sid] == "" {
			return false
		}
	}
	return true
}

func mergeServiceBinding(existing []apprelease.ServiceBinding, one apprelease.ServiceBinding) []apprelease.ServiceBinding {
	one.ServiceId = strings.TrimSpace(one.ServiceId)
	one.ArtifactId = strings.TrimSpace(one.ArtifactId)
	out := make([]apprelease.ServiceBinding, 0, len(existing)+1)
	replaced := false
	for _, b := range existing {
		if strings.TrimSpace(b.ServiceId) == one.ServiceId {
			merged := one
			if merged.DeployUnitId == "" {
				merged.DeployUnitId = b.DeployUnitId
			}
			if merged.SessionId == "" {
				merged.SessionId = b.SessionId
			}
			if merged.ConfigReleaseNo == nil {
				merged.ConfigReleaseNo = b.ConfigReleaseNo
			}
			out = append(out, merged)
			replaced = true
			continue
		}
		out = append(out, b)
	}
	if !replaced {
		out = append(out, one)
	}
	return out
}

// resolveLatestAvailableBindings 为发版成员选取当前阶段环境最新 available 制品。
// 任一成员无可用制品时返回 APPRELEASE_NO_AVAILABLE_ARTIFACT，供前端引导登记。
func resolveLatestAvailableBindings(
	ctx context.Context,
	artSvc artifact.Service,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
) ([]apprelease.ServiceBinding, error) {
	if len(rel.Members) == 0 {
		return nil, exception.NewBadRequest("release has no members")
	}
	bindings := make([]apprelease.ServiceBinding, 0, len(rel.Members))
	for _, m := range rel.Members {
		one, err := resolveLatestAvailableBindingForService(ctx, artSvc, rel, stage, m.ServiceId)
		if err != nil {
			return nil, err
		}
		bindings = append(bindings, one)
	}
	return bindings, nil
}

func resolveLatestAvailableBindingForService(
	ctx context.Context,
	artSvc artifact.Service,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	serviceID string,
) (apprelease.ServiceBinding, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return apprelease.ServiceBinding{}, exception.NewBadRequest("service_id is required")
	}
	envID := strings.TrimSpace(stage.EnvironmentId)
	if envID == "" {
		return apprelease.ServiceBinding{}, exception.NewBadRequest("stage environment_id is required")
	}
	appID := ""
	for _, m := range rel.Members {
		if strings.TrimSpace(m.ServiceId) == serviceID {
			appID = strings.TrimSpace(m.ApplicationId)
			break
		}
	}
	if appID == "" {
		appID = strings.TrimSpace(rel.ApplicationId)
	}
	q := artifact.NewQueryArtifactRequest()
	q.PageRequest = request.NewPageRequest(1, 1)
	q.Namespace = rel.Namespace
	q.EnvironmentId = envID
	q.ServiceId = serviceID
	if appID != "" {
		q.ApplicationId = appID
	}
	q.Status = artifact.STATUS_AVAILABLE
	set, err := artSvc.QueryArtifact(ctx, q)
	if err != nil {
		return apprelease.ServiceBinding{}, err
	}
	if set == nil || len(set.Items) == 0 || set.Items[0] == nil || strings.TrimSpace(set.Items[0].Id) == "" {
		return apprelease.ServiceBinding{}, apprelease.ErrNoAvailableArtifact("", apprelease.NoAvailableArtifactData{
			ServiceID:     serviceID,
			ApplicationID: appID,
			EnvironmentID: envID,
			StageKey:      stage.StageKey,
			Namespace:     rel.Namespace,
		})
	}
	return apprelease.ServiceBinding{
		ServiceId:       serviceID,
		ArtifactId:      strings.TrimSpace(set.Items[0].Id),
		ConfigReleaseNo: memberConfigReleaseNo(rel, serviceID),
	}, nil
}

func memberConfigReleaseNo(rel *apprelease.ApplicationRelease, serviceID string) *uint64 {
	if rel == nil {
		return nil
	}
	for _, m := range rel.Members {
		if strings.TrimSpace(m.ServiceId) == serviceID {
			return m.ConfigReleaseNo
		}
	}
	return nil
}

func (i *ApplicationReleaseServiceImpl) CaptureBaseline(ctx context.Context, in *apprelease.CaptureBaselineRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}

	serviceID := strings.TrimSpace(in.ServiceId)
	if serviceID != "" {
		if !memberServiceExists(rel, serviceID) {
			return nil, exception.NewBadRequest("service_id %s is not a release member", serviceID)
		}
		if stage.Baseline != nil && !in.ForceRefresh {
			if findBaselineMember(stage.Baseline, serviceID) != nil {
				return rel, nil
			}
		}
		snap, err := i.buildMemberBaselineSnap(ctx, rel, stage, serviceID)
		if err != nil {
			return nil, err
		}
		if stage.Baseline == nil {
			stage.Baseline = &apprelease.StageBaseline{
				CapturedAt:    time.Now(),
				CaptureReason: "manual_refresh",
				Members:       []apprelease.BaselineMemberSnap{*snap},
			}
		} else {
			stage.Baseline.Members = mergeBaselineMember(stage.Baseline.Members, *snap)
			stage.Baseline.CapturedAt = time.Now()
			if strings.TrimSpace(stage.Baseline.CaptureReason) == "" {
				stage.Baseline.CaptureReason = "manual_refresh"
			}
		}
	} else {
		if stage.Baseline != nil && !in.ForceRefresh {
			return rel, nil
		}
		baseline, err := i.buildStageBaseline(ctx, rel, stage, "manual_refresh")
		if err != nil {
			return nil, err
		}
		stage.Baseline = baseline
	}

	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

func memberServiceExists(rel *apprelease.ApplicationRelease, serviceID string) bool {
	for _, m := range rel.Members {
		if strings.TrimSpace(m.ServiceId) == serviceID {
			return true
		}
	}
	return false
}

func findBaselineMember(b *apprelease.StageBaseline, serviceID string) *apprelease.BaselineMemberSnap {
	if b == nil {
		return nil
	}
	for i := range b.Members {
		if strings.TrimSpace(b.Members[i].ServiceId) == serviceID {
			return &b.Members[i]
		}
	}
	return nil
}

func mergeBaselineMember(existing []apprelease.BaselineMemberSnap, one apprelease.BaselineMemberSnap) []apprelease.BaselineMemberSnap {
	one.ServiceId = strings.TrimSpace(one.ServiceId)
	out := make([]apprelease.BaselineMemberSnap, 0, len(existing)+1)
	replaced := false
	for _, m := range existing {
		if strings.TrimSpace(m.ServiceId) == one.ServiceId {
			out = append(out, one)
			replaced = true
			continue
		}
		out = append(out, m)
	}
	if !replaced {
		out = append(out, one)
	}
	return out
}

func (i *ApplicationReleaseServiceImpl) OpenExecution(ctx context.Context, in *apprelease.OpenExecutionRequest) (*apprelease.ApplicationReleaseDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("application release %s must be in_progress (status=%s)", rel.Id, rel.Status)
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}

	if err := i.assertStageAdmissionForOpen(ctx, rel.Namespace, stage); err != nil {
		return nil, err
	}
	if err := i.assertCriticalSodForStage(ctx, rel, stage); err != nil {
		return nil, err
	}
	if err := i.assertStageBindingsLineage(ctx, rel, stage); err != nil {
		return nil, err
	}

	phase, err := prepareOpenPhase(ctx, rel, stage, in)
	if err != nil {
		return nil, err
	}

	fullLink := in.ExecutionMode == apprelease.EXECUTION_MODE_FULL_LINK
	targetService := strings.TrimSpace(in.ServiceId)
	if !fullLink {
		sid, _, rerr := resolveOpenExecutionTarget(rel, stage, in.ServiceId)
		if rerr != nil {
			return nil, rerr
		}
		targetService = sid
	}

	if err := assertRolloutPath(stage, phase, fullLink); err != nil {
		return nil, err
	}
	if !fullLink && phase == nil {
		if detail, handled, aerr := i.assignUnsetFormalMode(ctx, rel, stage, in, targetService); aerr != nil {
			return nil, aerr
		} else if handled {
			return detail, nil
		}
	}

	var abandonedSession, abandonedProgram string
	if phase != nil {
		abandonedSession, abandonedProgram, err = preparePhaseForOpen(
			ctx, rel.Namespace, phase, in.Force, targetService, fullLink,
		)
	} else {
		abandonedSession, abandonedProgram, err = prepareStageForOpen(
			ctx, rel.Namespace, stage, in.Force, targetService, fullLink,
		)
	}
	if err != nil {
		return nil, err
	}
	if in.Force && in.CancelAbandoned {
		i.cancelAbandonedExecution(ctx, rel.Namespace, abandonedSession, abandonedProgram, in.Operator)
	}

	if stage.Baseline == nil {
		baseline, err := i.buildStageBaseline(ctx, rel, stage, "open_execution")
		if err != nil {
			return nil, err
		}
		stage.Baseline = baseline
	}

	if err := i.assertNoConcurrentStageLock(ctx, rel, stage.EnvironmentId); err != nil {
		return nil, err
	}

	// 质量门预检（P2.5）：on_fail=block 时拒绝 open
	if snap, err := i.evaluateStageGates(ctx, rel, stage, stage.Bindings); err != nil {
		return nil, err
	} else if snap != nil {
		stage.GateSnapshot = snap
	}

	if in.ExecutionMode == apprelease.EXECUTION_MODE_FULL_LINK {
		if err := i.assertFullLinkAfterEarlyPhases(ctx, rel, stage); err != nil {
			return nil, err
		}
		return i.openFullLinkExecution(ctx, rel, idx, stage, phase, in, abandonedSession, abandonedProgram)
	}
	return i.openSingleExecution(ctx, rel, idx, stage, phase, in, abandonedSession, abandonedProgram)
}

func (i *ApplicationReleaseServiceImpl) assertFullLinkAfterEarlyPhases(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage) error {
	if rel == nil || stage == nil {
		return nil
	}
	early := false
	for _, phase := range stage.RequiredPhases {
		switch strings.ToLower(strings.TrimSpace(phase)) {
		case string(apprelease.RELEASE_PHASE_PRE), string(apprelease.RELEASE_PHASE_GRAY):
			early = true
		}
	}
	if !early {
		return nil
	}
	var sessions []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("application_release_id = ? AND environment_id = ?", rel.Id, stage.EnvironmentId).
		Find(&sessions).Error; err != nil {
		return err
	}
	byService := map[string]releasesession.ReleaseSession{}
	for _, sess := range sessions {
		if !sess.Status.IsActive() {
			continue
		}
		byService[sess.ServiceId] = sess
	}
	for _, member := range rel.Members {
		sid := strings.TrimSpace(member.ServiceId)
		if sid == "" {
			continue
		}
		sess, ok := byService[sid]
		if !ok {
			want := ""
			if b := apprelease.BindingByService(stage.Bindings, sid); b != nil {
				want = b.ArtifactId
			}
			if memberArtifactLive(ctx, rel.Namespace, sid, stage.EnvironmentId, want) {
				continue
			}
			return exception.NewBadRequest("全链路只在正式阶段。请先让每个服务走完预发和灰度白名单验证")
		}
		if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(apprelease.RELEASE_PHASE_FORMAL)) {
			return exception.NewBadRequest("全链路只在正式阶段。请先在各自会话里走完预发和灰度白名单验证")
		}
	}
	return nil
}

// assignUnsetFormalMode 会话已进入正式但方式还没选时，按部署单元档案写入，不再另开会话。
func (i *ApplicationReleaseServiceImpl) assignUnsetFormalMode(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	in *apprelease.OpenExecutionRequest,
	serviceID string,
) (*apprelease.ApplicationReleaseDetail, bool, error) {
	if rel == nil || stage == nil || !apprelease.StageUsesSessionPhases(stage) {
		return nil, false, nil
	}
	sessionID := ""
	var binding *apprelease.ServiceBinding
	for idx := range stage.Bindings {
		if stage.Bindings[idx].ServiceId != serviceID {
			continue
		}
		sessionID = strings.TrimSpace(stage.Bindings[idx].SessionId)
		binding = &stage.Bindings[idx]
		break
	}
	if sessionID == "" {
		return nil, false, nil
	}
	var sess releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).Where("id = ? AND namespace = ?", sessionID, rel.Namespace).First(&sess).Error; err != nil {
		return nil, false, nil
	}
	if !sess.Status.IsActive() || !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(apprelease.RELEASE_PHASE_FORMAL)) {
		return nil, false, nil
	}
	if strings.TrimSpace(string(sess.SessionType)) != "" || releasesession.FormalModeChosen(sess.Progress.FormalSessionType) {
		return nil, false, nil
	}
	sessionType := releasesession.SESSION_TYPE(strings.TrimSpace(in.SessionType))
	arch := apprelease.OpenSessionArchive{}
	unit, allUnits, uerr := findDeployUnitsForMember(ctx, deployunit.GetService(), rel.Namespace, serviceID, stage.EnvironmentId)
	if uerr != nil {
		return nil, false, uerr
	}
	if serving := deployunit.PickServingUnit(allUnits); serving != nil {
		unit = serving
	}
	if unit != nil {
		arch.ReleaseShape = string(unit.ReleaseShape)
		arch.Platform = string(unit.Platform)
		arch.Kind = string(unit.Kind)
		arch.IntendedSessionType = unit.IntendedSessionType
	}
	resolved, inferErr := apprelease.ResolveOpenSessionType(string(sessionType), arch, describeEnvType(ctx, stage.EnvironmentId))
	if inferErr != nil {
		return nil, false, inferErr
	}
	sessionType = releasesession.PhaseSessionType(string(apprelease.RELEASE_PHASE_FORMAL), resolved)
	sess.SessionType = sessionType
	sess.Progress.FormalSessionType = string(sessionType)
	if sessionType == releasesession.SESSION_DIRECT || sessionType == releasesession.SESSION_SEQUENTIAL {
		if binding != nil && strings.TrimSpace(sess.LaneId) == "" {
			sess.DeployUnitId = strings.TrimSpace(binding.DeployUnitId)
		}
	} else {
		sess.DeployUnitId = ""
	}
	sess.Message = releasesession.MessageFormalModeChosen
	sess.Progress.PhaseHint = sess.Message
	if err := datasource.DBFromCtx(ctx).Save(&sess).Error; err != nil {
		return nil, false, err
	}
	return i.detailResponse(ctx, rel), true, nil
}

func (i *ApplicationReleaseServiceImpl) openSingleExecution(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	idx int,
	stage *apprelease.ReleaseStage,
	phase *apprelease.ReleasePhase,
	in *apprelease.OpenExecutionRequest,
	abandonedSession, abandonedProgram string,
) (*apprelease.ApplicationReleaseDetail, error) {
	serviceID, binding, err := resolveOpenExecutionTarget(rel, stage, in.ServiceId)
	if err != nil {
		return nil, err
	}

	sessionType := releasesession.SESSION_TYPE(strings.TrimSpace(in.SessionType))
	arch := apprelease.OpenSessionArchive{}
	unit, allUnits, uerr := findDeployUnitsForMember(ctx, deployunit.GetService(), rel.Namespace, serviceID, stage.EnvironmentId)
	if uerr != nil {
		return nil, uerr
	}
	if serving := deployunit.PickServingUnit(allUnits); serving != nil {
		unit = serving
	}
	if unit != nil {
		arch.ReleaseShape = string(unit.ReleaseShape)
		arch.Platform = string(unit.Platform)
		arch.Kind = string(unit.Kind)
		arch.IntendedSessionType = unit.IntendedSessionType
		if strings.TrimSpace(in.LaneId) == "" {
			in.LaneId = unit.LaneId
		}
	} else if phase == nil || phase.Phase != string(apprelease.RELEASE_PHASE_PRE) {
		return nil, exception.NewBadRequest("缺少部署单元，请先到部署单元向导创建")
	}
	if unit != nil && strings.TrimSpace(binding.DeployUnitId) == "" &&
		(phase == nil || phase.Phase != string(apprelease.RELEASE_PHASE_PRE)) {
		binding.DeployUnitId = unit.Id
	}

	formalType := ""
	requested := ""
	if in != nil {
		requested = in.ReleasePhase
	}
	releasePhase := apprelease.ResolveOpenReleasePhase(
		phaseKey(phase),
		requested,
		siblingActiveReleasePhase(ctx, rel.Namespace, rel.Id, stage.EnvironmentId),
		stage.RequiredPhases,
	)
	formalCandidate := ""
	if releasePhase == string(apprelease.RELEASE_PHASE_FORMAL) || releasePhase == "" {
		resolved, inferErr := apprelease.ResolveOpenSessionType(string(sessionType), arch, describeEnvType(ctx, stage.EnvironmentId))
		if inferErr != nil {
			return nil, inferErr
		}
		formalCandidate = strings.ToLower(strings.TrimSpace(resolved))
		sessionType = releasesession.SESSION_TYPE(formalCandidate)
	}

	switch releasePhase {
	case string(apprelease.RELEASE_PHASE_PRE):
		sessionType = releasesession.SESSION_DIRECT
		unitID, reason := preReleaseUnitID(ctx, rel.Namespace, serviceID, stage.EnvironmentId)
		if reason != "" {
			return nil, exception.NewBadRequest("%s", reason)
		}
		binding.DeployUnitId = unitID
	case string(apprelease.RELEASE_PHASE_GRAY):
		sessionType = releasesession.SESSION_GRAY
		if _, reason := grayUnitID(ctx, rel.Namespace, serviceID, stage.EnvironmentId); reason != "" {
			return nil, exception.NewBadRequest("%s", reason)
		}
	case string(apprelease.RELEASE_PHASE_FORMAL), "":
		if releasePhase == "" {
			releasePhase = string(apprelease.RELEASE_PHASE_FORMAL)
		}
		sessionType = releasesession.PhaseSessionType(string(apprelease.RELEASE_PHASE_FORMAL), formalCandidate)
		if releasesession.FormalModeChosen(string(sessionType)) {
			formalType = string(sessionType)
		}
	default:
		sessionType = releasesession.PhaseSessionType(releasePhase, formalCandidate)
		if releasesession.FormalModeChosen(formalCandidate) {
			formalType = formalCandidate
		}
	}
	// 直发/逐台才带部署单元。金丝雀、蓝绿、灰度按泳道开。
	// 预发虽是 direct，正式槽仍可能是 A/B：serving 的 lane_id 不能和预发单元 id 一起写入。
	sessionUnitID, laneID := releasesession.SessionScopeIDs(
		sessionType,
		binding.DeployUnitId,
		in.LaneId,
	)
	if formalType == "" && releasesession.FormalModeChosen(formalCandidate) {
		formalType = formalCandidate
	}
	if active, aerr := findActiveSessionOnLane(ctx, rel.Namespace, serviceID, stage.EnvironmentId, laneID); aerr != nil {
		return nil, aerr
	} else if active != nil {
		adopt, rerr := resolveLaneOccupant(rel, active)
		if rerr != nil {
			return nil, rerr
		}
		if adopt {
			return i.attachExistingSingleSession(ctx, rel, idx, stage, phase, in, binding, serviceID, active, abandonedSession, abandonedProgram, true)
		}
	}
	sessReq := &releasesession.CreateReleaseSessionRequest{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			Namespace:            rel.Namespace,
			CreateBy:             strings.TrimSpace(in.Operator),
			ServiceId:            serviceID,
			EnvironmentId:        stage.EnvironmentId,
			SessionType:          sessionType,
			ReleasePhase:         releasePhase,
			LaneId:               laneID,
			DeployUnitId:         sessionUnitID,
			ArtifactId:           strings.TrimSpace(binding.ArtifactId),
			ConfigReleaseNo:      binding.ConfigReleaseNo,
			ApplicationReleaseId: rel.Id,
			Remark:               fmt.Sprintf("application_release=%s stage=%s", rel.Id, stage.StageKey),
		},
		RequiredPhases:    append([]string(nil), stage.RequiredPhases...),
		FormalSessionType: formalType,
	}
	if releasePhase == string(apprelease.RELEASE_PHASE_PRE) {
		sessReq.SharedReleaseTag = stage.EnsureChainTagPre(rel.Id)
	}
	sess, err := releasesession.GetService().CreateReleaseSession(ctx, sessReq)
	if err != nil {
		// 并发下仍可能撞锁：转成可读冲突（含会话短 Id）
		if active, aerr := findActiveSessionOnLane(ctx, rel.Namespace, serviceID, stage.EnvironmentId, laneID); aerr == nil && active != nil {
			if adopt, rerr := resolveLaneOccupant(rel, active); rerr != nil {
				return nil, rerr
			} else if adopt {
				return i.attachExistingSingleSession(ctx, rel, idx, stage, phase, in, binding, serviceID, active, abandonedSession, abandonedProgram, true)
			}
		}
		return nil, err
	}
	return i.attachExistingSingleSession(ctx, rel, idx, stage, phase, in, binding, serviceID, sess, abandonedSession, abandonedProgram, false)
}

// attachExistingSingleSession 把已有/新建会话挂到阶段绑定并落库（同单泳道占用时复用，避免「未开」却 409）。
func (i *ApplicationReleaseServiceImpl) attachExistingSingleSession(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	idx int,
	stage *apprelease.ReleaseStage,
	phase *apprelease.ReleasePhase,
	in *apprelease.OpenExecutionRequest,
	binding *apprelease.ServiceBinding,
	serviceID string,
	sess *releasesession.ReleaseSession,
	abandonedSession, abandonedProgram string,
	reused bool,
) (*apprelease.ApplicationReleaseDetail, error) {
	if sess == nil {
		return nil, exception.NewInternalServerError("release session missing")
	}
	if err := persistChainTagPreOnSession(ctx, rel, stage, sess); err != nil {
		return nil, err
	}
	ref := &apprelease.ExecutionRef{ReleaseSessionId: sess.Id}
	if phase == nil {
		updatedBindings := make([]apprelease.ServiceBinding, len(stage.Bindings))
		copy(updatedBindings, stage.Bindings)
		found := false
		for i := range updatedBindings {
			if updatedBindings[i].ServiceId == serviceID {
				updatedBindings[i].SessionId = sess.Id
				if updatedBindings[i].DeployUnitId == "" {
					updatedBindings[i].DeployUnitId = sess.DeployUnitId
				}
				found = true
				break
			}
		}
		if !found {
			b := *binding
			b.ServiceId = serviceID
			b.SessionId = sess.Id
			updatedBindings = append(updatedBindings, b)
		}
		stage.Bindings = updatedBindings
	}
	stage.Status = apprelease.STAGE_STATUS_RELEASING
	rememberPhaseSession(stage, phase, serviceID, sess.Id, binding.DeployUnitId, ref)
	stage.ExecutionRef = &apprelease.ExecutionRef{ReleaseSessionId: sess.Id}
	rel.Stages[idx] = *stage
	rel.CurrentStageKey = stage.StageKey
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	extras := map[string]string{
		"stage_key":          stage.StageKey,
		"execution_mode":     string(apprelease.EXECUTION_MODE_SINGLE),
		"release_session_id": sess.Id,
		"service_id":         serviceID,
	}
	if reused {
		extras["reused_existing"] = "true"
	}
	attachForceOpenExtras(extras, in.Force, abandonedSession, abandonedProgram, in.CancelAbandoned)
	msg := "open-execution single session"
	if reused {
		msg = "open-execution single session (reused lane occupant)"
	} else if in.Force {
		msg = "open-execution single session (force re-open)"
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeExecutionOpened, msg, in.Operator, extras)
	// 灰度白名单规则不再在打开下一阶段（gray → formal）时提前撤 ✓。
	// 旧实现调 `releaseFinishedGraySlots`（发版单级）撤规则，却把灰度验证槽留着跑 ✗
	// ⇒「规则没了、槽还在占算力」。现在规则与验证槽成对活到**会话关闭**，
	// 由 `reclaimSessionResources` 一次收干净（见 release_session/impl/reclaim.go）。
	return i.detailResponse(ctx, rel), nil
}

func (i *ApplicationReleaseServiceImpl) openFullLinkExecution(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	idx int,
	stage *apprelease.ReleaseStage,
	phase *apprelease.ReleasePhase,
	in *apprelease.OpenExecutionRequest,
	abandonedSession, abandonedProgram string,
) (*apprelease.ApplicationReleaseDetail, error) {
	sessionType := releasesession.SESSION_TYPE(strings.TrimSpace(in.SessionType))
	entryID := strings.TrimSpace(in.EntryServiceId)
	if entryID == "" && len(in.Members) > 0 {
		entryID = strings.TrimSpace(in.Members[0].ServiceId)
	}
	arch := apprelease.OpenSessionArchive{ReleaseShape: "multi_slot"}
	if entryID != "" {
		if unit, uerr := findDeployUnitForMember(ctx, deployunit.GetService(), rel.Namespace, entryID, stage.EnvironmentId); uerr == nil && unit != nil {
			arch.ReleaseShape = string(unit.ReleaseShape)
			arch.Platform = string(unit.Platform)
			arch.Kind = string(unit.Kind)
			arch.IntendedSessionType = unit.IntendedSessionType
		}
	}
	resolved, inferErr := apprelease.ResolveOpenSessionType(string(sessionType), arch, describeEnvType(ctx, stage.EnvironmentId))
	if inferErr != nil {
		return nil, inferErr
	}
	sessionType = releasesession.SESSION_TYPE(strings.ToLower(strings.TrimSpace(resolved)))
	if phase != nil && phase.Phase == string(apprelease.RELEASE_PHASE_GRAY) {
		sessionType = releasesession.SESSION_GRAY
	}
	if !discovery.SessionTypesWithReleaseTag(sessionType) {
		return nil, exception.NewBadRequest("full_link session_type must be canary, gray, or blue_green")
	}

	members, entryServiceID, entryLaneID, err := resolveFullLinkMembers(rel, stage, in)
	if err != nil {
		return nil, err
	}
	if apprelease.StageUsesSessionPhases(stage) && stageHasMemberSession(stage) {
		return i.adoptFormalFullLink(ctx, rel, idx, stage, in, sessionType, members, entryServiceID, entryLaneID, abandonedSession, abandonedProgram)
	}

	firstArt := ""
	for _, b := range stage.Bindings {
		if strings.TrimSpace(b.ArtifactId) != "" {
			firstArt = b.ArtifactId
			break
		}
	}

	progReq := &releaseprogram.CreateReleaseProgramRequest{
		Name: fmt.Sprintf("%s/%s", firstNonEmpty(rel.Name, rel.Id), stage.StageKey),
		CreateReleaseProgramSpec: releaseprogram.CreateReleaseProgramSpec{
			Namespace:            rel.Namespace,
			CreateBy:             strings.TrimSpace(in.Operator),
			EnvironmentId:        stage.EnvironmentId,
			SessionType:          sessionType,
			Remark:               fmt.Sprintf("application_release=%s stage=%s", rel.Id, stage.StageKey),
			ArtifactId:           firstArt,
			EntryServiceId:       entryServiceID,
			EntryLaneId:          entryLaneID,
			ApplicationReleaseId: rel.Id,
			ReleasePhase:         phaseKey(phase),
		},
		Members: members,
	}
	detail, err := releaseprogram.GetService().CreateReleaseProgram(ctx, progReq)
	if err != nil {
		return nil, err
	}

	ref := &apprelease.ExecutionRef{ReleaseProgramId: detail.Id}
	if phase == nil {
		updatedBindings := make([]apprelease.ServiceBinding, len(stage.Bindings))
		copy(updatedBindings, stage.Bindings)
		for _, pm := range detail.Members {
			for j := range updatedBindings {
				if updatedBindings[j].ServiceId == pm.ServiceId {
					updatedBindings[j].SessionId = pm.SessionId
					break
				}
			}
		}
		stage.Bindings = updatedBindings
	} else {
		phase.Rollout = string(apprelease.EXECUTION_MODE_FULL_LINK)
		phase.Status = apprelease.STAGE_STATUS_RELEASING
		phase.ExecutionRef = ref
		for _, pm := range detail.Members {
			for j := range phase.Members {
				if phase.Members[j].ServiceId == pm.ServiceId {
					phase.Members[j].SessionId = pm.SessionId
					break
				}
			}
		}
	}
	stage.Status = apprelease.STAGE_STATUS_RELEASING
	stage.ExecutionRef = &apprelease.ExecutionRef{ReleaseProgramId: detail.Id}
	rel.Stages[idx] = *stage
	rel.CurrentStageKey = stage.StageKey
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	flExtras := map[string]string{
		"stage_key":          stage.StageKey,
		"execution_mode":     string(apprelease.EXECUTION_MODE_FULL_LINK),
		"release_program_id": detail.Id,
	}
	attachForceOpenExtras(flExtras, in.Force, abandonedSession, abandonedProgram, in.CancelAbandoned)
	flMsg := "open-execution full_link program"
	if in.Force {
		flMsg = "open-execution full_link program (force re-open)"
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeExecutionOpened, flMsg, in.Operator, flExtras)
	// 同上：不在打开正式阶段时提前撤灰度白名单，回收统一到会话关闭。
	return i.detailResponse(ctx, rel), nil
}

func stageHasMemberSession(stage *apprelease.ReleaseStage) bool {
	if stage == nil {
		return false
	}
	for _, binding := range stage.Bindings {
		if strings.TrimSpace(binding.SessionId) != "" {
			return true
		}
	}
	return false
}

// adoptFormalFullLink 正式波次把已经各自走到正式的会话并进一条全链路。
func (i *ApplicationReleaseServiceImpl) adoptFormalFullLink(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	idx int,
	stage *apprelease.ReleaseStage,
	in *apprelease.OpenExecutionRequest,
	sessionType releasesession.SESSION_TYPE,
	members []releaseprogram.ProgramMemberSpec,
	entryServiceID, entryLaneID, abandonedSession, abandonedProgram string,
) (*apprelease.ApplicationReleaseDetail, error) {
	var rows []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("application_release_id = ? AND environment_id = ?", rel.Id, stage.EnvironmentId).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	byService := map[string]releasesession.ReleaseSession{}
	for _, row := range rows {
		if row.Status.IsActive() {
			byService[row.ServiceId] = row
		}
	}
	adopted := make([]releaseprogram.AdoptMember, 0, len(members))
	for _, member := range members {
		sess, ok := byService[member.ServiceId]
		if !ok {
			if memberArtifactLive(ctx, rel.Namespace, member.ServiceId, stage.EnvironmentId, member.ArtifactId) {
				continue
			}
			return nil, exception.NewBadRequest("全链路只在正式阶段。请先让每个服务走完预发和灰度白名单验证")
		}
		adopted = append(adopted, releaseprogram.AdoptMember{
			ProgramMemberSpec: member,
			SessionId:         sess.Id,
		})
	}
	if len(adopted) < 2 {
		return nil, exception.NewBadRequest("全链路至少需要 2 个还要发布的服务")
	}
	firstArt := ""
	for _, binding := range stage.Bindings {
		if strings.TrimSpace(binding.ArtifactId) != "" {
			firstArt = binding.ArtifactId
			break
		}
	}
	detail, err := releaseprogram.GetService().AdoptReleaseProgram(ctx, &releaseprogram.AdoptReleaseProgramRequest{
		Name: fmt.Sprintf("%s/%s", firstNonEmpty(rel.Name, rel.Id), stage.StageKey),
		CreateReleaseProgramSpec: releaseprogram.CreateReleaseProgramSpec{
			Namespace:            rel.Namespace,
			CreateBy:             strings.TrimSpace(in.Operator),
			EnvironmentId:        stage.EnvironmentId,
			SessionType:          sessionType,
			Remark:               fmt.Sprintf("application_release=%s stage=%s", rel.Id, stage.StageKey),
			ArtifactId:           firstArt,
			EntryServiceId:       entryServiceID,
			EntryLaneId:          entryLaneID,
			ApplicationReleaseId: rel.Id,
			ReleasePhase:         string(apprelease.RELEASE_PHASE_FORMAL),
		},
		Members: adopted,
	})
	if err != nil {
		return nil, err
	}
	ref := &apprelease.ExecutionRef{ReleaseProgramId: detail.Id}
	updatedBindings := make([]apprelease.ServiceBinding, len(stage.Bindings))
	copy(updatedBindings, stage.Bindings)
	for _, pm := range detail.Members {
		for j := range updatedBindings {
			if updatedBindings[j].ServiceId == pm.ServiceId {
				updatedBindings[j].SessionId = pm.SessionId
				break
			}
		}
	}
	stage.Bindings = updatedBindings
	stage.Status = apprelease.STAGE_STATUS_RELEASING
	stage.ExecutionRef = ref
	rel.Stages[idx] = *stage
	rel.CurrentStageKey = stage.StageKey
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	extras := map[string]string{
		"stage_key":          stage.StageKey,
		"execution_mode":     string(apprelease.EXECUTION_MODE_FULL_LINK),
		"release_program_id": detail.Id,
	}
	attachForceOpenExtras(extras, in.Force, abandonedSession, abandonedProgram, in.CancelAbandoned)
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeExecutionOpened, "open-execution full_link adopt", in.Operator, extras)
	return i.detailResponse(ctx, rel), nil
}

func (i *ApplicationReleaseServiceImpl) AdvanceStage(ctx context.Context, in *apprelease.AdvanceStageRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}

	if len(stage.Phases) == 0 || in.MarkPassed {
		if err := i.assertBoundArtifactsLive(ctx, rel, stage); err != nil {
			return nil, err
		}
	}
	if in.MarkPassed {
		if err := apprelease.AssertRequiredTracksReady(stage); err != nil {
			return nil, err
		}
		if err := i.assertMembersReadyForPass(ctx, rel, stage); err != nil {
			return nil, err
		}
		if err := assertSoakElapsed(stage); err != nil {
			return nil, err
		}
		if next := nextStage(rel, idx); next != nil {
			if err := i.assertNextStageLineage(ctx, rel, stage, next); err != nil {
				return nil, err
			}
		}
		stage.Status = apprelease.STAGE_STATUS_PASSED
		rel.Stages[idx] = *stage
		if next := nextStage(rel, idx); next != nil {
			rel.CurrentStageKey = next.StageKey
			nextIdx, nextPtr, err := findStage(rel, next.StageKey)
			if err != nil {
				return nil, err
			}
			if nextPtr.Status == apprelease.STAGE_STATUS_PENDING && len(nextPtr.Bindings) > 0 {
				nextPtr.Status = apprelease.STAGE_STATUS_READY
			}
			if err := i.applyStageAdmissionPolicy(ctx, rel.Namespace, nextPtr); err != nil {
				return nil, err
			}
			if err := i.ensurePendingAdmissionTicket(ctx, rel, nextPtr, in.Operator); err != nil {
				return nil, err
			}
			rel.Stages[nextIdx] = *nextPtr
		}
	} else {
		// 验证：允许 ready（回退后 live 已对齐）直接标记 verified，不必再凑会话
		if err := i.assertBoundArtifactsLive(ctx, rel, stage); err != nil {
			return nil, err
		}
		if err := i.assertMembersReadyForPass(ctx, rel, stage); err != nil {
			return nil, err
		}
		now := time.Now()
		stage.Status = apprelease.STAGE_STATUS_VERIFIED
		stage.VerifiedAt = &now
		rel.Stages[idx] = *stage
	}
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStageAdvanced,
		"stage advanced", in.Operator,
		map[string]string{
			"stage_key":    in.StageKey,
			"mark_passed":  fmt.Sprintf("%v", in.MarkPassed),
			"stage_status": string(rel.Stages[idx].Status),
		},
	)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) RetreatStage(ctx context.Context, in *apprelease.RetreatStageRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("only in_progress releases can retreat stages")
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Status == apprelease.STAGE_STATUS_PENDING {
		return nil, exception.NewBadRequest("stage %s has not started; nothing to retreat", stage.StageKey)
	}
	if err := i.restoreDownstreamBaselinesForRetreat(ctx, rel, stage, in.Operator); err != nil {
		return nil, err
	}

	resetStageForRetreat(stage)
	if err := i.applyStageAdmissionPolicy(ctx, rel.Namespace, stage); err != nil {
		return nil, err
	}
	if err := i.ensurePendingAdmissionTicket(ctx, rel, stage, in.Operator); err != nil {
		return nil, err
	}
	rel.Stages[idx] = *stage
	rel.CurrentStageKey = stage.StageKey

	// 下游已触达阶段一并打回 ready，要求重新验证
	for j := range rel.Stages {
		if j == idx {
			continue
		}
		if rel.Stages[j].Order <= stage.Order {
			continue
		}
		st := &rel.Stages[j]
		if st.Status == apprelease.STAGE_STATUS_PENDING || st.Status == apprelease.STAGE_STATUS_SKIPPED {
			continue
		}
		resetStageForRetreat(st)
		if err := i.applyStageAdmissionPolicy(ctx, rel.Namespace, st); err != nil {
			return nil, err
		}
		if err := i.ensurePendingAdmissionTicket(ctx, rel, st, in.Operator); err != nil {
			return nil, err
		}
		rel.Stages[j] = *st
	}

	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	// 打回后本阶段再访 = 正向空脸：终止被重置阶段上仍活跃的补救，避免 overlay 继续盖「已回滚」。
	abortedKeys := map[string]struct{}{strings.TrimSpace(in.StageKey): {}}
	for j := range rel.Stages {
		if rel.Stages[j].Order > stage.Order {
			abortedKeys[strings.TrimSpace(rel.Stages[j].StageKey)] = struct{}{}
		}
	}
	_ = i.abortActiveRemediationsForStages(ctx, rel, abortedKeys, in.Operator)

	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStageRetreated,
		"stage retreated", in.Operator,
		map[string]string{"stage_key": in.StageKey},
	)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) AdmitStage(ctx context.Context, in *apprelease.AdmitStageRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Admission == apprelease.ADMISSION_NONE {
		return nil, exception.NewBadRequest("stage %s does not require admission", stage.StageKey)
	}
	if stage.Admission == apprelease.ADMISSION_PASSED {
		return rel, nil
	}
	if err := i.assertCriticalSodForStage(ctx, rel, stage); err != nil {
		return nil, err
	}

	// Prefer pending Ticket when present
	if tid := strings.TrimSpace(stage.AdmissionTicketId); tid != "" {
		ticket, err := i.getTicketById(ctx, tid, rel.Namespace)
		if err != nil {
			return nil, err
		}
		if ticket.Status == apprelease.APPROVAL_TICKET_PENDING {
			return i.decideTicketAndSyncStage(ctx, ticket, in.Operator, "", true, false)
		}
	}

	op := strings.TrimSpace(in.Operator)
	creator := strings.TrimSpace(rel.CreateBy)
	if op != "" && creator != "" && op == creator && !adminBypassForbidSelf(ctx) {
		forbidSelf := true
		if env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(stage.EnvironmentId)); err == nil && env != nil {
			forbidSelf = environment.ResolveForbidSelfApprove(env)
		}
		if forbidSelf {
			return nil, exception.NewBadRequest(
				"职责分离：发版单创建人 %s 不能自己点「准入通过」，请换其他审批人账号操作",
				creator,
			)
		}
	}
	stage.Admission = apprelease.ADMISSION_PASSED
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeAdmissionPassed,
		"stage admission passed", in.Operator,
		map[string]string{"stage_key": stage.StageKey},
	)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) RejectStageAdmission(ctx context.Context, in *apprelease.RejectStageAdmissionRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Admission == apprelease.ADMISSION_NONE {
		return nil, exception.NewBadRequest("stage %s does not require admission", stage.StageKey)
	}

	if tid := strings.TrimSpace(stage.AdmissionTicketId); tid != "" {
		ticket, err := i.getTicketById(ctx, tid, rel.Namespace)
		if err != nil {
			return nil, err
		}
		if ticket.Status == apprelease.APPROVAL_TICKET_PENDING {
			return i.decideTicketAndSyncStage(ctx, ticket, in.Operator, strings.TrimSpace(in.Remark), false, false)
		}
	}

	stage.Admission = apprelease.ADMISSION_FAILED
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeAdmissionFailed,
		"stage admission rejected", in.Operator,
		map[string]string{"stage_key": stage.StageKey, "remark": strings.TrimSpace(in.Remark)},
	)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) CloseApplicationRelease(ctx context.Context, in *apprelease.CloseApplicationReleaseRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status == apprelease.RELEASE_STATUS_COMPLETED ||
		rel.Status == apprelease.RELEASE_STATUS_ABORTED {
		return nil, exception.NewBadRequest("application release %s is already closed (status=%s)", rel.Id, rel.Status)
	}

	rel.Status = apprelease.RELEASE_STATUS_COMPLETED
	rel.Outcome = in.Outcome
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeClosed,
		"application release closed", in.Operator,
		map[string]string{"outcome": string(in.Outcome)},
	)
	return rel, nil
}

func (i *ApplicationReleaseServiceImpl) CreateRemediation(ctx context.Context, in *apprelease.CreateRemediationRequest) (*apprelease.ReleaseRemediation, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Baseline == nil || len(stage.Baseline.Members) == 0 {
		return nil, exception.NewBadRequest("stage %s has no baseline; capture baseline first", stage.StageKey)
	}
	if stage.Status == apprelease.STAGE_STATUS_RELEASING {
		return nil, exception.NewBadRequest(
			"stage %s is releasing; retreat or complete Session/Program before remediation",
			stage.StageKey,
		)
	}
	if err := apprelease.ClosedReleaseRemediationError(rel.Status); err != nil {
		return nil, err
	}
	if err := i.assertNoConcurrentStageLock(ctx, rel, stage.EnvironmentId); err != nil {
		return nil, err
	}
	if existing := i.activeRemediationForStage(ctx, rel.Id, rel.Namespace, stage.StageKey); existing != nil {
		return nil, exception.NewBadRequest(
			"本阶段已有进行中的补救单 %s，请在成员行重试/完成补救，不要再开新的「回上一版」",
			existing.Id,
		)
	}
	if in.Mode == apprelease.REMEDIATION_MODE_AUTO_BATCH {
		if err := i.assertAutoBatchRemediationOK(ctx, rel); err != nil {
			return nil, err
		}
	}

	members := make([]apprelease.RemediationMember, 0, len(stage.Baseline.Members))
	for _, m := range stage.Baseline.Members {
		members = append(members, apprelease.RemediationMember{
			ServiceId:               m.ServiceId,
			BaselineServiceDeployId: m.BaselineServiceDeployId,
			ArtifactId:              m.ArtifactId,
			Status:                  apprelease.MEMBER_REMEDIATION_PENDING,
		})
	}

	now := time.Now()
	rem := &apprelease.ReleaseRemediation{
		Id:                   uuid.NewString(),
		CreateAt:             now,
		Namespace:            rel.Namespace,
		CreateBy:             strings.TrimSpace(in.CreateBy),
		ApplicationReleaseId: rel.Id,
		StageKey:             stage.StageKey,
		EnvironmentId:        stage.EnvironmentId,
		Mode:                 in.Mode,
		Status:               apprelease.REMEDIATION_STATUS_IN_PROGRESS,
		Members:              members,
	}

	stage.Status = apprelease.STAGE_STATUS_ROLLING_BACK
	if stage.ExecutionRef == nil {
		stage.ExecutionRef = &apprelease.ExecutionRef{}
	}
	stage.ExecutionRef.RemediationId = rem.Id
	rel.Stages[idx] = *stage
	touch(rel)

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rem).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", rel.Id).Save(rel).Error
	})
	if err != nil {
		return nil, err
	}

	if in.Mode == apprelease.REMEDIATION_MODE_AUTO_BATCH {
		if err := i.runAutoBatchRemediation(ctx, rem, strings.TrimSpace(in.CreateBy)); err != nil {
			i.hydrateRemediationVersionDiff(ctx, rem)
			return rem, err
		}
	}
	i.hydrateRemediationVersionDiff(ctx, rem)
	return rem, nil
}

func (i *ApplicationReleaseServiceImpl) RollbackRemediationMember(ctx context.Context, in *apprelease.RollbackRemediationMemberRequest) (*apprelease.ReleaseRemediation, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rem, err := i.getRemediationById(ctx, in.RemediationId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rem.Status != apprelease.REMEDIATION_STATUS_IN_PROGRESS &&
		rem.Status != apprelease.REMEDIATION_STATUS_PENDING {
		return nil, exception.NewBadRequest("remediation %s is not active (status=%s)", rem.Id, rem.Status)
	}

	memberIdx := -1
	for j := range rem.Members {
		if rem.Members[j].ServiceId == strings.TrimSpace(in.ServiceId) {
			memberIdx = j
			break
		}
	}
	if memberIdx < 0 {
		return nil, exception.NewNotFound("remediation member service_id=%s not found", in.ServiceId)
	}
	member := &rem.Members[memberIdx]
	if strings.TrimSpace(member.BaselineServiceDeployId) == "" {
		return nil, exception.NewBadRequest("member %s has empty baseline_service_deploy_id; cannot rollback", member.ServiceId)
	}

	if handled, serr := i.tryRemediationViaSession(ctx, rem, member, strings.TrimSpace(in.Operator)); handled {
		if saveErr := i.saveRemediation(ctx, rem); saveErr != nil {
			return nil, saveErr
		}
		i.hydrateRemediationVersionDiff(ctx, rem)
		if serr != nil {
			return rem, serr
		}
		return rem, nil
	}
	// 无本场可转调会话 → 单元 Diff 分叉（路径 C 兜底）

	sdSvc := servicedeploy.GetService()
	baseline, err := sdSvc.DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: member.BaselineServiceDeployId,
		Namespace:       rem.Namespace,
	})
	if err != nil {
		return nil, err
	}
	baseline, err = i.formalRollbackDeploy(ctx, rem.Namespace, member.ServiceId, rem.EnvironmentId, baseline)
	if err != nil {
		return nil, err
	}
	hasDiff, err := remediationHasVersionDiff(ctx, rem.Namespace, baseline)
	if err != nil {
		return nil, err
	}
	lane, slot := i.baselineTrafficHint(ctx, rem, member.ServiceId)
	if !hasDiff {
		aligned := remediationTrafficAligned(ctx, rem, baseline, lane, slot)
		if aligned {
			member.Status = apprelease.MEMBER_REMEDIATION_SKIPPED
			if err := i.saveRemediation(ctx, rem); err != nil {
				return nil, err
			}
			i.hydrateRemediationVersionDiff(ctx, rem)
			return rem, nil
		}
		member.Status = apprelease.MEMBER_REMEDIATION_ROLLING
		if _, err := mtraffic.GetService().RestoreBaselineServing(ctx, &mtraffic.RestoreServingRequest{
			Namespace:        rem.Namespace,
			ServiceId:        member.ServiceId,
			EnvironmentId:    rem.EnvironmentId,
			LaneId:           lane,
			BaselineSlotRole: slot,
			Operator:         strings.TrimSpace(in.Operator),
			Remark:           fmt.Sprintf("remediation=%s application_release=%s restore_serving", rem.Id, rem.ApplicationReleaseId),
		}); err != nil {
			member.Status = apprelease.MEMBER_REMEDIATION_FAILED
			_ = i.saveRemediation(ctx, rem)
			return nil, err
		}
		member.Status = apprelease.MEMBER_REMEDIATION_VERIFIED
		if err := i.saveRemediation(ctx, rem); err != nil {
			return nil, err
		}
		i.hydrateRemediationVersionDiff(ctx, rem)
		return rem, nil
	}

	member.Status = apprelease.MEMBER_REMEDIATION_ROLLING
	if _, err := mtraffic.GetService().RestoreBaselineServing(ctx, &mtraffic.RestoreServingRequest{
		Namespace:        rem.Namespace,
		ServiceId:        member.ServiceId,
		EnvironmentId:    rem.EnvironmentId,
		LaneId:           lane,
		BaselineSlotRole: slot,
		Operator:         strings.TrimSpace(in.Operator),
		Remark:           fmt.Sprintf("remediation=%s application_release=%s restore_serving", rem.Id, rem.ApplicationReleaseId),
	}); err != nil {
		member.Status = apprelease.MEMBER_REMEDIATION_FAILED
		_ = i.saveRemediation(ctx, rem)
		return nil, err
	}

	deploy, err := sdSvc.RollbackDeployUnit(ctx, &servicedeploy.RollbackDeployUnitRequest{
		DeployUnitId:       baseline.DeployUnitId,
		ToServiceDeployId:  baseline.Id,
		Reason:             fmt.Sprintf("remediation=%s application_release=%s", rem.Id, rem.ApplicationReleaseId),
		Namespace:          rem.Namespace,
		CreateBy:           strings.TrimSpace(in.Operator),
		SkipTrafficRestore: true,
	})
	if err != nil {
		member.Status = apprelease.MEMBER_REMEDIATION_FAILED
		_ = i.saveRemediation(ctx, rem)
		return nil, err
	}
	member.ServiceDeployId = deploy.Id
	if next, ok := memberStatusFromRollbackDeploy(deploy); ok {
		member.Status = next
	} else {
		member.Status = apprelease.MEMBER_REMEDIATION_ROLLING
	}
	if err := i.saveRemediation(ctx, rem); err != nil {
		return nil, err
	}
	i.hydrateRemediationVersionDiff(ctx, rem)
	return rem, nil
}

func (i *ApplicationReleaseServiceImpl) CompleteRemediation(ctx context.Context, in *apprelease.CompleteRemediationRequest) (*apprelease.ReleaseRemediation, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	rem, err := i.getRemediationById(ctx, in.RemediationId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rem.Status != apprelease.REMEDIATION_STATUS_COMPLETED {
		for j := range rem.Members {
			switch rem.Members[j].Status {
			case apprelease.MEMBER_REMEDIATION_DONE,
				apprelease.MEMBER_REMEDIATION_VERIFIED,
				apprelease.MEMBER_REMEDIATION_SKIPPED:
				continue
			case apprelease.MEMBER_REMEDIATION_ROLLING:
				// 回滚已发起，允许办结时升为 done
				rem.Members[j].Status = apprelease.MEMBER_REMEDIATION_DONE
			case apprelease.MEMBER_REMEDIATION_FAILED:
				return nil, exception.NewBadRequest("remediation member %s is failed; resolve before complete", rem.Members[j].ServiceId)
			default:
				return nil, exception.NewBadRequest("remediation member %s is still %s", rem.Members[j].ServiceId, rem.Members[j].Status)
			}
		}

		rem.Status = apprelease.REMEDIATION_STATUS_COMPLETED
		now := time.Now()
		rem.UpdateAt = &now
		if err := i.saveRemediation(ctx, rem); err != nil {
			return nil, err
		}
	}
	if err := i.syncStageAfterRemediationComplete(ctx, rem); err != nil {
		return nil, err
	}
	return rem, nil
}

// syncStageAfterRemediationComplete 把父阶段从 rolling_back 落到 failed 并清 execution_ref。
// 幂等：补救已 completed 但阶段仍卡着时再调 CompleteRemediation 可修好锁。
func (i *ApplicationReleaseServiceImpl) syncStageAfterRemediationComplete(ctx context.Context, rem *apprelease.ReleaseRemediation) error {
	if rem == nil {
		return nil
	}
	rel, err := i.getById(ctx, rem.ApplicationReleaseId, rem.Namespace)
	if err != nil {
		return err
	}
	idx, stage, err := findStage(rel, rem.StageKey)
	if err != nil {
		return err
	}
	if !apprelease.ApplyRemediationCompleteToStage(stage) {
		return nil
	}
	rel.Stages[idx] = *stage
	touch(rel)
	return datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error
}

func (i *ApplicationReleaseServiceImpl) DescribeRemediation(ctx context.Context, in *apprelease.DescribeRemediationRequest) (*apprelease.ReleaseRemediation, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	return i.getRemediationById(ctx, in.RemediationId, in.Namespace)
}

func (i *ApplicationReleaseServiceImpl) Catalog(ctx context.Context) (*apprelease.ApplicationReleaseCatalog, error) {
	return apprelease.DefaultApplicationReleaseCatalog(), nil
}

func (i *ApplicationReleaseServiceImpl) SuggestTargetPath(ctx context.Context, in *apprelease.SuggestTargetPathRequest) (*apprelease.SuggestTargetPathResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}

	q := environment.NewQueryEnvironmentRequest()
	q.Namespace = ns
	q.Status = environment.STATUS_ACTIVE
	q.PageSize = 200
	set, err := environment.GetService().QueryEnvironment(ctx, q)
	if err != nil {
		return nil, err
	}
	cands := make([]apprelease.PathEnvCandidate, 0, len(set.Items))
	for _, env := range set.Items {
		if env == nil || strings.TrimSpace(env.Id) == "" {
			continue
		}
		cands = append(cands, apprelease.PathEnvCandidate{
			Id:          env.Id,
			Name:        env.Name,
			DisplayName: env.DisplayName,
			Type:        string(env.Type),
		})
	}

	var typeOrder []string
	if p := apprelease.LoadSpaceReleasePolicy(ctx, ns); p != nil {
		if in.PathProfile == apprelease.PATH_PROFILE_HOTFIX {
			typeOrder = p.HotfixPathTypes
		} else {
			typeOrder = p.StandardPathTypes
		}
	}
	return apprelease.SuggestTargetPathFromEnvs(in.PathProfile, cands, typeOrder), nil
}

// --- helpers ---

func (i *ApplicationReleaseServiceImpl) getById(ctx context.Context, id, ns string) (*apprelease.ApplicationRelease, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("application_release_id is required")
	}
	var ins apprelease.ApplicationRelease
	// 读请求内同一 (id, namespace) 只查一次 ✓（发版单详情里补救单逐成员回查同一发版单，实测 44 次 ✗）。
	// 返回的发版单在请求内共享，**调用方必须只读** ✓（水合只写 Bindings/Members 等展示字段）。
	return reqcache.Memo(ctx, reqcache.Join("apprelease.getById", id, strings.TrimSpace(ns)), func() (*apprelease.ApplicationRelease, error) {
		q := datasource.DBFromCtx(ctx).Where("id = ?", id)
		if namespace := strings.TrimSpace(ns); namespace != "" {
			q = q.Where("namespace = ?", namespace)
		}
		if err := q.First(&ins).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("application release %s not found", id)
			}
			return nil, err
		}
		if apprelease.FlattenLegacyRelease(&ins) {
			touch(&ins)
			if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(&ins).Error; err != nil {
				return nil, err
			}
			i.backfillSessionRequiredPhases(ctx, &ins)
		}
		i.backfillChainTagPre(ctx, &ins)
		return &ins, nil
	})
}

func (i *ApplicationReleaseServiceImpl) backfillSessionRequiredPhases(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil || strings.TrimSpace(rel.Id) == "" {
		return
	}
	byEnv := map[string][]string{}
	for _, st := range rel.Stages {
		if len(st.RequiredPhases) == 0 {
			continue
		}
		byEnv[strings.TrimSpace(st.EnvironmentId)] = append([]string(nil), st.RequiredPhases...)
	}
	if len(byEnv) == 0 {
		return
	}
	var rows []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("application_release_id = ?", rel.Id).
		Find(&rows).Error; err != nil {
		return
	}
	for i := range rows {
		sess := &rows[i]
		keys := byEnv[strings.TrimSpace(sess.EnvironmentId)]
		if len(keys) == 0 {
			continue
		}
		if len(sess.Progress.RequiredPhases) > 0 {
			continue
		}
		sess.Progress.RequiredPhases = append([]string(nil), keys...)
		now := time.Now()
		sess.UpdateAt = &now
		_ = datasource.DBFromCtx(ctx).Where("id = ?", sess.Id).Save(sess).Error
	}
}

func (i *ApplicationReleaseServiceImpl) getRemediationById(ctx context.Context, id, ns string) (*apprelease.ReleaseRemediation, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("remediation_id is required")
	}
	var ins apprelease.ReleaseRemediation
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if namespace := strings.TrimSpace(ns); namespace != "" {
		q = q.Where("namespace = ?", namespace)
	}
	if err := q.First(&ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("remediation %s not found", id)
		}
		return nil, err
	}
	i.hydrateRemediationVersionDiff(ctx, &ins)
	return &ins, nil
}

// abortActiveRemediationsForStages 阶段打回后终止相关活跃补救。
// 补救是退焦点前的一致性闸门；单据已退回 ready 后不应再盖成员进度脸。
func (i *ApplicationReleaseServiceImpl) abortActiveRemediationsForStages(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stageKeys map[string]struct{},
	operator string,
) error {
	if rel == nil || len(stageKeys) == 0 {
		return nil
	}
	now := time.Now()
	op := strings.TrimSpace(operator)
	for _, rem := range i.listRemediationsForRelease(ctx, rel.Id, rel.Namespace) {
		if rem == nil {
			continue
		}
		sk := strings.TrimSpace(rem.StageKey)
		if _, ok := stageKeys[sk]; !ok {
			continue
		}
		if rem.Status != apprelease.REMEDIATION_STATUS_IN_PROGRESS &&
			rem.Status != apprelease.REMEDIATION_STATUS_PENDING {
			continue
		}
		rem.Status = apprelease.REMEDIATION_STATUS_ABORTED
		rem.UpdateAt = &now
		if err := i.saveRemediation(ctx, rem); err != nil {
			return err
		}
		apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStageRetreated,
			fmt.Sprintf("abort remediation %s on retreat", rem.Id),
			op,
			map[string]string{
				"stage_key":      sk,
				"remediation_id": rem.Id,
				"reason":         "retreat_abort_remediation",
			},
		)
	}
	return nil
}

// activeRemediationForStage 同发版单×阶段是否已有进行中/待办补救（禁止连点堆单）。
func (i *ApplicationReleaseServiceImpl) activeRemediationForStage(
	ctx context.Context,
	releaseID, namespace, stageKey string,
) *apprelease.ReleaseRemediation {
	releaseID = strings.TrimSpace(releaseID)
	stageKey = strings.TrimSpace(stageKey)
	if releaseID == "" || stageKey == "" {
		return nil
	}
	for _, rem := range i.listRemediationsForRelease(ctx, releaseID, namespace) {
		if rem == nil {
			continue
		}
		if strings.TrimSpace(rem.StageKey) != stageKey {
			continue
		}
		switch rem.Status {
		case apprelease.REMEDIATION_STATUS_IN_PROGRESS, apprelease.REMEDIATION_STATUS_PENDING:
			return rem
		}
	}
	return nil
}

func (i *ApplicationReleaseServiceImpl) hydrateRemediationVersionDiff(ctx context.Context, rem *apprelease.ReleaseRemediation) {
	if rem == nil {
		return
	}
	for j := range rem.Members {
		m := &rem.Members[j]
		if strings.TrimSpace(m.BaselineServiceDeployId) == "" {
			continue
		}
		baseline, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: m.BaselineServiceDeployId,
			Namespace:       rem.Namespace,
		})
		if err != nil || baseline == nil {
			continue
		}
		hasDiff, err := remediationHasVersionDiff(ctx, rem.Namespace, baseline)
		if err != nil {
			continue
		}
		v := hasDiff
		m.VersionDiff = &v
		lane, slot := i.baselineTrafficHint(ctx, rem, m.ServiceId)
		aligned := remediationTrafficAligned(ctx, rem, baseline, lane, slot)
		m.TrafficAligned = &aligned
	}
	if i.reconcileRemediationMembers(ctx, rem) {
		_ = i.saveRemediation(ctx, rem)
	}
}

// remediationTrafficAligned：无多槽则视为对齐；多槽则基线槽 TrafficBinding.IsActive。
func remediationTrafficAligned(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	baseline *servicedeploy.ServiceDeploy,
	lane string,
	slot deployunit.SLOT_ROLE,
) bool {
	if rem == nil || baseline == nil {
		return true
	}
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: baseline.DeployUnitId,
		Namespace:    rem.Namespace,
	})
	if err != nil || unit == nil {
		return false
	}
	if !deployunit.NeedsLaneRemediation(unit) {
		return true
	}
	if slot == "" {
		slot = unit.SlotRole
	}
	if slot == "" {
		return unit.TrafficBinding != nil && unit.TrafficBinding.IsActive
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = rem.Namespace
	q.ServiceId = strings.TrimSpace(baseline.ServiceId)
	if q.ServiceId == "" {
		q.ServiceId = unit.ServiceId
	}
	q.EnvironmentId = rem.EnvironmentId
	if lid := strings.TrimSpace(lane); lid != "" {
		q.LaneId = lid
	} else {
		q.LaneId = strings.TrimSpace(unit.LaneId)
	}
	q.SlotRole = slot
	q.PageSize = 8
	items, fromPrefetch := queryUnitsFromEnvPrefetch(ctx, q)
	if !fromPrefetch {
		set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
		if err != nil || set == nil || len(set.Items) == 0 {
			return unit.TrafficBinding != nil && unit.TrafficBinding.IsActive && unit.SlotRole == slot
		}
		items = set.Items
	}
	if len(items) == 0 {
		return unit.TrafficBinding != nil && unit.TrafficBinding.IsActive && unit.SlotRole == slot
	}
	for _, u := range items {
		if u != nil && u.TrafficBinding != nil && u.TrafficBinding.IsActive {
			return true
		}
	}
	return false
}

func (i *ApplicationReleaseServiceImpl) saveRemediation(ctx context.Context, rem *apprelease.ReleaseRemediation) error {
	now := time.Now()
	rem.UpdateAt = &now
	return datasource.DBFromCtx(ctx).Where("id = ?", rem.Id).Save(rem).Error
}

func findStage(rel *apprelease.ApplicationRelease, stageKey string) (int, *apprelease.ReleaseStage, error) {
	key := strings.TrimSpace(stageKey)
	if rel == nil {
		return -1, nil, exception.NewBadRequest("application release is required")
	}
	for i := range rel.Stages {
		if rel.Stages[i].StageKey == key || rel.Stages[i].EnvironmentId == key {
			return i, &rel.Stages[i], nil
		}
	}
	return -1, nil, exception.NewNotFound("stage %s not found", stageKey)
}

func touch(rel *apprelease.ApplicationRelease) {
	if rel == nil {
		return
	}
	now := time.Now()
	rel.UpdateAt = &now
}

func defaultReleaseName(rel *apprelease.ApplicationRelease) string {
	if rel == nil {
		return time.Now().Format("2006-01-02") + " 发版"
	}
	if v := strings.TrimSpace(rel.ReleaseVersion); v != "" {
		return v
	}
	return time.Now().Format("2006-01-02") + " 发版"
}

func (i *ApplicationReleaseServiceImpl) withDefaultTracks(ctx context.Context, profile apprelease.PATH_PROFILE, namespace string, members []apprelease.ReleaseMember, stages []apprelease.ReleaseStage) []apprelease.ReleaseStage {
	maxCrit := ""
	if crits, err := loadMemberCriticalities(ctx, namespace, members); err == nil {
		levels := make([]string, 0, len(crits))
		for _, c := range crits {
			levels = append(levels, string(c))
		}
		maxCrit = apprelease.StrictestCriticality(levels)
	}
	located := suiteLocatedForMembers(ctx, namespace, members)
	var plans []apprelease.PhasePlan
	if policy, err := spacereleasepolicy.GetService().DescribeByNamespace(ctx, namespace); err == nil && policy != nil {
		for _, item := range policy.ReleasePhasePlans {
			plans = append(plans, apprelease.PhasePlan{EnvType: item.EnvType, Phases: item.Phases})
		}
	}
	for idx := range stages {
		envID := strings.TrimSpace(stages[idx].EnvironmentId)
		if envID == "" {
			continue
		}
		env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
		if err != nil || env == nil {
			continue
		}
		keys, err := apprelease.EffectiveReleasePhases(profile, string(env.Type), plans)
		if err != nil || len(keys) == 0 {
			continue
		}
		stages[idx].RequiredPhases = append([]string(nil), keys...)
		stages[idx].Phases = nil
		stages[idx].Tracks = apprelease.TracksForRequiredPhases(profile, string(env.Type), keys, maxCrit, located)
	}
	return stages
}

func suiteLocatedForMembers(ctx context.Context, namespace string, members []apprelease.ReleaseMember) map[string]bool {
	if len(members) == 0 {
		return nil
	}
	serviceIDs := make([]string, 0, len(members))
	appIDs := make([]string, 0, len(members))
	seenSvc := map[string]struct{}{}
	seenApp := map[string]struct{}{}
	for _, m := range members {
		if sid := strings.TrimSpace(m.ServiceId); sid != "" {
			if _, ok := seenSvc[sid]; !ok {
				seenSvc[sid] = struct{}{}
				serviceIDs = append(serviceIDs, sid)
			}
		}
		if aid := strings.TrimSpace(m.ApplicationId); aid != "" {
			if _, ok := seenApp[aid]; !ok {
				seenApp[aid] = struct{}{}
				appIDs = append(appIDs, aid)
			}
		}
	}
	db := datasource.DBFromCtx(ctx)
	var services []*application.AppService
	if len(serviceIDs) > 0 {
		q := db.Where("id IN ?", serviceIDs)
		if ns := strings.TrimSpace(namespace); ns != "" {
			q = q.Where("namespace = ?", ns)
		}
		if err := q.Find(&services).Error; err != nil {
			return nil
		}
		for _, svc := range services {
			if aid := strings.TrimSpace(svc.ApplicationId); aid != "" {
				if _, ok := seenApp[aid]; !ok {
					seenApp[aid] = struct{}{}
					appIDs = append(appIDs, aid)
				}
			}
		}
	}
	var apps []*application.Application
	if len(appIDs) > 0 {
		q := db.Where("id IN ?", appIDs)
		if ns := strings.TrimSpace(namespace); ns != "" {
			q = q.Where("namespace = ?", ns)
		}
		if err := q.Find(&apps).Error; err != nil {
			return nil
		}
	}
	return application.MergeLocatedKinds(apps, services)
}

func expandTargetPath(path []apprelease.TargetPathItem) []apprelease.ReleaseStage {
	items := append([]apprelease.TargetPathItem(nil), path...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Order < items[j].Order })
	stages := make([]apprelease.ReleaseStage, 0, len(items))
	for _, p := range items {
		envID := strings.TrimSpace(p.EnvironmentId)
		stages = append(stages, apprelease.ReleaseStage{
			StageKey:       envID,
			EnvironmentId:  envID,
			Order:          p.Order,
			Status:         apprelease.STAGE_STATUS_PENDING,
			Admission:      apprelease.ADMISSION_NONE,
			MinSoakMinutes: p.MinSoakMinutes,
			Bindings:       []apprelease.ServiceBinding{},
		})
	}
	return stages
}

func nextStage(rel *apprelease.ApplicationRelease, currentIdx int) *apprelease.ReleaseStage {
	if rel == nil || currentIdx < 0 || currentIdx+1 >= len(rel.Stages) {
		return nil
	}
	stages := append([]apprelease.ReleaseStage(nil), rel.Stages...)
	sort.SliceStable(stages, func(i, j int) bool { return stages[i].Order < stages[j].Order })
	curKey := rel.Stages[currentIdx].StageKey
	for i := range stages {
		if stages[i].StageKey == curKey && i+1 < len(stages) {
			return &stages[i+1]
		}
	}
	return nil
}

func assertStageNotBusyForOpen(ctx context.Context, namespace string, stage *apprelease.ReleaseStage) error {
	sid := ""
	if stage != nil && stage.ExecutionRef != nil {
		want := strings.TrimSpace(stage.ExecutionRef.ReleaseSessionId)
		for _, b := range stage.Bindings {
			if want != "" && strings.TrimSpace(b.SessionId) == want {
				sid = b.ServiceId
				break
			}
		}
	}
	_, _, err := prepareStageForOpen(ctx, namespace, stage, false, sid, false)
	return err
}

// prepareStageForOpen 忙等按「成员」计，不是整阶段只能有一个执行面。
// 同一服务已有活跃会话：默认 409，force 只废弃该成员。
// 终态会话指针（办结/取消/回滚）不挡新一轮去发布。
// 其它成员（或 full_link 且尚无 Program）可以接着开，保留已有 bindings.session_id。
func prepareStageForOpen(
	ctx context.Context,
	namespace string,
	stage *apprelease.ReleaseStage,
	force bool,
	targetServiceID string,
	fullLink bool,
) (abandonedSession, abandonedProgram string, err error) {
	if stage == nil {
		return "", "", nil
	}
	if stage.Status != apprelease.STAGE_STATUS_RELEASING &&
		stage.Status != apprelease.STAGE_STATUS_ROLLING_BACK {
		return "", "", nil
	}
	if stage.ExecutionRef == nil {
		return "", "", nil
	}
	abandonedSession = strings.TrimSpace(stage.ExecutionRef.ReleaseSessionId)
	abandonedProgram = strings.TrimSpace(stage.ExecutionRef.ReleaseProgramId)
	if abandonedSession == "" && abandonedProgram == "" {
		return "", "", nil
	}

	targetServiceID = strings.TrimSpace(targetServiceID)

	if fullLink {
		if abandonedProgram == "" {
			// 已有各自发布的会话由 AssertOneRolloutPath 拒绝，到不了这里。
			return "", "", nil
		}
		if !force {
			return "", "", exception.NewConflict(
				"stage %s already has open Program %s; complete it, or retry with force=true",
				stage.StageKey, abandonedProgram,
			)
		}
		stage.ExecutionRef = nil
		return "", abandonedProgram, nil
	}

	// 单服务：该成员还没开过 → 允许（一张单多个执行面）
	var existing string
	for _, b := range stage.Bindings {
		if b.ServiceId != targetServiceID {
			continue
		}
		existing = strings.TrimSpace(b.SessionId)
		break
	}
	if existing == "" {
		return "", "", nil
	}
	if !force && !sessionPointerBlocksOpen(ctx, namespace, existing) {
		force = true
	}
	if !force {
		return "", "", exception.NewConflict(
			"service %s already has open execution on stage %s; complete the session, or retry with force=true",
			targetServiceID, stage.StageKey,
		)
	}
	for i := range stage.Bindings {
		if stage.Bindings[i].ServiceId == targetServiceID {
			stage.Bindings[i].SessionId = ""
		}
	}
	if abandonedSession == existing {
		stage.ExecutionRef = nil
	}
	return abandonedSession, "", nil
}

func attachForceOpenExtras(extras map[string]string, force bool, abandonedSession, abandonedProgram string, cancelAbandoned bool) {
	if extras == nil || !force {
		return
	}
	extras["force"] = "true"
	if cancelAbandoned {
		extras["cancel_abandoned"] = "true"
	}
	if abandonedSession != "" {
		extras["abandoned_session_id"] = abandonedSession
	}
	if abandonedProgram != "" {
		extras["abandoned_program_id"] = abandonedProgram
	}
}

// cancelAbandonedExecution force 重开时可选：尽力 Cancel 旧执行面，失败只打日志。
func (i *ApplicationReleaseServiceImpl) cancelAbandonedExecution(
	ctx context.Context,
	namespace, sessionID, programID, operator string,
) {
	namespace = strings.TrimSpace(namespace)
	sessionID = strings.TrimSpace(sessionID)
	programID = strings.TrimSpace(programID)
	if programID != "" {
		if _, err := releaseprogram.GetService().CancelReleaseProgram(ctx, &releaseprogram.CancelReleaseProgramRequest{
			ReleaseProgramId: programID,
			Namespace:        namespace,
			Operator:         operator,
			Remark:           "application_release force re-open cancel_abandoned",
		}); err != nil {
			i.log.Warn().Err(err).Str("release_program_id", programID).Msg("cancel abandoned program failed")
		}
		return
	}
	if sessionID != "" {
		if _, err := releasesession.GetService().CancelReleaseSession(ctx, &releasesession.CancelReleaseSessionRequest{
			ReleaseSessionId: sessionID,
			Namespace:        namespace,
			Operator:         operator,
			Remark:           "application_release force re-open cancel_abandoned",
		}); err != nil {
			i.log.Warn().Err(err).Str("release_session_id", sessionID).Msg("cancel abandoned session failed")
		}
	}
}

func resolveOpenExecutionTarget(rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, serviceID string) (string, *apprelease.ServiceBinding, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		if len(rel.Members) == 1 {
			serviceID = rel.Members[0].ServiceId
		} else if len(stage.Bindings) == 1 {
			serviceID = stage.Bindings[0].ServiceId
		} else {
			return "", nil, exception.NewBadRequest("service_id is required for single open-execution with multiple members")
		}
	}

	var binding *apprelease.ServiceBinding
	for j := range stage.Bindings {
		if stage.Bindings[j].ServiceId == serviceID {
			b := stage.Bindings[j]
			binding = &b
			break
		}
	}
	if binding == nil {
		return "", nil, exception.NewBadRequest("no artifact binding for service %s in stage %s; bind artifacts first", serviceID, stage.StageKey)
	}
	if strings.TrimSpace(binding.ArtifactId) == "" {
		return "", nil, exception.NewBadRequest("binding for service %s has empty artifact_id", serviceID)
	}
	return serviceID, binding, nil
}

func resolveFullLinkMembers(
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	in *apprelease.OpenExecutionRequest,
) ([]releaseprogram.ProgramMemberSpec, string, string, error) {
	laneDefault := strings.TrimSpace(in.LaneId)
	specs := make([]releaseprogram.ProgramMemberSpec, 0)

	if len(in.Members) > 0 {
		for i, m := range in.Members {
			sid := strings.TrimSpace(m.ServiceId)
			lid := strings.TrimSpace(m.LaneId)
			if lid == "" {
				lid = laneDefault
			}
			if sid == "" {
				return nil, "", "", exception.NewBadRequest("members[%d].service_id is required", i)
			}
			if lid == "" {
				return nil, "", "", exception.NewBadRequest("members[%d].lane_id is required (or set lane_id)", i)
			}
			artID := ""
			for _, b := range stage.Bindings {
				if b.ServiceId == sid && strings.TrimSpace(b.ArtifactId) != "" {
					artID = strings.TrimSpace(b.ArtifactId)
					break
				}
			}
			if artID == "" {
				return nil, "", "", exception.NewBadRequest("no artifact binding for service %s; bind artifacts first", sid)
			}
			// Order 显式传入（含 0=并行）；不因零值改成 i+1
			specs = append(specs, releaseprogram.ProgramMemberSpec{
				ServiceId:  sid,
				LaneId:     lid,
				Order:      m.Order,
				Phase:      strings.TrimSpace(m.Phase),
				ArtifactId: artID,
			})
		}
	} else {
		if laneDefault == "" {
			return nil, "", "", exception.NewBadRequest("full_link requires lane_id or members[].lane_id")
		}
		if len(stage.Bindings) < 2 {
			return nil, "", "", exception.NewBadRequest("full_link requires at least 2 bound services")
		}
		for _, b := range stage.Bindings {
			if strings.TrimSpace(b.ServiceId) == "" || strings.TrimSpace(b.ArtifactId) == "" {
				continue
			}
			specs = append(specs, releaseprogram.ProgramMemberSpec{
				ServiceId:  b.ServiceId,
				LaneId:     laneDefault,
				Order:      0, // 默认并行；需要顺序时请显式传 members[].order
				ArtifactId: strings.TrimSpace(b.ArtifactId),
			})
		}
	}
	if len(specs) < 2 {
		return nil, "", "", exception.NewBadRequest("full_link requires at least 2 members")
	}

	entryServiceID := strings.TrimSpace(in.EntryServiceId)
	entryLaneID := strings.TrimSpace(in.EntryLaneId)
	if entryServiceID == "" {
		entryServiceID = specs[0].ServiceId
	}
	if entryLaneID == "" {
		for _, s := range specs {
			if s.ServiceId == entryServiceID {
				entryLaneID = s.LaneId
				break
			}
		}
	}
	if entryLaneID == "" {
		entryLaneID = specs[0].LaneId
	}
	return specs, entryServiceID, entryLaneID, nil
}

func resetStageForRetreat(stage *apprelease.ReleaseStage) {
	if stage == nil {
		return
	}
	stage.Status = apprelease.STAGE_STATUS_READY
	stage.VerifiedAt = nil
	// 新一轮正向访问：清执行面（含补救引用与阶段级会话）；回看走 remediations / 事件。
	stage.ExecutionRef = nil
	stage.Tracks = apprelease.ResetStageTracksOnRetreat(stage.Tracks)
	for i := range stage.Bindings {
		stage.Bindings[i].SessionId = ""
	}
	for i := range stage.Phases {
		stage.Phases[i].Status = apprelease.STAGE_STATUS_PENDING
		stage.Phases[i].Rollout = ""
		stage.Phases[i].ExecutionRef = nil
		stage.Phases[i].Tracks = apprelease.ResetStageTracksOnRetreat(stage.Phases[i].Tracks)
		for j := range stage.Phases[i].Members {
			stage.Phases[i].Members[j].Status = ""
			stage.Phases[i].Members[j].SessionId = ""
		}
	}
}

// restoreDownstreamBaselinesForRetreat：下游已触达且 live≠冻结基线时，先按基线还原再改单据。
// 还原失败则整次回退失败，避免「单据已退、线上仍挂本单」。
func (i *ApplicationReleaseServiceImpl) restoreDownstreamBaselinesForRetreat(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	target *apprelease.ReleaseStage,
	operator string,
) error {
	if rel == nil || target == nil {
		return nil
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	for j := range rel.Stages {
		st := &rel.Stages[j]
		if st.Order <= target.Order {
			continue
		}
		if st.Status == apprelease.STAGE_STATUS_PENDING || st.Status == apprelease.STAGE_STATUS_SKIPPED {
			continue
		}
		if !stageLiveDiffersFromBaseline(ctx, duSvc, sdSvc, rel.Namespace, st) {
			continue
		}
		if err := i.restoreStageBaselineInline(ctx, rel, j, st, operator); err != nil {
			return err
		}
	}
	return nil
}

func stageLiveDiffersFromBaseline(
	ctx context.Context,
	duSvc deployunit.Service,
	sdSvc servicedeploy.Service,
	namespace string,
	stage *apprelease.ReleaseStage,
) bool {
	if stage == nil || stage.Baseline == nil {
		return false
	}
	for _, m := range stage.Baseline.Members {
		baseArt := strings.TrimSpace(m.ArtifactId)
		sid := strings.TrimSpace(m.ServiceId)
		if sid == "" || baseArt == "" {
			continue
		}
		live := liveArtifactID(ctx, duSvc, sdSvc, namespace, sid, stage.EnvironmentId)
		if live != "" && live != baseArt {
			return true
		}
	}
	return false
}

func (i *ApplicationReleaseServiceImpl) restoreStageBaselineInline(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stageIdx int,
	stage *apprelease.ReleaseStage,
	operator string,
) error {
	if rel == nil || stage == nil || stage.Baseline == nil || len(stage.Baseline.Members) == 0 {
		return nil
	}
	if existing := i.activeRemediationForStage(ctx, rel.Id, rel.Namespace, stage.StageKey); existing != nil {
		return exception.NewBadRequest(
			"本阶段已有进行中的补救单 %s，请先完成补救再阶段回退",
			existing.Id,
		)
	}
	members := make([]apprelease.RemediationMember, 0, len(stage.Baseline.Members))
	for _, m := range stage.Baseline.Members {
		members = append(members, apprelease.RemediationMember{
			ServiceId:               m.ServiceId,
			BaselineServiceDeployId: m.BaselineServiceDeployId,
			ArtifactId:              m.ArtifactId,
			Status:                  apprelease.MEMBER_REMEDIATION_PENDING,
		})
	}
	now := time.Now()
	rem := &apprelease.ReleaseRemediation{
		Id:                   uuid.NewString(),
		CreateAt:             now,
		Namespace:            rel.Namespace,
		CreateBy:             strings.TrimSpace(operator),
		ApplicationReleaseId: rel.Id,
		StageKey:             stage.StageKey,
		EnvironmentId:        stage.EnvironmentId,
		Mode:                 apprelease.REMEDIATION_MODE_AUTO_BATCH,
		Status:               apprelease.REMEDIATION_STATUS_IN_PROGRESS,
		Members:              members,
	}
	prevStatus := stage.Status
	stage.Status = apprelease.STAGE_STATUS_ROLLING_BACK
	if stage.ExecutionRef == nil {
		stage.ExecutionRef = &apprelease.ExecutionRef{}
	}
	stage.ExecutionRef.RemediationId = rem.Id
	rel.Stages[stageIdx] = *stage
	touch(rel)

	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rem).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", rel.Id).Save(rel).Error
	})
	if err != nil {
		return err
	}

	if err := i.runAutoBatchRemediation(ctx, rem, strings.TrimSpace(operator)); err != nil {
		return exception.NewBadRequest(
			"阶段回退时还原下游 %s 到冻结基线失败：%s",
			stage.StageKey, err.Error(),
		)
	}
	if rem.Status != apprelease.REMEDIATION_STATUS_COMPLETED {
		return exception.NewBadRequest(
			"阶段回退时还原下游 %s 到冻结基线未完成（补救单 %s），请到该环境「回上一版」办结后再回退",
			stage.StageKey, rem.Id,
		)
	}
	// 回退后马上会 resetStageForRetreat 清执行面；此处只恢复阶段状态，避免残留 rolling_back。
	stage.Status = prevStatus
	rel.Stages[stageIdx] = *stage
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStageRetreated,
		fmt.Sprintf("retreat restore baseline on %s", stage.StageKey),
		operator,
		map[string]string{
			"stage_key":      stage.StageKey,
			"remediation_id": rem.Id,
			"reason":         "retreat_downstream_restore",
		},
	)
	return nil
}

func (i *ApplicationReleaseServiceImpl) SetStageTracks(ctx context.Context, in *apprelease.SetStageTracksRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_DRAFT && rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("tracks can only be set on draft or in_progress releases")
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Status == apprelease.STAGE_STATUS_PASSED {
		return nil, exception.NewBadRequest("cannot change tracks on a passed stage")
	}
	tracks, err := apprelease.NormalizeStageTracks(in.Tracks)
	if err != nil {
		return nil, err
	}
	phase, prevTracks, err := tracksForRun(stage, in.Phase)
	if err != nil {
		return nil, err
	}
	// 保留已决裁状态（同 key）；新轨默认 pending
	prevByKey := map[string]apprelease.ReleaseStageTrack{}
	for _, t := range prevTracks {
		prevByKey[apprelease.TrackIdentity(t.Step, t.TrackKey)] = t
	}
	for i := range tracks {
		if old, ok := prevByKey[apprelease.TrackIdentity(tracks[i].Step, tracks[i].TrackKey)]; ok {
			tracks[i].Status = old.Status
			tracks[i].DecidedBy = old.DecidedBy
			tracks[i].DecidedAt = old.DecidedAt
			tracks[i].Runs = old.Runs
			if tracks[i].Note == "" {
				tracks[i].Note = old.Note
			}
			if tracks[i].Label == "" {
				tracks[i].Label = old.Label
			}
		} else {
			tracks[i].Status = apprelease.TRACK_STATUS_PENDING
			tracks[i].DecidedBy = ""
			tracks[i].DecidedAt = nil
		}
	}
	if phase != nil {
		phase.Tracks = tracks
	} else {
		stage.Tracks = tracks
	}
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

// ReadStageTracks 读某阶段的验证轨（只读 ✓）。
//
// 为什么单独一个入口（一职责一入口 ✓）：详情首屏只下发**焦点阶段**的验证轨，
// 且每条轨只留「每个主体最新一条未作废运行」（= 办结判据同源 ✓，见 `apprelease.ProjectTrackReads`）。
// 其余阶段与旧运行都要等用户点开才取，所以必须有这个按需读入口：
//   - 切焦点 ⇒ 默认折叠（与详情同一套规则 ✓，不把 174.8KB 的运行历史白传 ✗）；
//   - 「历次运行」⇒ `include_history=true`（§570 旧运行只供回看 ✓）。
func (i *ApplicationReleaseServiceImpl) ReadStageTracks(ctx context.Context, in *apprelease.StageTracksRequest) (*apprelease.StageTracksView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	stageKey := strings.TrimSpace(in.StageKey)
	for si := range rel.Stages {
		if rel.Stages[si].StageKey != stageKey {
			continue
		}
		// 直接读库里的追加记录；不改写、不落库 ✓（只读接口 ✗ 无副作用）。
		view := &apprelease.StageTracksView{
			StageKey: stageKey,
			Tracks:   append([]apprelease.ReleaseStageTrack(nil), rel.Stages[si].Tracks...),
			Phases:   append([]apprelease.ReleasePhase(nil), rel.Stages[si].Phases...),
		}
		if !in.IncludeHistory {
			view.Tracks, view.Folded = apprelease.FoldTrackRunHistory(view.Tracks)
			for pi := range view.Phases {
				view.Phases[pi].Tracks, _ = apprelease.FoldTrackRunHistory(view.Phases[pi].Tracks)
			}
		}
		return view, nil
	}
	return nil, exception.NewBadRequest("阶段 %s 不在发版单 %s 上", stageKey, rel.Id)
}

func (i *ApplicationReleaseServiceImpl) DecideStageTrack(ctx context.Context, in *apprelease.DecideStageTrackRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("tracks can only be decided while release is in_progress")
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Status == apprelease.STAGE_STATUS_PASSED {
		return nil, exception.NewBadRequest("cannot decide tracks on a passed stage")
	}
	phase, prevTracks, err := tracksForRun(stage, in.Phase)
	if err != nil {
		return nil, err
	}
	purpose := ""
	if phase == nil {
		purpose = in.Phase
	}
	tracks, err := apprelease.ApplyTrackDecision(prevTracks, in.TrackKey, purpose, phase != nil, in.Status, in.Operator, in.Remark)
	if err != nil {
		return nil, err
	}
	if phase != nil {
		phase.Tracks = tracks
	} else {
		stage.Tracks = tracks
	}
	rel.Stages[idx] = *stage
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

func assertSoakElapsed(stage *apprelease.ReleaseStage) error {
	if stage == nil || stage.MinSoakMinutes <= 0 {
		return nil
	}
	if stage.Status != apprelease.STAGE_STATUS_VERIFIED {
		return exception.NewBadRequest(
			"stage %s must be verified before pass when min_soak_minutes=%d",
			stage.StageKey, stage.MinSoakMinutes,
		)
	}
	if stage.VerifiedAt == nil {
		return exception.NewBadRequest("stage %s missing verified_at for soak check", stage.StageKey)
	}
	need := time.Duration(stage.MinSoakMinutes) * time.Minute
	elapsed := time.Since(*stage.VerifiedAt)
	if elapsed < need {
		remain := need - elapsed
		return exception.NewBadRequest(
			"stage %s soak window not elapsed: need %d minutes, remain ~%d seconds",
			stage.StageKey, stage.MinSoakMinutes, int(remain.Seconds())+1,
		)
	}
	return nil
}

func (i *ApplicationReleaseServiceImpl) envRequiresApproval(ctx context.Context, namespace, environmentID string) (bool, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return false, nil
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
	if err != nil {
		return false, err
	}
	_ = namespace
	return env.RequireApproval, nil
}

func (i *ApplicationReleaseServiceImpl) applyStageAdmissionPolicy(ctx context.Context, namespace string, stage *apprelease.ReleaseStage) error {
	if stage == nil {
		return nil
	}
	need, err := i.envRequiresApproval(ctx, namespace, stage.EnvironmentId)
	if err != nil {
		return err
	}
	if need {
		if stage.Admission != apprelease.ADMISSION_PASSED {
			stage.Admission = apprelease.ADMISSION_PENDING
		}
	} else {
		stage.Admission = apprelease.ADMISSION_NONE
	}
	return nil
}

func (i *ApplicationReleaseServiceImpl) assertStageAdmissionForOpen(ctx context.Context, namespace string, stage *apprelease.ReleaseStage) error {
	if stage == nil {
		return nil
	}
	need, err := i.envRequiresApproval(ctx, namespace, stage.EnvironmentId)
	if err != nil {
		return err
	}
	if !need {
		return nil
	}
	if stage.Admission != apprelease.ADMISSION_PASSED {
		return exception.NewBadRequest(
			"environment requires approval: stage %s admission is %s (admit before open-execution)",
			stage.StageKey, stage.Admission,
		)
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func (i *ApplicationReleaseServiceImpl) assertNoConcurrentStageLock(ctx context.Context, self *apprelease.ApplicationRelease, environmentID string) error {
	environmentID = strings.TrimSpace(environmentID)
	if self == nil || environmentID == "" {
		return nil
	}
	myApps := self.InvolvedApplicationIDs()
	if len(myApps) == 0 {
		return nil
	}
	mySet := make(map[string]struct{}, len(myApps))
	for _, id := range myApps {
		mySet[id] = struct{}{}
	}

	var rows []*apprelease.ApplicationRelease
	q := datasource.DBFromCtx(ctx).
		Where("namespace = ?", self.Namespace).
		Where("status = ?", apprelease.RELEASE_STATUS_IN_PROGRESS)
	if err := q.Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		if row.Id == self.Id {
			continue
		}
		if !releaseTouchesApps(row, mySet) {
			continue
		}
		for _, st := range row.Stages {
			if strings.TrimSpace(st.EnvironmentId) != environmentID {
				continue
			}
			if st.Status == apprelease.STAGE_STATUS_RELEASING || st.Status == apprelease.STAGE_STATUS_ROLLING_BACK {
				overlap := firstOverlapApp(row, mySet)
				return exception.NewConflict(
					"application %s already has release %s stage %s in status %s for environment %s",
					overlap, row.Id, st.StageKey, st.Status, environmentID,
				)
			}
		}
	}
	return nil
}

func (i *ApplicationReleaseServiceImpl) buildStageBaseline(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, reason string) (*apprelease.StageBaseline, error) {
	members := make([]apprelease.BaselineMemberSnap, 0, len(rel.Members))
	for _, m := range rel.Members {
		snap, err := i.buildMemberBaselineSnap(ctx, rel, stage, m.ServiceId)
		if err != nil {
			return nil, err
		}
		members = append(members, *snap)
	}
	return &apprelease.StageBaseline{
		CapturedAt:    time.Now(),
		CaptureReason: reason,
		Members:       members,
	}, nil
}

func (i *ApplicationReleaseServiceImpl) buildMemberBaselineSnap(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
	serviceID string,
) (*apprelease.BaselineMemberSnap, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return nil, exception.NewBadRequest("service_id is required")
	}
	var cfgNo *uint64
	for _, m := range rel.Members {
		if strings.TrimSpace(m.ServiceId) == serviceID {
			cfgNo = m.ConfigReleaseNo
			break
		}
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	snap := &apprelease.BaselineMemberSnap{
		ServiceId:       serviceID,
		ConfigReleaseNo: cfgNo,
		Source:          "empty",
	}
	_, units, err := findDeployUnitsForMember(ctx, duSvc, rel.Namespace, serviceID, stage.EnvironmentId)
	if err != nil {
		return nil, err
	}
	units = formalMainUnits(units)
	unit := pickPreferredDeployUnit(units)
	if unit == nil && len(units) == 0 {
		snap.Note = "没有正式主流量槽，回上一版不会打预发或灰度白名单验证槽"
	}
	if unit != nil {
		snap.DeployUnitId = unit.Id
		snap.LaneId = strings.TrimSpace(unit.LaneId)
		snap.SlotRole = string(unit.SlotRole)
		applyServingSlot(snap, units)
		snap.WorkloadArtifactTag = unit.WorkloadSpec.ArtifactTag
		if strings.TrimSpace(unit.WorkloadSpec.ArtifactId) != "" ||
			strings.TrimSpace(unit.WorkloadSpec.ArtifactTag) != "" ||
			strings.TrimSpace(unit.WorkloadSpec.ArtifactRef) != "" {
			snap.ArtifactId = unit.WorkloadSpec.ArtifactId
			snap.ArtifactRef = unit.WorkloadSpec.ArtifactRef
			snap.ArtifactTag = unit.WorkloadSpec.ArtifactTag
			snap.Source = "workload_spec"
		}

		q := servicedeploy.NewQueryServiceDeployRequest()
		q.Namespace = rel.Namespace
		q.DeployUnitId = unit.Id
		q.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
		q.PageSize = 1
		set, err := sdSvc.QueryServiceDeploy(ctx, q)
		if err != nil {
			return nil, err
		}
		if set != nil && len(set.Items) > 0 {
			sd := set.Items[0]
			snap.BaselineServiceDeployId = sd.Id
			snap.ArtifactId = sd.ArtifactId
			snap.ArtifactRef = sd.ArtifactRef
			snap.ArtifactTag = sd.ArtifactTag
			if sd.ConfigReleaseNo != nil {
				snap.ConfigReleaseNo = sd.ConfigReleaseNo
			}
			if digest, ok := snapshotString(sd.SpecSnapshot, "artifact_digest"); ok {
				snap.ArtifactDigest = digest
			}
			snap.Source = "service_deploy"
			if wlTag := strings.TrimSpace(unit.WorkloadSpec.ArtifactTag); wlTag != "" &&
				wlTag != strings.TrimSpace(sd.ArtifactTag) {
				snap.Note = "drift_warning: workload_spec.artifact_tag != latest success deploy"
				snap.Source = "mixed"
			}
		} else if snap.Source == "workload_spec" {
			snap.Note = "no success service_deploy; weak baseline from workload_spec"
		} else {
			snap.Note = "no success deploy and empty workload artifact"
		}
	} else if snap.Note == "" {
		snap.Note = "deploy unit not found for service×environment"
	}
	return snap, nil
}

func formalMainUnits(units []*deployunit.DeployUnit) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0, len(units))
	for _, unit := range units {
		if unit == nil || deployunit.IsRollbackSideUnit(unit) {
			continue
		}
		out = append(out, unit)
	}
	return out
}

// formalRollbackDeploy 基线若落在预发或灰度槽，改打正式主流量上同一制品的成功部署。
func (i *ApplicationReleaseServiceImpl) formalRollbackDeploy(
	ctx context.Context,
	namespace, serviceID, environmentID string,
	baseline *servicedeploy.ServiceDeploy,
) (*servicedeploy.ServiceDeploy, error) {
	if baseline == nil {
		return nil, exception.NewBadRequest("回上一版缺少基线部署")
	}
	_, units, err := findDeployUnitsForMember(ctx, deployunit.GetService(), namespace, serviceID, environmentID)
	if err != nil {
		return nil, err
	}
	traffic := deployunit.PickTrafficUnit(units)
	// 基线落在旁路槽 / 回滚侧槽时，回滚目标改到当前接流槽上同制品的可回退部署。
	needRemap := false
	if traffic != nil && strings.TrimSpace(traffic.Id) != "" && traffic.Id != baseline.DeployUnitId {
		needRemap = true
	} else {
		unit, uerr := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
			DeployUnitId: baseline.DeployUnitId,
			Namespace:    namespace,
		})
		if uerr != nil {
			return nil, uerr
		}
		if unit != nil && deployunit.IsRollbackSideUnit(unit) {
			needRemap = true
		}
	}
	if !needRemap {
		return baseline, nil
	}
	main := traffic
	if main == nil || deployunit.IsRollbackSideUnit(main) {
		main = pickPreferredDeployUnit(formalMainUnits(units))
	}
	if main == nil {
		return nil, exception.NewBadRequest("回上一版只打正式主流量。当前没有可回退的主流量槽")
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = main.Id
	q.PageSize = 30
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil {
		return nil, err
	}
	want := strings.TrimSpace(baseline.ArtifactId)
	if set != nil {
		for _, item := range set.Items {
			if item == nil || want == "" || !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
				continue
			}
			if strings.TrimSpace(item.ArtifactId) == want {
				return item, nil
			}
		}
		// 接流槽上没有同制品成功部署时：保留基线记录，由后续 Rollback/RestoreServing
		// 切回基线槽（蓝绿对侧 / 灰度旁路槽）完成收口，而不是直接 400。
		return baseline, nil
	}
	return baseline, nil
}

func findDeployUnitsForMember(ctx context.Context, duSvc deployunit.Service, namespace, serviceID, environmentID string) (*deployunit.DeployUnit, []*deployunit.DeployUnit, error) {
	units, err := listUnitsForMemberCached(ctx, duSvc, namespace, serviceID, environmentID)
	if err != nil {
		return nil, nil, err
	}
	if len(units) == 0 {
		return nil, nil, nil
	}
	return pickPreferredDeployUnit(units), units, nil
}

func findDeployUnitForMember(ctx context.Context, duSvc deployunit.Service, namespace, serviceID, environmentID string) (*deployunit.DeployUnit, error) {
	u, _, err := findDeployUnitsForMember(ctx, duSvc, namespace, serviceID, environmentID)
	return u, err
}

func applyServingSlot(snap *apprelease.BaselineMemberSnap, units []*deployunit.DeployUnit) {
	if snap == nil {
		return
	}
	for _, u := range units {
		if u == nil || u.TrafficBinding == nil || !u.TrafficBinding.IsActive {
			continue
		}
		if deployunit.IsPreReleaseUnit(u) || deployunit.IsGrayUnit(u) {
			continue
		}
		if id := strings.TrimSpace(u.LaneId); id != "" {
			snap.LaneId = id
		}
		if role := strings.TrimSpace(string(u.SlotRole)); role != "" {
			snap.SlotRole = role
		}
		return
	}
}

func (i *ApplicationReleaseServiceImpl) baselineTrafficHint(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	serviceID string,
) (string, deployunit.SLOT_ROLE) {
	if rem == nil {
		return "", ""
	}
	rel, err := i.getById(ctx, rem.ApplicationReleaseId, rem.Namespace)
	if err != nil || rel == nil {
		return "", ""
	}
	_, stage, err := findStage(rel, rem.StageKey)
	if err != nil || stage == nil || stage.Baseline == nil {
		return "", ""
	}
	for _, snap := range stage.Baseline.Members {
		if strings.TrimSpace(snap.ServiceId) != strings.TrimSpace(serviceID) {
			continue
		}
		return strings.TrimSpace(snap.LaneId), deployunit.SLOT_ROLE(strings.TrimSpace(snap.SlotRole))
	}
	return "", ""
}

func pickPreferredDeployUnit(units []*deployunit.DeployUnit) *deployunit.DeployUnit {
	if len(units) == 0 {
		return nil
	}
	score := func(u *deployunit.DeployUnit) int {
		s := 0
		if u.CapacityClass == deployunit.CAPACITY_STANDARD {
			s += 10
		}
		if u.SlotRole == deployunit.SLOT_STABLE || u.SlotRole == "" {
			s += 5
		}
		if strings.TrimSpace(u.LaneId) == "" {
			s += 3
		}
		if u.Status == deployunit.UNIT_STATUS_ACTIVE {
			s += 2
		}
		return s
	}
	best := units[0]
	bestScore := score(best)
	for _, u := range units[1:] {
		if sc := score(u); sc > bestScore {
			best = u
			bestScore = sc
		}
	}
	return best
}

func snapshotString(m map[string]any, key string) (string, bool) {
	if m == nil {
		return "", false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	s = strings.TrimSpace(s)
	return s, s != ""
}

// enrichReleaseMembers 按 service_id 解析所属应用，回填 application_id；允许跨应用。
func enrichReleaseMembers(ctx context.Context, namespace string, members []apprelease.ReleaseMember) ([]apprelease.ReleaseMember, string, error) {
	out := make([]apprelease.ReleaseMember, 0, len(members))
	seenSvc := map[string]struct{}{}
	var primary string
	ns := strings.TrimSpace(namespace)

	for idx, m := range members {
		sid := strings.TrimSpace(m.ServiceId)
		if sid == "" {
			return nil, "", exception.NewBadRequest("member.service_id is required")
		}
		if _, dup := seenSvc[sid]; dup {
			return nil, "", exception.NewBadRequest("duplicate member.service_id %s", sid)
		}
		seenSvc[sid] = struct{}{}

		svc := &application.AppService{}
		q := datasource.DBFromCtx(ctx).Where("id = ?", sid)
		if ns != "" {
			q = q.Where("namespace = ?", ns)
		}
		if err := q.First(svc).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, "", exception.NewBadRequest("service %s not found", sid)
			}
			return nil, "", err
		}
		appID := strings.TrimSpace(m.ApplicationId)
		svcApp := strings.TrimSpace(svc.ApplicationId)
		if appID == "" {
			appID = svcApp
		} else if appID != svcApp {
			return nil, "", exception.NewBadRequest(
				"members[%d].application_id=%s does not match service %s (application %s)",
				idx, appID, sid, svcApp,
			)
		}
		if appID == "" {
			return nil, "", exception.NewBadRequest("service %s has empty application_id", sid)
		}
		m.ServiceId = sid
		m.ApplicationId = appID
		if primary == "" {
			primary = appID
		}
		out = append(out, m)
	}
	return out, primary, nil
}

func memberAppsContain(members []apprelease.ReleaseMember, applicationID string) bool {
	applicationID = strings.TrimSpace(applicationID)
	if applicationID == "" {
		return false
	}
	for _, m := range members {
		if strings.TrimSpace(m.ApplicationId) == applicationID {
			return true
		}
	}
	return false
}

func releaseTouchesApps(rel *apprelease.ApplicationRelease, apps map[string]struct{}) bool {
	if rel == nil || len(apps) == 0 {
		return false
	}
	for _, id := range rel.InvolvedApplicationIDs() {
		if _, ok := apps[id]; ok {
			return true
		}
	}
	return false
}

func firstOverlapApp(rel *apprelease.ApplicationRelease, apps map[string]struct{}) string {
	for _, id := range rel.InvolvedApplicationIDs() {
		if _, ok := apps[id]; ok {
			return id
		}
	}
	return ""
}
