package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ApplicationReleaseServiceImpl) AttachTrackReport(ctx context.Context, in *apprelease.AttachTrackReportRequest) (*apprelease.ApplicationRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	report := apprelease.NormalizeTrackReport(&apprelease.TrackReport{
		Summary:   in.Summary,
		RawRef:    in.RawRef,
		TargetURL: in.TargetURL,
		Cases:     in.Cases,
	})
	if report == nil {
		return nil, exception.NewBadRequest("报告是空的")
	}
	taskID := strings.TrimSpace(in.PipelineTaskId)
	var rels []*apprelease.ApplicationRelease
	q := datasource.DBFromCtx(ctx).Where("status = ?", apprelease.RELEASE_STATUS_IN_PROGRESS)
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Find(&rels).Error; err != nil {
		return nil, err
	}
	for _, rel := range rels {
		if !putTrackReport(rel, taskID, report) {
			continue
		}
		return saveRelease(ctx, rel)
	}
	return nil, exception.NewNotFound("没有进行中的验证运行 %s", taskID)
}

func (i *ApplicationReleaseServiceImpl) TrackReportFileURL(ctx context.Context, in *apprelease.TrackReportFileURLRequest) (*apprelease.TrackReportFileURLResponse, error) {
	if in == nil || strings.TrimSpace(in.ApplicationReleaseId) == "" || strings.TrimSpace(in.PipelineTaskId) == "" {
		return nil, exception.NewBadRequest("application_release_id and pipeline_task_id are required")
	}
	rel, err := i.getById(ctx, strings.TrimSpace(in.ApplicationReleaseId), strings.TrimSpace(in.Namespace))
	if err != nil {
		return nil, err
	}
	run := findTrackRun(rel, strings.TrimSpace(in.PipelineTaskId))
	if run == nil || run.Report == nil || strings.TrimSpace(run.Report.RawRef) == "" {
		return nil, exception.NewNotFound("这次运行没有报告文件")
	}
	ref := strings.TrimSpace(run.Report.RawRef)
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return &apprelease.TrackReportFileURLResponse{URL: ref, RawRef: ref}, nil
	}
	url, err := presignTrackReport(ctx, ref)
	if err != nil {
		return nil, err
	}
	return &apprelease.TrackReportFileURLResponse{URL: url, RawRef: ref}, nil
}

// absorbTrackReports 把库里已经写上的报告合并进这次内存里的发版单。
// 办结和插件写回会各自保存整张单，后保存的那次不能把刚写上的报告盖掉。
func absorbTrackReports(ctx context.Context, rel *apprelease.ApplicationRelease) bool {
	if rel == nil || strings.TrimSpace(rel.Id) == "" {
		return false
	}
	var fresh apprelease.ApplicationRelease
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).First(&fresh).Error; err != nil {
		return false
	}
	ready := map[string]*apprelease.TrackReport{}
	collect := func(tracks []apprelease.ReleaseStageTrack) {
		for _, track := range tracks {
			for _, run := range track.Runs {
				id := strings.TrimSpace(run.PipelineTaskId)
				if id == "" || !apprelease.ReportReady(run.Report) {
					continue
				}
				ready[id] = run.Report
			}
		}
	}
	for _, stage := range fresh.Stages {
		collect(stage.Tracks)
		for _, phase := range stage.Phases {
			collect(phase.Tracks)
		}
	}
	if len(ready) == 0 {
		return false
	}
	changed := false
	apply := func(tracks []apprelease.ReleaseStageTrack) {
		for ti := range tracks {
			for ri := range tracks[ti].Runs {
				run := &tracks[ti].Runs[ri]
				report := ready[strings.TrimSpace(run.PipelineTaskId)]
				if report == nil || apprelease.ReportReady(run.Report) {
					continue
				}
				run.Report = report
				changed = true
			}
		}
	}
	for si := range rel.Stages {
		apply(rel.Stages[si].Tracks)
		for pi := range rel.Stages[si].Phases {
			apply(rel.Stages[si].Phases[pi].Tracks)
		}
	}
	return changed
}

