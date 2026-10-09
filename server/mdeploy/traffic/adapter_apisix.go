package traffic

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
)

// APISIXAdapter 将泳道槽位映射为 APISIX Route / Upstream。
type APISIXAdapter struct {
	Client AdminClient
}

func (a APISIXAdapter) client(ctx context.Context, route *RouteContext) (AdminClient, error) {
	if a.Client != nil {
		return a.Client, nil
	}
	return resolveAdminClient(ctx, route)
}

func (a APISIXAdapter) SwitchBlueGreen(ctx context.Context, route *RouteContext, from, to deployunit.SLOT_ROLE) error {
	_ = from
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	if err := a.ensureServing(ctx, cli, route); err != nil {
		return err
	}
	total := GetConfig().Apisix.NodeWeightTotal
	weights := map[string]int{}
	for _, u := range route.Units {
		if u == nil {
			continue
		}
		role := string(u.SlotRole)
		if u.SlotRole == to {
			weights[role] = total
		} else if isServingSlot(u) {
			weights[role] = 0
		}
	}
	if err := AssertWeightedBackendsReachable(ctx, route, weights); err != nil {
		return err
	}
	return a.patchServingNodes(ctx, cli, route, weights)
}

func (a APISIXAdapter) SetWeights(ctx context.Context, route *RouteContext, weights map[string]int) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	if err := a.ensureServing(ctx, cli, route); err != nil {
		return err
	}
	if err := AssertWeightedBackendsReachable(ctx, route, weights); err != nil {
		return err
	}
	return a.patchServingNodes(ctx, cli, route, weights)
}

func (a APISIXAdapter) ApplyWhitelist(ctx context.Context, route *RouteContext, policy *deployunit.TrafficPolicy) error {
	_, _, _ = ctx, route, policy
	return exception.NewBadRequest("直送临时槽已停用。命中只盖 x-release-tag，再按本场标签选择临时槽")
}

// SelectReleaseTagSlot 只把已经带上本场标签的请求送进临时槽。
// 标签为空时撤掉这条路由。槽入口不可达时也撤掉，请求留在当前线上。
func (a APISIXAdapter) SelectReleaseTagSlot(ctx context.Context, route *RouteContext, releaseTag string) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	// 临时槽探测失败也会走到这里。先把线上 upstream 里已经不在账本的节点清掉，
	// 否则一个解析失败的旧节点会让每次请求都卡在 DNS 上。
	if err := a.ensureServing(ctx, cli, route); err != nil {
		return err
	}
	grayID := GrayRouteID(routeID)
	releaseTag = strings.TrimSpace(releaseTag)
	if releaseTag == "" {
		return deleteGrayResources(ctx, cli, grayID)
	}
	grayUnit := findGrayUnit(route.Units)
	if grayUnit == nil || grayUnit.TrafficBinding == nil {
		_ = deleteGrayResources(ctx, cli, grayID)
		return exception.NewBadRequest("临时槽还没就绪，流量留在当前线上")
	}
	ref := strings.TrimSpace(grayUnit.TrafficBinding.BackendRef)
	addrs, err := ParseBackendNodes(ref)
	if err != nil {
		_ = deleteGrayResources(ctx, cli, grayID)
		return exception.NewBadRequest("临时槽入口不可达，流量留在当前线上：%s", err.Error())
	}
	var failed []string
	var unverified []string
	for _, addr := range addrs {
		// **按视角判定** ✓（S2b）：集群内地址必须由集群内视角回答 ✓
		// 上轮我漏了这处 ⇒ 它**直接用平台本机 TCP 判** ✗ ⇒ 误判不可达 ⇒ **撤掉灰度路由** ✗
		//（本会话真实故障 ✓：把 backend_ref 改成 Service DNS 后路由被撤 ✓）
		err, verified := probeBackend(ctx, route, addr, backendProbeTimeout)
		switch {
		case err == nil: // 通过 ✓
		case !verified:
			// **无法判定** ⇒ ① 不切流（安全 ✓）② **不撤已有路由**（不破坏现状 ✓✓）
			// （本会话故障：平台用自己的网卡判集群内地址 ⇒ 误撤了一条本来能用的灰度路由 ✗）
			unverified = append(unverified, addr)
		default:
			failed = append(failed, fmt.Sprintf("%s 不可达：%v", addr, err))
		}
	}
	if len(unverified) > 0 {
		// **不删已有资源** ✓（删掉一条能用的路由本身就是破坏 ✗），只拒绝切流 ✓
		return exception.NewBadRequest(
			"临时槽地址无法从平台侧判定（%s）：需先接入集群内执行者 ✓（docs/CLUSTER_AGENT_ARCHITECTURE.md）；"+
				"已有路由保持不动", strings.Join(unverified, "、"))
	}
	if len(failed) > 0 {
		_ = deleteGrayResources(ctx, cli, grayID)
		return exception.NewBadRequest("临时槽入口不可达，流量留在当前线上：%s", strings.Join(failed, "；"))
	}
	nodes, err := ParseBackendNodes(ref)
	if err != nil {
		return err
	}
	total := GetConfig().Apisix.NodeWeightTotal
	if err := a.ensureUpstream(ctx, cli, grayID, route, apisix.Nodes(distributeNodeWeights(nodes, total)), true); err != nil {
		return err
	}
	name := httpVarName(ReleaseTagHeaderName)
	vars := []any{[]any{name, "==", releaseTag}}
	uri, hosts := servingMatch(route.Units)
	return a.ensureGrayRoute(ctx, cli, grayID, route, uri, hosts, vars)
}

