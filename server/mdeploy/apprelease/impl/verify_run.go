package impl

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"
)

type suiteArtifact struct {
	ID        string
	Digest    string
	ServiceID string
	GitSha    string
	GitRef    string
}

type suiteSubject struct {
	Key      string
	Location application.SuiteLocation
	App      *application.Application
	Arts     []suiteArtifact
}

func (i *ApplicationReleaseServiceImpl) RunStageTrack(ctx context.Context, in *apprelease.RunStageTrackRequest) (*apprelease.ApplicationRelease, error) {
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
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil, exception.NewBadRequest("只有进行中的发版单可以跑验证")
	}
	idx, stage, err := findStage(rel, in.StageKey)
	if err != nil {
		return nil, err
	}
	if stage.Status == apprelease.STAGE_STATUS_PASSED {
		return nil, exception.NewBadRequest("这个环境已经通过，不能再跑验证")
	}
	phase, tracks, err := tracksForRun(stage, in.Phase)
	if err != nil {
		return nil, err
	}
	if phase != nil && phase.Status != apprelease.STAGE_STATUS_VERIFIED {
		return nil, exception.NewBadRequest("本阶段还没发布完成")
	}
	purpose := ""
	if phase == nil {
		purpose = in.Phase
	}
	trackIdx, err := apprelease.FindStageTrack(tracks, in.TrackKey, purpose, phase != nil)
	if err != nil {
		return nil, err
	}
	track := tracks[trackIdx]
	wantSubject := strings.TrimSpace(in.Subject)
	if phase == nil {
		if err := i.assertPurposeTrackReady(ctx, rel, stage, track, wantSubject); err != nil {
			return nil, err
		}
	}
	if wantSubject == "" && track.Status == apprelease.TRACK_STATUS_PASSED && !in.Rerun {
		return rel, nil
	}
	if wantSubject == "" && in.Rerun && track.Status == apprelease.TRACK_STATUS_PASSED {
		track.Status = apprelease.TRACK_STATUS_PENDING
		track.DecidedBy = ""
		track.DecidedAt = nil
		track.Note = ""
	}
	if wantSubject != "" && subjectBusy(track.Runs, wantSubject) {
		return nil, exception.NewBadRequest("这一条还在跑，先取消再重跑")
	}
	if wantSubject == "" && track.Status != apprelease.TRACK_STATUS_PENDING && track.Status != apprelease.TRACK_STATUS_FAILED {
		return nil, exception.NewBadRequest("这条验证已经有结论")
	}

	subjects, err := planSuiteSubjects(ctx, rel.Namespace, rel.Members, stage.Bindings, track.TrackKey)
	if err != nil {
		return nil, err
	}
	if len(subjects) == 0 {
		return nil, exception.NewBadRequest("这条验证还没配套件位置")
	}

	evidencePhase := evidencePhaseOf(phase, track)
	mode := apprelease.TrackTargetModeForPhase(evidencePhase, track.Step)
	now := time.Now()
	gaps, blocks, err := serviceLocationView(ctx, rel.Namespace, rel.Members, track.TrackKey)
	if err != nil {
		return nil, err
	}
	track.Runs = appendLocationNotes(track.Runs, gaps)
	allMatched := len(subjects) > 0
	var pending []suiteSubject
	for _, subject := range subjects {
		if wantSubject != "" && subject.Key != wantSubject {
			continue
		}
		if wantSubject == "" && !in.Rerun && subjectRunPassed(track.Runs, subject.Key) {
			continue
		}
		allMatched = false
		if wantSubject == "" && subjectBusy(track.Runs, subject.Key) {
			continue
		}
		pending = append(pending, subject)
	}
	if wantSubject != "" && len(pending) == 0 {
		return nil, exception.NewBadRequest("没有这一条验证")
	}
	if wantSubject == "" && in.Rerun {
		keep := map[string]struct{}{}
		for _, subject := range subjects {
			keep[subject.Key] = struct{}{}
		}
		for i := range track.Runs {
			if track.Runs[i].Status == "noted" {
				continue
			}
			if _, ok := keep[track.Runs[i].Subject]; ok {
				continue
			}
			track.Runs[i].Superseded = true
		}
	}
	if allMatched && !blocks {
		track.Status = apprelease.TRACK_STATUS_PASSED
		track.DecidedBy = apprelease.SuiteVerifyJobName
		track.DecidedAt = &now
		track.Note = passedTrackNote(subjects, track.Runs)
		storeTrack(stage, phase, trackIdx, track)
		rel.Stages[idx] = *stage
		return saveRelease(ctx, rel)
	}
	if len(pending) == 0 {
		storeTrack(stage, phase, trackIdx, track)
		rel.Stages[idx] = *stage
		return saveRelease(ctx, rel)
	}

	endpoints := phaseServiceEndpoints(ctx, rel, stage, phase, evidencePhase)
	missing := missingEntryByService(ctx, rel, stage.EnvironmentId, endpoints)
	entryID := ""
	if evidencePhase == string(apprelease.RELEASE_PHASE_PRE) {
		hasHTTP := map[string]bool{}
		for id, url := range endpoints.ByID {
			if strings.TrimSpace(url) != "" {
				hasHTTP[id] = true
			}
		}
		entryID = apprelease.ResolvePreEntryServiceID(rel.Members, hasHTTP)
	}
	var runnable []suiteSubject
	for _, subject := range pending {
		if evidencePhase == string(apprelease.RELEASE_PHASE_PRE) && apprelease.TrackSuiteOwner(track.TrackKey) == "service" {
			sid := subjectServiceID(subject)
			if sid != "" && !preSlotOnBinding(ctx, rel.Namespace, sid, stage.EnvironmentId, bindingArtifact(stage, sid)) {
				track.Runs = append(track.Runs, apprelease.TrackRun{
					Subject:    subject.Key,
					Status:     "failed",
					Note:       "该服务预发槽还不是本场版本",
					TargetMode: mode,
				})
				continue
			}
		}
		if note := subjectEntryNote(track.TrackKey, subject, endpoints, missing); note != "" {
			track.Runs = append(track.Runs, apprelease.TrackRun{
				Subject:    subject.Key,
				Status:     "failed",
				Note:       note,
				TargetMode: mode,
			})
			continue
		}
		runnable = append(runnable, subject)
	}
	pending = runnable
	if len(pending) == 0 {
		track.Status = apprelease.TRACK_STATUS_FAILED
		track.DecidedBy = apprelease.SuiteVerifyJobName
		track.DecidedAt = &now
		track.Note = latestFailedNote(subjects, track.Runs)
		if strings.TrimSpace(track.Note) == "" {
			track.Note = "最近一次验证没有通过"
		}
		storeTrack(stage, phase, trackIdx, track)
		rel.Stages[idx] = *stage
		return saveRelease(ctx, rel)
	}
	published, err := publishedSuiteJob(ctx, rel.Namespace)
	if err != nil {
		return nil, err
	}
	envType, err := stageEnvType(ctx, stage.EnvironmentId)
	if err != nil {
		return nil, err
	}
	accountEnv := envType
	if evidencePhase == string(apprelease.RELEASE_PHASE_PRE) {
		accountEnv = "pre"
	}
	accounts, err := verifyAccountParams(ctx, rel.Namespace, accountEnv)
	if err != nil {
		return nil, err
	}
	for _, subject := range pending {
		run, err := startSuiteJob(ctx, rel.Namespace, stage.EnvironmentId, envType, evidencePhase, mode, track.TrackKey, subject, accounts, endpoints, published, entryID)
		if err != nil {
			return nil, err
		}
		track.Runs = append(track.Runs, run)
	}
	if track.Status == apprelease.TRACK_STATUS_FAILED || track.Status == apprelease.TRACK_STATUS_PASSED {
		track.Status = apprelease.TRACK_STATUS_PENDING
		track.DecidedBy = ""
		track.DecidedAt = nil
	}
	storeTrack(stage, phase, trackIdx, track)
	rel.Stages[idx] = *stage
	return saveRelease(ctx, rel)
}

