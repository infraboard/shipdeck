package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *GatewayServiceImpl) ResolveAdmitTarget(ctx context.Context, namespace, environmentID, serviceID, laneID string) (string, string, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return "", "", exception.NewBadRequest("环境不能空，无法确定白名单写到哪套网关")
	}
	laneID = strings.TrimSpace(laneID)
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = namespace
	req.ServiceId = strings.TrimSpace(serviceID)
	req.EnvironmentId = environmentID
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return "", "", err
	}
	var units []*deployunit.DeployUnit
	if set != nil {
		units = set.Items
	}
	prefer := deployunit.AdmitGatewayFacilityRef(units)
	routeID := deployunit.ServingEntryRouteID(units)
	if routeID == "" {
		routeID = laneID
	}
	if routeID == "" {
		return "", "", exception.NewBadRequest("%s", deployunit.ServingEntryRouteProblem(units))
	}
	fac, err := facility.PickGateway(ctx, environmentID, prefer)
	if err != nil {
		return "", "", err
	}
	if fac == nil || strings.TrimSpace(fac.Id) == "" {
		return "", "", exception.NewBadRequest("没有可用的网关，无法写入白名单")
	}
	return fac.Id, routeID, nil
}

func (i *GatewayServiceImpl) DescribeAdmit(ctx context.Context, gatewayID, namespace string) (*gateway.AdmitView, error) {
	// 发版单详情会为同一网关的多个会话重复读同一份 admit 快照（一个请求 21 个会话 → 14 次重复查询）。
	// AdmitView 在该读请求内只作为只读快照消费；读请求外 reqcache 不生效，写路径语义不变。
	return reqcache.Memo(ctx, describeAdmitCacheKey(gatewayID, namespace), func() (*gateway.AdmitView, error) {
		return i.describeAdmitUncached(ctx, gatewayID, namespace)
	})
}

func (i *GatewayServiceImpl) describeAdmitUncached(ctx context.Context, gatewayID, namespace string) (*gateway.AdmitView, error) {
	// 这里只要"网关存在 + 在视野内"✓，所以走**便宜的 requireGateway** ✓。
	// 不能调 DescribeGateway：它会 bindingsOf（把整环境部署单元逐个水合 ✗）+ observe（打 APISIX 管理面 ✗），
	// 而 admit 快照是插件每 5s 一次的高频心跳 ✗ —— 实测把它拖成每秒数百条单行查询（真实踩到 ✓）。
	if _, err := i.requireGateway(ctx, gatewayID, namespace); err != nil {
		return nil, err
	}
	cfg, err := i.loadAdmitConfig(ctx, gatewayID)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg = &gateway.AdmitConfig{GatewayId: gatewayID, Keys: []gateway.AdmitKey{}}
	} else {
		i.releaseExpiredAdmitSync(ctx, cfg)
	}
	rules, err := i.listAdmitRules(ctx, gatewayID)
	if err != nil {
		return nil, err
	}
	rules, missing, nodes := i.foldAdmit(ctx, cfg.GatewayId, cfg.Generation, rules)
	view := &gateway.AdmitView{
		Config: cfg, Rules: rules, Syncing: cfg.Syncing, LastError: cfg.LastSyncError, Missing: missing, Nodes: nodes,
	}
	for _, rule := range rules {
		switch rule.Status {
		case gateway.AdmitStatusEffective:
			view.Effective++
		case gateway.AdmitStatusDeleted:
		default:
			view.Unsynced++
		}
	}
	redactDirectoryToken(view.Config)
	mode := ""
	if view.Config != nil {
		mode = view.Config.Mode
	}
	view.Sync = gateway.BuildAdmitSyncReadout(mode, cfg.Generation, cfg.Syncing, cfg.LastSyncError, missing, view.Effective, view.Unsynced)
	return view, nil
}

func (i *GatewayServiceImpl) DescribeAdmitRule(ctx context.Context, gatewayID, ruleID, namespace string) (*gateway.AdmitRuleView, error) {
	view, err := i.DescribeAdmit(ctx, gatewayID, namespace)
	if err != nil {
		return nil, err
	}
	ruleID = strings.TrimSpace(ruleID)
	for _, rule := range view.Rules {
		if rule.Id != ruleID {
			continue
		}
		copied := rule
		gen := int64(0)
		if view.Config != nil {
			gen = view.Config.Generation
		}
		return &gateway.AdmitRuleView{
			Rule: &copied, Generation: gen, Syncing: view.Syncing, LastError: view.LastError, Missing: view.Missing,
		}, nil
	}
	return nil, exception.NewNotFound("规则 %s 不存在", ruleID)
}

