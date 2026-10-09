package impl

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (i *GatewayServiceImpl) SyncAdmit(ctx context.Context, gatewayID, namespace string) (*gateway.AdmitSyncResult, error) {
	if _, err := i.DescribeGateway(ctx, gatewayID, namespace); err != nil {
		return nil, err
	}
	var result *gateway.AdmitSyncResult
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		cfg, err := lockAdmitConfig(tx, gatewayID)
		if err != nil {
			return err
		}
		now := time.Now()
		started := time.Time{}
		if cfg.SyncStartedAt != nil {
			started = *cfg.SyncStartedAt
		}
		if gateway.AdmitSyncBusy(cfg.Syncing, started, now) {
			result = &gateway.AdmitSyncResult{
				Syncing: true, Message: "同步进行中", Generation: cfg.Generation, LastError: cfg.LastSyncError,
			}
			return nil
		}
		cfg.Syncing = true
		cfg.SyncStartedAt = &now
		cfg.LastSyncError = ""
		if err := tx.Save(cfg).Error; err != nil {
			return err
		}
		result = &gateway.AdmitSyncResult{
			Syncing: true, Message: "已发起同步，等待数据面确认。确认前规则不会变成已生效", Generation: cfg.Generation,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result != nil && result.Message != "同步进行中" {
		if note := i.mountAdmitPlugins(ctx, gatewayID, namespace); note != "" {
			result.Message = note
			result.LastError = note
			result.Syncing = false
			_ = datasource.DBFromCtx(ctx).Model(&gateway.AdmitConfig{}).Where("gateway_id = ?", gatewayID).
				Updates(map[string]any{"last_sync_error": note, "syncing": false}).Error
		}
	}
	return result, nil
}

func (i *GatewayServiceImpl) SyncAdmitRule(ctx context.Context, gatewayID, ruleID, namespace string) (*gateway.AdmitSyncResult, error) {
	if _, err := i.DescribeAdmitRule(ctx, gatewayID, ruleID, namespace); err != nil {
		return nil, err
	}
	return i.SyncAdmit(ctx, gatewayID, namespace)
}

func (i *GatewayServiceImpl) RetryStaleAdmitSyncs(ctx context.Context) (int, error) {
	var cfgs []gateway.AdmitConfig
	if err := datasource.DBFromCtx(ctx).Find(&cfgs).Error; err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for _, cfg := range cfgs {
		started := time.Time{}
		if cfg.SyncStartedAt != nil {
			started = *cfg.SyncStartedAt
		}
		unsynced := 0
		if strings.TrimSpace(cfg.LastSyncError) == "" {
			rules, err := i.listAdmitRules(ctx, cfg.GatewayId)
			if err != nil {
				if i.log != nil {
					i.log.Warn().Err(err).Str("gateway_id", cfg.GatewayId).Msg("列出白名单失败，跳过这次兜底")
				}
				continue
			}
			folded, _, _ := i.foldAdmit(ctx, cfg.GatewayId, cfg.Generation, rules)
			unsynced = gateway.AdmitUnsyncedCount(folded)
		}
		if !gateway.ShouldRetryAdmitSync(cfg.Syncing, started, cfg.LastSyncError, unsynced, now) {
			continue
		}
		if _, err := i.SyncAdmit(ctx, cfg.GatewayId, ""); err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("gateway_id", cfg.GatewayId).Msg("白名单定时同步失败")
			}
			continue
		}
		n++
	}
	return n, nil
}

func (i *GatewayServiceImpl) PullAdmitSnapshot(ctx context.Context, gatewayID, namespace string) (*gateway.AdmitSnapshot, error) {
	view, err := i.DescribeAdmit(ctx, gatewayID, namespace)
	if err != nil {
		return nil, err
	}
	gen := int64(0)
	jwks, directory, token := "", "", ""
	if view.Config != nil {
		gen = view.Config.Generation
		if view.Config.Mode == gateway.AdmitModeJWT {
			jwks = view.Config.JwksUri
		}
		if view.Config.Mode == gateway.AdmitModeUserCenter {
			directory = view.Config.DirectoryUri
			token = view.Config.DirectoryToken
		}
	}
	snap := gateway.BuildAdmitSnapshot(gen, jwks, directory, token, view.Rules)
	return &snap, nil
}

