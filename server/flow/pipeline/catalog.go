package pipeline

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// PipelineTaskCatalog 流水线运行字典。
type PipelineTaskCatalog struct {
	Statuses             []*CatalogOption `json:"statuses" description:"状态枚举"`
	TriggerSources       []*CatalogOption `json:"trigger_sources" description:"触发来源枚举"`
	WorkspaceAffinities  []*CatalogOption `json:"workspace_affinities" description:"共享目录亲和策略"`
	WorkspaceGCPolicies  []*CatalogOption `json:"workspace_gc_policies" description:"共享目录回收策略"`
	WorkspaceBackends    []*CatalogOption `json:"workspace_backends" description:"共享目录存储后端"`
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
		WorkspaceAffinities: []*CatalogOption{
			catalog.Opt(string(WORKSPACE_AFFINITY_NONE), "不亲和", catalog.Desc("仅按 env/feature 调度；不依赖本机 shared")),
			catalog.Opt(string(WORKSPACE_AFFINITY_PIPELINE), "流水线粘滞", catalog.Desc("同 run 内 sticky 步骤钉同一 Agent")),
			catalog.Opt(WorkspaceAffinitySameAsPrefix+"<node>", "跟随指定节点", catalog.Desc("步骤级：same_as:<DAG节点名>")),
		},
		WorkspaceGCPolicies: []*CatalogOption{
			catalog.Opt(string(WORKSPACE_GC_ON_SUCCESS), "成功后回收"),
			catalog.Opt(string(WORKSPACE_GC_ON_TERMINAL), "终态后回收"),
			catalog.Opt(string(WORKSPACE_GC_RETAIN), "保留不回收"),
		},
		WorkspaceBackends: []*CatalogOption{
			catalog.Opt(string(WORKSPACE_BACKEND_LOCAL), "本机 SharedDir", catalog.Desc("硬亲和：sticky 步骤必须同 Agent")),
			catalog.Opt(string(WORKSPACE_BACKEND_OBJECT_STORAGE), "对象存储", catalog.Desc("软亲和：可换机；Agent 经 WORKSPACE_URI 同步 tar")),
		},
	}
}