const admitPluginName = "shipdeck-admit"

// InstallAdmitPlugin 在入口路由挂上 shipdeck-admit，保留路由上已有的其它插件。
func (a APISIXAdapter) InstallAdmitPlugin(ctx context.Context, route *RouteContext, plugin map[string]any) error {
	if len(plugin) == 0 {
		return exception.NewBadRequest("白名单插件配置为空")
	}
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	if err := a.ensureServing(ctx, cli, route); err != nil {
		return err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	existing, err := cli.GetRoute(ctx, routeID)
	if err != nil {
		return err
	}
	plugins := map[string]any{}
	if existing != nil && existing.Plugins != nil {
		for k, v := range existing.Plugins {
			plugins[k] = v
		}
	}
	plugins[admitPluginName] = plugin
	_, err = cli.PatchRoute(ctx, routeID, map[string]any{"plugins": plugins})
	return err
}

func (a APISIXAdapter) SyncReleaseTagHeader(ctx context.Context, route *RouteContext, releaseTag string) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	if err := a.ensureServing(ctx, cli, route); err != nil {
		return err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	existing, err := cli.GetRoute(ctx, routeID)
	if err != nil && !apisix.IsNotFound(err) {
		return err
	}
	if existing != nil && !IsManagedLabels(existing.Labels) {
		return exception.NewBadRequest("route %s 已存在且不是 mdeploy 管理对象，拒绝覆盖", routeID)
	}
	dyeInner, err := dyeInnerForRoute(route, releaseTag)
	if err != nil {
		return err
	}
	patch := patchRouteReleaseTagWithDye(existing, releaseTag, dyeInner)
	_, err = cli.PatchRoute(ctx, routeID, patch)
	return err
}

func dyeInnerForRoute(route *RouteContext, releaseTag string) (map[string]any, error) {
	if route == nil || route.Dye == nil || strings.TrimSpace(releaseTag) == "" {
		return nil, nil
	}
	policy := *route.Dye
	policy.TagHeader = ReleaseTagHeaderName
	policy.TagValue = strings.TrimSpace(releaseTag)
	rendered, err := dye.RenderRoutePlugin(policy)
	if err != nil {
		return nil, err
	}
	inner, _ := rendered[dye.PluginNameShipdeckDye].(map[string]any)
	if inner == nil {
		return nil, exception.NewBadRequest("shipdeck-dye 配置为空")
	}
	return inner, nil
}

func (a APISIXAdapter) Observe(ctx context.Context, route *RouteContext) (map[string]int, error) {
	cli, err := a.client(ctx, route)
	if err != nil {
		return nil, err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return nil, err
	}
	up, err := cli.GetUpstream(ctx, routeID)
	if err != nil {
		if apisix.IsNotFound(err) {
			return map[string]int{}, nil
		}
		return nil, err
	}
	if !IsManagedLabels(up.Labels) {
		return nil, exception.NewBadRequest("upstream %s 不是 mdeploy 管理对象，拒绝观测覆盖语义", routeID)
	}
	nodeSlot := map[string]string{}
	for _, u := range route.Units {
		if u == nil || u.TrafficBinding == nil {
			continue
		}
		addrs, err := ParseBackendNodes(u.TrafficBinding.BackendRef)
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			nodeSlot[addr] = string(u.SlotRole)
		}
	}
	out := map[string]int{}
	for addr, w := range up.Nodes {
		role, ok := nodeSlot[addr]
		if !ok {
			continue
		}
		out[role] += w
	}
	return out, nil
}