// repairReportedRuns 任务已经成功、报告是后写上的，把「没有报告」的失败收回来。
func repairReportedRuns(rel *apprelease.ApplicationRelease) bool {
	if rel == nil {
		return false
	}
	changed := false
	apply := func(tracks []apprelease.ReleaseStageTrack) {
		for ti := range tracks {
			for ri := range tracks[ti].Runs {
				run := &tracks[ti].Runs[ri]
				if run.Status != "failed" || strings.TrimSpace(run.Note) != "跑完了，但没有本阶段的成功证据" {
					continue
				}
				if !apprelease.ReportReady(run.Report) {
					continue
				}
				note := "已有报告"
				if run.Report != nil && strings.TrimSpace(run.Report.Summary) != "" {
					note = strings.TrimSpace(run.Report.Summary)
				}
				run.Status = "passed"
				run.Note = note
				changed = true
			}
		}
	}
	for si := range rel.Stages {
		apply(rel.Stages[si].Tracks)
		for pi := range rel.Stages[si].Phases {
			apply(rel.Stages[si].Phases[pi].Tracks)
		}
	}
	return changed
}

func findTrackRun(rel *apprelease.ApplicationRelease, taskID string) *apprelease.TrackRun {
	if rel == nil || taskID == "" {
		return nil
	}
	var found *apprelease.TrackRun
	walk := func(tracks []apprelease.ReleaseStageTrack) {
		for ti := range tracks {
			for ri := range tracks[ti].Runs {
				run := &tracks[ti].Runs[ri]
				if strings.TrimSpace(run.PipelineTaskId) != taskID {
					continue
				}
				if found == nil || (found.Superseded && !run.Superseded) {
					found = run
				}
			}
		}
	}
	for si := range rel.Stages {
		walk(rel.Stages[si].Tracks)
		for pi := range rel.Stages[si].Phases {
			walk(rel.Stages[si].Phases[pi].Tracks)
		}
	}
	return found
}

func presignTrackReport(ctx context.Context, rawRef string) (string, error) {
	scheme, osf, bucket, key, err := facility.ParseObjectRef(rawRef)
	if err != nil || scheme != "osf" || osf == nil {
		return "", exception.NewBadRequest("打不开这份报告文件")
	}
	access, err := facility.ResolveObjectStorageAccess(ctx, osf.EnvironmentID, osf.FacilityID)
	if err != nil {
		return "", err
	}
	ttl := time.Duration(access.PresignGetTTL) * time.Second
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return access.PresignGet(ctx, bucket, key, ttl)
}

func putTrackReport(rel *apprelease.ApplicationRelease, taskID string, report *apprelease.TrackReport) bool {
	if rel == nil || taskID == "" || report == nil {
		return false
	}
	for si := range rel.Stages {
		stage := &rel.Stages[si]
		if putTrackReportOn(stage.Tracks, taskID, report) {
			return true
		}
		for pi := range stage.Phases {
			if putTrackReportOn(stage.Phases[pi].Tracks, taskID, report) {
				return true
			}
		}
	}
	return false
}

func putTrackReportOn(tracks []apprelease.ReleaseStageTrack, taskID string, report *apprelease.TrackReport) bool {
	for ti := range tracks {
		for ri := range tracks[ti].Runs {
			run := &tracks[ti].Runs[ri]
			if run.Superseded || strings.TrimSpace(run.PipelineTaskId) != taskID {
				continue
			}
			run.Report = report
			summary := ""
			if report != nil {
				summary = strings.TrimSpace(report.Summary)
			}
			note := strings.TrimSpace(run.Note)
			if summary != "" && (note == "" || note == "跑完了，但没有本阶段的成功证据" || note == "已有报告") {
				run.Note = summary
			}
			// 任务成功后报告晚到时，把「没有成功证据」收回为通过。
			if run.Status == "failed" && note == "跑完了，但没有本阶段的成功证据" && apprelease.ReportReady(report) {
				run.Status = "passed"
				if summary != "" {
					run.Note = summary
				} else {
					run.Note = "已有报告"
				}
			}
			return true
		}
	}
	return false
}

