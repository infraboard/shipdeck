package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func sessionExecSnapOf(sess *releasesession.ReleaseSession) apprelease.SessionExecSnap {
	if sess == nil {
		return apprelease.SessionExecSnap{}
	}
	formal := strings.TrimSpace(sess.Progress.FormalSessionType)
	if !releasesession.FormalModeChosen(formal) {
		formal = ""
	}
	return apprelease.SessionExecSnap{
		Type:             string(sess.SessionType),
		FormalType:       formal,
		Status:           string(sess.Status),
		Verified:         sess.Progress.Verified,
		PhaseHint:        sess.Progress.PhaseHint,
		FinishedPhases:   append([]string(nil), sess.Progress.FinishedPhases...),
		WhitelistApplied: sess.Progress.WhitelistApplied,
		DeployCount:      len(sess.Progress.DeployIds),
		CanaryWeight:     sess.Progress.CanaryWeight,
		ActiveSlotRole:   sess.Progress.ActiveSlotRole,
		ProgramId:        strings.TrimSpace(sess.Progress.ReleaseProgramId),
		CurrentPhase:     strings.TrimSpace(sess.ReleasePhase),
	}
}

func (i *ApplicationReleaseServiceImpl) DescribeApplicationRelease(ctx context.Context, in *apprelease.DescribeApplicationReleaseRequest) (*apprelease.ApplicationReleaseDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	// 读请求打开请求级缓存 ✓：同一 (服务,环境) 的部署单元 / 同一单元的线上部署 /
	// 同一环境的活跃会话 / 同一制品描述，整个请求只查一次 ✓（实测详情 2.3k SQL ▸ 重复查询占大头 ✗）。
	ctx = withAppreleaseReadCache(ctx)
	// 同一原则收口到「跨包只读查询」✓：环境 / 设施 / 健康检查探针 / 部署单元 / 会话 / 部署
	// 这些按 id 或过滤条件完全相同的查询，一次请求内只查一次 ✓（详见 server/pkg/reqcache）。
	ctx = reqcache.Open(ctx)
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		return nil, err
	}
	prefetchReleaseReadCaches(ctx, rel)
	if i.settleVerifyRuns(ctx, rel) {
		if saved, serr := saveRelease(ctx, rel); serr == nil && saved != nil {
			rel = saved
		}
	}
	// 验证轨读投影（唯一应用点 ✓）：只把**焦点阶段**的验证轨放进响应，
	// 且每条轨只留「每个主体最新一条未作废运行」✓ —— 实测这一步把响应里
	// stages[].tracks 从 174.8KB（非焦点阶段白传 ✗）压到按需，详见 apprelease.ProjectTrackReads。
	return apprelease.ApplyTrackReadProjection(i.hydrateDetail(ctx, rel), in.StageKey), nil
}

// detailResponse 详情响应的**唯一收口** ✓：水合 + 验证轨读投影。
// 写路径不带焦点阶段 ⇒ 回落发版单自己的 `current_stage_key`（= 前端默认焦点 ✓）。
// 读路径（DescribeApplicationRelease）显式传 `stage_key`，走 ApplyTrackReadProjection 同名入口 ✓。
func (i *ApplicationReleaseServiceImpl) detailResponse(ctx context.Context, rel *apprelease.ApplicationRelease) *apprelease.ApplicationReleaseDetail {
	return apprelease.ApplyTrackReadProjection(i.hydrateDetail(ctx, rel), "")
}

// releaseReadPrefetchMinMembers 只在大单（数十服务）启用环境级批量预热；
// 小单仍走原有的 (服务,环境) 命中缓存，避免把整个环境的单元全部拉出来造成反向放大。
const releaseReadPrefetchMinMembers = 4

