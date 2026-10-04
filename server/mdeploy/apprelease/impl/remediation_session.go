package impl

import (
	"context"
	"fmt"
	"strings"

	apprelease "github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// findRollableSessionForMember 找同服务×环境可办结后回滚的会话（优先本发版单）。
// 含：completed|rollback_failed；以及误标 rolled_back 但接流仍有 Diff 的本场会话（由 Rollback 内降级）。
func (i *ApplicationReleaseServiceImpl) findRollableSessionForMember(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	serviceID string,
) *releasesession.ReleaseSession {
	if rem == nil {
		return nil
	}
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return nil
	}
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = rem.Namespace
	q.ServiceId = serviceID
	q.EnvironmentId = rem.EnvironmentId
	q.PageSize = 30
	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil || set == nil {
		return nil
	}
	var best *releasesession.ReleaseSession
	arID := strings.TrimSpace(rem.ApplicationReleaseId)
	for _, s := range set.Items {
		if s == nil {
			continue
		}
		st := s.Status
		if !st.CanPostCompleteRollback() && st != releasesession.SESSION_STATUS_ROLLED_BACK {
			continue
		}
		if arID != "" && strings.TrimSpace(s.ApplicationReleaseId) != "" &&
			strings.TrimSpace(s.ApplicationReleaseId) != arID {
			continue
		}
		detail, err := releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: s.Id,
			Namespace:        rem.Namespace,
		})
		if err != nil || detail == nil {
			continue
		}
		if detail.Status == releasesession.SESSION_STATUS_ROLLED_BACK {
			// 残差 Diff 由 RollbackReleaseSession 降级；此处用补救侧接流 Diff 预判是否值得转调。
			if !memberSessionHasResidualDiff(ctx, rem, serviceID, detail) {
				continue
			}
		} else if !detail.RollbackAvailable {
			continue
		}
		if best == nil || detail.CreateAt.After(best.CreateAt) {
			best = detail
		}
	}
	return best
}

func memberSessionHasResidualDiff(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	serviceID string,
	sess *releasesession.ReleaseSession,
) bool {
	if rem == nil || sess == nil {
		return false
	}
	baselineID := strings.TrimSpace(sess.Progress.BaselineServiceDeployId)
	if baselineID == "" {
		for _, m := range rem.Members {
			if strings.TrimSpace(m.ServiceId) == strings.TrimSpace(serviceID) {
				baselineID = strings.TrimSpace(m.BaselineServiceDeployId)
				break
			}
		}
	}
	if baselineID == "" {
		return false
	}
	baseline, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: baselineID,
		Namespace:       rem.Namespace,
	})
	if err != nil || baseline == nil {
		return true
	}
	hasDiff, err := remediationHasVersionDiff(ctx, rem.Namespace, baseline)
	if err != nil {
		return true
	}
	return hasDiff
}

// tryRemediationViaSession 优先转调会话办结后回滚；命中则写成员态并返回 handled=true。
func (i *ApplicationReleaseServiceImpl) tryRemediationViaSession(
	ctx context.Context,
	rem *apprelease.ReleaseRemediation,
	member *apprelease.RemediationMember,
	operator string,
) (bool, error) {
	if rem == nil || member == nil {
		return false, nil
	}
	sess := i.findRollableSessionForMember(ctx, rem, member.ServiceId)
	if sess == nil {
		return false, nil
	}
	member.SessionId = sess.Id
	member.Status = apprelease.MEMBER_REMEDIATION_ROLLING
	out, err := releasesession.GetService().RollbackReleaseSession(ctx, &releasesession.RollbackReleaseSessionRequest{
		ReleaseSessionId: sess.Id,
		Namespace:        rem.Namespace,
		Operator:         operator,
		Remark:           fmt.Sprintf("remediation=%s application_release=%s", rem.Id, rem.ApplicationReleaseId),
	})
	if err != nil {
		if out != nil {
			member.SessionId = out.Id
			applySessionRollbackToMember(member, out)
		} else {
			member.Status = apprelease.MEMBER_REMEDIATION_FAILED
		}
		// 会话路径已接手（含残差 Diff 降级后仍失败）：禁止再掉单元路径堆新回滚部署。
		return true, err
	}
	applySessionRollbackToMember(member, out)
	return true, nil
}

func applySessionRollbackToMember(member *apprelease.RemediationMember, sess *releasesession.ReleaseSession) {
	if member == nil || sess == nil {
		return
	}
	member.SessionId = sess.Id
	switch sess.Status {
	case releasesession.SESSION_STATUS_ROLLED_BACK:
		member.Status = apprelease.MEMBER_REMEDIATION_DONE
	case releasesession.SESSION_STATUS_ROLLING_BACK:
		member.Status = apprelease.MEMBER_REMEDIATION_ROLLING
	case releasesession.SESSION_STATUS_ROLLBACK_FAILED:
		member.Status = apprelease.MEMBER_REMEDIATION_FAILED
	}
	for i := len(sess.Progress.DeployIds) - 1; i >= 0; i-- {
		id := strings.TrimSpace(sess.Progress.DeployIds[i])
		if id == "" {
			continue
		}
		member.ServiceDeployId = id
		break
	}
	if member.ServiceDeployId == "" {
		for i := len(sess.Deploys) - 1; i >= 0; i-- {
			d := sess.Deploys[i]
			if d == nil || d.EffectiveIntent() != servicedeploy.DEPLOY_INTENT_ROLLBACK {
				continue
			}
			member.ServiceDeployId = d.Id
			if next, ok := memberStatusFromRollbackDeploy(d); ok {
				member.Status = next
			}
			break
		}
	}
}
