package impl

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// syncBindingSessionFromPhases 阶段成员已有会话时，把空的 binding.session_id 补上（只改内存响应，不落库），
// 避免前端只读 bindings 时误显示「未开」。
func syncBindingSessionFromPhases(rel *apprelease.ApplicationRelease) {
	if rel == nil {
		return
	}
	for si := range rel.Stages {
		st := &rel.Stages[si]
		if len(st.Phases) == 0 {
			continue
		}
		bySvc := map[string]string{}
		for _, ph := range st.Phases {
			for _, m := range ph.Members {
				svc := strings.TrimSpace(m.ServiceId)
				sid := strings.TrimSpace(m.SessionId)
				if svc == "" || sid == "" {
					continue
				}
				bySvc[svc] = sid
			}
		}
		if len(bySvc) == 0 {
			continue
		}
		for bi := range st.Bindings {
			svc := strings.TrimSpace(st.Bindings[bi].ServiceId)
			if strings.TrimSpace(st.Bindings[bi].SessionId) != "" {
				continue
			}
			if sid := bySvc[svc]; sid != "" {
				st.Bindings[bi].SessionId = sid
			}
		}
	}
}

// findActiveSessionOnLane 泳道+服务+环境上的进行中会话（并发锁同口径）。
func findActiveSessionOnLane(
	ctx context.Context,
	namespace, serviceID, environmentID, laneID string,
) (*releasesession.ReleaseSession, error) {
	laneID = strings.TrimSpace(laneID)
	serviceID = strings.TrimSpace(serviceID)
	environmentID = strings.TrimSpace(environmentID)
	if laneID == "" || serviceID == "" || environmentID == "" {
		return nil, nil
	}
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = strings.TrimSpace(namespace)
	q.ServiceId = serviceID
	q.EnvironmentId = environmentID
	q.LaneId = laneID
	q.ActiveOnly = true
	q.PageSize = 5
	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return nil, nil
	}
	return set.Items[0], nil
}

// listActiveSessionsForEnv 某环境进行中会话（水合成员行用）。
func listActiveSessionsForEnv(
	ctx context.Context,
	namespace, environmentID string,
) ([]*releasesession.ReleaseSession, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil, nil
	}
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = strings.TrimSpace(namespace)
	q.EnvironmentId = environmentID
	q.ActiveOnly = true
	q.PageSize = 100
	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	return set.Items, nil
}

func shortSessionID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// resolveLaneOccupant 开执行前看泳道占用：同单则复用；其它发版单/孤儿则 Conflict。
func resolveLaneOccupant(
	rel *apprelease.ApplicationRelease,
	active *releasesession.ReleaseSession,
) (adopt bool, err error) {
	if active == nil || rel == nil {
		return false, nil
	}
	owner := strings.TrimSpace(active.ApplicationReleaseId)
	if owner == "" || owner == rel.Id {
		return true, nil
	}
	return false, exception.NewConflict(
		"泳道 %s 上已有进行中的会话 %s（属于其它发版单）。请先到该会话办结或取消，再点「去发布」",
		strings.TrimSpace(active.LaneId), shortSessionID(active.Id),
	)
}

// overlayActiveMemberSessions 绑定未挂 session_id 时，把本单进行中的会话补到成员行，
// 避免 UI「未开/去发布」与泳道锁冲突。
func overlayActiveMemberSessions(
	rel *apprelease.ApplicationRelease,
	views []apprelease.MemberExecutionView,
	activeByStage map[string][]*releasesession.ReleaseSession,
	sessionSnaps map[string]apprelease.SessionExecSnap,
) []apprelease.MemberExecutionView {
	if rel == nil || len(views) == 0 || len(activeByStage) == 0 {
		return views
	}
	for i := range views {
		v := &views[i]
		if strings.TrimSpace(v.SessionId) != "" {
			if snap, ok := sessionSnaps[v.SessionId]; ok {
				st := strings.ToLower(strings.TrimSpace(snap.Status))
				if st != "" && st != string(releasesession.SESSION_STATUS_COMPLETED) &&
					st != string(releasesession.SESSION_STATUS_CANCELLED) &&
					st != string(releasesession.SESSION_STATUS_FAILED) &&
					st != string(releasesession.SESSION_STATUS_ROLLED_BACK) {
					continue // 已有活跃绑定
				}
			} else {
				continue
			}
		}
		list := activeByStage[v.StageKey]
		if len(list) == 0 {
			continue
		}
		svc := strings.TrimSpace(v.ServiceId)
		var pick *releasesession.ReleaseSession
		for _, sess := range list {
			if sess == nil || strings.TrimSpace(sess.ServiceId) != svc {
				continue
			}
			owner := strings.TrimSpace(sess.ApplicationReleaseId)
			if owner != "" && owner != rel.Id {
				continue
			}
			if v.ReleasePhase != "" &&
				strings.TrimSpace(sess.ReleasePhase) != "" &&
				!strings.EqualFold(sess.ReleasePhase, v.ReleasePhase) {
				continue
			}
			pick = sess
			break
		}
		if pick == nil {
			continue
		}
		v.SessionId = pick.Id
		if snap, ok := sessionSnaps[pick.Id]; ok {
			v.SessionType = snap.Type
			v.SessionStatus = snap.Status
			v.SessionVerified = snap.Verified
			v.PhaseHint = snap.PhaseHint
			v.FinishedPhases = append([]string(nil), snap.FinishedPhases...)
			v.WhitelistApplied = snap.WhitelistApplied
			v.PhaseDeployCount = snap.DeployCount
			v.CanaryWeight = snap.CanaryWeight
			v.ActiveSlotRole = snap.ActiveSlotRole
			if v.ProgramId == "" {
				v.ProgramId = snap.ProgramId
			}
			if v.ReleasePhase == "" {
				v.ReleasePhase = snap.CurrentPhase
			}
		}
	}
	return views
}