func saveRelease(ctx context.Context, rel *apprelease.ApplicationRelease) (*apprelease.ApplicationRelease, error) {
	// 插件写回报告与 settle 可能并发 Save。落库前先并入库里已有 raw_ref，避免后写的整单把报告盖掉。
	_ = absorbTrackReports(ctx, rel)
	_ = repairReportedRuns(rel)
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	return rel, nil
}

func planSuiteSubjects(ctx context.Context, namespace string, members []apprelease.ReleaseMember, bindings []apprelease.ServiceBinding, trackKey string) ([]suiteSubject, error) {
	services, apps, err := loadMemberSuites(ctx, namespace, members)
	if err != nil {
		return nil, err
	}
	bound := map[string]string{}
	for _, b := range bindings {
		if id := strings.TrimSpace(b.ArtifactId); id != "" {
			bound[strings.TrimSpace(b.ServiceId)] = id
		}
	}
	arts, err := loadArtifacts(ctx, bound)
	if err != nil {
		return nil, err
	}
	owner := apprelease.TrackSuiteOwner(trackKey)
	var out []suiteSubject
	grouped := map[string]*suiteSubject{}
	var groupOrder []string
	usedKeys := map[string]string{}
	for _, member := range members {
		svc := services[strings.TrimSpace(member.ServiceId)]
		if svc == nil {
			continue
		}
		app := apps[strings.TrimSpace(svc.ApplicationId)]
		var loc application.SuiteLocation
		var ok bool
		if owner == "service" {
			loc, ok = findSuite(svc.SuiteLocations, trackKey)
		} else if app != nil {
			loc, ok = findSuite(app.SuiteLocations, trackKey)
		}
		if !ok {
			continue
		}
		art, err := requireArtifact(svc, bound, arts)
		if err != nil {
			return nil, err
		}
		ownRepo := ""
		if app != nil {
			ownRepo = app.RepoURL
		}
		if apprelease.SuiteRepoExternal(loc.RepoURL, ownRepo) {
			group := apprelease.ExternalSuiteGroupKey(loc.RepoURL, loc.Path, loc.GitRef)
			item := grouped[group]
			if item == nil {
				item = &suiteSubject{
					Key:      externalSubjectKey(group, loc, usedKeys),
					Location: loc,
					App:      app,
				}
				grouped[group] = item
				groupOrder = append(groupOrder, group)
			}
			item.Arts = append(item.Arts, art)
			continue
		}
		out = append(out, suiteSubject{Key: svc.Id, Location: loc, App: app, Arts: []suiteArtifact{art}})
	}
	for _, group := range groupOrder {
		out = append(out, *grouped[group])
	}
	return out, nil
}

