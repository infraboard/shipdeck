package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

// provisionEphemeralGrayUnit 灰度阶段挂上已初始化的持久灰度槽。没有则停住，不按正式槽补建。办结只撤白名单，不删槽。
func (i *ReleaseSessionServiceImpl) provisionEphemeralGrayUnit(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil || sess.SessionType != releasesession.SESSION_GRAY {
		return nil
	}
	if strings.TrimSpace(sess.Progress.EphemeralGrayUnitId) != "" {
		return nil
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = sess.Namespace
	q.ServiceId = sess.ServiceId
	q.EnvironmentId = sess.EnvironmentId
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return err
	}
	var units []*deployunit.DeployUnit
	if set != nil {
		units = set.Items
	}
	existing := deployunit.FindGrayUnit(units)
	if existing == nil {
		return exception.NewBadRequest("没有灰度槽。请先在发版单点「初始化发布槽」")
	}
	sess.Progress.EphemeralGrayUnitId = existing.Id
	sess.Progress.PhaseHint = "灰度槽已就绪"
	sess.Message = "使用已初始化的灰度槽"
	return i.saveSession(ctx, sess)
}

// ReleaseHeldGrayUnit 发版单打开下一阶段时，撤掉灰度阶段办结后仍留着的白名单。持久灰度槽不删。
func (i *ReleaseSessionServiceImpl) ReleaseHeldGrayUnit(ctx context.Context, namespace, sessionID, operator string) error {
	sess, err := i.getByID(ctx, sessionID, namespace)
	if err != nil || sess == nil {
		return err
	}
	if strings.TrimSpace(sess.Progress.EphemeralGrayUnitId) == "" {
		return nil
	}
	if err := i.releaseEphemeralGrayUnit(ctx, sess, operator); err != nil {
		return err
	}
	return i.saveSession(ctx, sess)
}

// releaseEphemeralGrayUnit 撤灰度旁路；仅会话级临时单元才删除。失败时保留 EphemeralGrayUnitId 便于重试。
func (i *ReleaseSessionServiceImpl) releaseEphemeralGrayUnit(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil {
		return nil
	}
	unitID := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId)
	if unitID == "" {
		return nil
	}
	if err := mtraffic.GetService().ReleaseGray(ctx, &mtraffic.ReleaseGrayRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		GrayDeployUnitId: unitID,
	}); err != nil {
		return exception.NewInternalServerError("释放灰度路由失败（已保留灰度单元 Id，可重试办结/取消）: %v", err)
	}
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = sess.Namespace
	unit, _ := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if deployunit.IsEphemeralGrayUnit(unit) {
		if _, err := deployunit.GetService().DeleteDeployUnit(ctx, &deployunit.DeleteDeployUnitRequest{
			DeployUnitId: unitID,
			Namespace:    sess.Namespace,
			Operator:     operator,
		}); err != nil {
			return exception.NewInternalServerError("删除临时灰度单元失败（网关旁路已释放，单元 Id 仍保留）: %v", err)
		}
	}
	sess.Progress.EphemeralGrayUnitId = ""
	return nil
}
