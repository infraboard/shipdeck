package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ReleaseSessionServiceImpl) assertCanCompleteSession(ctx context.Context, sess *releasesession.ReleaseSession) error {
	if sess == nil {
		return exception.NewBadRequest("session is required")
	}
	rows := make([]*servicedeploy.ServiceDeploy, 0, len(sess.Progress.DeployIds))
	for _, id := range sess.Progress.DeployIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		dep, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: id,
			Namespace:       sess.Namespace,
		})
		if err != nil || dep == nil {
			continue
		}
		rows = append(rows, dep)
	}
	// 只认"该单元的最新一条记录是否仍是失败态"：
	// 重试并成功之后，历史那条失败记录已被取代，不能再把会话永久钉死（详见 BlockingFailedDeploys）。
	if blockers := servicedeploy.BlockingFailedDeploys(rows); len(blockers) > 0 {
		blocker := blockers[0]
		return exception.NewBadRequest(
			"部署单元「%s」的最新部署仍是失败态：%s。请重试部署把它拉起来（重试成功后这条历史失败记录不再阻塞办结）；确实不再发布才标记发布会话为失败",
			i.deployUnitLabel(ctx, sess.Namespace, blocker.DeployUnitId), failedDeployReason(blocker),
		)
	}
	if sess.SessionType == releasesession.SESSION_BLUE_GREEN {
		if err := i.assertBlueGreenMigrationReady(ctx, sess); err != nil {
			return err
		}
	}
	return nil
}

// deployUnitLabel 报错要报"人能认的名字"，而不是 UUID 或空字符串（否则用户不知道去重试哪个单元）。
func (i *ReleaseSessionServiceImpl) deployUnitLabel(ctx context.Context, namespace, unitID string) string {
	unitID = strings.TrimSpace(unitID)
	if unitID == "" {
		return "（未知单元）"
	}
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil || unit == nil || strings.TrimSpace(unit.Name) == "" {
		return unitID
	}
	return unit.Name
}

func failedDeployReason(dep *servicedeploy.ServiceDeploy) string {
	if dep == nil {
		return "部署未成功"
	}
	if msg := strings.TrimSpace(dep.Message); msg != "" {
		return msg
	}
	return "部署未成功"
}

func (i *ReleaseSessionServiceImpl) assertPrePhaseReady(ctx context.Context, sess *releasesession.ReleaseSession) error {
	if sess == nil {
		return exception.NewBadRequest("预发槽还没就绪")
	}
	sawSuccess := false
	for _, id := range sess.Progress.DeployIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		dep, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: id,
			Namespace:       sess.Namespace,
		})
		if err != nil || dep == nil {
			continue
		}
		if dep.Status == servicedeploy.DEPLOY_STATUS_SUCCESS {
			sawSuccess = true
			break
		}
	}
	if releasesession.PreSlotReady(sawSuccess, preUnitArtifactID(ctx, sess), sess.ArtifactId) {
		return nil
	}
	return exception.NewBadRequest("预发槽还没就绪")
}

func preUnitArtifactID(ctx context.Context, sess *releasesession.ReleaseSession) string {
	unitID := strings.TrimSpace(sess.DeployUnitId)
	if unitID == "" {
		return ""
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = sess.Namespace
	q.DeployUnitId = unitID
	q.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
	q.PageSize = 1
	if set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q); err == nil && set != nil && len(set.Items) > 0 && set.Items[0] != nil {
		if id := strings.TrimSpace(set.Items[0].ArtifactId); id != "" {
			return id
		}
	}
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = sess.Namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil || unit == nil {
		return ""
	}
	return strings.TrimSpace(unit.WorkloadSpec.ArtifactId)
}

// assertBlueGreenMigrationReady 办结前：主侧应已缩空且对侧有 Ready，或 active 已在对侧。
func (i *ReleaseSessionServiceImpl) assertBlueGreenMigrationReady(ctx context.Context, sess *releasesession.ReleaseSession) error {
	units, err := i.listLaneUnits(ctx, sess)
	if err != nil {
		return err
	}
	if len(units) == 0 {
		return nil
	}
	releasesession.EnsureBaselinePrimary(sess, units)
	hint := releasesession.CapacityPrimaryHint(sess)
	primary, opposite := mtraffic.PickBlueGreenSides(units, hint, "")
	if primary == nil || opposite == nil {
		return nil
	}
	active := strings.TrimSpace(sess.Progress.ActiveSlotRole)
	onOpposite := active != "" && active == string(opposite.SlotRole)
	priEmpty := primary.DesiredReplicas <= 0 && primary.ReadyReplicas <= 0
	oppReady := opposite.ReadyReplicas > 0
	if priEmpty && oppReady {
		return nil
	}
	if onOpposite && opposite.ReadyReplicas > 0 && primary.DesiredReplicas <= 0 {
		return nil
	}
	if !onOpposite && active == "" {
		return exception.NewBadRequest("蓝绿办结前需主侧缩到 0 且对侧 Ready>0（副本驱动权重会切到对侧），或纠偏切流后再发布成功")
	}
	if primary.DesiredReplicas > 0 || primary.ReadyReplicas > 0 {
		return exception.NewBadRequest(
			"蓝绿分批尚未迁完：主侧「%s」仍有容量 desired=%d ready=%d。请先缩主侧到 0 后再发布成功",
			primary.Name, primary.DesiredReplicas, primary.ReadyReplicas,
		)
	}
	if opposite.ReadyReplicas <= 0 {
		return exception.NewBadRequest("蓝绿办结前对侧尚无 Ready 实例，请先对侧 +N 并等待就绪")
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
	active := releasesession.ActiveStatusStrings()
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