func externalSubjectKey(group string, loc application.SuiteLocation, used map[string]string) string {
	key := apprelease.ExternalSuiteSubjectKey(loc.RepoURL, loc.Path, loc.GitRef)
	if prev, ok := used[key]; ok && prev != group {
		sum := group
		if len(sum) > 8 {
			sum = sum[:8]
		}
		key = key + ":" + sum
	}
	used[key] = group
	return key
}

func findSuite(locs []application.SuiteLocation, kind string) (application.SuiteLocation, bool) {
	for _, loc := range locs {
		if strings.EqualFold(loc.Kind, kind) && loc.Configured() {
			return loc, true
		}
	}
	return application.SuiteLocation{}, false
}

func requireArtifact(svc *application.AppService, bound map[string]string, arts map[string]*artifact.AppArtifact) (suiteArtifact, error) {
	name := strings.TrimSpace(svc.DisplayName)
	if name == "" {
		name = svc.Name
	}
	id := bound[svc.Id]
	if id == "" {
		return suiteArtifact{}, exception.NewBadRequest("成员 %s 还没绑定制品", name)
	}
	art := arts[id]
	if art == nil {
		return suiteArtifact{}, exception.NewBadRequest("成员 %s 的制品不存在", name)
	}
	return suiteArtifact{
		ID: art.Id, Digest: art.Digest, ServiceID: svc.Id, GitSha: art.GitSha, GitRef: art.GitRef,
	}, nil
}

func loadMemberSuites(ctx context.Context, namespace string, members []apprelease.ReleaseMember) (map[string]*application.AppService, map[string]*application.Application, error) {
	serviceIDs := make([]string, 0, len(members))
	seen := map[string]struct{}{}
	for _, m := range members {
		id := strings.TrimSpace(m.ServiceId)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		serviceIDs = append(serviceIDs, id)
	}
	db := datasource.DBFromCtx(ctx)
	var services []*application.AppService
	if len(serviceIDs) > 0 {
		q := db.Where("id IN ?", serviceIDs)
		if ns := strings.TrimSpace(namespace); ns != "" {
			q = q.Where("namespace = ?", ns)
		}
		if err := q.Find(&services).Error; err != nil {
			return nil, nil, err
		}
	}
	svcByID := map[string]*application.AppService{}
	appIDs := make([]string, 0)
	seenApp := map[string]struct{}{}
	for _, svc := range services {
		svcByID[svc.Id] = svc
		if id := strings.TrimSpace(svc.ApplicationId); id != "" {
			if _, ok := seenApp[id]; !ok {
				seenApp[id] = struct{}{}
				appIDs = append(appIDs, id)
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
			return nil, nil, err
		}
	}
	appByID := map[string]*application.Application{}
	for _, app := range apps {
		appByID[app.Id] = app
	}
	return svcByID, appByID, nil
}

func loadArtifacts(ctx context.Context, bound map[string]string) (map[string]*artifact.AppArtifact, error) {
	ids := make([]string, 0, len(bound))
	seen := map[string]struct{}{}
	for _, id := range bound {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	out := map[string]*artifact.AppArtifact{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []*artifact.AppArtifact
	if err := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.Id] = row
	}
	return out, nil
}

func (i *ApplicationReleaseServiceImpl) settleVerifyRuns(ctx context.Context, rel *apprelease.ApplicationRelease) bool {
	if rel == nil {
		return false
	}
	changed := fillTrackReports(ctx, rel)
	if absorbTrackReports(ctx, rel) {
		changed = true
	}
	for si := range rel.Stages {
		stage := &rel.Stages[si]
		if i.settleTracks(ctx, rel, stage, nil, &stage.Tracks) {
			changed = true
		}
		for pi := range stage.Phases {
			phase := &stage.Phases[pi]
			if i.settleTracks(ctx, rel, stage, phase, &phase.Tracks) {
				changed = true
			}
		}
	}
	if absorbTrackReports(ctx, rel) {
		changed = true
	}
	if repairReportedRuns(rel) {
		changed = true
		if i.finishReportedTracks(ctx, rel) {
			changed = true
		}
	}
	return changed
}

func (i *ApplicationReleaseServiceImpl) finishReportedTracks(ctx context.Context, rel *apprelease.ApplicationRelease) bool {
	if rel == nil {
		return false
	}
	changed := false
	finish := func(stage *apprelease.ReleaseStage, tracks *[]apprelease.ReleaseStageTrack) {
		if stage == nil || tracks == nil {
			return
		}
		for ti := range *tracks {
			track := &(*tracks)[ti]
			if track.Status != apprelease.TRACK_STATUS_PENDING && track.Status != apprelease.TRACK_STATUS_FAILED {
				continue
			}
			subjects, err := planSuiteSubjects(ctx, rel.Namespace, rel.Members, stage.Bindings, track.TrackKey)
			if err != nil {
				continue
			}
			_, blocks, gapErr := serviceLocationView(ctx, rel.Namespace, rel.Members, track.TrackKey)
			if gapErr == nil && concludeTrack(track, subjects, !blocks) {
				changed = true
			}
		}
	}
	for si := range rel.Stages {
		stage := &rel.Stages[si]
		finish(stage, &stage.Tracks)
		for pi := range stage.Phases {
			finish(stage, &stage.Phases[pi].Tracks)
		}
	}
	return changed
}

func (i *ApplicationReleaseServiceImpl) settleTracks(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, tracks *[]apprelease.ReleaseStageTrack) bool {
	if tracks == nil {
		return false
	}
	changed := false
	for ti := range *tracks {
		track := &(*tracks)[ti]
		if i.annotateTrack(ctx, rel, stage, phase, track) {
			changed = true
		}
		if track.Status == apprelease.TRACK_STATUS_SKIPPED {
			continue
		}
		subjects, err := planSuiteSubjects(ctx, rel.Namespace, rel.Members, stage.Bindings, track.TrackKey)
		if err != nil {
			continue
		}
		_, blocks, gapErr := serviceLocationView(ctx, rel.Namespace, rel.Members, track.TrackKey)
		if gapErr == nil && (track.Status == apprelease.TRACK_STATUS_PENDING || track.Status == apprelease.TRACK_STATUS_FAILED) {
			if concludeTrack(track, subjects, !blocks) {
				changed = true
			}
		}
		if reopenTrack(track, subjects) {
			changed = true
		}
	}
	if task.GetService() == nil || !tracksHaveRunning(*tracks) {
		return changed
	}
	for ti := range *tracks {
		track := &(*tracks)[ti]
		subjects, err := planSuiteSubjects(ctx, rel.Namespace, rel.Members, stage.Bindings, track.TrackKey)
		if err != nil {
			subjects = nil
		}
		for ri := range track.Runs {
			run := track.Runs[ri]
			if run.Status != "running" || strings.TrimSpace(run.PipelineTaskId) == "" {
				continue
			}
			tk, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(run.PipelineTaskId))
			if err != nil || tk == nil {
				continue
			}
			evidenceNote, failNote := "", ""
			taskComplete := tk.Status.IsComplete()
			taskOK := tk.Status == task.STATUS_SUCCESS || tk.Status == task.STATUS_SKIP
			if tk.Status == task.STATUS_CANCELED {
				failNote = "已取消"
			}
			if apprelease.ReportReady(run.Report) && taskComplete {
				note := strings.TrimSpace(run.Report.Summary)
				if note == "" {
					note = "已有报告"
				}
				if taskOK {
					evidenceNote = note
				} else {
					failNote = note
				}
			}
			next, did := apprelease.SettleRunningRun(run, taskComplete, taskOK, evidenceNote, failNote)
			if !did {
				continue
			}
			track.Runs[ri] = next
			changed = true
		}
		_, blocks, gapErr := serviceLocationView(ctx, rel.Namespace, rel.Members, track.TrackKey)
		if gapErr == nil && concludeTrack(track, subjects, !blocks) {
			changed = true
		}
		if track.Status == apprelease.TRACK_STATUS_PASSED && strings.TrimSpace(track.Note) == "跑完了，但没有本阶段的成功证据" {
			if note := passedTrackNote(subjects, track.Runs); note != "" {
				track.Note = note
				changed = true
			}
		}
	}
	return changed
}

