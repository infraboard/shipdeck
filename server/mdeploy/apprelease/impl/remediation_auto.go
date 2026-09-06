package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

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
		m.Status = apprelease.MEMBER_REMEDIATION_ROLLING
		deploy, err := sdSvc.RollbackServiceDeploy(ctx, &servicedeploy.RollbackServiceDeployRequest{
			FromServiceDeployId: m.BaselineServiceDeployId,
			Namespace:           rem.Namespace,
			CreateBy:            operator,
			Remark: fmt.Sprintf(
				"auto_batch remediation=%s application_release=%s",
				rem.Id, rem.ApplicationReleaseId,
			),
		})
		if err != nil {
			m.Status = apprelease.MEMBER_REMEDIATION_FAILED
			anyFailed = true
			continue
		}
		m.ServiceDeployId = deploy.Id
		m.Status = apprelease.MEMBER_REMEDIATION_DONE
	}
	now := time.Now()
	rem.UpdateAt = &now
	if !anyFailed {
		rem.Status = apprelease.REMEDIATION_STATUS_COMPLETED
	}
	return i.saveRemediation(ctx, rem)
}
