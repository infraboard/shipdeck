package pipeline

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// PipelineTaskCatalog 流水线运行字典。
type PipelineTaskCatalog struct {
	Statuses       []*CatalogOption `json:"statuses" description:"状态枚举"`
	TriggerSources []*CatalogOption `json:"trigger_sources" description:"触发来源枚举"`
}

// DefaultPipelineTaskCatalog 返回内置 pipeline_task 字典。
func DefaultPipelineTaskCatalog() *PipelineTaskCatalog {
	return &PipelineTaskCatalog{
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_PENDDING), "等待中", catalog.Group("active")),
			catalog.Opt(string(STATUS_RUNNING), "运行中", catalog.Group("active")),
			catalog.Opt(string(STATUS_SUCCESS), "成功"),
			catalog.Opt(string(STATUS_FAILED), "失败"),
			catalog.Opt(string(STATUS_CANCELED), "已取消"),
		},
		TriggerSources: []*CatalogOption{
			catalog.Opt(string(TRIGGER_SOURCE_MANUAL), "手动运行"),
			catalog.Opt(string(TRIGGER_SOURCE_CRON), "定时任务"),
			catalog.Opt(string(TRIGGER_SOURCE_WEBHOOK), "Webhook 触发"),
			catalog.Opt(string(TRIGGER_SOURCE_DEPLOY), "发布部署"),
			catalog.Opt(string(TRIGGER_SOURCE_BLUEPRINT), "蓝图计划"),
			catalog.Opt(string(TRIGGER_SOURCE_API), "API 调用"),
		},
	}
}
