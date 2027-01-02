package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func (i *ServiceDeployServiceImpl) RollbackDeployUnit(ctx context.Context, in *servicedeploy.RollbackDeployUnitRequest) (*servicedeploy.ServiceDeploy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	plan, err := i.DescribeRollbackPlan(ctx, &servicedeploy.DescribeRollbackPlanRequest{
		DeployUnitId:      in.DeployUnitId,
		ToServiceDeployId: in.ToServiceDeployId,
		Namespace:         in.Namespace,
		AllowSessionId:    in.ReleaseSessionId,
	})
	if err != nil {
		return nil, err
	}
	if !plan.CanExecute {
		for _, b := range plan.Blockers {
			switch b.Code {
			case "active_session", "in_flight":
				return nil, exception.NewConflict("%s", b.Reason)
			}
		}
		if len(plan.Blockers) > 0 {
			return nil, exception.NewBadRequest("%s", plan.Blockers[0].Reason)
		}
		return nil, exception.NewBadRequest("当前不能回滚")
	}

	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: in.DeployUnitId,
		Namespace:    in.Namespace,
	})
	if err != nil {
		return nil, err
	}

	to, err := i.getById(ctx, in.ToServiceDeployId, firstNonEmpty(in.Namespace, unit.Namespace))
	if err != nil {
		return nil, err
	}
	if to.DeployUnitId != unit.Id {
		return nil, exception.NewBadRequest("目标记录不属于本部署单元")
	}
	if !to.Status.IsSelectableTarget() {
		return nil, exception.NewBadRequest("只能回滚到升级成功或回滚成功的记录")
	}
	if pinDigest(to) == "" {
		return nil, exception.NewBadRequest("该记录没有钉住的制品 digest，不能作为回滚目标")
	}

	replacedID := ""
	if plan.Current != nil {
		replacedID = strings.TrimSpace(plan.Current.ServiceDeployId)
	}

	if !in.SkipTrafficRestore && deployunit.NeedsLaneRemediation(unit) {
		if _, err := mtraffic.GetService().RestoreBaselineServing(ctx, &mtraffic.RestoreServingRequest{
			Namespace:        unit.Namespace,
			ServiceId:        unit.ServiceId,
			EnvironmentId:    unit.EnvironmentId,
			LaneId:           unit.LaneId,
			BaselineSlotRole: unit.SlotRole,
			Operator:         in.CreateBy,
			Remark:           fmt.Sprintf("rollback_unit=%s to=%s", unit.Id, to.Id),
		}); err != nil {
			return nil, err
		}
	}

	spec := servicedeploy.CreateServiceDeploySpec{
		Namespace:               unit.Namespace,
		DeployUnitId:            unit.Id,
		CreateBy:                in.CreateBy,
		ArtifactId:              to.ArtifactId,
		ArtifactRef:             to.ArtifactRef,
		ArtifactTag:             to.ArtifactTag,
		ConfigRevision:          to.ConfigRevision,
		ConfigReleaseNo:         to.ConfigReleaseNo,
		Strategy:                to.Strategy,
		StrategySpec:            to.StrategySpec,
		Remark:                  in.Reason,
		PipelineId:              to.PipelineId,
		RollbackFromDeployId:    to.Id,
		ReplacedServiceDeployId: replacedID,
		DeployIntent:            servicedeploy.DEPLOY_INTENT_ROLLBACK,
		DeploySource:            string(deploycontrol.DEPLOY_SOURCE_ROLLBACK),
		ReleaseSessionId:        in.ReleaseSessionId,
	}
	i.copyArtifactFromSnapshot(to, &spec)
	if spec.Strategy == servicedeploy.STRATEGY_BLUE_GREEN || spec.Strategy == servicedeploy.STRATEGY_CANARY {
		spec.Strategy = servicedeploy.STRATEGY_ROLLING
	}
	spec.Normalize()

	req := &servicedeploy.CreateServiceDeployRequest{CreateServiceDeploySpec: spec}
	if dig := pinDigest(to); dig != "" {
		req.PinArtifactDigest = dig
	}
	if len(to.ConfigSnapshot) > 0 {
		req.PinConfigSnapshot = to.ConfigSnapshot
	}

	return i.CreateServiceDeploy(ctx, req)
}