func (i *GatewayServiceImpl) AckAdmit(ctx context.Context, in *gateway.AdmitAckRequest) (*gateway.AdmitSyncResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.GatewayId = strings.TrimSpace(in.GatewayId)
	in.InstanceId = strings.TrimSpace(in.InstanceId)
	if in.GatewayId == "" || in.InstanceId == "" {
		return nil, exception.NewBadRequest("gateway_id and instance_id are required")
	}
	// 同 DescribeAdmit：ack 是 6.6 次/秒的心跳，验证只能走便宜的 requireGateway ✓
	// （DescribeGateway 会水合整环境的部署单元 + 打 APISIX 管理面 ✗）。
	if _, err := i.requireGateway(ctx, in.GatewayId, in.Namespace); err != nil {
		return nil, err
	}
	var result *gateway.AdmitSyncResult
	var readySessions, clearedSessions []string
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		cfg, err := lockAdmitConfig(tx, in.GatewayId)
		if err != nil {
			return err
		}
		if in.Generation != cfg.Generation {
			result = &gateway.AdmitSyncResult{
				Syncing: cfg.Syncing, Message: "确认的世代已旧，已忽略", Generation: cfg.Generation,
			}
			return nil
		}
		now := time.Now()
		var inst gateway.AdmitInstance
		find := tx.Where("gateway_id = ? AND instance_id = ?", in.GatewayId, in.InstanceId).First(&inst)
		if find.Error != nil && !errors.Is(find.Error, gorm.ErrRecordNotFound) {
			return find.Error
		}
		if errors.Is(find.Error, gorm.ErrRecordNotFound) {
			inst = gateway.AdmitInstance{Id: uuid.NewString(), GatewayId: in.GatewayId, InstanceId: in.InstanceId}
		}
		inst.Generation = in.Generation
		if in.Hashes == nil {
			inst.Hashes = map[string]string{}
		} else {
			inst.Hashes = in.Hashes
		}
		inst.SeenAt = now
		if err := tx.Save(&inst).Error; err != nil {
			return err
		}
		rules, err := listAdmitRulesTx(tx, in.GatewayId)
		if err != nil {
			return err
		}
		views, err := listAdmitInstancesTx(tx, in.GatewayId)
		if err != nil {
			return err
		}
		folded, missing := gateway.FoldAdmitStatus(cfg.Generation, rules, views, now)
		readySessions, clearedSessions = nil, nil
		for _, rule := range folded {
			if rule.Source != gateway.AdmitSourceSession {
				continue
			}
			if rule.Status == gateway.AdmitStatusEffective {
				readySessions = append(readySessions, rule.SourceId)
			}
			if rule.Status == gateway.AdmitStatusDeleted && (rule.DeletedAt == nil || rule.DeletedAt.IsZero()) {
				clearedSessions = append(clearedSessions, rule.SourceId)
			}
		}
		for _, rule := range folded {
			if rule.Status == gateway.AdmitStatusDeleted && (rule.DeletedAt == nil || rule.DeletedAt.IsZero()) {
				stamp := now
				if err := tx.Model(&gateway.AdmitRule{}).Where("id = ?", rule.Id).Update("deleted_at", stamp).Error; err != nil {
					return err
				}
			}
		}
		allCurrent := len(views) > 0 && len(missing) == 0
		if allCurrent {
			cfg.Syncing = false
			cfg.LastSyncAt = &now
			cfg.LastSyncError = ""
			if err := tx.Save(cfg).Error; err != nil {
				return err
			}
		}
		result = &gateway.AdmitSyncResult{
			Syncing: cfg.Syncing, Generation: cfg.Generation, Missing: missing,
			Message: "已记录该实例的确认",
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 重活（ensureGraySlotReady → 逐会话查单元/环境/设施/密钥）**不能**留在 ack 的同步路径上 ✗：
	// 每个受保护 route × worker × 网关实例都每 5s ack 一次（实测 ~6.6 次/秒 ✓），
	// 同步跑会退化成每秒数千条单行查询 + 行锁 ✗，把只读接口拖到 3s+（真实踩到 ✓）。
	// 改为登记「待收敛」并由 graySlots 按网关合并 ✓，自愈时延仍是秒级 ✓。
	i.graySlots.schedule(in.Namespace, in.GatewayId, readySessions, clearedSessions)
	return result, nil
}

func (i *GatewayServiceImpl) applyConfirmedGraySlots(ctx context.Context, namespace string, ready, cleared []string) {
	if len(ready) == 0 && len(cleared) == 0 {
		return
	}
	svc := releasesession.GetService()
	for _, id := range cleared {
		if err := svc.ClearGraySlot(ctx, namespace, id); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("session_id", id).Msg("确认删除后撤掉临时槽路由失败")
		}
	}
	for _, id := range ready {
		if err := svc.SyncGraySlotFromAdmit(ctx, namespace, id); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("session_id", id).Msg("确认已生效后安装临时槽路由失败")
		}
	}
}