func (a APISIXAdapter) ReleaseGray(ctx context.Context, route *RouteContext) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	return deleteGrayResources(ctx, cli, GrayRouteID(routeID))
}

func (a APISIXAdapter) ensureServing(ctx context.Context, cli AdminClient, route *RouteContext) error {
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	nodes, err := servingNodesFromLedger(route)
	if err != nil {
		return err
	}
	// 已有 upstream 保留各节点当前权重，只去掉账本里已经没有的地址，并补上新地址。
	if err := a.ensureUpstream(ctx, cli, routeID, route, nodes, false); err != nil {
		return err
	}
	uri, hosts := servingMatch(route.Units)
	return a.ensureServingRoute(ctx, cli, routeID, route, uri, hosts)
}

// ensureUpstream 创建缺失的 Upstream；已存在时仅校验 managed labels。
// syncNodes=true 时同步 nodes（灰度 upstream 需要随白名单更新节点）。
func (a APISIXAdapter) ensureUpstream(ctx context.Context, cli AdminClient, id string, route *RouteContext, nodes apisix.Nodes, syncNodes bool) error {
	existing, err := cli.GetUpstream(ctx, id)
	if err != nil && !apisix.IsNotFound(err) {
		return err
	}
	checks := upstreamChecksForRoute(ctx, route)
	if existing != nil {
		if !IsManagedLabels(existing.Labels) {
			return exception.NewBadRequest("upstream %s 已存在且不是 mdeploy 管理对象，拒绝覆盖", id)
		}
		next := nodes
		if !syncNodes {
			next = keepUpstreamWeights(existing.Nodes, nodes)
		}
		if !sameUpstreamNodes(existing.Nodes, next) {
			if _, err = cli.SetUpstreamNodes(ctx, id, next); err != nil {
				return err
			}
		}
		if checks != nil && existing.Checks == nil {
			_, err = cli.SetUpstreamChecks(ctx, id, checks)
			return err
		}
		return nil
	}
	_, err = cli.PutUpstream(ctx, id, &apisix.Upstream{
		ID:     id,
		Name:   id,
		Type:   "roundrobin",
		Nodes:  nodes,
		Labels: ManagedLabels(route.LaneId, route.ServiceId),
		Checks: checks,
	})
	return err
}

// upstreamChecksForRoute 仅在服务或单元显式配置了探测路径时下发主动检查。
func upstreamChecksForRoute(ctx context.Context, route *RouteContext) *apisix.UpstreamChecks {
	if route == nil {
		return nil
	}
	unitPath := ""
	for _, u := range route.Units {
		if p := deployunit.UnitExplicitProbePath(u); p != "" {
			unitPath = p
			break
		}
	}
	svcPath := ""
	if LookupServiceHealth != nil && strings.TrimSpace(route.ServiceId) != "" {
		svcPath = LookupServiceHealth(ctx, route.ServiceId)
	}
	probe := deployunit.ResolveProbePath(unitPath, svcPath)
	if !probe.GatewayCheck {
		return nil
	}
	path := probe.Path
	if path == "" {
		path = probe.AbsoluteURL
	}
	return apisix.HTTPActiveChecks(path)
}