// prefetchReleaseReadCaches 把发版详情里「服务×环境」的部署单元和线上制品读合并：
// 1) 每个环境一次 QueryDeployUnit 全量取回；2) 一次 QueryServiceDeploy(DeployUnitIds=...) 批量取 live 制品。
// 仅 DescribeApplicationRelease 打开了 apreleaseReadCache，写路径调用时这里直接 no-op。
func prefetchReleaseReadCaches(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil || len(rel.Members) < releaseReadPrefetchMinMembers {
		return
	}
	c := readCacheFromCtx(ctx)
	if c == nil {
		return
	}
	duSvc := deployunit.GetService()
	if duSvc == nil {
		return
	}
	for _, st := range rel.Stages {
		if strings.TrimSpace(st.EnvironmentId) == "" {
			continue
		}
		_ = prefetchUnitsForEnvironmentCached(ctx, duSvc, rel.Namespace, st.EnvironmentId)
	}
	serviceIDs := map[string]struct{}{}
	for _, m := range rel.Members {
		if id := strings.TrimSpace(m.ServiceId); id != "" {
			serviceIDs[id] = struct{}{}
		}
	}
	for _, st := range rel.Stages {
		for _, b := range st.Bindings {
			if id := strings.TrimSpace(b.ServiceId); id != "" {
				serviceIDs[id] = struct{}{}
			}
		}
		for _, ph := range st.Phases {
			for _, m := range ph.Members {
				if id := strings.TrimSpace(m.ServiceId); id != "" {
					serviceIDs[id] = struct{}{}
				}
			}
		}
	}
	units := make([]*deployunit.DeployUnit, 0)
	seen := map[string]struct{}{}
	for _, envUnits := range c.unitsByEnv {
		for _, u := range envUnits {
			if u == nil || strings.TrimSpace(u.Id) == "" {
				continue
			}
			if _, ok := serviceIDs[strings.TrimSpace(u.ServiceId)]; !ok {
				continue
			}
			if _, ok := seen[u.Id]; ok {
				continue
			}
			seen[u.Id] = struct{}{}
			units = append(units, u)
		}
	}
	prefetchLiveArtifactsForUnitsCached(ctx, rel.Namespace, units, servicedeploy.GetService())
}

func (i *ApplicationReleaseServiceImpl) hydrateDetail(ctx context.Context, rel *apprelease.ApplicationRelease) *apprelease.ApplicationReleaseDetail {
	out := &apprelease.ApplicationReleaseDetail{ApplicationRelease: rel}
	if rel == nil {
		return out
	}
	prefetchReleaseReadCaches(ctx, rel)
	syncBindingSessionFromPhases(rel)
	i.annotatePhaseUnits(ctx, rel)
	i.fillBindingGit(ctx, rel)
	i.fillBindingLive(ctx, rel)
	i.fillBindingLineage(ctx, rel)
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
		sessionSnaps[id] = sessionExecSnapOf(sess)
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
			AdmitKey:           prog.Summary.AdmitKey,
			AdmitValueCount:    prog.Summary.AdmitValueCount,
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
				view.AdmitKey = snap.AdmitKey
				view.AdmitValueCount = snap.AdmitValueCount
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
		apprelease.RemediationsEligibleForMemberOverlay(rel, rems),
	)
	// 绑定未挂会话时，把本单（或无主）进行中的会话补到成员行，避免「未开」却撞泳道锁
	activeByStage := map[string][]*releasesession.ReleaseSession{}
	for _, st := range rel.Stages {
		items, err := listActiveSessionsForEnvCached(ctx, rel.Namespace, st.EnvironmentId)
		if err != nil || len(items) == 0 {
			continue
		}
		activeByStage[st.StageKey] = items
		for _, sess := range items {
			if sess == nil {
				continue
			}
			owner := strings.TrimSpace(sess.ApplicationReleaseId)
			if owner != "" && owner != rel.Id {
				continue
			}
			if _, seen := sessionSnaps[sess.Id]; seen {
				continue
			}
			sessionSnaps[sess.Id] = sessionExecSnapOf(sess)
		}
	}
	if len(activeByStage) > 0 {
		out.MemberExecutions = overlayActiveMemberSessions(rel, out.MemberExecutions, activeByStage, sessionSnaps)
	}
	i.fillMemberServingUnits(ctx, rel, out.MemberExecutions)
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