func (i *ServiceDeployServiceImpl) DescribeRollbackPlan(ctx context.Context, in *servicedeploy.DescribeRollbackPlanRequest) (*servicedeploy.RollbackPlan, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.DeployUnitId == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}

	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: in.DeployUnitId,
		Namespace:    in.Namespace,
	})
	if err != nil {
		return nil, err
	}

	out := &servicedeploy.RollbackPlan{
		Blockers:         []servicedeploy.RollbackBlocker{},
		Candidates:       []*servicedeploy.RollbackCandidate{},
		Plan:             []string{},
		Diff:             &servicedeploy.RollbackDiff{},
		SupportsRollback: deployunit.UnitSupportsRollback(unit),
	}

	if rel := unit.LastRelease; rel != nil && strings.TrimSpace(rel.ApplicationReleaseId) != "" {
		out.ReleaseId = strings.TrimSpace(rel.ApplicationReleaseId)
	}

	active, err := unitHasActiveReleaseSession(ctx, unit, in.AllowSessionId)
	if err != nil {
		return nil, err
	}
	out.HasActiveSession = active
	if sid, hint := suggestPostCompleteSessionRollback(ctx, unit); sid != "" {
		out.SuggestedSessionId = sid
		out.SuggestedSessionHint = hint
	}

	var current *servicedeploy.ServiceDeploy
	var observeDigest string
	var readyCount, desiredCount int
	if obs, oerr := deployunit.GetService().ObserveWorkload(ctx, &deployunit.ObserveWorkloadRequest{
		DeployUnitId: unit.Id,
		Namespace:    unit.Namespace,
	}); oerr == nil && obs != nil {
		observeDigest = digestFromImageRef(firstNonEmpty(obs.Runtime.PackageRef, obs.Basic.ArtifactTag))
		readyCount = obs.Runtime.ReadyCount
		desiredCount = obs.Runtime.DesiredCount
	}

	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = unit.Namespace
	q.DeployUnitId = unit.Id
	q.PageSize = rollbackCandidateScan
	set, err := i.QueryServiceDeploy(ctx, q)
	if err != nil {
		return nil, err
	}

	selectableSeen := 0
	for _, item := range set.Items {
		if item == nil {
			continue
		}
		if current == nil && item.Status.IsSelectableTarget() {
			current = item
		}
		cand := candidateFromDeploy(item, current)
		if current != nil && item.Id == current.Id {
			cand.IsCurrent = true
			cand.Selectable = false
			cand.Reason = "当前版本"
		} else if !item.Status.IsSelectableTarget() {
			cand.Selectable = false
			if cand.Reason == "" {
				cand.Reason = "只能选择升级成功或回滚成功的记录"
			}
		} else if pinDigest(item) == "" {
			cand.Selectable = false
			cand.Reason = "该记录没有钉住的制品 digest，不能作为回滚目标"
		} else if !servicedeploy.SnapshotDiffers(current, item) && current != nil {
			cand.Selectable = false
			cand.Reason = "制品与配置与当前相同，这不是版本回滚"
		} else {
			cand.Selectable = true
		}
		out.Candidates = append(out.Candidates, cand)
		if item.Status.IsSelectableTarget() {
			selectableSeen++
			if selectableSeen >= rollbackCandidateCap {
				break
			}
		}
	}

	out.Current = sideFromUnit(unit, current, observeDigest, readyCount, desiredCount)
	if current != nil {
		out.Drift = detectRollbackDrift(current, observeDigest, unit)
	}

	if in.Focus == "previous" && in.ToServiceDeployId == "" {
		for _, c := range out.Candidates {
			if c != nil && c.Selectable {
				in.ToServiceDeployId = c.ServiceDeployId
				break
			}
		}
	}

	if tid := in.ToServiceDeployId; tid != "" {
		to, err := i.getById(ctx, tid, unit.Namespace)
		if err != nil {
			return nil, err
		}
		if to.DeployUnitId != unit.Id {
			addBlocker(out, "no_target", "目标记录不属于本部署单元")
		}
		if !to.Status.IsSelectableTarget() {
			addBlocker(out, "no_target", "只能选择升级成功或回滚成功的记录")
		}
		out.Target = sideFromDeploy(unit, to)
		out.Diff = diffSnapshots(current, to)
		if out.Current != nil && to.Id == strings.TrimSpace(out.Current.ServiceDeployId) {
			addBlocker(out, "no_diff", "不能回滚到当前这条记录")
		}
		if pinDigest(to) == "" {
			addBlocker(out, "snapshot_missing", "该记录没有钉住的制品 digest，不能作为回滚目标")
		} else if aid := strings.TrimSpace(to.ArtifactId); aid != "" {
			art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(aid))
			if aerr != nil || !artifact.IsDeployable(art) {
				addBlocker(out, "artifact_unavailable", "目标制品已不可拉取")
			}
		}
	}

	if !out.SupportsRollback {
		addBlocker(out, "unsupported", "该形态尚未适配回滚")
	}
	if out.HasActiveSession {
		addBlocker(out, "active_session", "请先办结或取消发布会话")
	}
	if err := i.requireNoActiveDeployOnUnit(ctx, unit.Id); err != nil {
		addBlocker(out, "in_flight", "已有进行中的升级或回滚")
	}
	eval, err := deploycontrol.GetService().Evaluate(ctx, &deploycontrol.EvaluateRequest{
		Namespace:     unit.Namespace,
		DeployUnitId:  unit.Id,
		EnvironmentId: unit.EnvironmentId,
		Source:        deploycontrol.DEPLOY_SOURCE_ROLLBACK,
		Operator:      "",
	})
	if err != nil {
		addBlocker(out, "window", "变更窗口预检失败")
	} else if eval != nil && !eval.Allowed {
		reason := strings.TrimSpace(eval.Reason)
		if reason == "" {
			reason = "当前不在变更窗口内"
		}
		addBlocker(out, "window", reason)
	}
	if out.Target == nil {
		hasSelectable := false
		for _, c := range out.Candidates {
			if c != nil && c.Selectable {
				hasSelectable = true
				break
			}
		}
		if hasSelectable {
			addBlocker(out, "no_target", "请选择要回到的版本")
		} else {
			addBlocker(out, "no_target", "没有可回的版本")
		}
	} else if out.Diff != nil && !out.Diff.HasDiff() {
		addBlocker(out, "no_diff", "制品与配置与目标相同，这不是版本回滚")
	}

	out.Plan = buildRollbackPlanSentences(unit, out)
	out.CanExecute = len(out.Blockers) == 0
	return out, nil
}