func (i *GatewayServiceImpl) PurgeExpiredAdmitRules(ctx context.Context) (int, error) {
	var rules []gateway.AdmitRule
	if err := datasource.DBFromCtx(ctx).Where("desired = ? AND deleted_at IS NOT NULL", gateway.AdmitDesiredDelete).Find(&rules).Error; err != nil {
		return 0, err
	}
	ids := gateway.AdmitPurgeIDs(rules, time.Now())
	if len(ids) == 0 {
		return 0, nil
	}
	if err := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Delete(&gateway.AdmitRule{}).Error; err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (i *GatewayServiceImpl) foldAdmit(ctx context.Context, gatewayID string, generation int64, rules []gateway.AdmitRule) ([]gateway.AdmitRule, []string, []gateway.AdmitNodeReport) {
	if gatewayID == "" {
		gatewayID = rulesGatewayID(rules)
	}
	now := time.Now()
	rows, err := listAdmitInstancesTx(datasource.DBFromCtx(ctx), gatewayID)
	if err != nil {
		for n := range rules {
			rules[n].Status = gateway.AdmitRuleStatus(rules[n].Desired, rules[n].Hash, gateway.AdmitMemory{})
		}
		return rules, nil, nil
	}
	nodes := gateway.SummarizeAdmitNodes(generation, rows, now)
	if len(rules) == 0 {
		return rules, nil, nodes
	}
	folded, missing := gateway.FoldAdmitStatus(generation, rules, rows, now)
	return folded, missing, nodes
}

func (i *GatewayServiceImpl) releaseExpiredAdmitSync(ctx context.Context, cfg *gateway.AdmitConfig) {
	if cfg == nil || !cfg.Syncing {
		return
	}
	if gateway.AdmitMountFailed(cfg.LastSyncError) {
		cfg.Syncing = false
		_ = datasource.DBFromCtx(ctx).Model(&gateway.AdmitConfig{}).Where("gateway_id = ?", cfg.GatewayId).
			Update("syncing", false).Error
		return
	}
	started := time.Time{}
	if cfg.SyncStartedAt != nil {
		started = *cfg.SyncStartedAt
	}
	if gateway.AdmitSyncBusy(cfg.Syncing, started, time.Now()) {
		return
	}
	cfg.Syncing = false
	cfg.LastSyncError = "上一轮同步未在租约内收到全部实例确认"
	_ = datasource.DBFromCtx(ctx).Model(&gateway.AdmitConfig{}).Where("gateway_id = ?", cfg.GatewayId).
		Updates(map[string]any{"syncing": false, "last_sync_error": cfg.LastSyncError}).Error
}

func rulesGatewayID(rules []gateway.AdmitRule) string {
	if len(rules) == 0 {
		return ""
	}
	return rules[0].GatewayId
}

func lockAdmitConfig(tx *gorm.DB, gatewayID string) (*gateway.AdmitConfig, error) {
	var cfg gateway.AdmitConfig
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("gateway_id = ?", gatewayID).First(&cfg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, exception.NewBadRequest("网关还没有启用白名单模式")
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func listAdmitInstancesTx(tx *gorm.DB, gatewayID string) ([]gateway.AdmitInstanceView, error) {
	if gatewayID == "" {
		return nil, nil
	}
	var rows []gateway.AdmitInstance
	if err := tx.Where("gateway_id = ?", gatewayID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]gateway.AdmitInstanceView, 0, len(rows))
	for _, row := range rows {
		out = append(out, gateway.AdmitInstanceView{
			InstanceId: row.InstanceId, Generation: row.Generation, Hashes: row.Hashes, SeenAt: row.SeenAt,
		})
	}
	return out, nil
}