func (a APISIXAdapter) ensureServingRoute(ctx context.Context, cli AdminClient, id string, route *RouteContext, uri string, hosts []string) error {
	existing, err := cli.GetRoute(ctx, id)
	if err != nil && !apisix.IsNotFound(err) {
		return err
	}
	if existing != nil {
		if !IsManagedLabels(existing.Labels) {
			return exception.NewBadRequest("route %s 已存在且不是 mdeploy 管理对象，拒绝覆盖", id)
		}
		return nil
	}
	in := &apisix.Route{
		ID:         id,
		Name:       id,
		URI:        uri,
		UpstreamID: id,
		Status:     1,
		Priority:   0,
		Labels:     ManagedLabels(route.LaneId, route.ServiceId),
	}
	if len(hosts) > 0 {
		in.Hosts = hosts
	}
	_, err = cli.PutRoute(ctx, id, in)
	return err
}

func (a APISIXAdapter) ensureGrayRoute(ctx context.Context, cli AdminClient, id string, route *RouteContext, uri string, hosts []string, vars []any) error {
	existing, err := cli.GetRoute(ctx, id)
	if err != nil && !apisix.IsNotFound(err) {
		return err
	}
	priority := GetConfig().Apisix.GrayRoutePriority
	if existing != nil {
		if !IsManagedLabels(existing.Labels) {
			return exception.NewBadRequest("route %s 已存在且不是 mdeploy 管理对象，拒绝覆盖", id)
		}
		_, err = cli.PatchRoute(ctx, id, map[string]any{
			"vars":        vars,
			"priority":    priority,
			"upstream_id": id,
		})
		return err
	}
	in := &apisix.Route{
		ID:         id,
		Name:       id,
		URI:        uri,
		UpstreamID: id,
		Status:     1,
		Priority:   priority,
		Labels:     ManagedLabels(route.LaneId, route.ServiceId),
		Vars:       vars,
	}
	if len(hosts) > 0 {
		in.Hosts = hosts
	}
	_, err = cli.PutRoute(ctx, id, in)
	return err
}

func (a APISIXAdapter) patchServingNodes(ctx context.Context, cli AdminClient, route *RouteContext, weights map[string]int) error {
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	nodes, err := nodesFromWeights(route, weights)
	if err != nil {
		return err
	}
	_, err = cli.SetUpstreamNodes(ctx, routeID, nodes)
	return err
}

func servingNodesFromLedger(route *RouteContext) (apisix.Nodes, error) {
	total := GetConfig().Apisix.NodeWeightTotal
	weights := map[string]int{}
	var active string
	for _, u := range route.Units {
		if u == nil || !isServingSlot(u) {
			continue
		}
		role := string(u.SlotRole)
		if u.TrafficBinding != nil && u.TrafficBinding.IsActive {
			active = role
			weights[role] = total
		} else {
			weights[role] = 0
		}
	}
	if active == "" {
		for _, u := range route.Units {
			if u == nil || !isServingSlot(u) {
				continue
			}
			weights[string(u.SlotRole)] = total
			break
		}
	}
	return nodesFromWeights(route, weights)
}

func nodesFromWeights(route *RouteContext, weights map[string]int) (apisix.Nodes, error) {
	out := apisix.Nodes{}
	foundServing := false
	for _, u := range route.Units {
		if u == nil || !isServingSlot(u) {
			continue
		}
		foundServing = true
		if u.TrafficBinding == nil {
			return nil, exception.NewBadRequest("deploy unit %s 缺少 traffic_binding.backend_ref", u.Id)
		}
		addrs, err := ParseBackendNodes(u.TrafficBinding.BackendRef)
		if err != nil {
			return nil, fmt.Errorf("slot %s: %w", u.SlotRole, err)
		}
		w := 0
		if weights != nil {
			w = weights[string(u.SlotRole)]
		}
		for addr, nw := range distributeNodeWeights(addrs, w) {
			out[addr] = nw
		}
	}
	if !foundServing {
		return nil, exception.NewBadRequest("lane 内没有可切流的 serving 槽")
	}
	if len(out) == 0 {
		return nil, exception.NewBadRequest("serving upstream nodes is empty")
	}
	return out, nil
}

