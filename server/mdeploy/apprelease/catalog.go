package apprelease

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type ApplicationReleaseCatalog struct {
	Statuses                  []*catalog.Option `json:"statuses"`
	Outcomes                  []*catalog.Option `json:"outcomes"`
	StageStatuses             []*catalog.Option `json:"stage_statuses"`
	Admissions                []*catalog.Option `json:"admissions"`
	PathProfiles              []*catalog.Option `json:"path_profiles"`
	ChangeKinds               []*catalog.Option `json:"change_kinds"`
	TrackKeys                 []*catalog.Option `json:"track_keys"`
	ReleasePhases             []*catalog.Option `json:"release_phases"`
	TrackStatuses             []*catalog.Option `json:"track_statuses"`
	ExecutionModes            []*catalog.Option `json:"execution_modes"`
	RemediationModes          []*catalog.Option `json:"remediation_modes"`
	RemediationStatuses       []*catalog.Option `json:"remediation_statuses"`
	MemberRemediationStatuses []*catalog.Option `json:"member_remediation_statuses"`
	ApprovalProviders         []*catalog.Option `json:"approval_providers"`
	ApprovalStatuses          []*catalog.Option `json:"approval_statuses"`
	CDBlockers                []*catalog.Option `json:"cd_blockers"`
}

