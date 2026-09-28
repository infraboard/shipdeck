package pipeline

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// AdmissionPreset 模板准入推荐组合（前端一键套用；真源在 catalog，禁止前端再写死）。
type AdmissionPreset struct {
	Value          string   `json:"value" description:"预设键，如 webhook"`
	Label          string   `json:"label"`
	Description    string   `json:"description,omitempty"`
	OverlapPolicy  string   `json:"overlap_policy"`
	CoalescePolicy string   `json:"coalesce_policy"`
	CoalesceDims   []string `json:"coalesce_dims,omitempty" description:"建议指纹维度；空则用 coalesce_dim_presets 默认三项"`
}

// PipelineTaskCatalog 流水线运行字典。
type PipelineTaskCatalog struct {
	Statuses            []*CatalogOption   `json:"statuses" description:"状态枚举"`
	TriggerSources      []*CatalogOption   `json:"trigger_sources" description:"触发来源枚举"`
	WorkspaceAffinities []*CatalogOption   `json:"workspace_affinities" description:"共享目录亲和策略"`
	WorkspaceGCPolicies []*CatalogOption   `json:"workspace_gc_policies" description:"共享目录回收策略"`
	WorkspaceBackends   []*CatalogOption   `json:"workspace_backends" description:"共享目录存储后端"`
	AdmissionStates     []*CatalogOption   `json:"admission_states" description:"准入状态"`
	LockScopes          []*CatalogOption   `json:"lock_scopes" description:"准入锁作用域"`
	OverlapPolicies     []*CatalogOption   `json:"overlap_policies" description:"撞锁策略"`
	CoalescePolicies    []*CatalogOption   `json:"coalesce_policies" description:"等待合并策略"`
	AdmissionErrorCodes []*CatalogOption   `json:"admission_error_codes" description:"准入稳定错误码"`
	AdmissionPresets    []*AdmissionPreset `json:"admission_presets" description:"准入推荐组合（如 webhook）"`
	CoalesceDimPresets  []*CatalogOption   `json:"coalesce_dim_presets" description:"合并指纹维度候选项"`
	DurationWindows     []*CatalogOption   `json:"duration_windows" description:"分析时间窗"`
	SlowFilters         []*CatalogOption   `json:"slow_filters" description:"慢运行墙钟下限"`
	DurationSorts       []*CatalogOption   `json:"duration_sorts" description:"耗时排序"`
	DurationHist        []*CatalogOption   `json:"duration_hist" description:"墙钟耗时分布桶"`
	AnomalyKinds        []*CatalogOption   `json:"anomaly_kinds" description:"运行异常类型"`
}