func addBlocker(out *servicedeploy.RollbackPlan, code, reason string) {
	if out == nil {
		return
	}
	for _, b := range out.Blockers {
		if b.Code == code {
			return
		}
	}
	out.Blockers = append(out.Blockers, servicedeploy.RollbackBlocker{Code: code, Reason: reason})
}

func candidateFromDeploy(item, current *servicedeploy.ServiceDeploy) *servicedeploy.RollbackCandidate {
	c := &servicedeploy.RollbackCandidate{
		ServiceDeployId: item.Id,
		Status:          string(item.Status),
		ArtifactRef:     item.ArtifactRef,
		ArtifactTag:     item.ArtifactTag,
		ArtifactDigest:  pinDigest(item),
		ConfigReleaseNo: configReleaseLabel(item),
		CreateBy:        item.CreateBy,
		CreateAt:        item.CreateAt.Format(time.RFC3339),
		FromRollback:    item.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK,
	}
	_ = current
	return c
}

func sideFromUnit(unit *deployunit.DeployUnit, current *servicedeploy.ServiceDeploy, observeDigest string, readyCount, desiredCount int) *servicedeploy.RollbackSideView {
	view := &servicedeploy.RollbackSideView{
		UnitName:        unit.Name,
		EnvironmentName: unit.EnvName,
		Platform:        string(unit.Platform),
		Kind:            string(unit.Kind),
		SlotRole:        string(unit.SlotRole),
		ArtifactRef:     unit.WorkloadSpec.ArtifactRef,
		ArtifactTag:     unit.WorkloadSpec.ArtifactTag,
		ObserveDigest:   observeDigest,
		ReadyCount:      readyCount,
		DesiredCount:    desiredCount,
	}
	if unit.TrafficBinding != nil {
		view.Serving = unit.TrafficBinding.IsActive
	}
	if unit.LaneIntegrity != nil {
		for _, sib := range unit.LaneIntegrity.Siblings {
			if sib == nil || sib.Id == unit.Id {
				continue
			}
			view.PeerName = sib.Name
			if sib.IsActive {
				break
			}
		}
	}
	if rel := unit.LastRelease; rel != nil {
		view.ReleaseId = strings.TrimSpace(rel.ApplicationReleaseId)
		view.SessionId = strings.TrimSpace(rel.ReleaseSessionId)
	}
	if current != nil {
		view.ServiceDeployId = current.Id
		view.ArtifactRef = firstNonEmpty(view.ArtifactRef, current.ArtifactRef)
		view.ArtifactTag = firstNonEmpty(view.ArtifactTag, current.ArtifactTag)
		view.ArtifactDigest = pinDigest(current)
		view.ConfigReleaseNo = configReleaseLabel(current)
		view.CreateBy = current.CreateBy
		view.CreateAt = current.CreateAt.Format(time.RFC3339)
		view.FromRollback = current.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK
		view.Strategy = string(current.Strategy)
		if view.ReleaseId == "" {
			view.ReleaseId = deployunit.ParseRemarkLabeledID(current.Remark, "application_release")
		}
		if view.SessionId == "" {
			view.SessionId = strings.TrimSpace(current.ReleaseSessionId)
		}
	}
	return view
}