func tracksHaveRunning(tracks []apprelease.ReleaseStageTrack) bool {
	for _, track := range tracks {
		for _, run := range track.Runs {
			if run.Status == "running" && strings.TrimSpace(run.PipelineTaskId) != "" {
				return true
			}
		}
	}
	return false
}

func evidencePhaseOf(phase *apprelease.ReleasePhase, track apprelease.ReleaseStageTrack) string {
	if phase != nil && strings.TrimSpace(phase.Phase) != "" {
		return phase.Phase
	}
	if step, err := apprelease.NormalizeTrackStep(track.Step); err == nil {
		switch step {
		case apprelease.TRACK_STEP_PRE:
			return "pre"
		case apprelease.TRACK_STEP_GRAY:
			return "gray"
		}
	}
	return "formal"
}

// assertPurposeTrackReady 预发、灰度的验证在该阶段结束线之后即可跑。正式验证仍等环境发布完成。
func (i *ApplicationReleaseServiceImpl) assertPurposeTrackReady(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, track apprelease.ReleaseStageTrack, wantSubject string) error {
	if stage != nil && stage.Status == apprelease.STAGE_STATUS_VERIFIED {
		return nil
	}
	purpose := "formal"
	if step, err := apprelease.NormalizeTrackStep(track.Step); err == nil {
		switch step {
		case apprelease.TRACK_STEP_PRE:
			purpose = "pre"
		case apprelease.TRACK_STEP_GRAY:
			purpose = "gray"
		}
	}
	if purpose == "formal" || rel == nil || stage == nil || len(stage.RequiredPhases) == 0 {
		return exception.NewBadRequest("本阶段还没发布完成")
	}
	if purpose == "pre" {
		return assertPreTrackSlotReady(ctx, rel, stage, track.TrackKey, wantSubject)
	}
	var sessions []releasesession.ReleaseSession
	if err := datasource.DBFromCtx(ctx).
		Where("application_release_id = ? AND environment_id = ?", rel.Id, stage.EnvironmentId).
		Find(&sessions).Error; err != nil {
		return err
	}
	byService := map[string]*releasesession.ReleaseSession{}
	for i := range sessions {
		sess := &sessions[i]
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
		want := ""
		if b := apprelease.BindingByService(stage.Bindings, sid); b != nil {
			want = b.ArtifactId
		}
		sess := byService[sid]
		if sess == nil {
			if memberArtifactLive(ctx, rel.Namespace, sid, stage.EnvironmentId, want) {
				continue
			}
			return exception.NewBadRequest("还有服务没到%s，验证先不跑", apprelease.PhaseLabel(purpose))
		}
		if err := apprelease.SessionPurposeReady(purpose, sess.ReleasePhase, sess.Progress.FinishedPhases, sess.Progress.WhitelistApplied, len(sess.Progress.DeployIds)); err != nil {
			return err
		}
	}
	return nil
}

