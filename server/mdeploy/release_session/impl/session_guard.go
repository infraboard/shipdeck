package impl

import (
	"context"
	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ReleaseSessionServiceImpl) assertCanCompleteSession(ctx context.Context, sess *releasesession.ReleaseSession) error {
	if sess == nil {
		return exception.NewBadRequest("session is required")
	}
	for _, id := range sess.Progress.DeployIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		dep, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: id,
			Namespace:       sess.Namespace,
		})
		if err != nil {
			continue
		}
		if dep.Status == servicedeploy.DEPLOY_STATUS_FAILED {
			return exception.NewBadRequest("存在失败的部署记录，请先重试部署，或标记发布会话为失败")
		}
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) assertNoActiveSessionOnServiceScope(
	ctx context.Context,
	namespace, serviceID, environmentID string,
	sessionType releasesession.SESSION_TYPE,
	laneID, deployUnitID string,
) error {
	if strings.TrimSpace(laneID) != "" || strings.TrimSpace(deployUnitID) != "" {
		return nil
	}
	if sessionType != releasesession.SESSION_DIRECT {
		return nil
	}
	serviceID = strings.TrimSpace(serviceID)
	environmentID = strings.TrimSpace(environmentID)
	if serviceID == "" || environmentID == "" {
		return nil
	}
	active := []string{
		string(releasesession.SESSION_STATUS_OPEN),
		string(releasesession.SESSION_STATUS_AWAITING_USER),
	}
	var count int64
	q := datasource.DBFromCtx(ctx).Model(&releasesession.ReleaseSession{}).
		Where("service_id = ? AND environment_id = ? AND session_type = ?", serviceID, environmentID, sessionType).
		Where("(lane_id = '' OR lane_id IS NULL)").
		Where("(deploy_unit_id = '' OR deploy_unit_id IS NULL)").
		Where("status IN ?", active)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("service %s in environment %s already has an active direct release session; complete or fail the existing session first", serviceID, environmentID)
	}
	return nil
}
