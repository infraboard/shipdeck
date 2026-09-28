package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/artifact"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *ApplicationReleaseServiceImpl) VisibleEnvironments(ctx context.Context, in *apprelease.VisibleEnvironmentsRequest) (*apprelease.VisibleEnvironmentSet, error) {
	ns := ""
	if in != nil {
		ns = strings.TrimSpace(in.Namespace)
	}
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	q := environment.NewQueryEnvironmentRequest()
	q.Namespace = ns
	q.Status = environment.STATUS_ACTIVE
	q.PageSize = 200
	set, err := environment.GetService().QueryEnvironment(ctx, q)
	if err != nil {
		return nil, err
	}
	out := &apprelease.VisibleEnvironmentSet{Items: []apprelease.VisibleEnvironment{}}
	artSvc := artifact.GetService()
	for _, env := range set.Items {
		if env == nil {
			continue
		}
		item := apprelease.VisibleEnvironment{
			Id:              env.Id,
			Name:            env.Name,
			DisplayName:     env.DisplayName,
			EnvType:         string(env.Type),
			RequireApproval: env.RequireApproval,
			OnFail:          "warn",
		}
		if artSvc != nil {
			if qs, qerr := artSvc.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{
				EnvironmentId: env.Id,
				Namespace:     ns,
			}); qerr == nil && qs != nil {
				item.GateEnabled = qs.GateEnabled
				item.OnFail = string(qs.OnFail)
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func (i *ApplicationReleaseServiceImpl) CDReadiness(ctx context.Context, in *apprelease.CDReadinessRequest) (*apprelease.CDReadinessSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(in.Namespace)
	appID := strings.TrimSpace(in.ApplicationId)
	if ns == "" || appID == "" {
		return nil, exception.NewBadRequest("namespace and application_id are required")
	}

	svcReq := application.NewQueryServiceRequest(appID)
	svcReq.Namespace = ns
	svcReq.PageSize = 200
	svcs, err := application.GetService().QueryService(ctx, svcReq)
	if err != nil {
		return nil, err
	}

	envs, err := i.VisibleEnvironments(ctx, &apprelease.VisibleEnvironmentsRequest{Namespace: ns})
	if err != nil {
		return nil, err
	}
	filterEnv := strings.TrimSpace(in.EnvironmentId)
	filterSvc := strings.TrimSpace(in.ServiceId)
	duSvc := deployunit.GetService()
	artSvc := artifact.GetService()
	out := &apprelease.CDReadinessSet{Items: []apprelease.CDReadinessRow{}}

	pendingAdmission := map[string]bool{}
	qrel := apprelease.NewQueryApplicationReleaseRequest()
	qrel.Namespace = ns
	qrel.ApplicationId = appID
	qrel.Status = []apprelease.RELEASE_STATUS{apprelease.RELEASE_STATUS_IN_PROGRESS}
	qrel.PageSize = 50
	if relSet, rerr := i.QueryApplicationRelease(ctx, qrel); rerr == nil && relSet != nil {
		for _, rel := range relSet.Items {
			if rel == nil {
				continue
			}
			for _, st := range rel.Stages {
				if st.Admission == apprelease.ADMISSION_PENDING {
					pendingAdmission[st.EnvironmentId] = true
				}
			}
		}
	}

	for _, svc := range svcs.Items {
		if svc == nil {
			continue
		}
		if filterSvc != "" && svc.Id != filterSvc {
			continue
		}
		for _, env := range envs.Items {
			if filterEnv != "" && env.Id != filterEnv {
				continue
			}
			q := deployunit.NewQueryDeployUnitRequest()
			q.Namespace = ns
			q.ServiceId = svc.Id
			q.EnvironmentId = env.Id
			q.PageSize = 50
			uset, qerr := duSvc.QueryDeployUnit(ctx, q)
			if qerr != nil {
				return nil, qerr
			}
			snap := apprelease.CDReadinessSnapshot{}
			if uset != nil {
				for _, u := range uset.Items {
					if u == nil {
						continue
					}
					complete := true
					if u.LaneIntegrity != nil {
						complete = u.LaneIntegrity.Complete
					}
					snap.Units = append(snap.Units, apprelease.CDUnitBrief{
						Id:        u.Id,
						Name:      u.Name,
						Shape:     string(u.ReleaseShape),
						Slot:      string(u.SlotRole),
						Lane:      u.LaneId,
						Integrity: complete,
					})
					snap.Shape = string(u.ReleaseShape)
					snap.IntendedSessionType = u.IntendedSessionType
					if u.LaneIntegrity != nil {
						snap.LaneComplete = u.LaneIntegrity.Complete
					} else if u.ReleaseShape == deployunit.SHAPE_SINGLE {
						snap.LaneComplete = true
					}
					needs := u.ReleaseShape == deployunit.SHAPE_BLUE_GREEN || u.ReleaseShape == deployunit.SHAPE_MULTI_SLOT || u.ReleaseShape == deployunit.SHAPE_GRAY
					snap.NeedsTraffic = needs
					if needs && u.TrafficBinding != nil && strings.TrimSpace(u.TrafficBinding.GatewayFacilityRef) != "" && strings.TrimSpace(u.TrafficBinding.BackendRef) != "" {
						snap.TrafficBound = true
					}
					if !deployunit.LooksLikeServing(u.Exposure, u.TrafficBinding) {
						continue
					}
					acc := deployunit.ComposeAccess(u.Exposure, dataplaneURLForUnit(ctx, u), true)
					if acc.URL == "" && acc.Blocker != "" && acc.Blocker != deployunit.AccessBlockerNotApplicable {
						snap.AccessUnbound = true
					}
				}
			}
			if artSvc != nil {
				aq := artifact.NewQueryArtifactRequest()
				aq.Namespace = ns
				aq.ServiceId = svc.Id
				aq.EnvironmentId = env.Id
				aq.PageSize = 1
				if aset, aerr := artSvc.QueryArtifact(ctx, aq); aerr == nil && aset != nil && len(aset.Items) > 0 {
					art := aset.Items[0]
					snap.HasArtifact = true
					snap.LatestArtifact = &apprelease.CDArtifactBrief{
						Id:     art.Id,
						Tag:    art.Tag,
						Digest: art.Digest,
					}
					gate := &apprelease.CDGateResult{OnFail: env.OnFail}
					if env.GateEnabled {
						eval, eerr := artSvc.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
							ArtifactId:    art.Id,
							EnvironmentId: env.Id,
							Namespace:     ns,
						})
						if eerr == nil && eval != nil {
							gate.Blocked = eval.Blocked
							if eval.Blocked {
								snap.GateBlock = true
							}
						}
					}
					snap.GateResult = gate
				}
			}
			if pendingAdmission[env.Id] {
				snap.AdmissionRequired = true
			}
			out.Items = append(out.Items, apprelease.AssessCDReadiness(svc.Id, env.Id, snap))
		}
	}
	return out, nil
}

func dataplaneURLForUnit(ctx context.Context, ins *deployunit.DeployUnit) string {
	if ins == nil {
		return ""
	}
	ref := ""
	if ins.TrafficBinding != nil {
		ref = strings.TrimSpace(ins.TrafficBinding.GatewayFacilityRef)
	}
	gwSvc := gateway.GetService()
	if ref != "" {
		if gw, err := gwSvc.DescribeGateway(ctx, ref, ins.Namespace); err == nil && gw != nil {
			if u := strings.TrimSpace(gw.DataplaneURL); u != "" {
				return u
			}
		}
	}
	q := gateway.NewQueryGatewayRequest()
	q.Namespace = ins.Namespace
	q.EnvironmentId = ins.EnvironmentId
	q.PageSize = 5
	set, err := gwSvc.QueryGateway(ctx, q)
	if err != nil || set == nil {
		return ""
	}
	for _, gw := range set.Items {
		if gw == nil {
			continue
		}
		if u := strings.TrimSpace(gw.DataplaneURL); u != "" {
			return u
		}
	}
	return ""
}