func sideFromDeploy(unit *deployunit.DeployUnit, d *servicedeploy.ServiceDeploy) *servicedeploy.RollbackSideView {
	return &servicedeploy.RollbackSideView{
		ServiceDeployId: d.Id,
		UnitName:        unit.Name,
		EnvironmentName: unit.EnvName,
		Platform:        string(unit.Platform),
		Kind:            string(unit.Kind),
		SlotRole:        string(unit.SlotRole),
		ArtifactRef:     d.ArtifactRef,
		ArtifactTag:     d.ArtifactTag,
		ArtifactDigest:  pinDigest(d),
		ConfigReleaseNo: configReleaseLabel(d),
		CreateBy:        d.CreateBy,
		CreateAt:        d.CreateAt.Format(time.RFC3339),
		FromRollback:    d.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK,
		Strategy:        string(d.Strategy),
	}
}

func diffSnapshots(current, to *servicedeploy.ServiceDeploy) *servicedeploy.RollbackDiff {
	d := &servicedeploy.RollbackDiff{}
	if current == nil || to == nil {
		d.Artifact = true
		return d
	}
	d.Artifact = strings.TrimSpace(current.ArtifactId) != strings.TrimSpace(to.ArtifactId) ||
		strings.TrimSpace(current.ArtifactTag) != strings.TrimSpace(to.ArtifactTag)
	curDig, toDig := pinDigest(current), pinDigest(to)
	d.Digest = curDig != "" && toDig != "" && !digestEqual(curDig, toDig)
	d.Config = configReleaseLabel(current) != configReleaseLabel(to)
	return d
}

func configReleaseLabel(d *servicedeploy.ServiceDeploy) string {
	if d == nil {
		return ""
	}
	if d.ConfigReleaseNo != nil {
		return fmt.Sprintf("%d", *d.ConfigReleaseNo)
	}
	if d.ConfigRevision != nil {
		return fmt.Sprintf("%d", *d.ConfigRevision)
	}
	return ""
}

