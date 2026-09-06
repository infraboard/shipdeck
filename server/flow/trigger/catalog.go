package trigger

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// TriggerCatalog 流水线触发字典。
type TriggerCatalog struct {
	EventProviders []*CatalogOption `json:"event_providers" description:"事件提供方"`
	EventTypes     []*CatalogOption `json:"event_types" description:"主事件类型"`
	SubEventTypes  []*CatalogOption `json:"sub_event_types" description:"子事件类型（MR）"`
	TriggerTypes   []*CatalogOption `json:"trigger_types" description:"触发方式"`
	RecordStatuses []*CatalogOption `json:"record_statuses" description:"触发记录状态"`
}

// DefaultTriggerCatalog 返回内置 trigger 字典。
func DefaultTriggerCatalog() *TriggerCatalog {
	return &TriggerCatalog{
		EventProviders: []*CatalogOption{
			catalog.Opt(string(EVENT_PROVIDER_GITLAB), "GitLab"),
			catalog.Opt(string(EVENT_PROVIDER_GITHUB), "GitHub"),
			catalog.Opt(string(EVENT_PROVIDER_CUSTOM), "自定义"),
		},
		EventTypes: []*CatalogOption{
			catalog.Opt(string(EVENT_TYPE_PUSH_REQUEST), "Push",
				catalog.Hint("分支推送")),
			catalog.Opt(string(EVENT_TYPE_MERGE_REQUEST), "Merge Request",
				catalog.Hint("合并请求生命周期")),
			catalog.Opt(string(EVENT_TYPE_ADD_TAG), "Tag",
				catalog.Hint("打标签")),
		},
		SubEventTypes: []*CatalogOption{
			catalog.Opt(string(SUB_EVENT_MR_OPEN), "MR 打开"),
			catalog.Opt(string(SUB_EVENT_MR_UPDATE), "MR 更新"),
			catalog.Opt(string(SUB_EVENT_MR_MERGE), "MR 合并"),
			catalog.Opt(string(SUB_EVENT_MR_CLOSE), "MR 关闭"),
		},
		TriggerTypes: []*CatalogOption{
			catalog.Opt(string(TRIGGER_TYPE_WEBHOOK), "Webhook"),
			catalog.Opt(string(TRIGGER_TYPE_MANUAL), "手动"),
			catalog.Opt(string(TRIGGER_TYPE_CRON), "定时"),
		},
		RecordStatuses: []*CatalogOption{
			catalog.Opt(string(TRIGGER_RECORD_STATUS_RECEIVED), "已接收", catalog.Color("arcoblue")),
			catalog.Opt(string(TRIGGER_RECORD_STATUS_MATCHED), "已匹配", catalog.Color("cyan")),
			catalog.Opt(string(TRIGGER_RECORD_STATUS_UNMATCHED), "未匹配", catalog.Color("orangered")),
			catalog.Opt(string(TRIGGER_RECORD_STATUS_DISPATCHED), "已派发", catalog.Color("green")),
			catalog.Opt(string(TRIGGER_RECORD_STATUS_FAILED), "失败", catalog.Color("red")),
			catalog.Opt(string(TRIGGER_RECORD_STATUS_SKIPPED), "已跳过", catalog.Color("gray")),
		},
	}
}