func (i *GatewayServiceImpl) SaveAdmitMode(ctx context.Context, in *gateway.SaveAdmitModeRequest) (*gateway.AdmitConfig, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.GatewayId = strings.TrimSpace(in.GatewayId)
	if in.GatewayId == "" {
		return nil, exception.NewBadRequest("gateway_id is required")
	}
	// 对外入口多一道"网关确实存在"（人可能填错 id ✓）；
	// 迁移内部的搬运（`CopyAdmitMode` ✓）用 `writeAdmitMode` ✓ —— 目标设施已由迁移入口校验过 ✓。
	if _, err := i.DescribeGateway(ctx, in.GatewayId, in.Namespace); err != nil {
		return nil, err
	}
	return i.writeAdmitMode(ctx, in)
}

// writeAdmitMode 白名单识别方式的**唯一写入口** ✓（校验 + 落库；`SaveAdmitMode` 与 `CopyAdmitMode` 都走它 ✓）。
func (i *GatewayServiceImpl) writeAdmitMode(ctx context.Context, in *gateway.SaveAdmitModeRequest) (*gateway.AdmitConfig, error) {
	in.Mode = strings.TrimSpace(in.Mode)
	if err := gateway.ValidateAdmitMode(in.Mode); err != nil {
		return nil, err
	}
	in.Keys = gateway.NormalizeAdmitKeys(in.Keys)
	if err := gateway.ValidateAdmitKeys(in.Keys); err != nil {
		return nil, err
	}
	in.JwksUri = strings.TrimSpace(in.JwksUri)
	in.DirectoryUri = strings.TrimSpace(in.DirectoryUri)
	in.DirectoryToken = strings.TrimSpace(in.DirectoryToken)
	if in.Mode != gateway.AdmitModeJWT {
		in.JwksUri = ""
	}
	if in.Mode != gateway.AdmitModeUserCenter {
		in.DirectoryUri = ""
		in.DirectoryToken = ""
	}
	if err := gateway.ValidateAdmitJwks(in.Mode, in.JwksUri); err != nil {
		return nil, err
	}
	if err := gateway.ValidateAdmitDirectory(in.Mode, in.DirectoryUri); err != nil {
		return nil, err
	}
	rules, err := i.listAdmitRules(ctx, in.GatewayId)
	if err != nil {
		return nil, err
	}
	current, err := i.loadAdmitConfig(ctx, in.GatewayId)
	if err != nil {
		return nil, err
	}
	if in.Mode == gateway.AdmitModeUserCenter && in.DirectoryToken == "" && current != nil {
		in.DirectoryToken = current.DirectoryToken
	}
	if current != nil && current.Mode != "" && current.Mode != in.Mode && gateway.AdmitModeSwitchBlocked(rules) {
		return nil, exception.NewBadRequest("还有规则未变成已删除，不能切换白名单模式")
	}
	cfg := &gateway.AdmitConfig{
		GatewayId: in.GatewayId, Mode: in.Mode, Keys: in.Keys,
		JwksUri: in.JwksUri, DirectoryUri: in.DirectoryUri, DirectoryToken: in.DirectoryToken,
	}
	if current != nil {
		cfg.Generation = current.Generation
		cfg.Syncing = current.Syncing
		cfg.SyncStartedAt = current.SyncStartedAt
		cfg.LastSyncError = current.LastSyncError
		cfg.LastSyncAt = current.LastSyncAt
	}
	if err := datasource.DBFromCtx(ctx).Save(cfg).Error; err != nil {
		return nil, err
	}
	redactDirectoryToken(cfg)
	return cfg, nil
}

func redactDirectoryToken(cfg *gateway.AdmitConfig) {
	if cfg == nil || cfg.DirectoryToken == "" {
		return
	}
	cfg.DirectoryTokenSet = true
	cfg.DirectoryToken = ""
}

