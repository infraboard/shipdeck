package releasesession

// SessionTypeGuide 发布会话类型选型指引（catalog 下发，供创建页展示）。
type SessionTypeGuide struct {
	SessionType    string               `json:"session_type" description:"会话类型"`
	Tagline        string               `json:"tagline" description:"tagline"`
	IndustryAnalog string               `json:"industry_analog" description:"industry analog"`
	Summary        string               `json:"summary" description:"摘要"`
	DeployUnitSpec *GuideDeployUnitSpec `json:"deploy_unit_spec,omitempty" description:"deploy unit spec"`
	WhenToUse      []string             `json:"when_to_use" description:"when to use"`
	TypicalFlow    []string             `json:"typical_flow" description:"typical flow"`
	Prerequisites  string               `json:"prerequisites" description:"prerequisites"`
	AvoidWhen      []string             `json:"avoid_when" description:"avoid when"`
	CompareWith    []GuideCompare       `json:"compare_with,omitempty" description:"compare with"`
}

// GuideDeployUnitSpec 该会话类型对部署单元的数量与角色要求（选型核心约束）。
type GuideDeployUnitSpec struct {
	CountSummary string              `json:"count_summary" description:"count summary"`
	Description  string              `json:"description,omitempty" description:"描述"`
	Roles        []GuideDeployUnitRole `json:"roles,omitempty" description:"roles"`
	LaneNote     string              `json:"lane_note,omitempty" description:"lane note"`
}

// GuideDeployUnitRole 单个槽位 / 单元的角色说明。
type GuideDeployUnitRole struct {
	Name string `json:"name" description:"名称"`
	Desc string `json:"desc" description:"desc"`
}

// GuideCompare 与相近行业方案的对照说明。
type GuideCompare struct {
	Name string `json:"name" description:"名称"`
	Note string `json:"note" description:"备注"`
}

// sessionGoal 五种会话类型的共同目标（文案片段）。
const sessionGoal = "目标一致：在一次会话内完成对对外服务（standard/serving）集群的版本升级；办结时新版本应已稳态承接流量，旧版本副本/实例已缩容至 0 或停止释放。"