func assertPreTrackSlotReady(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, trackKey, wantSubject string) error {
	if apprelease.TrackSuiteOwner(trackKey) == "service" {
		sid := strings.TrimSpace(wantSubject)
		if sid == "" {
			return nil
		}
		if !preSlotOnBinding(ctx, rel.Namespace, sid, stage.EnvironmentId, bindingArtifact(stage, sid)) {
			return exception.NewBadRequest("该服务预发槽还不是本场版本")
		}
		return nil
	}
	var missing []string
	for _, member := range rel.Members {
		sid := strings.TrimSpace(member.ServiceId)
		if sid == "" {
			continue
		}
		if preSlotOnBinding(ctx, rel.Namespace, sid, stage.EnvironmentId, bindingArtifact(stage, sid)) {
			continue
		}
		missing = append(missing, sid)
	}
	if len(missing) == 0 {
		return nil
	}
	return exception.NewBadRequest("%s", apprelease.FormatMissingPreMembers(missing))
}

func bindingArtifact(stage *apprelease.ReleaseStage, serviceID string) string {
	if stage == nil {
		return ""
	}
	if b := apprelease.BindingByService(stage.Bindings, serviceID); b != nil {
		return strings.TrimSpace(b.ArtifactId)
	}
	return ""
}

func subjectServiceID(subject suiteSubject) string {
	for _, art := range subject.Arts {
		if id := strings.TrimSpace(art.ServiceID); id != "" {
			return id
		}
	}
	return strings.TrimSpace(subject.Key)
}

func concludeTrack(track *apprelease.ReleaseStageTrack, subjects []suiteSubject, allowPass bool) bool {
	if track == nil || (track.Status != apprelease.TRACK_STATUS_PENDING && track.Status != apprelease.TRACK_STATUS_FAILED) {
		return false
	}
	if allowPass && subjectsSettledPassed(subjects, track.Runs) {
		now := time.Now()
		track.Status = apprelease.TRACK_STATUS_PASSED
		track.DecidedBy = apprelease.SuiteVerifyJobName
		track.DecidedAt = &now
		track.Note = passedTrackNote(subjects, track.Runs)
		return true
	}
	if !subjectsSettledFailed(subjects, track.Runs) {
		return false
	}
	if track.Status == apprelease.TRACK_STATUS_FAILED && track.DecidedBy == apprelease.SuiteVerifyJobName {
		return false
	}
	now := time.Now()
	track.Status = apprelease.TRACK_STATUS_FAILED
	track.DecidedBy = apprelease.SuiteVerifyJobName
	track.DecidedAt = &now
	if note := latestFailedNote(subjects, track.Runs); note != "" {
		track.Note = note
	}
	return true
}

// reopenTrack 已经判过的轨，若最新一轮并没有全部带着报告通过，就把结论收回来。
func reopenTrack(track *apprelease.ReleaseStageTrack, subjects []suiteSubject) bool {
	if track == nil || track.Status != apprelease.TRACK_STATUS_PASSED || len(subjects) == 0 {
		return false
	}
	if subjectsSettledPassed(subjects, track.Runs) {
		return false
	}
	now := time.Now()
	track.DecidedAt = &now
	track.DecidedBy = apprelease.SuiteVerifyJobName
	for _, subject := range subjects {
		if latestRunStatus(track.Runs, subject.Key) == "running" {
			track.Status = apprelease.TRACK_STATUS_PENDING
			track.Note = "还有验证在跑"
			return true
		}
	}
	track.Status = apprelease.TRACK_STATUS_FAILED
	track.Note = latestFailedNote(subjects, track.Runs)
	if strings.TrimSpace(track.Note) == "" {
		track.Note = "最近一次验证没有通过"
	}
	return true
}

func subjectRunPassed(runs []apprelease.TrackRun, subject string) bool {
	var last *apprelease.TrackRun
	for i := range runs {
		if runs[i].Superseded || runs[i].Subject != subject {
			continue
		}
		last = &runs[i]
	}
	return last != nil && last.Status == "passed" && apprelease.ReportReady(last.Report)
}

func subjectsSettledFailed(subjects []suiteSubject, runs []apprelease.TrackRun) bool {
	if len(subjects) == 0 {
		return false
	}
	failed := false
	for _, subject := range subjects {
		status := latestRunStatus(runs, subject.Key)
		if status == "running" || status == "" {
			return false
		}
		if status == "failed" {
			failed = true
		}
	}
	return failed
}

func latestRunStatus(runs []apprelease.TrackRun, subject string) string {
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].Superseded || runs[i].Subject != subject {
			continue
		}
		return runs[i].Status
	}
	return ""
}

func latestFailedNote(subjects []suiteSubject, runs []apprelease.TrackRun) string {
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].Status != "failed" {
			continue
		}
		for _, subject := range subjects {
			if runs[i].Subject == subject.Key && strings.TrimSpace(runs[i].Note) != "" {
				return runs[i].Note
			}
		}
	}
	return ""
}

