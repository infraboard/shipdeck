package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
)

// provisionGrayValidationSlot 灰度阶段挂上已初始化的**持久**灰度白名单验证槽。
// 没有就停住，不按正式槽补建（验证槽归属发版单「初始化发布槽」，不在会话里偷偷造 ✗）。
//
// 命名说明（历史遗留）：`Progress.EphemeralGrayUnitId` 字段名带 Ephemeral，但实际存的是
// **持久**灰度槽 Id（会话级临时槽的自动创建尚未落地）。所以：
//   - 字段保留旧名（在 JSON 里，改名要迁移老数据，风险大于收益）；
//   - **形态判断一律以单元标签为准**（`deployunit.IsEphemeralGrayUnit`），绝不按字段名推断 ✗。
func (i *ReleaseSessionServiceImpl) provisionGrayValidationSlot(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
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
	sess.Progress.PhaseHint = "灰度白名单验证槽已就绪"
	sess.Message = "使用已初始化的灰度白名单验证槽"
	return i.saveSession(ctx, sess)
}
