package impl

import (
	"context"
	"strings"
	"time"

	apprelease "github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// reconcileRemediationMembers 把补救成员态与回滚部署终态 / 线上是否已回基线对齐。
// 典型坑：auto_batch 发起 RollbackDeployUnit 后立刻标 done/failed，部署异步成功后发版卡仍失败且没有回滚部署链接。
func (i *ApplicationReleaseServiceImpl) reconcileRemediationMembers(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
) bool {
	if rem == nil || rem.Status == apprelease.REMEDIATION_STATUS_COMPLETED {
		return false
	}
	dirty := false
	for j := range rem.Members {
		m := &rem.Members[j]
		switch m.Status {
		case apprelease.MEMBER_REMEDIATION_DONE,
			apprelease.MEMBER_REMEDIATION_VERIFIED,
			apprelease.MEMBER_REMEDIATION_SKIPPED:
			// 终态仍可补链接
			if strings.TrimSpace(m.ServiceDeployId) == "" && strings.TrimSpace(m.BaselineServiceDeployId) != "" {
				if d := i.findBaselineRollbackDeploy(ctx, rem, m); d != nil {
					m.ServiceDeployId = d.Id
					dirty = true
				}
			}
			// 接流槽仍相对基线有 Diff：误标 skipped/done 时重开，避免「已跳过但制品仍为本发版」
			if m.VersionDiff != nil && *m.VersionDiff {
				m.Status = apprelease.MEMBER_REMEDIATION_FAILED
				dirty = true
			}
			continue
		}

		if sid := strings.TrimSpace(m.ServiceDeployId); sid != "" {
			dep := i.loadRollbackDeployFresh(ctx, rem.Namespace, sid)
			if dep != nil {
				if next, ok := memberStatusFromRollbackDeploy(dep); ok && next != m.Status {
					m.Status = next
					dirty = true
				}
			}
		}

		needDiscover := strings.TrimSpace(m.ServiceDeployId) == "" &&
			(m.Status == apprelease.MEMBER_REMEDIATION_FAILED ||
				m.Status == apprelease.MEMBER_REMEDIATION_ROLLING ||
				m.Status == apprelease.MEMBER_REMEDIATION_PENDING)
		if needDiscover && strings.TrimSpace(m.BaselineServiceDeployId) != "" {
			if d := i.findBaselineRollbackDeploy(ctx, rem, m); d != nil {
				d = i.loadRollbackDeployFresh(ctx, rem.Namespace, d.Id)
				if d == nil {
					continue
				}
				m.ServiceDeployId = d.Id
				dirty = true
				if next, ok := memberStatusFromRollbackDeploy(d); ok && next != m.Status {
					m.Status = next
				}
			}
		}

		// 线上已与基线一致：失败/进行中应收口，避免「部署回滚成功、发版卡仍失败」
		if m.Status == apprelease.MEMBER_REMEDIATION_FAILED || m.Status == apprelease.MEMBER_REMEDIATION_ROLLING {
			if m.VersionDiff != nil && !*m.VersionDiff {
				if strings.TrimSpace(m.ServiceDeployId) != "" {
					m.Status = apprelease.MEMBER_REMEDIATION_DONE
				} else if m.TrafficAligned != nil && *m.TrafficAligned {
					m.Status = apprelease.MEMBER_REMEDIATION_SKIPPED
				} else {
					m.Status = apprelease.MEMBER_REMEDIATION_VERIFIED
				}
				dirty = true
			}
		}
	}
	return dirty
}

// loadRollbackDeployFresh 读取回滚部署；若仍在途则先 Sync，避免 K8s 已 ProgressDeadlineExceeded
// 而部署单长期卡在 rolling_back，补救/发版页一直「回滚中」。
func (i *ApplicationReleaseServiceImpl) loadRollbackDeployFresh(
	ctx context.Context,
	namespace, deployID string,
) *servicedeploy.ServiceDeploy {
	deployID = strings.TrimSpace(deployID)
	if deployID == "" {
		return nil
	}
	sdSvc := servicedeploy.GetService()
	dep, err := sdSvc.DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: deployID,
		Namespace:       namespace,
	})
	if err != nil || dep == nil {
		return nil
	}
	if !dep.Status.IsInFlight() {
		return dep
	}
	synced, serr := sdSvc.SyncServiceDeploy(ctx, &servicedeploy.SyncServiceDeployRequest{
		ServiceDeployId: deployID,
		Namespace:       namespace,
	})
	if serr == nil && synced != nil {
		return synced
	}
	return dep
}

func memberStatusFromRollbackDeploy(dep *servicedeploy.ServiceDeploy) (apprelease.MEMBER_REMEDIATION_STATUS, bool) {
	if dep == nil {
		return "", false
	}
	st := dep.Status
	switch {
	case st == servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS:
		return apprelease.MEMBER_REMEDIATION_DONE, true
	case st == servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED:
		return apprelease.MEMBER_REMEDIATION_FAILED, true
	case st.IsInFlight() && dep.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK:
		return apprelease.MEMBER_REMEDIATION_ROLLING, true
	case st == servicedeploy.DEPLOY_STATUS_SUCCESS && dep.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK:
		return apprelease.MEMBER_REMEDIATION_DONE, true
	case st == servicedeploy.DEPLOY_STATUS_FAILED && dep.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK:
		return apprelease.MEMBER_REMEDIATION_FAILED, true
	default:
		return "", false
	}
}

func (i *ApplicationReleaseServiceImpl) findBaselineRollbackDeploy(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	m *apprelease.RemediationMember,
) *servicedeploy.ServiceDeploy {
	if rem == nil || m == nil {
		return nil
	}
	baselineID := strings.TrimSpace(m.BaselineServiceDeployId)
	if baselineID == "" {
		return nil
	}
	baseline, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: baselineID,
		Namespace:       rem.Namespace,
	})
	if err != nil || baseline == nil || strings.TrimSpace(baseline.DeployUnitId) == "" {
		return nil
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = rem.Namespace
	q.DeployUnitId = baseline.DeployUnitId
	q.PageSize = 30
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil || set == nil {
		return nil
	}
	remID := strings.TrimSpace(rem.Id)
	var best *servicedeploy.ServiceDeploy
	for _, d := range set.Items {
		if d == nil || d.EffectiveIntent() != servicedeploy.DEPLOY_INTENT_ROLLBACK {
			continue
		}
		from := strings.TrimSpace(d.RollbackFromDeployId)
		remark := d.Remark
		match := from == baselineID
		if remID != "" && strings.Contains(remark, remID) {
			match = true
		}
		if !match {
			continue
		}
		if !rem.CreateAt.IsZero() && d.CreateAt.Before(rem.CreateAt.Add(-2*time.Minute)) {
			// 过旧的同基线回滚：仅当 remark 钉了本补救单才认
			if remID == "" || !strings.Contains(remark, remID) {
				continue
			}
		}
		if best == nil {
			best = d
			continue
		}
		// 优先终态成功，其次更新时间新
		bestOK := best.Status == servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS
		curOK := d.Status == servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS
		if curOK && !bestOK {
			best = d
			continue
		}
		if curOK == bestOK && d.CreateAt.After(best.CreateAt) {
			best = d
		}
	}
	return best
}