func subjectsSettledPassed(subjects []suiteSubject, runs []apprelease.TrackRun) bool {
	if len(subjects) == 0 {
		return false
	}
	for _, subject := range subjects {
		if !subjectRunPassed(runs, subject.Key) {
			return false
		}
	}
	return true
}

func appendLocationNotes(runs []apprelease.TrackRun, gaps []apprelease.TrackRun) []apprelease.TrackRun {
	for _, gap := range gaps {
		runs, _ = ensureNotedRun(runs, gap)
	}
	return runs
}

func ensureNotedRun(runs []apprelease.TrackRun, gap apprelease.TrackRun) ([]apprelease.TrackRun, bool) {
	for _, run := range runs {
		if run.Subject == gap.Subject && run.Note == gap.Note {
			return runs, false
		}
	}
	return append(runs, gap), true
}

func passedTrackNote(subjects []suiteSubject, runs []apprelease.TrackRun) string {
	note := ""
	for _, subject := range subjects {
		one := latestRunNote(runs, subject.Key)
		if one == "" {
			continue
		}
		if note == "" {
			note = one
			continue
		}
		if note != one {
			return apprelease.NotePhaseEvidence
		}
	}
	if note == "" {
		return apprelease.NotePhaseEvidence
	}
	return note
}

func latestRunNote(runs []apprelease.TrackRun, subject string) string {
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].Subject == subject && runs[i].Status == "passed" {
			return strings.TrimSpace(runs[i].Note)
		}
	}
	return ""
}

func automaticTrackNote(note string) bool {
	switch strings.TrimSpace(note) {
	case apprelease.NoteNoSuiteLocation, apprelease.NoteSuiteLocationMissing, apprelease.NoteBuildEvidence, apprelease.NotePhaseEvidence, apprelease.NoteEvidenceWrongPhase, apprelease.NoteMissingCommand:
		return true
	default:
		return false
	}
}

func (i *ApplicationReleaseServiceImpl) annotateTrack(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, track *apprelease.ReleaseStageTrack) bool {
	if rel == nil || stage == nil || track == nil {
		return false
	}
	if track.Status != apprelease.TRACK_STATUS_PENDING && track.Status != apprelease.TRACK_STATUS_FAILED {
		return false
	}
	subjects, err := planSuiteSubjects(ctx, rel.Namespace, rel.Members, stage.Bindings, track.TrackKey)
	if err != nil {
		return false
	}
	gaps, blocks, err := serviceLocationView(ctx, rel.Namespace, rel.Members, track.TrackKey)
	if err != nil {
		return false
	}
	changed := false
	for _, gap := range gaps {
		next, added := ensureNotedRun(track.Runs, gap)
		if added {
			track.Runs = next
			changed = true
		}
	}
	if track.Status != apprelease.TRACK_STATUS_PENDING || strings.TrimSpace(track.Note) != "" {
		return changed
	}
	if blocks || (track.Required && len(subjects) == 0 && apprelease.TrackSuiteOwner(track.TrackKey) != "service") {
		track.Note = apprelease.NoteSuiteLocationMissing
		return true
	}
	return changed
}

func serviceLocationView(ctx context.Context, namespace string, members []apprelease.ReleaseMember, trackKey string) ([]apprelease.TrackRun, bool, error) {
	if apprelease.TrackSuiteOwner(trackKey) != "service" {
		return nil, false, nil
	}
	services, _, err := loadMemberSuites(ctx, namespace, members)
	if err != nil {
		return nil, false, err
	}
	var gaps []apprelease.TrackRun
	blocks := false
	for _, member := range members {
		svc := services[strings.TrimSpace(member.ServiceId)]
		if svc == nil {
			continue
		}
		_, located := findSuite(svc.SuiteLocations, trackKey)
		crit := string(svc.Criticality)
		if apprelease.MemberRequiresSuite(trackKey, crit, located) {
			blocks = true
			continue
		}
		note := apprelease.MemberSuiteGap(trackKey, crit, located)
		if note == "" {
			continue
		}
		gaps = append(gaps, apprelease.TrackRun{Subject: svc.Id, Status: "noted", Note: note})
	}
	return gaps, blocks, nil
}

func subjectBusy(runs []apprelease.TrackRun, subject string) bool {
	for _, run := range runs {
		if run.Superseded {
			continue
		}
		if run.Subject == subject && run.Status == "running" {
			return true
		}
	}
	return false
}

func checkoutOf(subject suiteSubject) apprelease.SuiteCheckout {
	repo, branch := "", ""
	if subject.App != nil {
		repo = subject.App.RepoURL
		branch = subject.App.RepoBranch
	}
	sha, ref := "", ""
	if len(subject.Arts) > 0 {
		sha = subject.Arts[0].GitSha
		ref = subject.Arts[0].GitRef
	}
	return apprelease.ResolveSuiteCheckout(
		subject.Location.Kind, subject.Location.RepoURL, subject.Location.Path, subject.Location.GitRef,
		repo, sha, ref, branch,
	)
}

func publishedSuiteJob(ctx context.Context, namespace string) (*job.Job, error) {
	q := job.NewQueryJobRequest()
	q.Namespace = namespace
	q.Name = apprelease.SuiteVerifyJobName
	q.Status = string(job.STATUS_PUBLISHED)
	q.PageSize = 20
	set, err := job.GetService().QueryJob(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return nil, exception.NewBadRequest("测试插件 suite_verify 还没发布。请先在插件市场发布后再跑")
	}
	for _, item := range set.Items {
		if item != nil && item.Namespace == namespace {
			return item, nil
		}
	}
	return set.Items[0], nil
}

