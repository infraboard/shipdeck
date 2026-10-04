package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ApplicationReleaseServiceImpl) assertAutoBatchRemediationOK(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
) error {
	if rel == nil {
		return nil
	}
	allowed, err := apprelease.ResolveAllowAutoBatchRemediation(ctx, rel.Namespace)
	if err != nil {
		return err
	}
	crits, err := loadMemberCriticalities(ctx, rel.Namespace, rel.Members)
	if err != nil {
		return err
	}
	return apprelease.AssertAutoBatchRemediationAllowed(allowed, crits)
}

func loadMemberCriticalities(
	ctx context.Context,
	namespace string,
	members []apprelease.ReleaseMember,
) ([]application.SERVICE_CRITICALITY, error) {
	if len(members) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(members))
	seen := map[string]struct{}{}
	for _, m := range members {
		sid := strings.TrimSpace(m.ServiceId)
		if sid == "" {
			continue
		}
		if _, ok := seen[sid]; ok {
			continue
		}
		seen[sid] = struct{}{}
		ids = append(ids, sid)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	q := datasource.DBFromCtx(ctx).Model(&application.AppService{}).
		Select("id", "criticality").
		Where("id IN ?", ids)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []application.AppService
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	byID := make(map[string]application.SERVICE_CRITICALITY, len(rows))
	for _, row := range rows {
		byID[row.Id] = row.Criticality
	}
	out := make([]application.SERVICE_CRITICALITY, 0, len(ids))
	for _, id := range ids {
		out = append(out, byID[id])
	}
	return out, nil
}

