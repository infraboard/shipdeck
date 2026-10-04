package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/http/request"
)

// refreshUnitSnapshots 采集当前会话相关单元写入 progress（内存）；调用方负责 save。
func (i *ReleaseSessionServiceImpl) refreshUnitSnapshots(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	units, err := i.collectSessionUnits(ctx, sess)
	if err != nil || len(units) == 0 {
		return
	}
	now := time.Now()
	snaps := make([]releasesession.UnitSnapshot, 0, len(units))
	for _, u := range units {
		if u == nil || strings.TrimSpace(u.Id) == "" {
			continue
		}
		snap := releasesession.UnitSnapshot{
			DeployUnitId: u.Id,
			Name:         u.Name,
			SlotRole:     string(u.SlotRole),
			ReleaseShape: string(u.ReleaseShape),
			Phase:        string(u.Phase),
			Status:       string(u.Status),
			LaneId:       u.LaneId,
			Ephemeral:    deployunit.IsEphemeralGrayUnit(u),
			CapturedAt:   now,
		}
		if u.TrafficBinding != nil {
			snap.IsActive = u.TrafficBinding.IsActive
			snap.BackendRef = strings.TrimSpace(u.TrafficBinding.BackendRef)
		}
		snaps = append(snaps, snap)
	}
	if len(snaps) > 0 {
		sess.Progress.UnitSnapshots = snaps
	}
}

func (i *ReleaseSessionServiceImpl) collectSessionUnits(ctx context.Context, sess *releasesession.ReleaseSession) ([]*deployunit.DeployUnit, error) {
	if sess == nil {
		return nil, nil
	}
	seen := map[string]struct{}{}
	out := make([]*deployunit.DeployUnit, 0, 8)
	add := func(u *deployunit.DeployUnit) {
		if u == nil || strings.TrimSpace(u.Id) == "" {
			return
		}
		if _, ok := seen[u.Id]; ok {
			return
		}
		seen[u.Id] = struct{}{}
		out = append(out, u)
	}
	loadByID := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		desc := deployunit.NewDescribeDeployUnitRequest(id)
		desc.Namespace = sess.Namespace
		u, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
		if err == nil {
			add(u)
		}
	}

	loadByID(sess.DeployUnitId)
	laneUnits, err := i.listLaneUnits(ctx, sess)
	if err != nil {
		return out, err
	}
	for _, u := range laneUnits {
		add(u)
	}
	loadByID(sess.Progress.EphemeralGrayUnitId)
	if sessionHasWavePhases(sess) {
		wave, werr := i.listServiceEnvUnits(ctx, sess)
		if werr != nil {
			return out, werr
		}
		for _, u := range wave {
			if waveAssociatedUnit(u) {
				add(u)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := deployunit.WaveDisplayRank(out[i]), deployunit.WaveDisplayRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return strings.TrimSpace(out[i].Name) < strings.TrimSpace(out[j].Name)
	})
	return out, nil
}

func sessionHasWavePhases(sess *releasesession.ReleaseSession) bool {
	if sess == nil {
		return false
	}
	for _, p := range sess.Progress.RequiredPhases {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "pre", "gray":
			return true
		}
	}
	return false
}

func waveAssociatedUnit(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	if deployunit.IsPreReleaseUnit(u) || deployunit.IsGrayUnit(u) {
		return true
	}
	switch u.ReleaseShape {
	case deployunit.SHAPE_SINGLE, deployunit.SHAPE_BLUE_GREEN, deployunit.SHAPE_MULTI_SLOT:
		return true
	default:
		return false
	}
}

func (i *ReleaseSessionServiceImpl) listServiceEnvUnits(ctx context.Context, sess *releasesession.ReleaseSession) ([]*deployunit.DeployUnit, error) {
	if sess == nil {
		return nil, nil
	}
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = sess.Namespace
	req.ServiceId = sess.ServiceId
	req.EnvironmentId = sess.EnvironmentId
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	return set.Items, nil
}

// hydrateVisibility Describe 时水合流量账本与子部署，便于办结后过程可见。
func (i *ReleaseSessionServiceImpl) hydrateVisibility(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	i.hydrateTrafficOps(ctx, sess)
	i.hydrateDeploys(ctx, sess)
	// 旧会话无快照时，尽力从仍存活的单元补采；办结态写回 progress，避免下次仍空
	hadSnaps := len(sess.Progress.UnitSnapshots) > 0
	if !hadSnaps {
		i.refreshUnitSnapshots(ctx, sess)
		if !sess.Status.IsActive() && len(sess.Progress.UnitSnapshots) > 0 {
			if err := i.saveSession(ctx, sess); err != nil && i.log != nil {
				i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("persist backfilled unit_snapshots failed")
			}
		}
	}
}

func (i *ReleaseSessionServiceImpl) hydrateTrafficOps(ctx context.Context, sess *releasesession.ReleaseSession) {
	req := &mtraffic.QueryTrafficOpRequest{
		Namespace:        sess.Namespace,
		ReleaseSessionId: sess.Id,
		Page:             request.NewPageRequest(200, 1),
	}
	set, err := mtraffic.GetService().QueryTrafficOp(ctx, req)
	if err != nil || set == nil {
		return
	}
	sess.TrafficOps = set.Items
	if len(sess.Progress.TrafficOpIds) == 0 && len(set.Items) > 0 {
		ids := make([]string, 0, len(set.Items))
		for _, op := range set.Items {
			if op != nil && op.Id != "" {
				ids = append(ids, op.Id)
			}
		}
		sess.Progress.TrafficOpIds = ids
	}
}

func (i *ReleaseSessionServiceImpl) hydrateDeploys(ctx context.Context, sess *releasesession.ReleaseSession) {
	req := servicedeploy.NewQueryServiceDeployRequest()
	req.Namespace = sess.Namespace
	req.ReleaseSessionId = sess.Id
	req.PageSize = 200
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, req)
	if err == nil && set != nil && len(set.Items) > 0 {
		sess.Deploys = set.Items
		if len(sess.Progress.DeployIds) == 0 {
			ids := make([]string, 0, len(set.Items))
			for _, d := range set.Items {
				if d != nil && d.Id != "" {
					ids = append(ids, d.Id)
				}
			}
			sess.Progress.DeployIds = ids
		}
		return
	}
	// fallback: progress.deploy_ids 逐条 Describe
	ids := sess.Progress.DeployIds
	if len(ids) == 0 {
		return
	}
	out := make([]*servicedeploy.ServiceDeploy, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		d, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: id,
			Namespace:       sess.Namespace,
		})
		if err != nil || d == nil {
			continue
		}
		out = append(out, d)
	}
	sess.Deploys = out
}