func buildRollbackPlanSentences(unit *deployunit.DeployUnit, plan *servicedeploy.RollbackPlan) []string {
	traffic := "流量：保持当前入口"
	if unit != nil && deployunit.NeedsLaneRemediation(unit) && plan != nil && plan.Diff != nil && plan.Diff.HasDiff() {
		traffic = "流量：先恢复基线切流，再换本单元制品（不对端槽动手）"
		if strings.TrimSpace(string(unit.SlotRole)) != "" {
			traffic = fmt.Sprintf("流量：先恢复基线切流（本槽 %s），再换本单元制品", unit.SlotRole)
		}
	}
	art := "制品与配置：请选择目标版本"
	if plan != nil && plan.Current != nil && plan.Target != nil {
		art = formatArtifactConfigPlan(plan)
	}
	land := "落地：按目标快照滚动"
	if unit != nil {
		switch unit.Platform {
		case deployunit.PLATFORM_K8S:
			land = "落地：K8s 滚动更新（不改 recreate）"
		case deployunit.PLATFORM_VM:
			land = "落地：按目标包逐台推进；批间暂停记在本回滚单上，点推进继续，不新开发布会话"
		}
	}
	return []string{traffic, art, land}
}

func artifactLabel(v *servicedeploy.RollbackSideView) string {
	if v == nil {
		return "-"
	}
	tag := strings.TrimSpace(v.ArtifactTag)
	dig := strings.TrimSpace(v.ArtifactDigest)
	base := "-"
	if tag != "" && dig != "" {
		base = fmt.Sprintf("%s@%s", tag, shortDigest(dig))
	} else if tag != "" {
		base = tag
	} else if dig != "" {
		base = shortDigest(dig)
	}
	cfg := strings.TrimSpace(v.ConfigReleaseNo)
	if cfg != "" {
		return fmt.Sprintf("%s（配置 %s）", base, cfg)
	}
	return base
}

// formatArtifactConfigPlan：纯配置 / 仅 digest / 全量换版用不同中文，避免「同 digest 又说从 A 回到 A」看不清。
func formatArtifactConfigPlan(plan *servicedeploy.RollbackPlan) string {
	if plan == nil || plan.Current == nil || plan.Target == nil {
		return "制品与配置：请选择目标版本"
	}
	cur, to := plan.Current, plan.Target
	diff := plan.Diff
	if diff == nil {
		diff = &servicedeploy.RollbackDiff{}
	}
	onlyConfig := diff.Config && !diff.Artifact && !diff.Digest
	if onlyConfig {
		return fmt.Sprintf("制品与配置：制品不变（%s），配置从 %s 回到 %s",
			artifactCoreLabel(cur),
			configPlanLabel(cur.ConfigReleaseNo),
			configPlanLabel(to.ConfigReleaseNo),
		)
	}
	onlyDigest := diff.Digest && !diff.Artifact && !diff.Config
	if onlyDigest {
		return fmt.Sprintf("制品与配置：digest 从 %s 回到 %s（配置不变）",
			shortDigest(firstNonEmpty(cur.ArtifactDigest, cur.ObserveDigest)),
			shortDigest(to.ArtifactDigest),
		)
	}
	return fmt.Sprintf("制品与配置：从 %s 回到 %s", artifactLabel(cur), artifactLabel(to))
}

func artifactCoreLabel(v *servicedeploy.RollbackSideView) string {
	if v == nil {
		return "-"
	}
	tag := strings.TrimSpace(v.ArtifactTag)
	dig := strings.TrimSpace(v.ArtifactDigest)
	if tag != "" && dig != "" {
		return fmt.Sprintf("%s@%s", tag, shortDigest(dig))
	}
	if tag != "" {
		return tag
	}
	if dig != "" {
		return shortDigest(dig)
	}
	return "-"
}

func configPlanLabel(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "无配置发布号"
	}
	return v
}

