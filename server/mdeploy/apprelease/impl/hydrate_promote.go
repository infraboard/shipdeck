package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ApplicationReleaseServiceImpl) DescribeApplicationRelease(ctx context.Context, in *apprelease.DescribeApplicationReleaseRequest) (*apprelease.ApplicationReleaseDetail, error) {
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
	if i.settleVerifyRuns(ctx, rel) {
		if saved, serr := saveRelease(ctx, rel); serr == nil && saved != nil {
			rel = saved
		}
	}
	return i.hydrateDetail(ctx, rel), nil
}

func (i *ApplicationReleaseServiceImpl) hydrateDetail(ctx context.Context, rel *apprelease.ApplicationRelease) *apprelease.ApplicationReleaseDetail {
	out := &apprelease.ApplicationReleaseDetail{ApplicationRelease: rel}
	if rel == nil {
		return out
	}
	i.annotatePhaseUnits(ctx, rel)
	rsSvc := releasesession.GetService()
	rpSvc := releaseprogram.GetService()
	plSvc := pipeline.GetService()

	sessionSnaps := map[string]apprelease.SessionExecSnap{}
	programSnaps := map[string]apprelease.ProgramExecSnap{}

	loadSession := func(id string) *releasesession.ReleaseSession {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil
		}
		if _, seen := sessionSnaps[id]; seen {
			return nil
		}
		sess, err := rsSvc.DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: id,
			Namespace:        rel.Namespace,
		})
		if err != nil || sess == nil {
			sessionSnaps[id] = apprelease.SessionExecSnap{}
			return nil
		}
		sessionSnaps[id] = apprelease.SessionExecSnap{
			Type:           string(sess.SessionType),
			Status:         string(sess.Status),
			Verified:       sess.Progress.Verified,
			PhaseHint:      sess.Progress.PhaseHint,
			CanaryWeight:   sess.Progress.CanaryWeight,
			ActiveSlotRole: sess.Progress.ActiveSlotRole,
			ProgramId:      strings.TrimSpace(sess.Progress.ReleaseProgramId),
		}
		return sess
	}
	loadProgram := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, seen := programSnaps[id]; seen {
			return
		}
		prog, err := rpSvc.DescribeReleaseProgram(ctx, &releaseprogram.DescribeReleaseProgramRequest{
			ReleaseProgramId: id,
			Namespace:        rel.Namespace,
		})
		if err != nil || prog == nil {
			programSnaps[id] = apprelease.ProgramExecSnap{}
			return
		}
		mode, rule, count := apprelease.DyeAdmitSnap(prog.DyePolicy)
		programSnaps[id] = apprelease.ProgramExecSnap{
			Status:             string(prog.Status),
			SessionType:        string(prog.SessionType),
			DyeMode:            mode,
			DyeRule:            rule,
			DyeCount:           count,
			EntryGatewaySynced: prog.Summary.EntryGatewaySynced,
		}
	}

	for _, st := range rel.Stages {
		view := apprelease.StageExecutionView{StageKey: st.StageKey}
		ref := st.ExecutionRef
		if ref != nil {
			view.ReleaseSessionId = strings.TrimSpace(ref.ReleaseSessionId)
			view.ReleaseProgramId = strings.TrimSpace(ref.ReleaseProgramId)
			view.PipelineTaskId = strings.TrimSpace(ref.PipelineTaskId)
			view.PromotePipelineTaskId = strings.TrimSpace(ref.PromotePipelineTaskId)

			if sess := loadSession(view.ReleaseSessionId); sess != nil {
				view.SessionStatus = string(sess.Status)
				view.SessionVerified = sess.Progress.Verified
			} else if snap, ok := sessionSnaps[view.ReleaseSessionId]; ok {
				view.SessionStatus = snap.Status
				view.SessionVerified = snap.Verified
			}
			if view.ReleaseProgramId != "" {
				loadProgram(view.ReleaseProgramId)
				snap := programSnaps[view.ReleaseProgramId]
				view.ProgramStatus = snap.Status
				view.ProgramSessionType = snap.SessionType
				view.DyeMode = snap.DyeMode
				view.DyeRule = snap.DyeRule
				view.DyeCount = snap.DyeCount
				view.EntryGatewaySynced = snap.EntryGatewaySynced
			}
			pipeID := view.PromotePipelineTaskId
			if pipeID == "" {
				pipeID = view.PipelineTaskId
			}
			if pipeID != "" {
				if pt, err := plSvc.DescribePipelineTask(ctx, pipeline.NewDescribePipelineTask(pipeID)); err == nil && pt != nil && pt.PipelineTaskStatus != nil {
					view.PipelineStatus = string(pt.Status)
				}
			}
		}
		for _, b := range st.Bindings {
			loadSession(b.SessionId)
		}
		for _, ph := range st.Phases {
			if ph.ExecutionRef != nil {
				loadSession(ph.ExecutionRef.ReleaseSessionId)
				loadProgram(ph.ExecutionRef.ReleaseProgramId)
			}
			for _, m := range ph.Members {
				loadSession(m.SessionId)
			}
		}
		out.Executions = append(out.Executions, view)
	}
	rems := i.listRemediationsForRelease(ctx, rel.Id, rel.Namespace)
	out.Remediations = rems
	out.MemberExecutions = apprelease.OverlayMemberRemediations(
		apprelease.BuildMemberExecutions(rel, sessionSnaps, programSnaps),
		rems,
	)
	for i := range out.Executions {
		exec := &out.Executions[i]
		if exec.ReleaseProgramId == "" {
			continue
		}
		var members []apprelease.MemberExecutionView
		for _, m := range out.MemberExecutions {
			if m.StageKey != exec.StageKey {
				continue
			}
			if m.ReleasePhase != "" && m.ProgramId != exec.ReleaseProgramId {
				continue
			}
			members = append(members, m)
		}
		exec.TrafficText = apprelease.FullLinkTrafficText(exec.ProgramStatus, exec.ProgramSessionType, members)
	}
	out.Admissions = i.hydrateAdmissions(ctx, rel)
	return out
}

