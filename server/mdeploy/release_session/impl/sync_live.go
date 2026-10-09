package impl

import (
	"context"
	"strconv"
	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/exception"
)

// actionSyncLive 会话页自动刷新的统一同步入口：
// 1) 本场未终态子部署 SyncServiceDeploy（原生/流水线进度）
// 2) 蓝绿：纠偏 Desired→集群 + 采 Ready + 按 Ready 写权重（部分失败 soft-fail，不阻断整次）
// 3) 其它类型：对本场部署单元采一次实例运行态
// 手动「同步运行态 / 同步部署」仍可作为兜底；自动轮询只调本动作。
// 无实质变化时不改 Message/LastAction，避免每 5s 写库噪声。
func (i *ReleaseSessionServiceImpl) actionSyncLive(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil {
		return exception.NewBadRequest("session is required")
	}
	if !sess.Status.IsActive() {
		return exception.NewBadRequest("会话已结束，无需同步现场")
	}

	var notes []string
	syncedDeploys := i.syncSessionDeploys(ctx, sess)
	if syncedDeploys > 0 {
		notes = append(notes, "子部署 "+strconv.Itoa(syncedDeploys)+" 条")
	}

	switch sess.SessionType {
	case releasesession.SESSION_BLUE_GREEN:
		if errs := i.syncBlueGreenRuntimeOnce(ctx, sess, operator); len(errs) > 0 {
			i.log.Warn().Strs("errs", errs).Str("session_id", sess.Id).Msg("sync_live blue_green partial failure")
			notes = append(notes, "蓝绿运行态部分失败："+strings.Join(errs, "; "))
		} else {
			notes = append(notes, "蓝绿运行态与权重")
		}
	case releasesession.SESSION_SLOT_ROLLOUT:
		// 灰度（A/B 双槽）：同步两侧单元实例 Ready，权重由放量动作驱动、不在这里纠偏。
		if errs := i.syncLaneUnitInstances(ctx, sess, operator); len(errs) > 0 {
			i.log.Warn().Strs("errs", errs).Str("session_id", sess.Id).Msg("sync_live slot_rollout partial failure")
			notes = append(notes, "灰度白名单验证槽运行态部分失败："+strings.Join(errs, "; "))
		} else {
			notes = append(notes, "灰度白名单验证单元运行态")
		}
	default:
		if unitID := strings.TrimSpace(sess.DeployUnitId); unitID != "" {
			if _, err := serviceinstance.GetService().SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
				DeployUnitId: unitID,
				Namespace:    sess.Namespace,
				Operator:     operator,
			}); err != nil {
				i.log.Warn().Err(err).Str("unit_id", unitID).Msg("sync_live unit instances failed")
				notes = append(notes, "单元实例同步失败")
			} else {
				notes = append(notes, "单元实例")
			}
		}
	}

	msg := "现场已同步（无待推进的子部署或运行态变化）"
	if len(notes) > 0 {
		msg = "现场已同步：" + strings.Join(notes, "；")
	}

	refreshed, _ := i.getByID(ctx, sess.Id, sess.Namespace)
	if refreshed == nil {
		return nil
	}
	last := string(releasesession.ACTION_SYNC_LIVE)
	if refreshed.Progress.LastAction == last && refreshed.Message == msg {
		return nil
	}
	refreshed.Progress.LastAction = last
	refreshed.Message = msg
	_ = i.saveSession(ctx, refreshed)
	return nil
}

func (i *ReleaseSessionServiceImpl) syncSessionDeploys(ctx context.Context, sess *releasesession.ReleaseSession) int {
	if sess == nil {
		return 0
	}
	sdSvc := servicedeploy.GetService()
	if sdSvc == nil {
		return 0
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = sess.Namespace
	q.ReleaseSessionId = sess.Id
	if q.PageRequest != nil {
		q.PageSize = 100
	}
	set, err := sdSvc.QueryServiceDeploy(ctx, q)
	if err != nil || set == nil {
		return 0
	}
	n := 0
	for _, d := range set.Items {
		if d == nil || d.Status.IsTerminal() {
			continue
		}
		if _, serr := sdSvc.SyncServiceDeploy(ctx, &servicedeploy.SyncServiceDeployRequest{
			ServiceDeployId: d.Id,
			Namespace:       sess.Namespace,
		}); serr != nil {
			i.log.Warn().Err(serr).Str("deploy_id", d.Id).Msg("sync_live deploy failed")
			continue
		}
		n++
	}
	return n
}