// DefaultPipelineTaskCatalog 返回内置 pipeline_task 字典。
func DefaultPipelineTaskCatalog() *PipelineTaskCatalog {
	return &PipelineTaskCatalog{
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_PENDDING), "等待中", catalog.Group("active"), catalog.Desc("含即将执行与准入等待；看 admission_state 区分")),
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
		AdmissionStates: []*CatalogOption{
			catalog.Opt(string(ADMISSION_STATE_NONE), "无准入等待", catalog.Desc("allow / 无锁 / 终态清空")),
			catalog.Opt(string(ADMISSION_STATE_WAITING), "等待资源组", catalog.Desc("已入队，未获锁，未占 Agent")),
			catalog.Opt(string(ADMISSION_STATE_MATERIALIZING), "落步骤中", catalog.Desc("已获锁、正在写 DAG；算持锁")),
			catalog.Opt(string(ADMISSION_STATE_ACQUIRED), "已获锁", catalog.Desc("步骤已落库，可推进")),
		},
		LockScopes: []*CatalogOption{
			catalog.Opt(string(LOCK_SCOPE_TEMPLATE), "按模板", catalog.Desc("同空间同 template_id 串行")),
			catalog.Opt(string(LOCK_SCOPE_GROUP), "按并发组", catalog.Desc("填了 concurrency_group 时自动生效；跨模板串行")),
			catalog.Opt(string(LOCK_SCOPE_TEMPLATE_APP), "按模板+服务/应用", catalog.Desc("同模板不同 service_id（或 application_id）可并行（如 shop-api ∥ shop-web）；无键时降级按模板")),
		},
		OverlapPolicies: []*CatalogOption{
			catalog.Opt(string(OVERLAP_FORBID), "拒绝", catalog.Desc("撞锁立即 409；默认")),
			catalog.Opt(string(OVERLAP_QUEUE), "排队等待", catalog.Desc("有界准入等待；获锁后再跑")),
			catalog.Opt(string(OVERLAP_ALLOW), "允许并行", catalog.Desc("跳过互斥；须确认无共享副作用")),
			catalog.Opt(string(OVERLAP_REPLACE), "替换进行中", catalog.Desc("仅手动触发可打断持锁；系统触发降级排队；门禁中可配 replace_after_gate=false")),
		},
		CoalescePolicies: []*CatalogOption{
			catalog.Opt(string(COALESCE_NONE), "不合并"),
			catalog.Opt(string(COALESCE_SAME_FINGERPRINT), "同指纹拒绝重复", catalog.Desc("已有同指纹等待则 409")),
			catalog.Opt(string(COALESCE_KEEP_LATEST), "同指纹只留最新", catalog.Desc("旧 waiting 标 canceled；打爆发")),
		},
		AdmissionErrorCodes: []*CatalogOption{
			catalog.Opt(CodeAdmissionBusy, "资源组忙"),
			catalog.Opt(CodeAdmissionQueueFull, "准入等待已满", catalog.Desc("HTTP 429")),
			catalog.Opt(CodeAdmissionWaitTimeout, "准入等待超时"),
			catalog.Opt(CodeAdmissionCoalesced, "同指纹已合并"),
			catalog.Opt(CodeAdmissionReplaced, "被替换取消"),
			catalog.Opt(CodeAdmissionEmptyDAG, "获锁后空 DAG"),
		},
		AdmissionPresets: []*AdmissionPreset{
			{
				Value:          "webhook",
				Label:          "Webhook 推荐",
				Description:    "高并发推送：有界排队 + 同指纹只留最新（不强制改存量模板）",
				OverlapPolicy:  string(OVERLAP_QUEUE),
				CoalescePolicy: string(COALESCE_KEEP_LATEST),
				CoalesceDims:   DefaultCoalesceDims(),
			},
		},
		CoalesceDimPresets: []*CatalogOption{
			catalog.Opt("application_id", "application_id", catalog.Group("default"), catalog.Desc("应用 ID")),
			catalog.Opt("git_ref", "git_ref", catalog.Group("default"), catalog.Desc("分支/标签")),
			catalog.Opt("commit_sha", "commit_sha", catalog.Group("default"), catalog.Desc("提交 SHA")),
			catalog.Opt("service_id", "service_id", catalog.Desc("服务 ID")),
			catalog.Opt("blueprint_entity", "blueprint_entity", catalog.Desc("蓝图实体")),
			catalog.Opt("params_hash", "params_hash", catalog.Desc("运行参数稳定哈希")),
		},
		DurationWindows: []*CatalogOption{
			catalog.Opt("24h", "近 24 小时", catalog.Hint("值班排障默认窗")),
			catalog.Opt("7d", "近 7 天", catalog.Hint("周运营回顾")),
			catalog.Opt("30d", "近 30 天", catalog.Hint("模板与容量优化基线")),
		},
		SlowFilters: []*CatalogOption{
			catalog.Opt("300000", "墙钟 ≥ 5 分钟"),
			catalog.Opt("900000", "墙钟 ≥ 15 分钟"),
			catalog.Opt("1800000", "墙钟 ≥ 30 分钟"),
		},
		DurationSorts: []*CatalogOption{
			catalog.Opt("start_at", "按开始时间"),
			catalog.Opt("run_ms", "按墙钟耗时"),
		},
		DurationHist: task.DurationHistOptions(),
		AnomalyKinds: []*CatalogOption{
			catalog.Opt(AnomalyFailed, "失败"),
			catalog.Opt(AnomalyTimeout, "超时失败"),
			catalog.Opt(AnomalyCanceled, "已取消"),
			catalog.Opt(AnomalyAdmissionWait, "等资源组"),
			catalog.Opt(AnomalyAudit, "待审核"),
			catalog.Opt(AnomalyWaiting, "步骤等待中"),
			catalog.Opt(AnomalyEscalation, "即将超时"),
			catalog.Opt(AnomalyLiveSlow, "进行中过久"),
		},
	}
}