// fillTrackReports 把旧的证据编号收成这一阶段运行上的报告。新跑的结果直接写在运行上，不再写制品。
func fillTrackReports(ctx context.Context, rel *apprelease.ApplicationRelease) bool {
	if rel == nil {
		return false
	}
	ids := map[string]struct{}{}
	collect := func(tracks []apprelease.ReleaseStageTrack) {
		for _, track := range tracks {
			for _, run := range track.Runs {
				if apprelease.ReportReady(run.Report) {
					continue
				}
				for _, id := range run.EvidenceIds {
					if id = strings.TrimSpace(id); id != "" {
						ids[id] = struct{}{}
					}
				}
			}
		}
	}
	for _, stage := range rel.Stages {
		collect(stage.Tracks)
		for _, phase := range stage.Phases {
			collect(phase.Tracks)
		}
	}
	if len(ids) == 0 {
		return false
	}
	list := make([]string, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	var rows []artifact.MiscEvidence
	if err := datasource.DBFromCtx(ctx).Where("id IN ?", list).Find(&rows).Error; err != nil {
		return false
	}
	byID := map[string]artifact.MiscEvidence{}
	for _, row := range rows {
		byID[row.Id] = row
	}
	changed := false
	apply := func(tracks []apprelease.ReleaseStageTrack) {
		for ti := range tracks {
			for ri := range tracks[ti].Runs {
				run := &tracks[ti].Runs[ri]
				if apprelease.ReportReady(run.Report) || len(run.EvidenceIds) == 0 {
					continue
				}
				report := reportFromEvidence(run.EvidenceIds, byID)
				if report == nil {
					continue
				}
				run.Report = report
				changed = true
			}
		}
	}
	for si := range rel.Stages {
		apply(rel.Stages[si].Tracks)
		for pi := range rel.Stages[si].Phases {
			apply(rel.Stages[si].Phases[pi].Tracks)
		}
	}
	return changed
}

func reportFromEvidence(ids []string, byID map[string]artifact.MiscEvidence) *apprelease.TrackReport {
	report := &apprelease.TrackReport{}
	for _, id := range ids {
		row, ok := byID[strings.TrimSpace(id)]
		if !ok {
			continue
		}
		if report.Summary == "" {
			report.Summary = row.Summary
		}
		if report.RawRef == "" {
			report.RawRef = row.RawRef
		}
		if report.TargetURL == "" {
			report.TargetURL, _ = row.Payload["target_url"].(string)
		}
		report.Cases = append(report.Cases, casesFromPayload(row.Payload, row.Status == artifact.EVIDENCE_STATUS_SUCCEEDED)...)
	}
	return apprelease.NormalizeTrackReport(report)
}

func casesFromPayload(payload map[string]any, defaultPassed bool) []apprelease.TrackReportCase {
	if payload == nil {
		return nil
	}
	raw, ok := payload["cases"].([]any)
	if !ok {
		return nil
	}
	out := make([]apprelease.TrackReportCase, 0, len(raw))
	for _, item := range raw {
		fields, ok := item.(map[string]any)
		if !ok {
			continue
		}
		passed := defaultPassed
		if value, present := payloadBool(fields, "passed"); present {
			passed = value
		}
		out = append(out, apprelease.TrackReportCase{
			Name:   payloadString(fields, "name"),
			Method: payloadString(fields, "method"),
			URL:    payloadString(fields, "url"),
			Expect: payloadString(fields, "expect"),
			Actual: payloadString(fields, "actual"),
			Passed: passed,
			Detail: payloadString(fields, "detail"),
		})
	}
	return out
}

func payloadString(fields map[string]any, key string) string {
	v, _ := fields[key].(string)
	return v
}

func payloadBool(fields map[string]any, key string) (bool, bool) {
	switch v := fields[key].(type) {
	case bool:
		return v, true
	case float64:
		return v != 0, true
	default:
		return false, false
	}
}
