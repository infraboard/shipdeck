package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// 正式方式（发布类型）由**正式槽的部署单元档案**决定，不是"到了生产再选"。
//
// 全仓库只有这一处把「部署单元档案 → 正式方式」推断出来 ✓：
//   - 开会话时写入（CreateReleaseSession）；
//   - 进正式前补齐（session_phase_advance 的推进路径）；
//   - 读时自愈历史会话（enrichSessionDetail）。
//
// 档案不明确（例如生产上的 gray 档案、multi_slot 未声明放量方式）时返回 ok=false，
// 这时才保留"进正式后显式选一次"的旧路径（assignUnsetFormalMode）。

// fillFormalModeFromUnits 按正式槽部署单元档案补会话的正式方式。只在还没定、且正式槽存在时写。
// 返回是否改动了会话（调用方决定要不要落库）。
func (i *ReleaseSessionServiceImpl) fillFormalModeFromUnits(ctx context.Context, sess *releasesession.ReleaseSession) bool {
	if sess == nil || releasesession.FormalModeChosen(sess.Progress.FormalSessionType) {
		return false
	}
	mode, ok := i.inferFormalModeFromServiceUnits(ctx, sess.Namespace, sess.ServiceId, sess.EnvironmentId)
	if !ok {
		return false
	}
	sess.Progress.FormalSessionType = mode
	if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), string(apprelease.RELEASE_PHASE_FORMAL)) {
		return true
	}
	// 正式阶段：会话类型就是正式方式。老会话此前被清空成 ""（并留下"还未选择"提示），这里一并纠正。
	if !releasesession.FormalModeChosen(string(sess.SessionType)) {
		sess.SessionType = releasesession.SESSION_TYPE(mode)
	}
	if strings.TrimSpace(sess.Progress.PhaseHint) == releasesession.MessageFormalModeUnset {
		sess.Message = releasesession.MessageEnteredFormal
		sess.Progress.PhaseHint = sess.Message
	}
	return true
}

// inferFormalModeFromServiceUnits 按服务在某环境的正式槽档案推断正式方式。档案不明确时 ok=false。
//
// 用 PickServingUnit：它跳过预发/灰度槽，只认正式槽——正式方式不能拿预发槽（pre_release）的
// 档案去猜，否则会永远推成 direct。
func (i *ReleaseSessionServiceImpl) inferFormalModeFromServiceUnits(ctx context.Context, namespace, serviceID, environmentID string) (string, bool) {
	units, err := i.queryServiceUnits(ctx, namespace, serviceID, environmentID)
	if err != nil || len(units) == 0 {
		return "", false
	}
	serving := deployunit.PickServingUnit(units)
	if serving == nil {
		return "", false
	}
	return apprelease.InferFormalSessionType(
		apprelease.OpenSessionArchive{
			ReleaseShape:        string(serving.ReleaseShape),
			Platform:            string(serving.Platform),
			Kind:                string(serving.Kind),
			IntendedSessionType: serving.IntendedSessionType,
		},
		environmentTypeOf(ctx, environmentID),
	)
}

// environmentTypeOf 环境类型；取不到返回空（非生产默认直发的分支就不会误命中）。
func environmentTypeOf(ctx context.Context, environmentID string) string {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return ""
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
	if err != nil || env == nil {
		return ""
	}
	return string(env.Type)
}