// fillBindingGit 把制品上的分支和提交抄到绑定上，供发版单对照这次代码是不是预期的那一版。
func (i *ApplicationReleaseServiceImpl) fillBindingGit(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil {
		return
	}
	ids := map[string]struct{}{}
	for _, st := range rel.Stages {
		for _, b := range st.Bindings {
			if id := strings.TrimSpace(b.ArtifactId); id != "" {
				ids[id] = struct{}{}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	byID := map[string]apprelease.ArtifactGit{}
	for id := range ids {
		art, err := describeArtifactCached(ctx, rel.Namespace, id)
		if err != nil || art == nil {
			continue
		}
		byID[id] = apprelease.ArtifactGit{Ref: art.GitRef, Sha: art.GitSha}
	}
	apprelease.AnnotateBindingGit(rel, byID)
}

// fillBindingLive 抄出该环境承接单元上的制品，用来判断绑定的这一版有没有部署。
func (i *ApplicationReleaseServiceImpl) fillBindingLive(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil {
		return
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	for si := range rel.Stages {
		envID := strings.TrimSpace(rel.Stages[si].EnvironmentId)
		for bi := range rel.Stages[si].Bindings {
			b := &rel.Stages[si].Bindings[bi]
			sid := strings.TrimSpace(b.ServiceId)
			if sid == "" || envID == "" {
				continue
			}
			b.LiveArtifactId = liveArtifactID(ctx, duSvc, sdSvc, rel.Namespace, sid, envID)
		}
	}
}

// fillBindingLineage 标注后续阶段绑定是否相对上一阶段同源。
func (i *ApplicationReleaseServiceImpl) fillBindingLineage(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil || len(rel.Stages) == 0 {
		return
	}
	ids := map[string]struct{}{}
	for si := range rel.Stages {
		for _, b := range rel.Stages[si].Bindings {
			if id := strings.TrimSpace(b.ArtifactId); id != "" {
				ids[id] = struct{}{}
			}
		}
	}
	artByID := loadArtifactLineageViews(ctx, rel.Namespace, ids)
	for si := range rel.Stages {
		stage := &rel.Stages[si]
		prev := apprelease.PrevStage(rel, stage)
		for bi := range stage.Bindings {
			b := &stage.Bindings[bi]
			aid := strings.TrimSpace(b.ArtifactId)
			if aid == "" {
				b.LineageOk = nil
				continue
			}
			ok := apprelease.LineageOKForBinding(prev, b.ServiceId, aid, artByID)
			b.LineageOk = &ok
		}
	}
}

func loadArtifactLineageViews(ctx context.Context, namespace string, ids map[string]struct{}) map[string]apprelease.ArtifactLineageView {
	out := map[string]apprelease.ArtifactLineageView{}
	if len(ids) == 0 {
		return out
	}
	for id := range ids {
		// 走请求级缓存：与 fillBindingGit 共享同一份制品描述 ✓（读请求内不重复查 ✗）。
		art, err := describeArtifactCached(ctx, namespace, id)
		if err != nil || art == nil {
			out[id] = apprelease.ArtifactLineageView{Id: id}
			continue
		}
		out[id] = apprelease.ArtifactLineageView{
			Id:             art.Id,
			Digest:         art.Digest,
			PromotedFromId: art.PromotedFromId,
		}
	}
	return out
}

func (i *ApplicationReleaseServiceImpl) assertNextStageLineage(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	current, next *apprelease.ReleaseStage,
) error {
	if rel == nil || current == nil || next == nil {
		return nil
	}
	ids := map[string]struct{}{}
	for _, b := range current.Bindings {
		if id := strings.TrimSpace(b.ArtifactId); id != "" {
			ids[id] = struct{}{}
		}
	}
	for _, b := range next.Bindings {
		if id := strings.TrimSpace(b.ArtifactId); id != "" {
			ids[id] = struct{}{}
		}
	}
	artByID := loadArtifactLineageViews(ctx, rel.Namespace, ids)
	missing := apprelease.LineageMissingServices(current.Bindings, next.Bindings, artByID)
	if len(missing) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"下一环境 %s 尚有 %d 个服务未登记本单同源制品，请先「晋升制品」（共享仓库可用 logical），再通过并推进：%s",
		next.StageKey, len(missing), strings.Join(missing, ", "),
	)
}

func (i *ApplicationReleaseServiceImpl) assertStageBindingsLineage(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
) error {
	if rel == nil || stage == nil {
		return nil
	}
	prev := apprelease.PrevStage(rel, stage)
	if prev == nil {
		return nil
	}
	ids := map[string]struct{}{}
	for _, b := range prev.Bindings {
		if id := strings.TrimSpace(b.ArtifactId); id != "" {
			ids[id] = struct{}{}
		}
	}
	for _, b := range stage.Bindings {
		if id := strings.TrimSpace(b.ArtifactId); id != "" {
			ids[id] = struct{}{}
		}
	}
	artByID := loadArtifactLineageViews(ctx, rel.Namespace, ids)
	missing := apprelease.LineageMissingServices(prev.Bindings, stage.Bindings, artByID)
	if len(missing) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"环境 %s 绑定的制品与上一阶段非同源（缺晋升登记），请先晋升本单制品后再发布：%s",
		stage.StageKey, strings.Join(missing, ", "),
	)
}

func memberArtifactLive(ctx context.Context, namespace, serviceID, environmentID, want string) bool {
	want = strings.TrimSpace(want)
	serviceID = strings.TrimSpace(serviceID)
	if want == "" || serviceID == "" {
		return false
	}
	live := liveArtifactID(ctx, deployunit.GetService(), servicedeploy.GetService(), namespace, serviceID, environmentID)
	return live != "" && live == want
}

func liveArtifactID(ctx context.Context, duSvc deployunit.Service, sdSvc servicedeploy.Service, namespace, serviceID, environmentID string) string {
	_, units, err := findDeployUnitsForMember(ctx, duSvc, namespace, serviceID, environmentID)
	if err != nil || len(units) == 0 {
		return ""
	}
	return liveArtifactOfUnitCached(ctx, namespace, deployunit.PickTrafficUnit(units), sdSvc)
}

func liveArtifactOfUnit(ctx context.Context, namespace string, unit *deployunit.DeployUnit, sdSvc servicedeploy.Service) string {
	if unit == nil {
		return ""
	}
	if sdSvc != nil {
		q := servicedeploy.NewQueryServiceDeployRequest()
		q.Namespace = namespace
		q.DeployUnitId = unit.Id
		q.PageSize = 30
		set, err := sdSvc.QueryServiceDeploy(ctx, q)
		if err == nil && set != nil {
			for _, item := range set.Items {
				if item == nil || !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
					continue
				}
				if id := strings.TrimSpace(item.ArtifactId); id != "" {
					return id
				}
			}
		}
	}
	return strings.TrimSpace(unit.WorkloadSpec.ArtifactId)
}

func unitArtifactLive(ctx context.Context, namespace, unitID, want string) bool {
	want = strings.TrimSpace(want)
	unitID = strings.TrimSpace(unitID)
	if want == "" || unitID == "" {
		return false
	}
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: unitID,
		Namespace:    namespace,
	})
	if err != nil || unit == nil {
		return false
	}
	if strings.TrimSpace(unit.WorkloadSpec.ArtifactId) == want {
		return true
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = unitID
	q.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
	q.PageSize = 20
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil || set == nil {
		return false
	}
	return servicedeploy.LatestImageArtifactID(set.Items) == want
}