func stageEnvType(ctx context.Context, environmentID string) (string, error) {
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
	if err != nil {
		return "", err
	}
	if env == nil {
		return "", exception.NewBadRequest("环境不存在")
	}
	return string(env.Type), nil
}

func verifyAccountParams(ctx context.Context, namespace, envType string) (map[string]string, error) {
	policy, err := spacereleasepolicy.GetService().DescribeByNamespace(ctx, namespace)
	if err != nil {
		return nil, err
	}
	want := apprelease.VerifyAccountEnvType(envType)
	out := map[string]string{}
	if policy == nil {
		return out, nil
	}
	for _, binding := range policy.VerifyAccounts {
		if binding.EnvType != want {
			continue
		}
		sec, err := secret.GetService().GetSecret(ctx, &secret.GetSecretRequest{SecretId: binding.SecretId})
		if err != nil || sec == nil || strings.TrimSpace(sec.SecretName) == "" {
			return nil, exception.NewBadRequest("回归账号 %s 绑定的凭证不存在", binding.Name)
		}
		out[binding.Name] = secret.FormatSecretRef(sec.SecretName, "")
	}
	return out, nil
}

type phaseEndpoints struct {
	ByName map[string]string
	ByID   map[string]string
}

func missingEntryByService(ctx context.Context, rel *apprelease.ApplicationRelease, environmentID string, endpoints phaseEndpoints) map[string]string {
	out := map[string]string{}
	if rel == nil {
		return out
	}
	services, _, err := loadMemberSuites(ctx, rel.Namespace, rel.Members)
	if err != nil {
		return out
	}
	for _, member := range rel.Members {
		id := strings.TrimSpace(member.ServiceId)
		if id == "" {
			continue
		}
		item := apprelease.PhaseEntryMember{Name: id, URL: endpoints.ByID[id]}
		if svc := services[id]; svc != nil {
			item.Port = svc.Port
			if name := strings.TrimSpace(svc.DisplayName); name != "" {
				item.Name = name
			} else if name := strings.TrimSpace(svc.Name); name != "" {
				item.Name = name
			}
		}
		serving := true
		if unit, err := findDeployUnitForMember(ctx, deployunit.GetService(), rel.Namespace, id, environmentID); err == nil && unit != nil {
			serving = deployunit.LooksLikeServing(unit.Exposure, unit.TrafficBinding)
		}
		if !apprelease.PublicEntryRequired(item.Port, serving) {
			continue
		}
		if strings.TrimSpace(item.URL) == "" {
			out[id] = item.Name
		}
	}
	return out
}

func subjectEntryNote(trackKey string, subject suiteSubject, endpoints phaseEndpoints, missing map[string]string) string {
	if !apprelease.TrackNeedsDeployedURL(trackKey) {
		return ""
	}
	if firstEndpoint(endpoints, subject, trackKey, "", "") != "" {
		return ""
	}
	var names []string
	for _, art := range subject.Arts {
		if name := missing[art.ServiceID]; name != "" {
			names = append(names, name)
		}
	}
	if len(names) > 0 {
		return "缺" + strings.Join(names, "、") + "的入口"
	}
	return "还没有这一阶段的入口地址"
}

func phaseServiceEndpoints(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, evidencePhase string) phaseEndpoints {
	out := phaseEndpoints{ByName: map[string]string{}, ByID: map[string]string{}}
	if rel == nil || stage == nil {
		return out
	}
	services, _, err := loadMemberSuites(ctx, rel.Namespace, rel.Members)
	if err != nil {
		return out
	}
	for _, member := range rel.Members {
		id := strings.TrimSpace(member.ServiceId)
		svc := services[id]
		name := id
		if svc != nil && strings.TrimSpace(svc.Name) != "" {
			name = svc.Name
		}
		url := phaseEntryURL(ctx, rel.Namespace, stage, phase, id, evidencePhase)
		if url == "" {
			continue
		}
		out.ByName[name] = url
		out.ByID[id] = url
	}
	return out
}

func phaseEntryURL(ctx context.Context, namespace string, stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, serviceID, evidencePhase string) string {
	if stage == nil {
		return ""
	}
	serviceID = strings.TrimSpace(serviceID)
	unitID := ""
	switch evidencePhase {
	case string(apprelease.RELEASE_PHASE_PRE):
		unitID, _ = preReleaseUnitID(ctx, namespace, serviceID, stage.EnvironmentId)
	case string(apprelease.RELEASE_PHASE_GRAY):
		unitID = grayCandidateUnitID(ctx, namespace, stage, phase, serviceID)
	default:
		if unit, err := findDeployUnitForMember(ctx, deployunit.GetService(), namespace, serviceID, stage.EnvironmentId); err == nil && unit != nil {
			unitID = unit.Id
		}
	}
	return unitAccessURL(ctx, namespace, unitID)
}

func grayCandidateUnitID(ctx context.Context, namespace string, stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, serviceID string) string {
	sessionID := apprelease.GrayCandidateSessionID(stage, phase, serviceID)
	if sessionID == "" {
		return ""
	}
	sess, err := releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
		ReleaseSessionId: sessionID,
		Namespace:        namespace,
	})
	if err != nil || sess == nil {
		return ""
	}
	return strings.TrimSpace(sess.Progress.EphemeralGrayUnitId)
}