func DefaultApplicationReleaseCatalog() *ApplicationReleaseCatalog {
	return &ApplicationReleaseCatalog{
		Statuses: []*catalog.Option{
			catalog.Opt(string(RELEASE_STATUS_DRAFT), "草稿"),
			catalog.Opt(string(RELEASE_STATUS_IN_PROGRESS), "进行中"),
			catalog.Opt(string(RELEASE_STATUS_COMPLETED), "已关单"),
			catalog.Opt(string(RELEASE_STATUS_ABORTED), "已终止"),
			catalog.Opt(string(RELEASE_STATUS_FAILED), "失败"),
		},
		Outcomes: []*catalog.Option{
			catalog.Opt(string(RELEASE_OUTCOME_SUCCESS), "成功"),
			catalog.Opt(string(RELEASE_OUTCOME_FAILED), "失败"),
			catalog.Opt(string(RELEASE_OUTCOME_ABORTED), "终止"),
			catalog.Opt(string(RELEASE_OUTCOME_ROLLED_BACK), "已回滚"),
		},
		StageStatuses: []*catalog.Option{
			catalog.Opt(string(STAGE_STATUS_PENDING), "待开始",
				catalog.Hint("成员制品未绑齐；在服务行逐个绑定后进入「就绪」"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_READY), "就绪",
				catalog.Hint("制品已齐，可开执行（服务行单服务 / 阶段更多里全链路）"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_RELEASING), "发布中",
				catalog.Hint("已打开执行面；验证通过后进入「已验证」"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_VERIFIED), "已验证",
				catalog.Hint("执行面已验证；可「通过并推进」进入下一环境"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_PASSED), "已通过",
				catalog.Hint("本环境阶段完成；焦点将落到下一环境"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_FAILED), "失败",
				catalog.Hint("执行失败；可打回重试或开补救回滚"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_SKIPPED), "已跳过",
				catalog.Hint("本阶段被跳过，不参与主轴推进"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
			catalog.Opt(string(STAGE_STATUS_ROLLING_BACK), "回滚中",
				catalog.Hint("补救回滚进行中；完成后在补救区办结"),
				catalog.Detail("生命周期：待开始 → 就绪 → 发布中 → 已验证 → 已通过。打回回到就绪并清空执行面。")),
		},
		Admissions: []*catalog.Option{
			catalog.Opt(string(ADMISSION_NONE), "无需审批"),
			catalog.Opt(string(ADMISSION_PENDING), "待审批"),
			catalog.Opt(string(ADMISSION_PASSED), "已通过"),
			catalog.Opt(string(ADMISSION_FAILED), "已驳回"),
		},
		PathProfiles: []*catalog.Option{
			catalog.Opt(string(PATH_PROFILE_STANDARD), "标准",
				catalog.Hint("日常完整主轴；环境按空间已有站自选，不强制满站"),
				catalog.Detail("同一套发版系统的黄金路径。建议开发→测试→预发→生产；空间缺站时按现有可用环境顺序勾选。不豁免质量门。"),
			),
			catalog.Opt(string(PATH_PROFILE_HOTFIX), "热修",
				catalog.Hint("紧急缩短路径；须事故原因；生产门不豁免"),
				catalog.Detail("同系统 fast-track：裁非必要等待站（建议测试→生产或仅生产），强制 incident/remark。非逃逸门禁，与破窗正交。"),
			),
		},
		ChangeKinds: []*catalog.Option{
			catalog.Opt(string(CHANGE_KIND_CODE), "代码变更",
				catalog.Hint("默认：以制品/代码为主的发版"),
			),
			catalog.Opt(string(CHANGE_KIND_CONFIG_ONLY), "纯配置",
				catalog.Hint("仅配置发布号；开始发版前成员须带 config_release_no"),
				catalog.Detail("仍走同套阶段与审批；不豁免制品绑定与质量门。"),
			),
			catalog.Opt(string(CHANGE_KIND_MIXED), "代码+配置",
				catalog.Hint("同单同时带制品与配置发布号"),
			),
		},
		ReleasePhases: []*catalog.Option{
			catalog.Opt(string(RELEASE_PHASE_PRE), "预发",
				catalog.Hint("打本环境的预发单元，不接公网主流量"),
			),
			catalog.Opt(string(RELEASE_PHASE_GRAY), "灰度白名单验证",
				catalog.Hint("按白名单打到临时验证槽，主流量仍是旧版本；验证槽可能回收"),
			),
			catalog.Opt(string(RELEASE_PHASE_FORMAL), "正式",
				catalog.Hint("主流量切到本次版本。不能关闭，排在最后"),
			),
		},
		TrackKeys: []*catalog.Option{
			catalog.Opt(string(TRACK_KEY_FUNCTIONAL), "功能",
				catalog.Hint("业务功能，可带桩。按服务，配了套件位置才出现"),
			),
			catalog.Opt(string(TRACK_KEY_API), "接口",
				catalog.Hint("该服务自己的接口契约"),
			),
			catalog.Opt(string(TRACK_KEY_E2E), "端到端",
				catalog.Hint("跨服务的用户旅程，对着环境入口或候选"),
			),
			catalog.Opt(string(TRACK_KEY_LOADTEST), "压测",
				catalog.Hint("性能/容量验证（可并行环境，本切片仅手工决裁）"),
			),
			catalog.Opt(string(TRACK_KEY_SECURITY), "安全",
				catalog.Hint("安全扫描或渗透结论"),
			),
			catalog.Opt(string(TRACK_KEY_INTEGRATION), "集成",
				catalog.Hint("联调/集成验证"),
			),
			catalog.Opt(string(TRACK_KEY_CUSTOM), "自定义",
				catalog.Hint("其它验证点，用 label/note 说明"),
			),
		},
		TrackStatuses: []*catalog.Option{
			catalog.Opt(string(TRACK_STATUS_PENDING), "待完成"),
			catalog.Opt(string(TRACK_STATUS_PASSED), "已通过"),
			catalog.Opt(string(TRACK_STATUS_FAILED), "失败"),
			catalog.Opt(string(TRACK_STATUS_SKIPPED), "已跳过"),
		},
		ExecutionModes: []*catalog.Option{
			catalog.Opt(string(EXECUTION_MODE_SINGLE), "单服务会话"),
			catalog.Opt(string(EXECUTION_MODE_FULL_LINK), "全链路 Program"),
		},
		RemediationModes: []*catalog.Option{
			catalog.Opt(string(REMEDIATION_MODE_MANUAL), "人工逐服务"),
			catalog.Opt(string(REMEDIATION_MODE_AUTO_BATCH), "自动批量"),
		},
		RemediationStatuses: []*catalog.Option{
			catalog.Opt(string(REMEDIATION_STATUS_PENDING), "待开始"),
			catalog.Opt(string(REMEDIATION_STATUS_IN_PROGRESS), "进行中"),
			catalog.Opt(string(REMEDIATION_STATUS_COMPLETED), "已完成"),
			catalog.Opt(string(REMEDIATION_STATUS_ABORTED), "已终止"),
			catalog.Opt(string(REMEDIATION_STATUS_FAILED), "失败"),
		},
		MemberRemediationStatuses: []*catalog.Option{
			catalog.Opt(string(MEMBER_REMEDIATION_PENDING), "待回滚", catalog.Color("gray")),
			catalog.Opt(string(MEMBER_REMEDIATION_ROLLING), "回滚中", catalog.Color("arcoblue")),
			catalog.Opt(string(MEMBER_REMEDIATION_VERIFIED), "已验证回滚", catalog.Color("orangered")),
			catalog.Opt(string(MEMBER_REMEDIATION_DONE), "已回滚", catalog.Color("orangered"),
				catalog.Hint("已按发版前基线收回，不算正向发布成功")),
			catalog.Opt(string(MEMBER_REMEDIATION_SKIPPED), "已跳过", catalog.Color("gray")),
			catalog.Opt(string(MEMBER_REMEDIATION_FAILED), "回滚失败", catalog.Color("red")),
		},
		ApprovalProviders: []*catalog.Option{
			catalog.Opt(string(APPROVAL_PROVIDER_BUILTIN), "内置审批"),
			catalog.Opt(string(APPROVAL_PROVIDER_WEBHOOK), "外部 Webhook",
				catalog.Hint("由外部 OA/自动化回调决裁；站内不可点通过/驳回")),
		},
		ApprovalStatuses: []*catalog.Option{
			catalog.Opt(string(APPROVAL_TICKET_PENDING), "待审批"),
			catalog.Opt(string(APPROVAL_TICKET_APPROVED), "已通过"),
			catalog.Opt(string(APPROVAL_TICKET_REJECTED), "已驳回"),
			catalog.Opt(string(APPROVAL_TICKET_CANCELED), "已取消"),
		},
		CDBlockers: []*catalog.Option{
			catalog.Opt(BlockerMissingUnit, "缺少部署单元", catalog.Hint("去部署单元向导创建")),
			catalog.Opt(BlockerLaneIncomplete, "泳道不成对", catalog.Hint("补齐蓝绿/多槽对端")),
			catalog.Opt(BlockerTrafficUnbound, "未绑定流量入口", catalog.Hint("绑定网关或补 backend_ref")),
			catalog.Opt(BlockerNoArtifact, "无可用制品", catalog.Hint("先跑 CI")),
			catalog.Opt(BlockerGateBlock, "质量门阻断", catalog.Hint("换制品或处理证据")),
			catalog.Opt(BlockerAdmissionRequired, "待环境准入", catalog.Hint("申请准入后等人批")),
			catalog.Opt(BlockerSessionTypeAmbiguous, "未钉放量方式", catalog.Hint("在部署单元向导选择金丝雀或灰度滚动")),
			catalog.Opt(BlockerShapeSessionMismatch, "会话类型与档案不兼容", catalog.Hint("改单元档案，不要在开执行改类型")),
			catalog.Opt(BlockerAccessUnbound, "未接入访问入口", catalog.Hint("直发不挡发布；去添加环境网关或打开 Exposure")),
		},
	}
}