// keepUpstreamWeights 去掉账本里已经没有的节点，保留还在的节点的现有权重。
// 新地址用账本权重补上。不能整表覆盖，否则会冲掉已经调好的金丝雀权重。
func keepUpstreamWeights(existing, desired apisix.Nodes) apisix.Nodes {
	if len(desired) == 0 {
		return existing
	}
	out := apisix.Nodes{}
	for addr, w := range existing {
		if _, ok := desired[addr]; ok {
			out[addr] = w
		}
	}
	for addr, w := range desired {
		if _, ok := out[addr]; !ok {
			out[addr] = w
		}
	}
	return out
}

func sameUpstreamNodes(a, b apisix.Nodes) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// EnsureServing 按**账本**把 serving 泳道的数据面重渲染一遍（A40 ✓）。
//
// 语义与其它写路径里的 `ensureServing` **完全一致** ✓（同一函数 ✓，幂等 ✓：
// 保留已调好的节点权重 ✓、只去掉账本里已经没有的地址 ✓、补上新地址 ✓）。
// 单独暴露它的原因 ✗：`promote_weight` / `switch` / 挂 admit 插件都会**顺带**调用它 ✓，
// 但三者都带**别的副作用** ✗（改权重 / 改准入）⇒ 账本收敛后想"只把数据面对齐"没有入口 ✗
//（真实代价 ✓：`devops-server-pre-release` 账本已是 `…default.svc:80` ✓，数据面却一直停在旧地址 ✗）。
func (a APISIXAdapter) EnsureServing(ctx context.Context, route *RouteContext) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	return a.ensureServing(ctx, cli, route)
}

func (a APISIXAdapter) EnsurePreRelease(ctx context.Context, route *RouteContext) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	pre := findPreUnit(route.Units)
	if pre == nil || pre.TrafficBinding == nil {
		return exception.NewBadRequest("预发槽还没就绪")
	}
	nodes, err := ParseBackendNodes(pre.TrafficBinding.BackendRef)
	if err != nil {
		return exception.NewBadRequest("预发还没有上游：%s", err.Error())
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	total := GetConfig().Apisix.NodeWeightTotal
	if err := a.ensureUpstream(ctx, cli, routeID, route, apisix.Nodes(distributeNodeWeights(nodes, total)), true); err != nil {
		return err
	}
	uri, hosts := preMatch(route.Units)
	if len(hosts) == 0 {
		return exception.NewBadRequest("预发 Route 必须有独立 Host")
	}
	if err := assertHostsURIFree(ctx, cli, routeID, hosts, uri); err != nil {
		return err
	}
	return a.ensurePreRoute(ctx, cli, routeID, route, uri, hosts)
}

func (a APISIXAdapter) ReleasePreRelease(ctx context.Context, route *RouteContext) error {
	cli, err := a.client(ctx, route)
	if err != nil {
		return err
	}
	routeID, err := RouteID(route)
	if err != nil {
		return err
	}
	return deleteGrayResources(ctx, cli, routeID)
}

func (a APISIXAdapter) ensurePreRoute(ctx context.Context, cli AdminClient, id string, route *RouteContext, uri string, hosts []string) error {
	existing, err := cli.GetRoute(ctx, id)
	if err != nil && !apisix.IsNotFound(err) {
		return err
	}
	priority := GetConfig().Apisix.GrayRoutePriority
	tag := ""
	if route != nil {
		tag = strings.TrimSpace(route.ReleaseTag)
	}
	pluginsPatch := patchRouteReleaseTag(existing, tag)
	if existing != nil {
		if !IsManagedLabels(existing.Labels) {
			return exception.NewBadRequest("route %s 已存在且不是 mdeploy 管理对象，拒绝覆盖", id)
		}
		patch := map[string]any{
			"uri":         uri,
			"hosts":       hosts,
			"priority":    priority,
			"upstream_id": id,
		}
		for k, v := range pluginsPatch {
			patch[k] = v
		}
		_, err = cli.PatchRoute(ctx, id, patch)
		return err
	}
	in := &apisix.Route{
		ID:         id,
		Name:       id,
		URI:        uri,
		Hosts:      hosts,
		UpstreamID: id,
		Status:     1,
		Priority:   priority,
		Labels:     ManagedLabels(route.LaneId, route.ServiceId),
		Plugins:    mergeReleaseTagHeaderPlugins(nil, tag),
	}
	_, err = cli.PutRoute(ctx, id, in)
	return err
}