func (i *ApplicationReleaseServiceImpl) RequestPromote(ctx context.Context, in *apprelease.RequestPromoteRequest) (*apprelease.ApplicationReleaseDetail, error) {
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
		return nil, exception.NewBadRequest("application release %s must be in_progress", rel.Id)
	}

	srcIdx, src, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if len(src.Bindings) == 0 {
		return nil, exception.NewBadRequest("source stage %s has no artifact bindings", src.StageKey)
	}

	targetKey := strings.TrimSpace(in.TargetStageKey)
	var tgt *apprelease.ReleaseStage
	if targetKey == "" {
		tgt = nextStage(rel, srcIdx)
		if tgt == nil {
			return nil, exception.NewBadRequest("no next stage after %s; pass target_stage_key", src.StageKey)
		}
	} else {
		_, tgt, err = findStage(rel, targetKey)
		if err != nil {
			return nil, err
		}
	}
	if tgt.EnvironmentId == src.EnvironmentId {
		return nil, exception.NewBadRequest("target stage must be a different environment")
	}

	templateID := strings.TrimSpace(in.TemplateId)
	if templateID == "" {
		def, err := apprelease.ResolveDefaultPromoteTemplateID(ctx, rel.Namespace)
		if err != nil {
			return nil, err
		}
		templateID = strings.TrimSpace(def)
	}
	if templateID == "" {
		return nil, exception.NewBadRequest(
			"template_id is required：请选择晋升模板，或在空间发版策略中配置默认制品晋升模板",
		)
	}
	in.TemplateId = templateID

	artSvc := artifact.GetService()
	imageByArtifact := map[string]string{}
	for _, b := range src.Bindings {
		aid := strings.TrimSpace(b.ArtifactId)
		if aid == "" {
			continue
		}
		art, err := artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
			ArtifactId: aid,
			Namespace:  rel.Namespace,
		})
		if err != nil {
			return nil, err
		}
		imageByArtifact[aid] = promoteImageRef(art.Repository, art.Tag, art.URI)
	}
	laneParams, err := promoteLaneParams(src.Bindings, imageByArtifact)
	if err != nil {
		return nil, err
	}
	params := pipeline.PipelineRunParams{}
	params = append(params,
		&pipeline.PipelineRunParam{Name: "application_release_id", Value: rel.Id},
		&pipeline.PipelineRunParam{Name: "application_id", Value: rel.ApplicationId},
		&pipeline.PipelineRunParam{Name: "source_stage_key", Value: src.StageKey},
		&pipeline.PipelineRunParam{Name: "source_environment_id", Value: src.EnvironmentId},
		&pipeline.PipelineRunParam{Name: "target_stage_key", Value: tgt.StageKey},
		&pipeline.PipelineRunParam{Name: "target_environment_id", Value: tgt.EnvironmentId},
	)
	params = append(params, laneParams...)
	for k, v := range in.Params {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		params = append(params, &pipeline.PipelineRunParam{Name: k, Value: v})
	}

	runReq := pipeline.NewRunPipelineRequest()
	runReq.Namespace = rel.Namespace
	runReq.TemplateId = templateID
	runReq.Description = fmt.Sprintf("promote %s → %s (release %s)", src.StageKey, tgt.StageKey, rel.Id)
	runReq.RunBy = strings.TrimSpace(in.Operator)
	runReq.TriggerSource = pipeline.TRIGGER_SOURCE_MANUAL
	runReq.TriggerRefId = rel.Id
	runReq.Params = params
	runReq.Labels = map[string]string{
		"application_release_id": rel.Id,
		"application_id":         rel.ApplicationId,
		"source_stage_key":       src.StageKey,
		"target_stage_key":       tgt.StageKey,
		"target_environment_id":  tgt.EnvironmentId,
		"purpose":                "artifact_promote",
	}

	pt, err := pipeline.GetService().RunPipeline(ctx, runReq)
	if err != nil {
		return nil, err
	}

	if src.ExecutionRef == nil {
		src.ExecutionRef = &apprelease.ExecutionRef{}
	}
	src.ExecutionRef.PromotePipelineTaskId = pt.Id
	rel.Stages[srcIdx] = *src
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}

	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypePromoteRequested,
		fmt.Sprintf("promote requested %s → %s", src.StageKey, tgt.StageKey),
		in.Operator,
		map[string]string{
			"source_stage_key":         src.StageKey,
			"target_stage_key":         tgt.StageKey,
			"template_id":              templateID,
			"promote_pipeline_task_id": pt.Id,
		},
	)
	return i.hydrateDetail(ctx, rel), nil
}

func (i *ApplicationReleaseServiceImpl) listRemediationsForRelease(
	ctx context.Context,
	releaseID, namespace string,
) []*apprelease.ReleaseRemediation {
	releaseID = strings.TrimSpace(releaseID)
	if releaseID == "" {
		return nil
	}
	var rows []*apprelease.ReleaseRemediation
	q := datasource.DBFromCtx(ctx).Where("application_release_id = ?", releaseID)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Order("create_at desc").Limit(20).Find(&rows).Error; err != nil {
		return nil
	}
	for _, rem := range rows {
		i.hydrateRemediationVersionDiff(ctx, rem)
	}
	return rows
}