func unitAccessURL(ctx context.Context, namespace, unitID string) string {
	unitID = strings.TrimSpace(unitID)
	if unitID == "" {
		return ""
	}
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: unitID,
		Namespace:    namespace,
	})
	if err != nil || unit == nil || unit.Access == nil {
		return ""
	}
	if deployunit.IsPreReleaseUnit(unit) {
		if u := deployunit.CallableGatewayURL(unit.Access.URL); u != "" {
			return u
		}
	}
	// 验证套件要打可调用的探测入口（如 /stock/version），不要把路由通配 /stock* 原样塞给 curl。
	if u := strings.TrimSpace(unit.Access.GatewayCheckURL); u != "" {
		return u
	}
	if u := strings.TrimSpace(unit.Access.ProbeURL); u != "" {
		return u
	}
	return deployunit.CallableGatewayURL(unit.Access.URL)
}

func startSuiteJob(ctx context.Context, namespace, environmentID, environmentType, phase, mode, trackKey string, subject suiteSubject, accounts map[string]string, endpoints phaseEndpoints, published *job.Job, entryServiceID string) (apprelease.TrackRun, error) {
	agentEnv := strings.TrimSpace(subject.Location.AgentEnvName)
	if agentEnv == "" {
		return apprelease.TrackRun{}, exception.NewBadRequest("请先在套件位置里选择 Agent 环境")
	}
	checkout := checkoutOf(subject)
	rawSubjects, err := json.Marshal(subjectPayload(subject))
	if err != nil {
		return apprelease.TrackRun{}, err
	}
	params := map[string]string{
		"repo_url":          checkout.RepoURL,
		"git_ref":           checkout.GitRef,
		"suite_path":        checkout.Path,
		"kind":              trackKey,
		"namespace":         namespace,
		"environment_id":    environmentID,
		"environment_type":  strings.ToLower(strings.TrimSpace(environmentType)),
		"phase":             phase,
		"target_mode":       mode,
		"target_url":        firstEndpoint(endpoints, subject, trackKey, phase, entryServiceID),
		"service_endpoints": "",
		"git_sha":           "",
		"subjects":          string(rawSubjects),
		"server_url":        "${devops_api_token.metadata.server_url}",
		"api_token":         "${devops_api_token.value}",
	}
	if raw, err := json.Marshal(endpoints.ByName); err == nil && len(endpoints.ByName) > 0 {
		params["service_endpoints"] = string(raw)
	}
	if len(subject.Arts) > 0 {
		params["git_sha"] = subject.Arts[0].GitSha
		params["artifact_id"] = subject.Arts[0].ID
		params["digest"] = subject.Arts[0].Digest
		params["service_id"] = subject.Arts[0].ServiceID
	}
	for name, ref := range accounts {
		params[name] = ref
	}
	built, err := job.BuildTaskFromJob(published, &job.BuildTaskOptions{
		NodeName:    apprelease.SuiteVerifyJobName,
		Namespace:   namespace,
		Description: "套件验证 " + trackKey,
		InputParams: params,
		// 宿主机克隆。容器里没有仓库凭证，插件只读共享目录里的这一份。
		RunnerValues: map[string]string{
			"git_url":       checkout.RepoURL,
			"git_branch":    checkout.GitRef,
			"git_repo_name": "suite",
		},
		AgentLabel: map[string]string{"env_name": agentEnv},
		Label:      map[string]string{"source": "suite_verify"},
	})
	if err != nil {
		return apprelease.TrackRun{}, exception.NewBadRequest("%s", err.Error())
	}
	if built.InputParams == nil {
		built.InputParams = map[string]string{}
	}
	built.InputParams["pipeline_task_id"] = built.Id
	if built.InputParamsTemplate == nil {
		built.InputParamsTemplate = map[string]string{}
	}
	built.InputParamsTemplate["pipeline_task_id"] = built.Id
	ran, err := task.GetService().RunTask(ctx, built)
	if err != nil {
		return apprelease.TrackRun{}, err
	}
	taskID := ""
	if ran != nil {
		taskID = ran.Id
	}
	now := time.Now()
	return apprelease.TrackRun{
		Subject:        subject.Key,
		Status:         "running",
		PipelineTaskId: taskID,
		StartedAt:      &now,
		TargetMode:     mode,
		RepoURL:        checkout.RepoURL,
		GitRef:         checkout.GitRef,
		Path:           checkout.Path,
	}, nil
}

func firstEndpoint(endpoints phaseEndpoints, subject suiteSubject, trackKey, phase, entryServiceID string) string {
	if strings.EqualFold(strings.TrimSpace(phase), string(apprelease.RELEASE_PHASE_PRE)) &&
		apprelease.TrackSuiteOwner(trackKey) == "application" {
		if url := endpoints.ByID[strings.TrimSpace(entryServiceID)]; url != "" {
			return url
		}
	}
	for _, art := range subject.Arts {
		if url := endpoints.ByID[art.ServiceID]; url != "" {
			return url
		}
	}
	for _, url := range endpoints.ByName {
		return url
	}
	return ""
}

func subjectPayload(subject suiteSubject) []map[string]string {
	out := make([]map[string]string, 0, len(subject.Arts))
	for _, art := range subject.Arts {
		out = append(out, map[string]string{
			"artifact_id": art.ID,
			"digest":      art.Digest,
			"service_id":  art.ServiceID,
		})
	}
	return out
}