func DefaultSessionTypeGuides() []*SessionTypeGuide {
	return []*SessionTypeGuide{
		{
			SessionType:    string(SESSION_DIRECT),
			Tagline:        "单槽滚动升级，完成一次对外服务发布",
			IndustryAnalog: "对标 K8s Rolling Update、GitLab Deploy、Jenkins 直推（单 Deployment）",
			Summary:        sessionGoal + " 直发在单个部署单元上滚动替换副本，无泳道切流；适合单槽或无多槽基础设施的场景。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "恰好 1 个部署单元",
				Description:  "会话绑定一个 deploy_unit_id，对该单元执行 deploy.roll 完成升级；无需 lane_id。",
				Roles: []GuideDeployUnitRole{
					{Name: "对外服务单元 ×1", Desc: "release_shape=single、capacity_class=standard，承接主流量；rolling/recreate 将旧副本逐批替换为新版本。"},
				},
				LaneNote: "预发槽（validation/pre_release）为可选单元，全量验证也用直发对准该单元；与下面多槽会话不同。",
			},
			WhenToUse: []string{
				"单槽 K8s Deployment / 单实例组，直接升级对外服务",
				"开发 / 测试环境日常迭代",
				"可接受短暂滚动替换、无需先验后切",
				"紧急热修（配合 breakglass）",
			},
			TypicalFlow: []string{
				"deploy.roll → 对外服务单元滚动升级到新版本",
				"观察部署记录与健康检查，确认副本已全部为新版本",
				"complete（办结：本次对外服务升级完成）",
			},
			Prerequisites: "服务+环境下已有 1 个 standard/single 部署单元（或明确绑定的 deploy_unit_id）。",
			AvoidWhen: []string{
				"需要零停机「先验后切」→ 蓝绿分批",
				"需要按百分比渐进放量 → 金丝雀",
				"需要灰度槽白名单先验再切主流量 → 灰度发布",
			},
			CompareWith: []GuideCompare{
				{Name: "K8s rollingUpdate", Note: "等价于单 Deployment 滚动升级；会话用于审计与 Pipeline 闸门。"},
			},
		},
		{
			SessionType:    string(SESSION_BLUE_GREEN),
			Tagline:        "人工控批：先对新集群 +N 验活，再对老集群 -N",
			IndustryAnalog: "对标网关/前置服务双池发布：两集群挂共用 LB，由人控制每批新旧实例个数与观察窗口",
			Summary:        sessionGoal + " 典型：老版本集群现有 20 个实例；升级时对侧集群先 +2 并观察 LB 下这 2 个能否正常工作——异常则把这 2 个下掉、老版本不动；正常再对老版本 -2。循环直至老版本为 0、新版本承接全量。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内恰好 2 个标准集群（blue + green），必须",
				Description:  "一侧跑当前主版本（如 20 实例），另一侧空闲或承接增量；每批由人决定扩几个、观察多久，验证通过后再等量缩减老版本。",
				Roles: []GuideDeployUnitRole{
					{Name: "主版本集群（如 blue）", Desc: "slot_role=blue；当前承接主流量的集群，分批阶段保持实例数，仅在验证通过后按批 -N。"},
					{Name: "对侧集群（如 green）", Desc: "slot_role=green；每批先 deploy.roll +N 拉起新版本实例，经验证后再配合主版本侧 -N。"},
				},
				LaneNote: "两集群须挂同一 LB。每批节奏：对侧 +N → 观察 →（失败：对侧 -N 回滚）/（成功：主版本 -N）→ 下一批。",
			},
			WhenToUse: []string{
				"需要人工控制每批新旧实例个数，而非一次性切流或自动权重",
				"网关、网络前置等经 LB 多实例对外，可逐批观察健康与业务指标",
				"希望异常时仅撤回本批新增实例，不影响尚未迁移的老实例",
			},
			TypicalFlow: []string{
				"初始：主版本集群 20 实例，对侧 0（或旧版残留）",
				"deploy.roll → 对侧集群 +2（新版本，本批增量）",
				"观察 LB 下新增 2 实例：健康检查、连接、业务指标",
				"若异常：deploy.roll → 对侧 -2（仅下掉本批，主版本仍 20）",
				"若正常：deploy.roll → 主版本集群 -2（变为 18，对侧保持 2）",
				"重复「对侧 +N → 观察 → 主版本 -N」直至主版本 0、新版本全量",
				"complete",
			},
			Prerequisites: "lane 内 blue + green 双单元；两集群已注册同一 LB 后端池。",
			AvoidWhen: []string{
				"仅单槽 K8s Deployment 滚动即可 → 直发",
				"希望按权重 5%→100% 渐进 → 金丝雀",
				"需白名单灰度先验 → 灰度发布",
			},
			CompareWith: []GuideCompare{
				{Name: "一次性蓝绿切流", Note: "本类型不强调一切切换；强调人控每批个数，先验新再缩旧。"},
				{Name: "金丝雀", Note: "金丝雀调 LB 权重百分比；蓝绿分批调两侧实例个数。"},
			},
		},
		{
			SessionType:    string(SESSION_CANARY),
			Tagline:        "slot_b 渐进接流，slot_a 稳态收尾",
			IndustryAnalog: "对标 Argo Rollouts / Istio：stable + canary 双池，按 LB 权重 5%→100% 渐进放量",
			Summary:        sessionGoal + " 典型：slot_a（stable）跑当前主版本满副本；slot_b（canary）先 deploy.roll 拉起新版本少量实例，再多次 promote_weight 把流量从 5% 调到 100%；全量验证通过后 slot_a 升版、slot_b 缩至 0 后办结。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内 2 个标准单元：slot_a（stable）+ slot_b（canary），必须",
				Description:  "release_shape=multi_slot；两池挂同一 LB。权重由会话 promote_weight 记在 lane 级，不靠 is_active 离散切流。",
				Roles: []GuideDeployUnitRole{
					{Name: "slot_a（stable）", Desc: "主版本池，初始承接大部分流量；办结前应运行新版本并恢复 100% 权重。"},
					{Name: "slot_b（canary）", Desc: "金丝雀池，先部署新版本；promote_weight 把 weight% 打到本槽，收尾缩容至 0。"},
				},
				LaneNote: "promote_weight 映射：slot_b=weight%，slot_a=100-weight%。异常回滚：promote_weight 0% + slot_b 缩容。",
			},
			WhenToUse: []string{
				"生产按百分比渐进放量（5%→20%→…→100%）",
				"有监控体系，每步调权前可人工确认",
				"与蓝绿分批（控实例个数）、灰度发布（白名单先验）区分",
			},
			TypicalFlow: []string{
				"初始：slot_a v1×N，slot_b 0",
				"deploy.roll → slot_b（v2，拉起少量副本）",
				"promote_weight 5% → 观察 / ack_verify",
				"promote_weight 20% → 50% → … → 100%",
				"deploy.roll → slot_a 升到 v2",
				"promote_weight 100%→slot_a 或 0%→slot_b（稳态归位，可选）",
				"deploy.roll → slot_b 缩容至 0",
				"complete",
			},
			Prerequisites: "lane 内 slot_a + slot_b，均为 standard multi_slot；共用 gateway_ref/LB。",
			AvoidWhen: []string{
				"人控每批实例个数迁移 → 蓝绿分批",
				"需白名单先验 → 灰度发布",
				"单槽 rolling 即可 → 直发",
			},
			CompareWith: []GuideCompare{
				{Name: "Argo Rollouts", Note: "setWeight 对应 promote_weight；缩旧/升 stable 需会话内 deploy.roll。"},
				{Name: "蓝绿分批", Note: "蓝绿分批调两侧实例个数；金丝雀调 LB 权重百分比。"},
			},
		},
		{
			SessionType:    string(SESSION_GRAY),
			Tagline:        "A/B 标准槽切流，灰度验证槽随会话自动创建",
			IndustryAnalog: "对标「先灰度环境验证 → 再 A/B 生产切换」；灰度槽克隆当前主流量槽，会话结束自动释放",
			Summary:        sessionGoal + " 泳道内持久保留标准 A/B 双槽（multi_slot，slot_a + slot_b）承接主流量切换；创建会话时系统克隆**当前承接主流量的 slot_a 或 slot_b** 自动创建临时灰度验证槽，白名单验证通过后升级空闲 A/B 槽、switch_traffic 切流、缩旧槽至 0，办结/取消时自动释放灰度槽。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内 2 个标准部署单元（slot_a + slot_b），必须",
				Description:  "lane 内只需预置标准 A/B 双槽（multi_slot），用于新旧流量离散切换。灰度验证槽不要求预置——创建会话时由系统克隆当前有流量的 A 或 B 槽自动创建，办结/取消后自动释放。",
				Roles: []GuideDeployUnitRole{
					{Name: "标准槽 A（slot_a）", Desc: "capacity_class=standard，release_shape=multi_slot；与 slot_b 组成 A/B 服务对，承接主流量切换。"},
					{Name: "标准槽 B（slot_b）", Desc: "capacity_class=standard，release_shape=multi_slot；与 slot_a 对等；验证通过后 deploy.roll 升版，switch_traffic 切到新版。"},
				},
				LaneNote: "必须选择 lane_id。无需手工创建灰度槽（validation/gray）。预发槽（pre_release）为可选独立单元，用直发发布。",
			},
			WhenToUse: []string{
				"新版本必须先经白名单/小范围验证，再切 A/B 主流量",
				"希望灰度验证槽随会话生命周期自动创建与释放，不长期占用 lane",
				"合规要求「先验后切」，且收尾方式与蓝绿分批类似（A/B 离散切换）",
			},
			TypicalFlow: []string{
				"创建会话 → 系统克隆当前主流量 A/B 槽，自动 provision 临时灰度槽",
				"deploy.roll → 临时灰度槽（新版本）",
				"apply_whitelist 限制验证范围",
				"ack_verify 确认灰度验证通过",
				"deploy.roll → 空闲 A/B 标准槽（升版到新版本）",
				"switch_traffic → 主流量切到新版本 A/B 槽",
				"deploy.roll → 旧 A/B 槽缩容至 0",
				"complete → 系统自动 release 临时灰度槽",
			},
			Prerequisites: "lane 内恰好 2 个 standard multi_slot 单元：slot_a + slot_b。不要求、也不需预置灰度槽。",
			AvoidWhen: []string{
				"生产主泳道按百分比渐进放量 → 金丝雀",
				"双槽对等一切切换、无需灰度先验 → 蓝绿分批",
				"单槽滚动即可 → 直发",
			},
			CompareWith: []GuideCompare{
				{Name: "蓝绿分批", Note: "蓝绿分批用持久 blue/green 双集群 + 共用 LB，按批 +N/-N 迁移；灰度多一步会话级临时灰度槽白名单先验。"},
				{Name: "金丝雀", Note: "金丝雀用 multi_slot 权重渐进；灰度用白名单验证后离散 switch_traffic 到 A/B 标准槽。"},
			},
		},
		{
			SessionType:    string(SESSION_SEQUENTIAL),
			Tagline:        "VM 逐台升级，完成对外服务全实例发布",
			IndustryAnalog: "对标 Ansible serial、传统运维逐台发版、ASG 逐批替换",
			Summary:        sessionGoal + " 逐台在单个 VM/实例组单元内按批推进，全部实例升级到新版本后办结。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "通常 1 个 VM / 实例组部署单元",
				Description:  "strategy=sequential；一台或一批实例升级完成后继续下一批。",
				Roles: []GuideDeployUnitRole{
					{Name: "VM 单元 ×1", Desc: "platform=vm / instance_group；机内全部实例最终运行新版本，旧实例逐批替换或停止。"},
				},
				LaneNote: "需 lane_id；多机组蓝绿分批仍用 blue_green 会话。",
			},
			WhenToUse: []string{
				"虚拟机、物理机投放面",
				"需「发一台、看一台」降低风险",
				"维护窗口内分批替换实例",
			},
			TypicalFlow: []string{
				"deploy.roll（strategy=sequential，启动逐台计划）",
				"deploy.continue_batch 推进下一台/下一批，直至全部实例为新版本",
				"确认旧实例已停止或释放",
				"complete（对外服务全部实例已升级）",
			},
			Prerequisites: "VM / instance_group 类部署单元，支持 sequential 策略。",
			AvoidWhen: []string{
				"K8s 无状态单槽 → 直发 rolling",
				"需槽位切流 → 蓝绿分批/灰度/金丝雀",
			},
			CompareWith: []GuideCompare{
				{Name: "Ansible serial", Note: "逐台推进；批进度由 deploy.continue_batch 表达。"},
			},
		},
	}
}
