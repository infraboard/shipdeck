package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/domain"
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
	"github.com/infraboard/shipdeck/server/pkg/gatewayclient"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *GatewayServiceImpl) QueryGateway(ctx context.Context, in *gateway.QueryGatewayRequest) (*types.Set[*gateway.Gateway], error) {
	if in == nil {
		in = gateway.NewQueryGatewayRequest()
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	// 读请求内同一「过滤条件 + 分页」只查一次 ✓（发版单详情/就绪核算会反复问同一环境的入口 ✗）。
	return reqcache.Memo(ctx, queryGatewayCacheKey(in), func() (*types.Set[*gateway.Gateway], error) {
		return i.queryGateway(ctx, in)
	})
}

func (i *GatewayServiceImpl) queryGateway(ctx context.Context, in *gateway.QueryGatewayRequest) (*types.Set[*gateway.Gateway], error) {
	if strings.TrimSpace(in.EnvironmentId) != "" {
		return i.queryGatewayByEnvironment(ctx, in)
	}
	return i.queryGatewayAllEnvironments(ctx, in)
}

func (i *GatewayServiceImpl) queryGatewayByEnvironment(ctx context.Context, in *gateway.QueryGatewayRequest) (*types.Set[*gateway.Gateway], error) {
	if in.PageRequest == nil {
		in.PageRequest = gateway.NewQueryGatewayRequest().PageRequest
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	envID := strings.TrimSpace(in.EnvironmentId)
	// 可见性校验：当前空间能看到该环境即可查
	desc := environment.NewDescribeEnvironmentRequest(envID)
	desc.Namespace = ns
	if _, err := environment.GetService().DescribeEnvironment(ctx, desc); err != nil {
		return nil, err
	}

	out := types.New[*gateway.Gateway]()
	query := datasource.DBFromCtx(ctx).Model(&facility.Facility{}).
		Where("kind = ?", facility.KIND_GATEWAY).
		Where("environment_id = ?", envID)
	query = applyGatewayNamespaceVisibility(query, ns)
	query = applyGatewayListFilters(query, in)
	if err := query.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var rows []*facility.Facility
	if err := query.Order("sort_order asc, create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, gateway.FromFacility(item))
	}
	return out, nil
}

func (i *GatewayServiceImpl) queryGatewayAllEnvironments(ctx context.Context, in *gateway.QueryGatewayRequest) (*types.Set[*gateway.Gateway], error) {
	if in.PageRequest == nil {
		in.PageRequest = gateway.NewQueryGatewayRequest().PageRequest
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	envIDs, err := visibleEnvironmentIDs(ctx, ns)
	if err != nil {
		return nil, err
	}
	out := types.New[*gateway.Gateway]()
	if len(envIDs) == 0 {
		return out, nil
	}
	query := datasource.DBFromCtx(ctx).Model(&facility.Facility{}).
		Where("kind = ?", facility.KIND_GATEWAY).
		Where("environment_id IN ?", envIDs)
	query = applyGatewayNamespaceVisibility(query, ns)
	query = applyGatewayListFilters(query, in)
	if err := query.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var rows []*facility.Facility
	if err := query.Order("sort_order asc, create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, gateway.FromFacility(item))
	}
	return out, nil
}

// applyGatewayNamespaceVisibility 公共全可见；空间独占仅登记空间可见（分页前过滤，Total 准确）。
func applyGatewayNamespaceVisibility(query *gorm.DB, ns string) *gorm.DB {
	return query.Where(
		"(share_mode = ? OR share_mode = '' OR share_mode IS NULL) OR (share_mode IN ? AND namespace = ?)",
		facility.SHARE_SHARED,
		[]string{string(facility.SHARE_NAMESPACE), string(facility.SHARE_DEDICATED)},
		ns,
	)
}

func applyGatewayListFilters(query *gorm.DB, in *gateway.QueryGatewayRequest) *gorm.DB {
	if in == nil {
		return query
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR address LIKE ? OR note LIKE ? OR provider LIKE ? OR host LIKE ?",
			like, like, like, like, like,
		)
	}
	if s := strings.TrimSpace(in.Status); s != "" {
		query = query.Where("status = ?", s)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if sm := strings.TrimSpace(in.ShareMode); sm != "" {
		switch sm {
		case string(facility.SHARE_SHARED):
			query = query.Where("share_mode = ? OR share_mode = '' OR share_mode IS NULL", facility.SHARE_SHARED)
		case string(facility.SHARE_NAMESPACE), string(facility.SHARE_DEDICATED):
			query = query.Where("share_mode IN ?", []string{string(facility.SHARE_NAMESPACE), string(facility.SHARE_DEDICATED)})
		default:
			query = query.Where("share_mode = ?", sm)
		}
	}
	return query
}

func visibleEnvironmentIDs(ctx context.Context, ns string) ([]string, error) {
	const pageSize = 200
	page := uint64(1)
	ids := make([]string, 0)
	for {
		req := environment.NewQueryEnvironmentRequest()
		req.Namespace = ns
		req.PageNumber = page
		req.PageSize = pageSize
		set, err := environment.GetService().QueryEnvironment(ctx, req)
		if err != nil {
			return nil, err
		}
		for _, env := range set.Items {
			if env == nil {
				continue
			}
			id := strings.TrimSpace(env.Id)
			if id != "" {
				ids = append(ids, id)
			}
		}
		if int64(page*pageSize) >= set.Total {
			break
		}
		page++
	}
	return ids, nil
}

func (i *GatewayServiceImpl) DescribeGateway(ctx context.Context, id, viewerNS string) (*gateway.Gateway, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	gw := gateway.FromFacility(fac)
	bindings, _ := i.bindingsOf(ctx, fac)
	gw.Summary = summaryFrom(bindings, nil, nil)
	probe, routes, ups := i.observe(ctx, fac)
	gw.Probe = probe
	gw.Summary = summaryFrom(bindings, routes, ups)
	return gw, nil
}

func (i *GatewayServiceImpl) CreateGateway(ctx context.Context, in *gateway.CreateGatewayRequest) (*gateway.Gateway, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	// 对外入口必须与该环境的网关归属一致 ✓（§10.0 ✓）：被接入环境**不许**登记环境内地址 ✗
	// （那是"能点、点了没反应"的入口 ✗，见 A43 ✓）。判据收口在 `gateway.EntryProblemForEnv` ✓。
	// 手工登记**没有**"声明暴露方式"这个输入 ⇒ 只走地址判据 ✓（`declaredClusterIP=false` ✓）。
	if reason := gateway.EntryProblemForEnv(ctx, in.EnvironmentId, in.DataplaneURL, false); reason != "" {
		return nil, exception.NewBadRequest("%s", reason)
	}
	fac, err := facility.GetService().CreateFacility(ctx, in.ToFacility())
	if err != nil {
		return nil, err
	}
	return gateway.FromFacility(fac), nil
}

func (i *GatewayServiceImpl) UpdateGateway(ctx context.Context, in *gateway.UpdateGatewayRequest) (*gateway.Gateway, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	fac, err := i.requireGateway(ctx, in.FacilityId, in.Namespace)
	if err != nil {
		return nil, err
	}
	// 同上（§10.0 ✓）：只在**这次要改对外入口**时校验 ✓，局部更新（改名/换分享模式等）不受影响 ✓。
	if reason := gateway.EntryProblemForEnv(ctx, fac.EnvironmentId, in.DataplaneURL, false); reason != "" {
		return nil, exception.NewBadRequest("%s", reason)
	}
	req := facility.NewUpdateFacilityRequest(fac.Id)
	req.Namespace = in.Namespace
	req.UpdateBy = in.UpdateBy
	req.Name = in.Name
	spec := fac.UpdateFacilitySpec
	spec.Kind = facility.KIND_GATEWAY
	partial := in.Name == "" && in.Address == "" && in.ShareMode == "" && in.CredentialSecretId == ""
	if in.Engine != "" {
		spec.Provider = in.Engine
	}
	if in.ShareMode != "" {
		spec.ShareMode = facility.SHARE_MODE(in.ShareMode)
	}
	if !partial {
		spec.AllowedAppIds = nil // 产品面已弃用应用白名单
		spec.ConsoleURL = in.ConsoleURL
		spec.DataplaneURL = in.DataplaneURL
		spec.MetricsURL = in.MetricsURL
		spec.Note = in.Note
		spec.HealthcheckURL = in.HealthcheckURL
		if in.Host != "" || in.Address != "" {
			spec.Host = in.Host
		}
	}
	if in.Protocol != "" {
		spec.Protocol = facility.PROTOCOL(in.Protocol)
	}
	if in.Port > 0 {
		spec.Port = in.Port
	}
	if in.Address != "" {
		spec.Address = in.Address
	}
	if in.AuthType != "" {
		spec.AuthType = facility.AUTH_TYPE(in.AuthType)
	}
	if in.CredentialSecretId != "" {
		spec.CredentialSecretId = in.CredentialSecretId
	}
	if in.Status != "" {
		spec.Status = facility.STATUS(in.Status)
	}
	if in.Enabled != nil {
		spec.Enabled = *in.Enabled
	}
	if in.Version != "" {
		spec.Version = in.Version
	}
	spec.HealthcheckURL = in.HealthcheckURL
	req.UpdateFacilitySpec = spec
	updated, err := facility.GetService().UpdateFacility(ctx, req)
	if err != nil {
		return nil, err
	}
	return gateway.FromFacility(updated), nil
}

func (i *GatewayServiceImpl) DeleteGateway(ctx context.Context, id, operator, viewerNS string) (*gateway.Gateway, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	// 拦截判据与 `GET /{id}/usage` **同源** ✓（一个概念一个判据 ✓，不两边各写一遍 ✗）。
	usage, err := i.gatewayUsage(ctx, fac)
	if err != nil {
		return nil, err
	}
	if usage.BlockMessage != "" {
		return nil, exception.NewBadRequest("%s", usage.BlockMessage)
	}
	req := facility.NewDeleteFacilityRequest(fac.Id)
	req.Operator = operator
	deleted, err := facility.GetService().DeleteFacility(ctx, req)
	if err != nil {
		return nil, err
	}
	return gateway.FromFacility(deleted), nil
}

func (i *GatewayServiceImpl) ProbeGateway(ctx context.Context, in *gateway.ProbeGatewayRequest) (*gateway.GatewayProbe, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	address := in.Address
	secretID := in.CredentialSecretId
	facilityID := in.FacilityId
	facilityName := in.FacilityName
	healthURL := in.HealthcheckURL
	var fac *facility.Facility
	if facilityID != "" {
		var err error
		fac, err = i.requireGateway(ctx, facilityID, in.Namespace)
		if err != nil {
			return nil, err
		}
		if address == "" {
			address = facility.EffectiveAPIEndpoint(fac)
		}
		if secretID == "" {
			secretID = fac.CredentialSecretId
		}
		if facilityName == "" {
			facilityName = fac.Name
		}
		if healthURL == "" {
			healthURL = fac.HealthcheckURL
		}
	}
	probedAt := time.Now().UTC()
	out := &gateway.GatewayProbe{ProbedAt: probedAt.Format(time.RFC3339)}

	key, keyErr := loadAPIKey(ctx, secretID, facilityID, facilityName)
	if keyErr != nil && strings.TrimSpace(healthURL) == "" {
		out.Connected = false
		out.Message = keyErr.Error()
		_ = i.writebackProbe(ctx, fac, in, out)
		return out, nil
	}
	apiKey := ""
	if keyErr == nil {
		apiKey = key
	}

	version := ""
	var probeErr error
	if target := gateway.ResolveHealthcheckURL(address, healthURL); target != "" {
		// **谁在观测由 `AdminProbe` 统一决定** ✓（集群内地址经集群 agent ✓，见 §10 ✓）
		probeErr = gateway.AdminProbe(ctx, fac.EnvironmentId, target, apiKey)
		if probeErr == nil && apiKey != "" && strings.TrimSpace(address) != "" {
			if cli, err := adminClientFor(ctx, fac, address, apiKey); err == nil {
				if pr, err := cli.Probe(ctx); err == nil && pr != nil {
					version = strings.TrimSpace(pr.Version)
				}
				_ = cli.Close()
			}
		}
	} else {
		if apiKey == "" {
			out.Connected = false
			out.Message = "未关联 Admin API Key Secret"
			_ = i.writebackProbe(ctx, fac, in, out)
			return out, nil
		}
		cli, err := adminClientFor(ctx, fac, address, apiKey)
		if err != nil {
			out.Connected = false
			out.Message = err.Error()
			_ = i.writebackProbe(ctx, fac, in, out)
			return out, nil
		}
		pr, err := cli.Probe(ctx)
		_ = cli.Close()
		probeErr = err
		if pr != nil {
			version = strings.TrimSpace(pr.Version)
		}
	}

	if probeErr != nil {
		out.Connected = false
		out.Message = probeErr.Error()
		_ = i.writebackProbe(ctx, fac, in, out)
		return out, nil
	}
	out.Connected = true
	out.Version = version
	if version != "" {
		out.Message = fmt.Sprintf("Admin API 连通正常（%s）", version)
	} else if strings.TrimSpace(healthURL) != "" {
		out.Message = "健康检查连通正常"
	} else {
		out.Message = "Admin API 连通正常"
	}
	_ = i.writebackProbe(ctx, fac, in, out)
	return out, nil
}

// writebackProbe 已登记网关探测后回写 Facility.version 与连通 labels；失败不影响探测结果。
func (i *GatewayServiceImpl) writebackProbe(ctx context.Context, fac *facility.Facility, in *gateway.ProbeGatewayRequest, probe *gateway.GatewayProbe) error {
	if fac == nil || probe == nil {
		return nil
	}
	ns := ""
	operator := ""
	if in != nil {
		ns = strings.TrimSpace(in.Namespace)
		operator = strings.TrimSpace(in.UpdateBy)
	}
	if ns == "" {
		ns = fac.Namespace
	}
	req := facility.NewUpdateFacilityRequest(fac.Id)
	req.Namespace = ns
	req.UpdateBy = operator
	req.UpdateFacilitySpec = fac.UpdateFacilitySpec
	req.Kind = facility.KIND_GATEWAY
	if v := strings.TrimSpace(probe.Version); v != "" {
		req.Version = v
	}
	at := time.Now().UTC()
	if probe.ProbedAt != "" {
		if t, err := time.Parse(time.RFC3339, probe.ProbedAt); err == nil {
			at = t
		}
	}
	req.Labels = gateway.ApplyProbeLabels(req.Labels, probe.Connected, at)
	updated, err := facility.GetService().UpdateFacility(ctx, req)
	if err != nil {
		probe.Message = strings.TrimSpace(probe.Message + "（登记信息回写失败: " + err.Error() + "）")
		return err
	}
	probe.Written = true
	if updated != nil && strings.TrimSpace(updated.Version) != "" && probe.Version == "" {
		probe.Version = updated.Version
	}
	return nil
}

func (i *GatewayServiceImpl) ListRoutes(ctx context.Context, id, viewerNS string) ([]gateway.GatewayRoute, *gateway.GatewayProbe, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, nil, err
	}
	probe, routes, _ := i.observe(ctx, fac)
	if probe != nil && !probe.Connected {
		return []gateway.GatewayRoute{}, probe, nil
	}
	// ⚠️ 孤儿判据用**全局**单元视图 ✓：同一物理 APISIX 会被多环境各登记一条网关记录 ✓，
	// 只按本环境建索引会把**别的环境的生产路由**整批误判成孤儿 ✗（详见 `globalUnits` ✓）。
	units, _ := i.globalUnits(ctx)
	refs := make([]gateway.LiveUnitRef, 0, len(units))
	for _, u := range units {
		if u == nil {
			continue
		}
		refs = append(refs, gateway.LiveUnitRef{
			LaneId:    u.LaneId,
			ServiceId: u.ServiceId,
			Live:      u.Status != deployunit.UNIT_STATUS_DELETING,
		})
	}
	live := gateway.BuildRouteLiveIndex(refs)
	out := make([]gateway.GatewayRoute, 0, len(routes))
	allHosts := make([]string, 0)
	for _, r := range routes {
		allHosts = append(allHosts, gateway.RouteHosts(r.Host, r.Hosts)...)
	}
	dnsByHost := i.loadRouteDNSByHost(ctx, fac.Id, allHosts)
	for _, r := range routes {
		labels := r.Labels
		laneID := gateway.LaneIDFromLabels(labels)
		svcID := gateway.ServiceIDFromLabels(labels)
		managed := gateway.IsManaged(labels)
		hosts := gateway.RouteHosts(r.Host, r.Hosts)
		item := gateway.GatewayRoute{
			Id:         strings.TrimSpace(r.ID),
			Name:       r.Name,
			URI:        gateway.RouteURI(r.URI, r.URIs),
			Hosts:      hosts,
			UpstreamId: r.UpstreamID,
			Priority:   r.Priority,
			Status:     r.Status,
			Labels:     labels,
			Managed:    managed,
			LaneId:     laneID,
			ServiceId:  svcID,
			Orphan:     gateway.IsOrphanManagedRoute(managed, laneID, svcID, live),
			DnsStatus:  summarizeRouteDNS(hosts, dnsByHost),
		}
		out = append(out, item)
	}
	return out, probe, nil
}

func (i *GatewayServiceImpl) loadRouteDNSByHost(ctx context.Context, gatewayFacilityID string, hosts []string) map[string]domain.HostCheckItem {
	out := map[string]domain.HostCheckItem{}
	if len(hosts) == 0 {
		return out
	}
	defer func() {
		if rec := recover(); rec != nil && i != nil && i.log != nil {
			i.log.Warn().Interface("panic", rec).Msg("CheckGatewayHosts panic; dns_status omitted")
		}
	}()
	report, err := domain.GetService().CheckGatewayHosts(ctx, &domain.CheckGatewayHostsRequest{
		GatewayFacilityId: gatewayFacilityID,
		Hosts:             hosts,
	})
	if err != nil {
		if i != nil && i.log != nil {
			i.log.Warn().Err(err).Str("gateway_facility_id", gatewayFacilityID).Msg("CheckGatewayHosts failed; dns_status omitted")
		}
		return out
	}
	if report == nil {
		return out
	}
	for _, it := range report.Items {
		out[it.Host] = it
	}
	return out
}

// summarizeRouteDNS 取路由上各 Host 对账的最差状态（摘要，不嵌 RR 表）。
func summarizeRouteDNS(hosts []string, byHost map[string]domain.HostCheckItem) *gateway.RouteDnsStatus {
	if len(hosts) == 0 || len(byHost) == 0 {
		return nil
	}
	rank := map[domain.HOST_CHECK_STATUS]int{
		domain.HOST_OK:      0,
		domain.HOST_UNKNOWN: 1,
		domain.HOST_NO_ZONE: 2,
		domain.HOST_MISSING: 3,
		domain.HOST_DRIFT:   4,
	}
	worst := domain.HOST_OK
	var problems []string
	var msg string
	statuses := map[domain.HOST_CHECK_STATUS]struct{}{}
	for _, h := range hosts {
		it, ok := byHost[domain.NormalizeHostname(h)]
		if !ok {
			continue
		}
		statuses[it.Status] = struct{}{}
		if rank[it.Status] > rank[worst] {
			worst = it.Status
			msg = it.Message
		}
		if it.Status != domain.HOST_OK {
			problems = append(problems, it.Host)
		}
	}
	if len(statuses) == 0 {
		return nil
	}
	status := string(worst)
	if len(statuses) > 1 && worst != domain.HOST_OK {
		// 多 Host 且存在问题：若不全是同一状态，标 mixed 但仍保留最差说明
		uniq := 0
		for range statuses {
			uniq++
		}
		if uniq > 1 {
			status = "mixed"
		}
	}
	return &gateway.RouteDnsStatus{
		Status:  status,
		Message: msg,
		Hosts:   problems,
	}
}

func (i *GatewayServiceImpl) ListUpstreams(ctx context.Context, id, viewerNS string) ([]gateway.GatewayUpstream, *gateway.GatewayProbe, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, nil, err
	}
	probe, _, ups := i.observe(ctx, fac)
	if probe != nil && !probe.Connected {
		return []gateway.GatewayUpstream{}, probe, nil
	}
	out := make([]gateway.GatewayUpstream, 0, len(ups))
	for _, u := range ups {
		nodes := map[string]int{}
		for k, v := range u.Nodes {
			nodes[k] = v
		}
		out = append(out, gateway.GatewayUpstream{
			Id:     strings.TrimSpace(u.ID),
			Name:   u.Name,
			Type:   u.Type,
			Scheme: u.Scheme,
			Nodes:  nodes,
			Labels: u.Labels,
		})
	}
	return out, probe, nil
}

func (i *GatewayServiceImpl) ListBindings(ctx context.Context, id, viewerNS string) ([]gateway.GatewayBinding, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	return i.bindingsOf(ctx, fac)
}

// DescribeGatewayUsage 引用态势（`APISIX_K8S_MIGRATION.md` §5.1 ✓）：退役 / 删除前先查引用 ✓。
//
// **一职责一入口** ✓：与 `DeleteGateway` 的拦截共用 `gatewayUsage` ✓ —— 删不掉的原因
// 必须能在删之前**先看到** ✓（这正是退役遗留网关缺的那一步 ✗）。
func (i *GatewayServiceImpl) DescribeGatewayUsage(ctx context.Context, id, viewerNS string) (*gateway.GatewayUsage, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	return i.gatewayUsage(ctx, fac)
}

// gatewayUsage 引用统计的唯一实现（`DeleteGateway` 与 `DescribeGatewayUsage` 共用 ✓）。
func (i *GatewayServiceImpl) gatewayUsage(ctx context.Context, fac *facility.Facility) (*gateway.GatewayUsage, error) {
	bindings, err := i.bindingsOf(ctx, fac)
	if err != nil {
		return nil, err
	}
	out := &gateway.GatewayUsage{
		GatewayId:     fac.Id,
		EnvironmentId: fac.EnvironmentId,
		Name:          fac.Name,
		ShareMode:     string(fac.EffectiveShareMode()),
		Units:         bindings,
	}
	for _, b := range bindings {
		if b.Explicit {
			out.ExplicitCount++
		} else {
			out.ImplicitCount++
		}
	}
	out.TotalCount = len(bindings)
	out.BlockMessage = gateway.DeleteBlockMessage(out.ExplicitCount, out.ImplicitCount)
	out.Deletable = out.BlockMessage == ""
	return out, nil
}

func (i *GatewayServiceImpl) GetMetrics(ctx context.Context, id, viewerNS string) (*gateway.GatewayMetrics, error) {
	fac, err := i.requireGateway(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	gw := gateway.FromFacility(fac)
	routeItems, _, err := i.ListRoutes(ctx, id, viewerNS)
	if err != nil {
		return nil, err
	}
	return gateway.FetchGatewayMetrics(ctx, gw, gateway.RouteIndexFrom(routeItems))
}

func (i *GatewayServiceImpl) requireGateway(ctx context.Context, id, viewerNS string) (*facility.Facility, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(id))
	if err != nil {
		return nil, err
	}
	if fac.Kind != facility.KIND_GATEWAY {
		return nil, exception.NewBadRequest("设施 %s 不是网关 (kind=%s)", id, fac.Kind)
	}
	if err := gateway.AssertVisibleInNamespace(gateway.FromFacility(fac), viewerNS); err != nil {
		return nil, err
	}
	return fac, nil
}

func (i *GatewayServiceImpl) observe(ctx context.Context, fac *facility.Facility) (*gateway.GatewayProbe, []apisix.Route, []apisix.Upstream) {
	cli, err := clientFromFacility(ctx, fac)
	if err != nil {
		return &gateway.GatewayProbe{Connected: false, Message: err.Error()}, nil, nil
	}
	defer func() { _ = cli.Close() }()
	pr, err := cli.Probe(ctx)
	if err != nil {
		return &gateway.GatewayProbe{Connected: false, Message: err.Error()}, nil, nil
	}
	version := ""
	if pr != nil {
		version = strings.TrimSpace(pr.Version)
	}
	routes, err := cli.ListRoutes(ctx)
	if err != nil {
		return &gateway.GatewayProbe{Connected: false, Message: err.Error(), Version: version}, nil, nil
	}
	ups, err := cli.ListUpstreams(ctx)
	if err != nil {
		return &gateway.GatewayProbe{Connected: true, Message: err.Error(), Version: version}, routes, nil
	}
	msg := "Admin API 连通正常"
	if version != "" {
		msg = fmt.Sprintf("Admin API 连通正常（%s）", version)
	}
	return &gateway.GatewayProbe{Connected: true, Message: msg, Version: version}, routes, ups
}

func (i *GatewayServiceImpl) envUnits(ctx context.Context, environmentID string) ([]*deployunit.DeployUnit, error) {
	q := deployunit.NewQueryDeployUnitRequest()
	q.EnvironmentId = strings.TrimSpace(environmentID)
	return i.pageUnits(ctx, q)
}

// globalUnits 全平台部署单元（不分环境）。
//
// **孤儿判据必须用它** ✓，不能只查"本环境" ✗ —— 一套物理 APISIX 会被**多个环境**各登记
// 一条网关设施记录 ✓（Admin 地址相同 ✓，实测 env `10f9599f` / `bc37fdfb` / `d3f3358d`
// 三条记录指向同一实例 ✓）。若按本环境建索引 ✗，别的环境的**生产路由**会被整批误判成孤儿 ✗
//（实测：env `10f9599f` 的记录上 13 条 demo 生产路由全被判孤儿 ✗，
// 一旦按它清理就会**删掉别的环境的线上入口** ✗）。
//
// 代价（可接受 ✓）：清理 / 展示路由前多一次分页全表查；这是管理面读，不是热路径 ✓。
func (i *GatewayServiceImpl) globalUnits(ctx context.Context) ([]*deployunit.DeployUnit, error) {
	return i.pageUnits(ctx, deployunit.NewQueryDeployUnitRequest())
}

func (i *GatewayServiceImpl) pageUnits(ctx context.Context, q *deployunit.QueryDeployUnitRequest) ([]*deployunit.DeployUnit, error) {
	const pageSize = 200
	page := uint64(1)
	out := make([]*deployunit.DeployUnit, 0)
	for {
		q.PageNumber = page
		q.PageSize = pageSize
		set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, u := range set.Items {
			if u != nil {
				out = append(out, u)
			}
		}
		if int64(page*pageSize) >= set.Total {
			break
		}
		page++
	}
	return out, nil
}

func (i *GatewayServiceImpl) bindingsOf(ctx context.Context, fac *facility.Facility) ([]gateway.GatewayBinding, error) {
	units, err := i.envUnits(ctx, fac.EnvironmentId)
	if err != nil {
		return nil, err
	}
	uniqueShared := uniqueSharedGatewayID(ctx, fac.EnvironmentId)
	out := make([]gateway.GatewayBinding, 0)
	for _, u := range units {
		if u == nil {
			continue
		}
		ref := ""
		active := false
		if u.TrafficBinding != nil {
			ref = strings.TrimSpace(u.TrafficBinding.GatewayFacilityRef)
			active = u.TrafficBinding.IsActive
		}
		explicit := ref == fac.Id
		implicit := ref == "" && uniqueShared == fac.Id && fac.EffectiveShareMode() == facility.SHARE_SHARED
		if !explicit && !implicit {
			continue
		}
		out = append(out, gateway.GatewayBinding{
			DeployUnitId:       u.Id,
			Name:               u.Name,
			AppId:              u.AppId,
			ServiceId:          u.ServiceId,
			LaneId:             u.LaneId,
			SlotRole:           string(u.SlotRole),
			Explicit:           explicit,
			GatewayFacilityRef: ref,
			IsActive:           active,
		})
	}
	return out, nil
}

func uniqueSharedGatewayID(ctx context.Context, environmentID string) string {
	const pageSize = 100
	page := uint64(1)
	var id string
	n := 0
	for {
		q := facility.NewQueryFacilityRequest()
		q.EnvironmentId = environmentID
		q.Kind = facility.KIND_GATEWAY
		q.PageNumber = page
		q.PageSize = pageSize
		enabled := true
		q.Enabled = &enabled
		q.ShareMode = facility.SHARE_SHARED
		set, err := facility.GetService().QueryFacility(ctx, q)
		if err != nil || set == nil {
			return ""
		}
		for _, item := range set.Items {
			if item == nil || item.Status == facility.STATUS_DEPRECATED || item.Status == facility.STATUS_MAINTENANCE {
				continue
			}
			if item.EffectiveShareMode() != facility.SHARE_SHARED {
				continue
			}
			n++
			id = item.Id
			if n > 1 {
				return ""
			}
		}
		if int64(page*pageSize) >= set.Total {
			break
		}
		page++
	}
	if n == 1 {
		return id
	}
	return ""
}

func summaryFrom(bindings []gateway.GatewayBinding, routes []apisix.Route, ups []apisix.Upstream) gateway.GatewaySummary {
	lanes := map[string]struct{}{}
	apps := map[string]struct{}{}
	for _, b := range bindings {
		if lid := strings.TrimSpace(b.LaneId); lid != "" {
			lanes[lid] = struct{}{}
		}
		if aid := strings.TrimSpace(b.AppId); aid != "" {
			apps[aid] = struct{}{}
		}
	}
	managed := 0
	for _, r := range routes {
		if gateway.IsManaged(r.Labels) {
			managed++
		}
	}
	return gateway.GatewaySummary{
		RouteCount:     len(routes),
		UpstreamCount:  len(ups),
		ManagedRoutes:  managed,
		BoundLaneCount: len(lanes),
		BoundAppCount:  len(apps),
		BoundUnitCount: len(bindings),
	}
}

func clientFromFacility(ctx context.Context, fac *facility.Facility) (*apisix.Client, error) {
	endpoint, key, _, err := facility.ResolveGatewayAccess(ctx, fac.EnvironmentId, fac.Id)
	if err != nil {
		return nil, err
	}
	return adminClientFor(ctx, fac, endpoint, string(key))
}

func loadAPIKey(ctx context.Context, secretID, facilityID, facilityName string) (string, error) {
	secretID = strings.TrimSpace(secretID)
	if secretID == "" {
		return "", fmt.Errorf("未关联 Admin API Key Secret")
	}
	req := secret.NewGetSecretForResourceRequest(secretID, secret.RESOURCE_FACILITY, facilityID, facilityName)
	req.ExpectedDomain = secret.DOMAIN_OPS
	sec, err := secret.GetService().GetSecretForResource(ctx, req)
	if err != nil {
		return "", err
	}
	if sec == nil {
		return "", fmt.Errorf("secret not found")
	}
	key := strings.TrimSpace(sec.SecretValue)
	if key == "" {
		return "", fmt.Errorf("Secret 明文为空")
	}
	return key, nil
}

// adminClientFor 构造 Admin 客户端（**唯一**入口 ✓，见 `pkg/gatewayclient` ✓）。
//
// fac 可为空（只给了 address+secret 的探测路径 ✓）⇒ 此时若地址是**集群内**地址，
// `gatewayclient.New` 会**明确报错** ✓（无从解析集群身份 ✓）—— 这是刻意的：
// "平台本机直连集群内地址"正是本架构要消除的形态 ✗（见 docs/CLUSTER_AGENT_ARCHITECTURE.md §10 ✓）。
func adminClientFor(ctx context.Context, fac *facility.Facility, address, apiKey string) (*apisix.Client, error) {
	envID := ""
	if fac != nil {
		envID = fac.EnvironmentId
	}
	return gatewayclient.New(ctx, gatewayclient.Access{
		EnvironmentID: envID,
		Endpoint:      address,
		APIKey:        strings.TrimSpace(apiKey),
	})
}