func (i *ApplicationReleaseServiceImpl) runAutoBatchRemediation(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	operator string,
) error {
	if rem == nil {
		return nil
	}
	sdSvc := servicedeploy.GetService()
	anyFailed := false
	for j := range rem.Members {
		m := &rem.Members[j]
		if strings.TrimSpace(m.BaselineServiceDeployId) == "" {
			m.Status = apprelease.MEMBER_REMEDIATION_SKIPPED
			continue
		}
		baseline, err := sdSvc.DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: m.BaselineServiceDeployId,
			Namespace:       rem.Namespace,
		})
		if err != nil {
			m.Status = apprelease.MEMBER_REMEDIATION_FAILED
			anyFailed = true
			continue
		}
		baseline, err = i.formalRollbackDeploy(ctx, rem.Namespace, m.ServiceId, rem.EnvironmentId, baseline)
		if err != nil {
			m.Status = apprelease.MEMBER_REMEDIATION_FAILED
			anyFailed = true
			continue
		}
		if handled, herr := i.tryRemediationViaSession(ctx, rem, m, operator); handled {
			if herr != nil {
				anyFailed = true
			}
			continue
		}
		// 无本场可转调会话：单元 Diff 分叉
		hasDiff, err := remediationHasVersionDiff(ctx, rem.Namespace, baseline)
		if err != nil {
			m.Status = apprelease.MEMBER_REMEDIATION_FAILED
			anyFailed = true
			continue
		}
		if !hasDiff {
			lane, slot := i.baselineTrafficHint(ctx, rem, m.ServiceId)
			if remediationTrafficAligned(ctx, rem, baseline, lane, slot) {
				m.Status = apprelease.MEMBER_REMEDIATION_SKIPPED
				continue
			}
			unit, uerr := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
				DeployUnitId: baseline.DeployUnitId,
				Namespace:    rem.Namespace,
			})
			if uerr == nil && deployunit.NeedsLaneRemediation(unit) {
				if _, rerr := mtraffic.GetService().RestoreBaselineServing(ctx, &mtraffic.RestoreServingRequest{
					Namespace:        rem.Namespace,
					ServiceId:        m.ServiceId,
					EnvironmentId:    rem.EnvironmentId,
					LaneId:           lane,
					BaselineSlotRole: slot,
					Operator:         operator,
					Remark:           fmt.Sprintf("auto_batch remediation=%s restore_serving", rem.Id),
				}); rerr != nil {
					m.Status = apprelease.MEMBER_REMEDIATION_FAILED
					anyFailed = true
					continue
				}
				m.Status = apprelease.MEMBER_REMEDIATION_VERIFIED
				continue
			}
			m.Status = apprelease.MEMBER_REMEDIATION_SKIPPED
			continue
		}
		m.Status = apprelease.MEMBER_REMEDIATION_ROLLING
		deploy, err := sdSvc.RollbackDeployUnit(ctx, &servicedeploy.RollbackDeployUnitRequest{
			DeployUnitId:      baseline.DeployUnitId,
			ToServiceDeployId: baseline.Id,
			Reason: fmt.Sprintf(
				"auto_batch remediation=%s application_release=%s",
				rem.Id, rem.ApplicationReleaseId,
			),
			Namespace: rem.Namespace,
			CreateBy:  operator,
		})
		if err != nil {
			// 可能已有同基线回滚在飞/已成功：挂上部署 Id，交给读时对账，避免「部署成功、补救仍失败」
			if d := i.findBaselineRollbackDeploy(ctx, rem, m); d != nil {
				m.ServiceDeployId = d.Id
				if next, ok := memberStatusFromRollbackDeploy(d); ok {
					m.Status = next
					if next == apprelease.MEMBER_REMEDIATION_DONE || next == apprelease.MEMBER_REMEDIATION_ROLLING {
						continue
					}
				}
			}
			m.Status = apprelease.MEMBER_REMEDIATION_FAILED
			anyFailed = true
			continue
		}
		m.ServiceDeployId = deploy.Id
		if next, ok := memberStatusFromRollbackDeploy(deploy); ok {
			m.Status = next
		} else {
			m.Status = apprelease.MEMBER_REMEDIATION_ROLLING
		}
		if m.Status == apprelease.MEMBER_REMEDIATION_FAILED {
			anyFailed = true
		}
	}
	now := time.Now()
	rem.UpdateAt = &now
	// 有进行中成员时不要标 completed；等读时对账或办结
	allTerminal := true
	for _, m := range rem.Members {
		switch m.Status {
		case apprelease.MEMBER_REMEDIATION_DONE,
			apprelease.MEMBER_REMEDIATION_VERIFIED,
			apprelease.MEMBER_REMEDIATION_SKIPPED:
		case apprelease.MEMBER_REMEDIATION_FAILED:
			anyFailed = true
			allTerminal = false
		default:
			allTerminal = false
		}
	}
	if !anyFailed && allTerminal {
		rem.Status = apprelease.REMEDIATION_STATUS_COMPLETED
	}
	return i.saveRemediation(ctx, rem)
}

func remediationHasVersionDiff(ctx context.Context, namespace string, baseline *servicedeploy.ServiceDeploy) (bool, error) {
	if baseline == nil {
		return true, nil
	}
	// 多槽（金丝雀/蓝绿）时基线部署可能落在旁路槽；对账必须以接流槽线上制品为准。
	sid := strings.TrimSpace(baseline.ServiceId)
	env := strings.TrimSpace(baseline.EnvironmentId)
	want := strings.TrimSpace(baseline.ArtifactId)
	if sid != "" && env != "" && want != "" {
		live := liveArtifactID(ctx, deployunit.GetService(), servicedeploy.GetService(), namespace, sid, env)
		if live != "" {
			return live != want, nil
		}
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = baseline.DeployUnitId
	q.PageSize = 30
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil {
		return false, err
	}
	var current *servicedeploy.ServiceDeploy
	for _, item := range set.Items {
		if item != nil && item.Status.IsSelectableTarget() {
			current = item
			break
		}
	}
	if current == nil {
		return true, nil
	}
	if current.Id == baseline.Id {
		return false, nil
	}
	return servicedeploy.SnapshotDiffers(current, baseline), nil
}