// CopyAdmitMode 把白名单识别方式搬到另一个网关实例（A35 ✓）。
//
// 为什么必须随迁移一起做 ✓：`admit` 配置按 **`gateway_id`** 记账 ✓ ⇒ 网关搬家（遗留网关 →
// 环境内网关 ✓）后新网关是"没有启用白名单模式" ✗ ⇒ 灰度规则建不出来 ✗ ⇒ 会话只能安全降级
// （`流量留在当前线上` ✓）——**功能静默失效** ✗。识别方式属于**环境**的灰度语义 ✓，应当跟过去 ✓。
//
// 规则**不搬** ✓：规则带 `release_tag`，由会话路径重建 ✓（一职责一入口 ✓）。
// 写库**复用唯一入口** `SaveAdmitMode` ✓（模式/键/凭据的校验只此一处 ✓，不新造第二份 ✗）。
func (i *GatewayServiceImpl) CopyAdmitMode(ctx context.Context, in *gateway.CopyAdmitModeRequest) (*gateway.CopyAdmitModeResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	from := strings.TrimSpace(in.FromGatewayId)
	to := strings.TrimSpace(in.ToGatewayId)
	if from == "" || to == "" || from == to {
		return &gateway.CopyAdmitModeResult{Reason: "来源与目标相同（或缺失），无需搬运"}, nil
	}
	src, err := i.loadAdmitConfig(ctx, from)
	if err != nil {
		return nil, err
	}
	dst, err := i.loadAdmitConfig(ctx, to)
	if err != nil {
		return nil, err
	}
	carry, reason := gateway.PlanAdmitModeCarry(src, dst)
	if !carry {
		return &gateway.CopyAdmitModeResult{Reason: reason}, nil
	}
	cfg, err := i.writeAdmitMode(ctx, &gateway.SaveAdmitModeRequest{
		GatewayId:      to,
		Namespace:      strings.TrimSpace(in.Namespace),
		Mode:           src.Mode,
		Keys:           src.Keys,
		JwksUri:        src.JwksUri,
		DirectoryUri:   src.DirectoryUri,
		DirectoryToken: src.DirectoryToken,
	})
	if err != nil {
		return nil, err
	}
	return &gateway.CopyAdmitModeResult{
		Carried: true,
		Mode:    cfg.Mode,
		Keys:    len(cfg.Keys),
		Reason:  fmt.Sprintf("已搬运白名单识别方式（%s，%d 个标识）", cfg.Mode, len(cfg.Keys)),
	}, nil
}

func (i *GatewayServiceImpl) UpsertAdmitRule(ctx context.Context, in *gateway.UpsertAdmitRuleRequest) (*gateway.AdmitRuleSaveResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.GatewayId = strings.TrimSpace(in.GatewayId)
	in.RouteId = strings.TrimSpace(in.RouteId)
	in.Source = strings.TrimSpace(in.Source)
	in.SourceId = strings.TrimSpace(in.SourceId)
	in.ReleaseTag = strings.TrimSpace(in.ReleaseTag)
	if in.GatewayId == "" || in.RouteId == "" || in.SourceId == "" || in.ReleaseTag == "" {
		return nil, exception.NewBadRequest("网关、路由、来源和 release_tag 都不能空")
	}
	if in.Source != gateway.AdmitSourceSession && in.Source != gateway.AdmitSourceProgram {
		return nil, exception.NewBadRequest("来源必须是发布会话或全链路")
	}
	if _, err := i.DescribeGateway(ctx, in.GatewayId, in.Namespace); err != nil {
		return nil, err
	}
	cfg, err := i.loadAdmitConfig(ctx, in.GatewayId)
	if err != nil {
		return nil, err
	}
	if cfg == nil || cfg.Mode == "" {
		return nil, exception.NewBadRequest("网关还没有启用白名单模式")
	}
	key, err := gateway.ResolveAdmitKey(cfg.Keys, in.Key)
	if err != nil {
		return nil, err
	}
	values := gateway.NormalizeAdmitValues(in.Values)
	if len(values) == 0 {
		return nil, exception.NewBadRequest("请至少填写一个放行值")
	}
	if len(values) > gateway.MaxAdmitValues {
		return nil, exception.NewBadRequest("放行值不能超过 %d 条", gateway.MaxAdmitValues)
	}
	priority := gateway.AdmitPriority(in.Source)
	hash := gateway.AdmitContentHash(cfg.Mode, in.RouteId, key, in.ReleaseTag, priority, values)
	var saved *gateway.AdmitRule
	var warnings []gateway.AdmitOverlap
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		rules, err := listAdmitRulesTx(tx, in.GatewayId)
		if err != nil {
			return err
		}
		incoming := gateway.AdmitRule{
			GatewayId: in.GatewayId, RouteId: in.RouteId, Source: in.Source, SourceId: in.SourceId,
			Priority: priority, Key: key, Values: values, Desired: gateway.AdmitDesiredActive,
		}
		if err := gateway.CheckAdmitOverlaps(rules, incoming); err != nil {
			return err
		}
		warnings = gateway.AdmitOverlapWarnings(rules, incoming)
		var current gateway.AdmitRule
		find := tx.Where("gateway_id = ? AND source = ? AND source_id = ?", in.GatewayId, in.Source, in.SourceId).First(&current)
		if find.Error != nil && find.Error != gorm.ErrRecordNotFound {
			return find.Error
		}
		if find.Error == gorm.ErrRecordNotFound {
			current = gateway.AdmitRule{Id: uuid.NewString(), GatewayId: in.GatewayId, Source: in.Source, SourceId: in.SourceId}
		}
		changed := current.Hash != hash || current.Desired != gateway.AdmitDesiredActive
		current.RouteId = in.RouteId
		current.Priority = priority
		current.Mode = cfg.Mode
		current.Key = key
		current.Values = values
		current.ReleaseTag = in.ReleaseTag
		current.Hash = hash
		current.Desired = gateway.AdmitDesiredActive
		current.DeletedAt = nil
		if changed {
			if err := tx.Model(&gateway.AdmitConfig{}).Where("gateway_id = ?", in.GatewayId).
				Update("generation", gorm.Expr("generation + 1")).Error; err != nil {
				return err
			}
		}
		if err := tx.Save(&current).Error; err != nil {
			return err
		}
		current.Status = gateway.AdmitRuleStatus(current.Desired, current.Hash, gateway.AdmitMemory{})
		saved = &current
		return nil
	})
	if err != nil {
		return nil, err
	}
	result := &gateway.AdmitRuleSaveResult{Rule: saved, Warnings: warnings}
	result.SyncMessage, result.SyncFailed = i.kickAdmitSync(ctx, in.GatewayId, in.Namespace)
	return result, nil
}