func preSlotOnBinding(ctx context.Context, namespace, serviceID, environmentID, want string) bool {
	unitID, _ := preReleaseUnitID(ctx, namespace, serviceID, environmentID)
	return unitArtifactLive(ctx, namespace, unitID, want)
}

// fillMemberServingUnits 给成员行挂上正式槽与各会话阶段槽上的制品落地。
func (i *ApplicationReleaseServiceImpl) fillMemberServingUnits(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	views []apprelease.MemberExecutionView,
) {
	if rel == nil || len(views) == 0 {
		return
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	envByStage := map[string]string{}
	phasesByStage := map[string][]string{}
	wantByStageSvc := map[string]string{}
	for _, st := range rel.Stages {
		envByStage[st.StageKey] = strings.TrimSpace(st.EnvironmentId)
		phasesByStage[st.StageKey] = st.RequiredPhases
		for _, b := range st.Bindings {
			wantByStageSvc[st.StageKey+"\n"+strings.TrimSpace(b.ServiceId)] = strings.TrimSpace(b.ArtifactId)
		}
	}
	type memberUnits struct {
		serving []apprelease.ServingUnitView
		units   []*deployunit.DeployUnit
	}
	cache := map[string]memberUnits{}
	for vi := range views {
		v := &views[vi]
		envID := envByStage[v.StageKey]
		sid := strings.TrimSpace(v.ServiceId)
		if envID == "" || sid == "" {
			continue
		}
		key := sid + "\n" + envID
		got, ok := cache[key]
		if !ok {
			_, units, err := findDeployUnitsForMember(ctx, duSvc, rel.Namespace, sid, envID)
			if err != nil {
				units = nil
			}
			out := make([]apprelease.ServingUnitView, 0, len(units))
			for _, u := range units {
				if u == nil || deployunit.IsRollbackSideUnit(u) || deployunit.IsPreReleaseUnit(u) || deployunit.IsGrayUnit(u) {
					continue
				}
				row := apprelease.ServingUnitView{
					DeployUnitId:  u.Id,
					Name:          u.Name,
					SlotRole:      string(u.SlotRole),
					ReadyReplicas: u.ReadyReplicas,
				}
				if u.TrafficBinding != nil {
					row.IsActive = u.TrafficBinding.IsActive
					if u.TrafficBinding.Policy != nil {
						row.WeightPercent = u.TrafficBinding.Policy.WeightPercent
					}
				}
				out = append(out, row)
			}
			got = memberUnits{serving: out, units: units}
			cache[key] = got
		}
		v.ServingUnits = got.serving
		liveByPhase := map[string]string{}
		slotPresent := map[string]bool{}
		for _, phase := range apprelease.SessionPhasesForDisplay(phasesByStage[v.StageKey]) {
			var unit *deployunit.DeployUnit
			switch phase {
			case string(apprelease.RELEASE_PHASE_PRE):
				unit = deployunit.FindPreReleaseUnit(got.units)
			case string(apprelease.RELEASE_PHASE_GRAY):
				unit = deployunit.FindGrayUnit(got.units)
			default:
				unit = deployunit.PickTrafficUnit(got.units)
			}
			slotPresent[phase] = unit != nil
			if unit != nil {
				liveByPhase[phase] = liveArtifactOfUnitCached(ctx, rel.Namespace, unit, sdSvc)
			}
		}
		v.PhaseDeploys = apprelease.PhaseDeployStates(
			phasesByStage[v.StageKey],
			wantByStageSvc[v.StageKey+"\n"+sid],
			liveByPhase,
			slotPresent,
		)
	}
}

func (i *ApplicationReleaseServiceImpl) assertBoundArtifactsLive(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage) error {
	if rel == nil || stage == nil {
		return nil
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	n := 0
	for _, b := range stage.Bindings {
		want := strings.TrimSpace(b.ArtifactId)
		sid := strings.TrimSpace(b.ServiceId)
		if want == "" || sid == "" {
			continue
		}
		live := liveArtifactID(ctx, duSvc, sdSvc, rel.Namespace, sid, stage.EnvironmentId)
		if live != "" && live != want {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return exception.NewBadRequest("还有 %d 个服务绑定的制品还没落到该环境集群，请先在服务行去发布", n)
}

// assertMembersReadyForPass：会话已开/办结，或绑定制品已与集群 live 对齐，均算发布完成。
func (i *ApplicationReleaseServiceImpl) assertMembersReadyForPass(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
) error {
	if rel == nil || stage == nil {
		return nil
	}
	duSvc := deployunit.GetService()
	sdSvc := servicedeploy.GetService()
	liveOK := func(serviceID, artifactID string) bool {
		want := strings.TrimSpace(artifactID)
		sid := strings.TrimSpace(serviceID)
		if want == "" || sid == "" {
			return false
		}
		live := liveArtifactID(ctx, duSvc, sdSvc, rel.Namespace, sid, stage.EnvironmentId)
		return live != "" && live == want
	}

	if len(stage.Phases) > 0 {
		for _, ph := range stage.Phases {
			label := apprelease.PhaseLabel(ph.Phase)
			for _, m := range ph.Members {
				if strings.TrimSpace(m.BlockReason) != "" {
					return exception.NewBadRequest("%s：%s", label, m.BlockReason)
				}
				if m.Status == "done" {
					continue
				}
				artID := ""
				if b := apprelease.BindingByService(stage.Bindings, m.ServiceId); b != nil {
					artID = b.ArtifactId
				}
				if liveOK(m.ServiceId, artID) {
					continue
				}
				if strings.TrimSpace(m.SessionId) != "" {
					continue
				}
				return exception.NewBadRequest("%s还有服务没发布完成（未开会话且集群也不是该版）", label)
			}
		}
		return nil
	}

	n := 0
	for _, b := range stage.Bindings {
		if strings.TrimSpace(b.ArtifactId) == "" {
			continue
		}
		if liveOK(b.ServiceId, b.ArtifactId) {
			continue
		}
		sid := strings.TrimSpace(b.SessionId)
		if sid != "" {
			var sess releasesession.ReleaseSession
			if err := datasource.DBFromCtx(ctx).Where("id = ? AND namespace = ?", sid, rel.Namespace).First(&sess).Error; err == nil {
				phase := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
				formalDone := sess.Status == releasesession.SESSION_STATUS_COMPLETED &&
					(phase == "" || phase == string(apprelease.RELEASE_PHASE_FORMAL) || len(stage.RequiredPhases) == 0)
				if formalDone {
					continue
				}
			}
		}
		n++
	}
	if n == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"还有 %d 个服务未发布完成：请去发布并办结，或确认集群已是本单绑定制品",
		n,
	)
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
	var tgtIdx int
	var tgt *apprelease.ReleaseStage
	if targetKey == "" {
		tgt = nextStage(rel, srcIdx)
		if tgt == nil {
			return nil, exception.NewBadRequest("no next stage after %s; pass target_stage_key", src.StageKey)
		}
		tgtIdx, tgt, err = findStage(rel, tgt.StageKey)
		if err != nil {
			return nil, err
		}
	} else {
		tgtIdx, tgt, err = findStage(rel, targetKey)
		if err != nil {
			return nil, err
		}
	}
	if tgt.EnvironmentId == src.EnvironmentId {
		return nil, exception.NewBadRequest("target stage must be a different environment")
	}

	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" || mode == apprelease.PROMOTE_MODE_PHYSICAL {
		return i.requestPhysicalPromote(ctx, rel, srcIdx, src, tgt, in)
	}
	if mode != apprelease.PROMOTE_MODE_LOGICAL {
		return nil, exception.NewBadRequest("mode must be logical or physical")
	}
	return i.requestLogicalPromote(ctx, rel, src, tgtIdx, tgt, in)
}

func (i *ApplicationReleaseServiceImpl) requestLogicalPromote(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	src *apprelease.ReleaseStage,
	tgtIdx int,
	tgt *apprelease.ReleaseStage,
	in *apprelease.RequestPromoteRequest,
) (*apprelease.ApplicationReleaseDetail, error) {
	artSvc := artifact.GetService()
	bindings := append([]apprelease.ServiceBinding(nil), tgt.Bindings...)
	for _, b := range src.Bindings {
		sid := strings.TrimSpace(b.ServiceId)
		srcArtID := strings.TrimSpace(b.ArtifactId)
		if sid == "" || srcArtID == "" {
			continue
		}
		srcArt, err := artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
			ArtifactId: srcArtID,
			Namespace:  rel.Namespace,
		})
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(srcArt.Digest) == "" {
			return nil, exception.NewBadRequest(
				"service %s artifact %s has empty digest; cannot logical-promote",
				sid, srcArtID,
			)
		}
		envName := ""
		if env, eerr := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(tgt.EnvironmentId)); eerr == nil && env != nil {
			envName = env.Name
		}
		reg, err := artSvc.RegisterArtifact(ctx, &artifact.RegisterArtifactRequest{
			CreateAppArtifactSpec: artifact.CreateAppArtifactSpec{
				Namespace:          rel.Namespace,
				CreateBy:           strings.TrimSpace(in.Operator),
				ApplicationId:      srcArt.ApplicationId,
				ServiceId:          sid,
				EnvironmentId:      tgt.EnvironmentId,
				EnvName:            envName,
				Type:               srcArt.Type,
				Slot:               srcArt.Slot,
				Variant:            srcArt.Variant,
				Platform:           srcArt.Platform,
				Name:               srcArt.Name,
				Repository:         srcArt.Repository,
				Tag:                srcArt.Tag,
				Digest:             srcArt.Digest,
				RegistryFacilityId: srcArt.RegistryFacilityId,
				URI:                srcArt.URI,
				BuildId:            srcArt.BuildId,
				PipelineTaskId:     srcArt.PipelineTaskId,
				GitSha:             srcArt.GitSha,
				GitRef:             srcArt.GitRef,
				Deployable:         srcArt.Deployable,
				Labels:             srcArt.Labels,
				Remark:             "logical promote from " + src.StageKey,
			},
		})
		if err != nil {
			return nil, err
		}
		if err := ensurePromotedFrom(ctx, reg, srcArtID); err != nil {
			return nil, err
		}
		one := apprelease.ServiceBinding{
			ServiceId:  sid,
			ArtifactId: reg.Id,
		}
		if existing := apprelease.BindingByService(bindings, sid); existing != nil {
			one.DeployUnitId = existing.DeployUnitId
			one.SessionId = existing.SessionId
			one.ConfigReleaseNo = existing.ConfigReleaseNo
		}
		bindings = mergeServiceBinding(bindings, one)
	}
	tgt.Bindings = bindings
	if tgt.Status == apprelease.STAGE_STATUS_PENDING && allMembersBound(rel, bindings) {
		tgt.Status = apprelease.STAGE_STATUS_READY
	}
	rel.Stages[tgtIdx] = *tgt
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		return nil, err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypePromoteRequested,
		fmt.Sprintf("logical promote %s → %s", src.StageKey, tgt.StageKey),
		in.Operator,
		map[string]string{
			"source_stage_key": src.StageKey,
			"target_stage_key": tgt.StageKey,
			"mode":             apprelease.PROMOTE_MODE_LOGICAL,
		},
	)
	return i.detailResponse(ctx, rel), nil
}

func ensurePromotedFrom(ctx context.Context, art *artifact.AppArtifact, fromID string) error {
	if art == nil {
		return nil
	}
	fromID = strings.TrimSpace(fromID)
	if fromID == "" {
		return nil
	}
	if strings.TrimSpace(art.PromotedFromId) == fromID {
		return nil
	}
	art.PromotedFromId = fromID
	return datasource.DBFromCtx(ctx).Model(art).Update("promoted_from_id", fromID).Error
}

func (i *ApplicationReleaseServiceImpl) requestPhysicalPromote(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	srcIdx int,
	src *apprelease.ReleaseStage,
	tgt *apprelease.ReleaseStage,
	in *apprelease.RequestPromoteRequest,
) (*apprelease.ApplicationReleaseDetail, error) {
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
			"template_id is required：请选择晋升模板，或在空间发版策略中配置默认制品晋升模板（共享仓库可改用 mode=logical）",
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
			"mode":                     apprelease.PROMOTE_MODE_PHYSICAL,
		},
	)
	return i.detailResponse(ctx, rel), nil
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
