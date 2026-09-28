package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

const scaleBlockedByActiveSession = "有进行中发布会话，请在会话里放量，或等办结后再改副本"

func unitHasActiveReleaseSession(ctx context.Context, unit *deployunit.DeployUnit) (bool, error) {
	if unit == nil || strings.TrimSpace(unit.Id) == "" {
		return false, nil
	}
	svc := releasesession.GetService()
	q := releasesession.NewQueryReleaseSessionRequest()
	q.Namespace = unit.Namespace
	q.DeployUnitId = unit.Id
	q.ActiveOnly = true
	q.PageSize = 8
	set, err := svc.QueryReleaseSession(ctx, q)
	if err != nil {
		return false, err
	}
	if set != nil && len(set.Items) > 0 {
		return true, nil
	}
	lane := strings.TrimSpace(unit.LaneId)
	if lane == "" || strings.TrimSpace(unit.ServiceId) == "" || strings.TrimSpace(unit.EnvironmentId) == "" {
		return false, nil
	}
	q2 := releasesession.NewQueryReleaseSessionRequest()
	q2.Namespace = unit.Namespace
	q2.LaneId = lane
	q2.ServiceId = unit.ServiceId
	q2.EnvironmentId = unit.EnvironmentId
	q2.ActiveOnly = true
	q2.PageSize = 8
	set2, err := svc.QueryReleaseSession(ctx, q2)
	if err != nil {
		return false, err
	}
	return set2 != nil && len(set2.Items) > 0, nil
}

func disableScaleDuringActiveSession(items []instanceops.ActionItem, active bool) []instanceops.ActionItem {
	if !active {
		return items
	}
	for i := range items {
		if items[i].Action != instanceops.ActionScale || items[i].Disabled {
			continue
		}
		items[i].Disabled = true
		items[i].Reason = scaleBlockedByActiveSession
	}
	return items
}