func assertHostsURIFree(ctx context.Context, cli AdminClient, selfID string, hosts []string, uri string) error {
	list, err := cli.ListRoutes(ctx)
	if err != nil {
		return err
	}
	want := hostsURIKey(hosts, uri)
	selfID = strings.TrimSpace(selfID)
	for i := range list {
		r := list[i]
		if strings.TrimSpace(r.ID) == selfID {
			continue
		}
		if hostsURIKey(r.Hosts, r.URI) == want {
			return exception.NewBadRequest("预发路由与已有 Route %s 的 (hosts, uri) 相同", r.ID)
		}
	}
	return nil
}

func hostsURIKey(hosts []string, uri string) string {
	cp := make([]string, 0, len(hosts))
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" {
			cp = append(cp, h)
		}
	}
	sort.Strings(cp)
	return strings.Join(cp, ",") + "|" + strings.TrimSpace(uri)
}

func preMatch(units []*deployunit.DeployUnit) (uri string, hosts []string) {
	uri = "/*"
	pre := findPreUnit(units)
	if pre == nil {
		return uri, nil
	}
	if p := deployunit.PublishedRouteURI(pre.Exposure, ""); p != "" {
		uri = p
	}
	for _, h := range pre.Exposure.Hosts {
		h = strings.TrimSpace(h)
		if h != "" {
			hosts = append(hosts, h)
		}
	}
	return uri, hosts
}

func findPreUnit(units []*deployunit.DeployUnit) *deployunit.DeployUnit {
	for _, u := range units {
		if u != nil && deployunit.IsPreReleaseUnit(u) {
			return u
		}
	}
	return nil
}

func servingMatch(units []*deployunit.DeployUnit) (uri string, hosts []string) {
	uri = "/*"
	for _, u := range units {
		if u == nil || !isServingSlot(u) || !u.Exposure.Enabled {
			continue
		}
		if p := deployunit.PublishedRouteURI(u.Exposure, ""); p != "" && strings.TrimSpace(u.Exposure.PathPrefix) != "" {
			uri = p
			if len(u.Exposure.Hosts) > 0 {
				return uri, append([]string{}, u.Exposure.Hosts...)
			}
		} else if len(u.Exposure.Hosts) > 0 && len(hosts) == 0 {
			hosts = append([]string{}, u.Exposure.Hosts...)
		}
	}
	if uri != "/*" {
		return uri, hosts
	}
	for _, u := range units {
		if u == nil || !isServingSlot(u) || !u.Exposure.Enabled {
			continue
		}
		if len(u.Exposure.Hosts) > 0 {
			return uri, append([]string{}, u.Exposure.Hosts...)
		}
	}
	return uri, hosts
}

func isServingSlot(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	switch u.SlotRole {
	case deployunit.SLOT_GRAY, deployunit.SLOT_PRE_RELEASE:
		return false
	default:
		return true
	}
}

func findGrayUnit(units []*deployunit.DeployUnit) *deployunit.DeployUnit {
	for _, u := range units {
		if u != nil && u.SlotRole == deployunit.SLOT_GRAY {
			return u
		}
	}
	return nil
}

func deleteGrayResources(ctx context.Context, cli AdminClient, grayID string) error {
	if err := cli.DeleteRoute(ctx, grayID); err != nil && !apisix.IsNotFound(err) {
		return err
	}
	if err := cli.DeleteUpstream(ctx, grayID); err != nil && !apisix.IsNotFound(err) {
		return err
	}
	return nil
}
