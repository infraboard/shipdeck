package crontab

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// CrontabCatalog 定时调度字典。
type CrontabCatalog struct {
	TargetTypes             []*CatalogOption `json:"target_types" description:"目标类型"`
	OverlapPolicies         []*CatalogOption `json:"overlap_policies" description:"重叠策略"`
	MisfirePolicies         []*CatalogOption `json:"misfire_policies" description:"错过策略"`
	HistoryFailedPriorities []*CatalogOption `json:"history_failed_priorities" description:"失败历史优先级"`
	RecordStatuses          []*CatalogOption `json:"record_statuses" description:"记录状态"`
	TriggerSources          []*CatalogOption `json:"trigger_sources" description:"触发来源枚举"`
}

// DefaultCrontabCatalog 返回内置 crontab 字典。
func DefaultCrontabCatalog() *CrontabCatalog {
	return &CrontabCatalog{
		TargetTypes: []*CatalogOption{
			catalog.Opt(string(TARGET_TYPE_JOB), "Job"),
			catalog.Opt(string(TARGET_TYPE_PIPELINE_TEMPLATE), "流水线模板"),
			catalog.Opt(string(TARGET_TYPE_TRIGGER_POLICY), "Webhook 触发策略",
				catalog.Hint("复用 trigger Policy 的模板与参数 overlay")),
		},
		OverlapPolicies: []*CatalogOption{
			catalog.Opt(string(OVERLAP_FORBID), "禁止重叠",
				catalog.Hint("存在进行中触发时本次跳过")),
			catalog.Opt(string(OVERLAP_ALLOW), "允许重叠",
				catalog.Hint("允许与未完成触发并发")),
		},
		MisfirePolicies: []*CatalogOption{
			catalog.Opt(string(MISFIRE_SKIP), "跳过漏跑",
				catalog.Hint("从当前时间算下次，不补中间槽位")),
			catalog.Opt(string(MISFIRE_FIRE_ONCE), "补跑一次",
				catalog.Hint("补触发 1 次后再算下次")),
			catalog.Opt(string(MISFIRE_FIRE_ALL), "全部补跑",
				catalog.Hint("按 cron 补跑至当前，受补跑上限约束")),
		},
		HistoryFailedPriorities: []*CatalogOption{
			catalog.Opt(string(HISTORY_FAILED_PREFER_PURGE), "优先清理失败",
				catalog.Hint("超限时先删失败/跳过记录（适合触发审计噪声多）")),
			catalog.Opt(string(HISTORY_FAILED_PROTECT), "保护失败",
				catalog.Hint("超限删除时优先保留失败记录（适合排障）")),
		},
		RecordStatuses: []*CatalogOption{
			catalog.Opt(string(RECORD_STATUS_RECEIVED), "执行中"),
			catalog.Opt(string(RECORD_STATUS_SUCCESS), "成功"),
			catalog.Opt(string(RECORD_STATUS_FAILED), "失败"),
			catalog.Opt(string(RECORD_STATUS_SKIPPED), "已跳过"),
		},
		TriggerSources: []*CatalogOption{
			catalog.Opt(string(TRIGGER_SOURCE_CRON), "定时触发"),
			catalog.Opt(string(TRIGGER_SOURCE_MANUAL), "手动触发"),
		},
	}
}