func shortDigest(d string) string {
	d = strings.TrimSpace(d)
	if len(d) > 19 {
		return d[:19]
	}
	return d
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

const (
	rollbackCandidateScan = 80
	rollbackCandidateCap  = 20
)

func pinDigest(d *servicedeploy.ServiceDeploy) string {
	if d == nil {
		return ""
	}
	if s := d.SnapshotDigest(); s != "" {
		return s
	}
	tag := strings.TrimSpace(d.ArtifactTag)
	if strings.HasPrefix(tag, "sha256:") || strings.Contains(tag, "@sha256:") {
		return tag
	}
	return ""
}

func digestFromImageRef(ref string) string {
	s := strings.TrimSpace(ref)
	if i := strings.LastIndex(s, "@"); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	if strings.HasPrefix(s, "sha256:") {
		return s
	}
	return ""
}

func digestEqual(a, b string) bool {
	na := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(a)), "sha256:")
	nb := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(b)), "sha256:")
	if na == "" || nb == "" {
		return false
	}
	return na == nb
}

func detectRollbackDrift(current *servicedeploy.ServiceDeploy, observeDigest string, unit *deployunit.DeployUnit) bool {
	if current == nil {
		return false
	}
	cur := pinDigest(current)
	if observeDigest != "" && cur != "" {
		return !digestEqual(observeDigest, cur)
	}
	liveTag := ""
	if unit != nil {
		liveTag = strings.TrimSpace(unit.WorkloadSpec.ArtifactTag)
	}
	if liveTag != "" && strings.TrimSpace(current.ArtifactTag) != "" && liveTag != strings.TrimSpace(current.ArtifactTag) {
		return true
	}
	return false
}

func unitHasActiveReleaseSession(ctx context.Context, unit *deployunit.DeployUnit, allowSessionID string) (bool, error) {
	if unit == nil || strings.TrimSpace(unit.Id) == "" {
		return false, nil
	}
	allowSessionID = strings.TrimSpace(allowSessionID)
	svc := releasesession.GetService()
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = unit.Namespace
	q.DeployUnitId = unit.Id
	q.ActiveOnly = true
	q.PageSize = 8
	set, err := svc.QueryReleaseSession(ctx, q)
	if err != nil {
		return false, err
	}
	if set != nil && hasOtherActiveSession(set.Items, allowSessionID) {
		return true, nil
	}
	lane := strings.TrimSpace(unit.LaneId)
	if lane == "" || strings.TrimSpace(unit.ServiceId) == "" || strings.TrimSpace(unit.EnvironmentId) == "" {
		return false, nil
	}
	q2 := releasesession.NewQueryReleaseSessionRequest()
	q2.Namespace = unit.Namespace
	q2.LaneId = lane
	q2.ServiceId = unit.ServiceId
	q2.EnvironmentId = unit.EnvironmentId
	q2.ActiveOnly = true
	q2.PageSize = 8
	set2, err := svc.QueryReleaseSession(ctx, q2)
	if err != nil {
		return false, err
	}
	return set2 != nil && hasOtherActiveSession(set2.Items, allowSessionID), nil
}

func hasOtherActiveSession(items []*releasesession.ReleaseSession, allowSessionID string) bool {
	for _, s := range items {
		if s == nil {
			continue
		}
		if allowSessionID != "" && strings.TrimSpace(s.Id) == allowSessionID {
			continue
		}
		return true
	}
	return false
}

func suggestPostCompleteSessionRollback(ctx context.Context, unit *deployunit.DeployUnit) (string, string) {
	if unit == nil || strings.TrimSpace(unit.ServiceId) == "" || strings.TrimSpace(unit.EnvironmentId) == "" {
		return "", ""
	}
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = unit.Namespace
	q.ServiceId = unit.ServiceId
	q.EnvironmentId = unit.EnvironmentId
	if lid := strings.TrimSpace(unit.LaneId); lid != "" {
		q.LaneId = lid
	}
	q.PageSize = 20
	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil || set == nil {
		return "", ""
	}
	for _, s := range set.Items {
		if s == nil || !s.Status.CanPostCompleteRollback() {
			continue
		}
		detail, err := releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: s.Id,
			Namespace:        unit.Namespace,
		})
		if err != nil || detail == nil || !detail.RollbackAvailable {
			continue
		}
		return detail.Id, "本场办结回基线请到发布会话；本页仍可维护选任意历史版"
	}
	return "", ""
}
