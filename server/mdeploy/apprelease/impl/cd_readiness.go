package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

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

// CDReadiness 一次算出「本应用 服务 × 环境」的发布就绪脸。
//
// 性能约束（实测 3.2s / 3207 条 SQL ▸ 见 docs/OPEN_ITEMS.md）：
// 原来是**逐格**查询 —— 每格一次 QueryDeployUnit（内部再按泳道/入口/健康检查展开 ✗），
// 再逐单元 DescribeGateway（整环境水合 ✗）⇒ 14 格把 45 个部署单元放大成 600+ 条 SQL ✗。
// 现在改成**一次批量取全应用部署单元 + 按服务批量取制品 + 入口 URL 记忆化** ✓，
// 语义逐格不变 ✓，只是把重复解析收敛成一次 ✓。
//
// 另外支持 ServiceIds / EnvironmentIds 按需收窄 ✓：发版单详情只关心本单的
// 成员服务 × 阶段环境 ✓，不该为整个应用全量核算 ✗。
func (i *ApplicationReleaseServiceImpl) CDReadiness(ctx context.Context, in *apprelease.CDReadinessRequest) (*apprelease.CDReadinessSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(in.Namespace)
	appID := strings.TrimSpace(in.ApplicationId)
	if ns == "" || appID == "" {
		return nil, exception.NewBadRequest("namespace and application_id are required")
	}

	// 打开质量核算的请求级缓存 ✓：本函数按「服务 × 环境」逐格 EvaluateQuality，
	// 而每次调用都会重跑 ensureQualityProfiles 并各查一次空间策略/环境门禁/服务档位 ✗
	// （实测 mflow_artifact_quality_profiles 147 条 ✗）。缓存后同一批次各按 key 只查一次 ✓，
	// 且只缓存档位/策略、**不缓存评估结论** ✗ —— 结论依赖证据，证据会变 ✓。
	ctx = artifact.WithQualityReadCache(ctx)
	// 同时打开通用读缓存 ✓：就绪核算按「服务 × 环境」逐格查部署单元 / 设施 / 健康探针，
	// 同一 id 在一次请求里会被反复 Describe ✗（实测一次 744 条 SQL）。缓存后按 key 只查一次 ✓。
	ctx = reqcache.Open(ctx)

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
	filterSvc := cdIDSet(in.ServiceId, in.ServiceIds)
	filterEnv := cdIDSet(in.EnvironmentId, in.EnvironmentIds)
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

	// 批量取「本应用全部部署单元」⇒ 取代 服务×环境 次重复查询：
	// 每次 QueryDeployUnit 都会重建泳道/入口/健康检查缓存，逐格调用时全部重算 ✗。
	unitsByCell := map[string][]*deployunit.DeployUnit{}
	if duSvc != nil {
		q := deployunit.NewQueryDeployUnitRequest()
		q.Namespace = ns
		q.AppId = appID
		q.PageSize = 500
		if uset, uerr := duSvc.QueryDeployUnit(ctx, q); uerr == nil && uset != nil {
			for _, u := range uset.Items {
				if u == nil {
					continue
				}
				key := cdCellKey(u.ServiceId, u.EnvironmentId)
				unitsByCell[key] = append(unitsByCell[key], u)
			}
		}
	}

	// 制品按**服务**批量取（create_at desc）⇒ 每个环境取该服务最新一条，
	// 与原来「逐格 PageSize=1 取首条」语义一致 ✓，查询次数从 服务×环境 收敛到 服务 ✓。
	artByCell := map[string]*artifact.AppArtifact{}
	if artSvc != nil {
		for _, svc := range svcs.Items {
			if svc == nil {
				continue
			}
			aq := artifact.NewQueryArtifactRequest()
			aq.Namespace = ns
			aq.ServiceId = svc.Id
			aq.PageSize = 500
			aset, aerr := artSvc.QueryArtifact(ctx, aq)
			if aerr != nil || aset == nil {
				continue
			}
			for _, art := range aset.Items {
				if art == nil || strings.TrimSpace(art.EnvironmentId) == "" {
					continue
				}
				key := cdCellKey(svc.Id, art.EnvironmentId)
				if _, ok := artByCell[key]; !ok {
					artByCell[key] = art
				}
			}
		}
	}

	plan := newCDDataplaneResolver(ctx, gateway.GetService())

	for _, svc := range svcs.Items {
		if svc == nil {
			continue
		}
		if len(filterSvc) > 0 {
			if _, ok := filterSvc[svc.Id]; !ok {
				continue
			}
		}
		for _, env := range envs.Items {
			if len(filterEnv) > 0 {
				if _, ok := filterEnv[env.Id]; !ok {
					continue
				}
			}
			key := cdCellKey(svc.Id, env.Id)
			snap := apprelease.CDReadinessSnapshot{}
			for _, u := range unitsByCell[key] {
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
				acc := deployunit.ComposeAccess(u.Exposure, plan.urlFor(u), true)
				if acc.URL == "" && acc.Blocker != "" && acc.Blocker != deployunit.AccessBlockerNotApplicable {
					snap.AccessUnbound = true
				}
			}
			if artSvc != nil {
				if art := artByCell[key]; art != nil {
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

// cdCellKey 就绪格的唯一键：服务 × 环境。
func cdCellKey(serviceID, environmentID string) string {
	return strings.TrimSpace(serviceID) + "\n" + strings.TrimSpace(environmentID)
}

// cdIDSet 合并单值 / 多值筛选（多值支持逗号分隔或重复参数）。
func cdIDSet(single string, multi []string) map[string]struct{} {
	out := map[string]struct{}{}
	if v := strings.TrimSpace(single); v != "" {
		out[v] = struct{}{}
	}
	for _, raw := range multi {
		for _, part := range strings.Split(raw, ",") {
			if v := strings.TrimSpace(part); v != "" {
				out[v] = struct{}{}
			}
		}
	}
	return out
}

// cdDataplaneResolver 记忆化「单元 → 数据面入口 URL」。
//
// dataplaneURLForUnit 原来的语义（先按单元自身 gateway_ref DescribeGateway，
// 再按环境兜底 QueryGateway）**必须保留** ✓ —— 但同一次请求里同 ref / 同环境会被反复问 ✗
// （实测整环境水合把一次就绪核算放大成 3.2k 条 SQL ✗），所以按 ref / 环境各缓存一次 ✓。
type cdDataplaneResolver struct {
	ctx     context.Context
	gw      gateway.Service
	refURL  map[string]string
	refDone map[string]bool
	envURL  map[string]string
	envDone map[string]bool
}

func newCDDataplaneResolver(ctx context.Context, gw gateway.Service) *cdDataplaneResolver {
	return &cdDataplaneResolver{
		ctx:     ctx,
		gw:      gw,
		refURL:  map[string]string{},
		refDone: map[string]bool{},
		envURL:  map[string]string{},
		envDone: map[string]bool{},
	}
}

func (r *cdDataplaneResolver) urlFor(ins *deployunit.DeployUnit) string {
	if ins == nil || r.gw == nil {
		return ""
	}
	ref := ""
	if ins.TrafficBinding != nil {
		ref = strings.TrimSpace(ins.TrafficBinding.GatewayFacilityRef)
	}
	if ref != "" {
		if !r.refDone[ref] {
			r.refDone[ref] = true
			if gw, err := r.gw.DescribeGateway(r.ctx, ref, ins.Namespace); err == nil && gw != nil {
				r.refURL[ref] = strings.TrimSpace(gw.DataplaneURL)
			}
		}
		if u := r.refURL[ref]; u != "" {
			return u
		}
	}
	envID := strings.TrimSpace(ins.EnvironmentId)
	if envID == "" {
		return ""
	}
	if !r.envDone[envID] {
		r.envDone[envID] = true
		q := gateway.NewQueryGatewayRequest()
		q.Namespace = ins.Namespace
		q.EnvironmentId = envID
		q.PageSize = 5
		if set, err := r.gw.QueryGateway(r.ctx, q); err == nil && set != nil {
			for _, gw := range set.Items {
				if gw == nil {
					continue
				}
				if u := strings.TrimSpace(gw.DataplaneURL); u != "" {
					r.envURL[envID] = u
					break
				}
			}
		}
	}
	return r.envURL[envID]
}
