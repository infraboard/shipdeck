package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// InspectDrift 巡检：算出当前有哪些"已安装内容落后于平台版本"的组件。
//
// 判定范围刻意限定在**每个目标的最新一次成功安装**（见 LatestSuccessfulPerTarget）：
// 历史安装记录天然是"旧版本"，把它们也报出来只会制造噪音。
func InspectDrift(ctx context.Context) ([]*systemcomponent.DriftFinding, error) {
	records, err := ListAllInstalls(ctx)
	if err != nil {
		return nil, err
	}
	return systemcomponent.EvaluateDriftFindings(records, currentDigestOf), nil
}

// currentDigestOf 用记录里的**参数快照**重算"平台当前会装出来的摘要"。
func currentDigestOf(rec *systemcomponent.InstallRecord) string {
	if rec == nil {
		return ""
	}
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil {
		return ""
	}
	digest, err := systemcomponent.ContentDigest(comp, systemcomponent.Params(rec.Params))
	if err != nil {
		return ""
	}
	return digest
}

// startDriftInspector 启动周期巡检。
//
// 默认关闭之外的行为都对齐 secret 模块的扫描器：启动后延迟一轮，
// 避免与 AutoMigrate / 其它 Init 抢资源。
func (i *SystemComponentServiceImpl) startDriftInspector() {
	raw := strings.TrimSpace(i.DriftInspectInterval)
	if raw == "" {
		raw = "1h"
	}
	if raw == "0" || strings.EqualFold(raw, "off") {
		i.log.Info().Msg("system component drift inspector disabled")
		return
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		i.log.Warn().Str("value", raw).Msg("invalid drift inspect interval, inspector disabled")
		return
	}

	i.log.Info().Dur("interval", d).Msg("system component drift inspector started")
	go func() {
		time.Sleep(20 * time.Second)
		ticker := time.NewTicker(d)
		defer ticker.Stop()
		reported := map[string]bool{}
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			// 顺带对账隧道：断了/被杀掉的隧道在这里被重建
			if err := portForwards.Reconcile(ctx); err != nil {
				i.log.Warn().Err(err).Msg("port-forward reconcile failed")
			}
			findings, err := InspectDrift(ctx)
			if err != nil {
				i.log.Warn().Err(err).Msg("drift inspect failed")
			} else {
				i.reportDrift(ctx, findings, reported)
			}
			cancel()
			<-ticker.C
		}
	}()
}

// reportDrift 把落后项写成事件（同一对摘要只报一次，避免每周期刷屏）。
func (i *SystemComponentServiceImpl) reportDrift(ctx context.Context, findings []*systemcomponent.DriftFinding, reported map[string]bool) {
	// 清理已不存在的键，防止 map 无限增长
	alive := make(map[string]bool, len(findings))
	for _, f := range findings {
		alive[f.DriftKey()] = true
	}
	for k := range reported {
		if !alive[k] {
			delete(reported, k)
		}
	}

	for _, f := range findings {
		if reported[f.DriftKey()] {
			continue
		}
		reported[f.DriftKey()] = true
		i.log.Warn().
			Str("component", f.ComponentId).
			Str("namespace", f.Namespace).
			Str("environment_id", f.EnvironmentId).
			Str("install_id", f.InstallId).
			Str("installed_digest", f.Installed).
			Str("current_digest", f.Current).
			Msg("system component drift detected")

		spec := event.NewEventSpec()
		spec.Namespace = f.Namespace
		spec.Type = event.TypeSystemComponentDrift
		spec.ResourceKind = event.ResourceKindFacility
		spec.ResourceName = f.ComponentId
		spec.Message = "系统组件版本落后：" + f.Message
		spec.SetLabel(event.LabelEnvironmentID, f.EnvironmentId)
		spec.SetLabel("component_id", f.ComponentId)
		spec.SetLabel("install_id", f.InstallId)
		spec.SetMeta("installed_digest", f.Installed)
		spec.SetMeta("current_digest", f.Current)
		event.Record(ctx, spec)

		// 除了记事件，还要**主动找人**：落后意味着网关可能在跑旧插件
		notifyf(ctx, NotifyMessage{
			Level:       NotifyLevelWarning,
			ComponentId: f.ComponentId,
			Namespace:   f.Namespace,
			EnvID:       f.EnvironmentId,
			InstallId:   f.InstallId,
			Title:       "系统组件版本落后",
			Message:     fmt.Sprintf("%s（%s）已安装内容 %s 与平台当前 %s 不一致", f.ComponentId, f.Namespace, shortDigest(f.Installed), shortDigest(f.Current)),
			Action:      "重新安装该组件以刷新到平台当前版本",
			DedupeKey:   "drift|" + f.DriftKey(),
		})
	}
}

// recordComponentEvent 记录组件版本生命周期事件（安装/升级/回滚）。
//
// 与漂移事件同源：版本信息只有配上"谁在什么时候动的、动到了哪个摘要"才真正可追溯 ——
// 否则"网关为什么落后了"只能靠翻安装记录时间线。
func recordComponentEvent(ctx context.Context, rec *systemcomponent.InstallRecord, evtType, message string) {
	if rec == nil {
		return
	}
	spec := event.NewEventSpec()
	spec.Namespace = rec.Namespace
	spec.Type = evtType
	spec.ResourceKind = event.ResourceKindFacility
	spec.ResourceName = rec.ComponentId
	spec.Message = message
	spec.SetLabel("component_id", rec.ComponentId)
	spec.SetLabel("install_id", rec.Id)
	spec.SetLabel(event.LabelEnvironmentID, rec.EnvironmentId)
	spec.SetMeta("content_digest", rec.ContentDigest)
	event.Record(ctx, spec)
}

// shortDigest 摘要前 12 位，够用于人工比对，又不至于把日志刷满。
func shortDigest(d string) string {
	d = strings.TrimSpace(d)
	if len(d) <= 12 {
		return d
	}
	return d[:12]
}