func (i *GatewayServiceImpl) MarkDeleteAdmitRule(ctx context.Context, in *gateway.MarkDeleteAdmitRuleRequest) (*gateway.AdmitRuleSaveResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.GatewayId = strings.TrimSpace(in.GatewayId)
	in.Source = strings.TrimSpace(in.Source)
	in.SourceId = strings.TrimSpace(in.SourceId)
	if in.GatewayId == "" || in.SourceId == "" {
		return nil, exception.NewBadRequest("gateway_id and source_id are required")
	}
	if _, err := i.DescribeGateway(ctx, in.GatewayId, in.Namespace); err != nil {
		return nil, err
	}
	var saved gateway.AdmitRule
	changed := false
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("gateway_id = ? AND source = ? AND source_id = ?", in.GatewayId, in.Source, in.SourceId).
			First(&saved).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return exception.NewNotFound("白名单规则不存在")
			}
			return err
		}
		if saved.Desired == gateway.AdmitDesiredDelete {
			saved.Status = gateway.AdmitRuleStatus(saved.Desired, saved.Hash, gateway.AdmitMemory{})
			return nil
		}
		changed = true
		saved.Desired = gateway.AdmitDesiredDelete
		if err := tx.Model(&gateway.AdmitConfig{}).Where("gateway_id = ?", in.GatewayId).
			Update("generation", gorm.Expr("generation + 1")).Error; err != nil {
			return err
		}
		if err := tx.Save(&saved).Error; err != nil {
			return err
		}
		saved.Status = gateway.AdmitRuleStatus(saved.Desired, saved.Hash, gateway.AdmitMemory{})
		return nil
	})
	if err != nil {
		return nil, err
	}
	result := &gateway.AdmitRuleSaveResult{Rule: &saved}
	if changed {
		result.SyncMessage, result.SyncFailed = i.kickAdmitSync(ctx, in.GatewayId, in.Namespace)
	}
	return result, nil
}

// kickAdmitSync 清单变更后立刻占锁并挂上插件。保存本身已经落库，同步失败不回滚规则。
func (i *GatewayServiceImpl) kickAdmitSync(ctx context.Context, gatewayID, namespace string) (string, bool) {
	out, err := i.SyncAdmit(ctx, gatewayID, namespace)
	if err != nil {
		return err.Error(), true
	}
	if out == nil {
		return "", false
	}
	if out.LastError != "" {
		return out.LastError, true
	}
	return out.Message, false
}

func (i *GatewayServiceImpl) loadAdmitConfig(ctx context.Context, gatewayID string) (*gateway.AdmitConfig, error) {
	var cfg gateway.AdmitConfig
	err := datasource.DBFromCtx(ctx).Where("gateway_id = ?", gatewayID).First(&cfg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if cfg.Keys == nil {
		cfg.Keys = []gateway.AdmitKey{}
	}
	return &cfg, nil
}

func (i *GatewayServiceImpl) listAdmitRules(ctx context.Context, gatewayID string) ([]gateway.AdmitRule, error) {
	return listAdmitRulesTx(datasource.DBFromCtx(ctx), gatewayID)
}

func listAdmitRulesTx(tx *gorm.DB, gatewayID string) ([]gateway.AdmitRule, error) {
	var rules []gateway.AdmitRule
	if err := tx.Where("gateway_id = ?", gatewayID).Order("priority desc, id").Find(&rules).Error; err != nil {
		return nil, err
	}
	for n := range rules {
		if rules[n].Values == nil {
			rules[n].Values = []string{}
		}
		rules[n].Status = gateway.AdmitRuleStatus(rules[n].Desired, rules[n].Hash, gateway.AdmitMemory{})
	}
	return rules, nil
}
