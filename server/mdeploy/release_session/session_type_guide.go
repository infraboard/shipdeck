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
	CountSummary string                `json:"count_summary" description:"count summary"`
	Description  string                `json:"description,omitempty" description:"描述"`
	Roles        []GuideDeployUnitRole `json:"roles,omitempty" description:"roles"`
	LaneNote     string                `json:"lane_note,omitempty" description:"lane note"`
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

// sessionGoal 各会话类型的共同目标（文案片段）。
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
				"需要新槽整版就绪后放量到 100%、再退旧槽 → 灰度滚动",
				"需要白名单先验 → 在发版策略里勾选灰度白名单验证阶段",
			},
			CompareWith: []GuideCompare{
				{Name: "K8s rollingUpdate", Note: "等价于单 Deployment 滚动升级；会话用于审计与 Pipeline 闸门。"},
			},
		},
		{
			SessionType:    string(SESSION_BLUE_GREEN),
			Tagline:        "人控本批 +N/-N，Ready 后平台按副本自动切流比例",
			IndustryAnalog: "对标双池挂共用 LB：扩新缩旧迁容量；流量比例跟就绪实例走，不必人手填百分比",
			Summary:        sessionGoal + " 典型：主版本侧 10 实例接流；对侧先 +N 拉起本场版本，Ready 后网关自动按就绪占比分流；观察通过后再对主侧 -N（可攒批一次缩完）。异常只撤回对侧本批。禁止扩容旧侧；未就绪时禁止减满载旧侧。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内恰好 2 个标准集群（blue + green），必须",
				Description:  "一侧为主版本（接流），另一侧为对侧增量；人定每批 N。流量由平台按 Ready 写入 Upstream，用户不手填切流%。",
				Roles: []GuideDeployUnitRole{
					{Name: "主版本集群（如 blue/green 中接流侧）", Desc: "当前承接主流量；分批中只允许 -N，禁止扩容。"},
					{Name: "对侧集群", Desc: "先 deploy +N 本场版本；Ready 后自动获得对应入口权重。"},
				},
				LaneNote: "两集群挂同一 LB/Upstream。节奏：对侧 +N → 自动权重 → 观察 → 主侧 -N。详情见 BLUE_GREEN_CAPACITY_TRAFFIC.md。",
			},
			WhenToUse: []string{
				"需要人工控制每批新旧实例个数，而非按请求百分比金丝雀",
				"网关/前置等多实例对外，希望流量随副本自然迁移",
				"希望异常时仅撤回本批新增实例，不影响尚未迁移的老实例",
			},
			TypicalFlow: []string{
				"初始：主版本侧 10 Ready，对侧 0",
				"deploy.roll → 对侧首次落地本场制品并 +N",
				"平台：Ready 后按就绪占比 SetWeights（用户不调权）",
				"观察入口与业务指标",
				"若异常：deploy.scale → 对侧 -N → 自动调权",
				"若正常：deploy.scale → 主侧 -N（或最后一次性到 0）→ 自动调权；对侧继续 +N 也走 scale",
				"主侧 0、对侧全量 → ack_verify → complete",
			},
			Prerequisites: "lane 内 blue + green；各槽 backend_ref 已挂同一网关 Upstream。",
			AvoidWhen: []string{
				"仅单槽 K8s Deployment 滚动即可 → 直发",
				"希望按权重 5%→20% 人手抽检 → 金丝雀",
				"希望整槽就绪后整体放量到 100% 再退旧槽 → 灰度滚动",
				"需白名单先验 → 发版策略的灰度白名单验证阶段",
			},
			CompareWith: []GuideCompare{
				{Name: "金丝雀", Note: "金丝雀人控 LB 百分比；蓝绿人控副本 N，权重由 Ready 自动推。"},
				{Name: "一次性蓝绿翻牌", Note: "仍可用 switch_traffic 作纠偏；默认叙事是分批 +N/-N + 自动权重。"},
			},
		},
		{
			SessionType:    string(SESSION_SLOT_ROLLOUT),
			Tagline:        "A/B 对等双槽交替：新槽整版就绪后放量到 100%，再收掉旧槽",
			IndustryAnalog: "对标「整槽切流」：先把完整新版本起在另一槽，验活后权重 0%→100% 迁移，旧槽缩到 0",
			Summary:        sessionGoal + " 典型：slot_a 跑老版本承接主流量；slot_b 起完整新版本（承载全量副本）并验活；把权重从 0% 逐级放到 100% 由 slot_b 承接全量；确认后把 slot_a 缩到 0。下一轮发布时两槽对调（A/B 交替）。新版本在接真实流量前已整版就绪，比金丝雀更稳。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内 2 个标准单元：slot_a + slot_b（对等），必须",
				Description:  "release_shape=multi_slot、intended_session_type=slot_rollout；两槽挂同一 LB，**对等、可交替**。权重由 promote_weight 记在 lane 级：候选（新）槽 = weight%，旧槽 = 100-weight%。",
				Roles: []GuideDeployUnitRole{
					{Name: "slot_a（对等槽）", Desc: "与 slot_b 对等；可作旧版本接流侧，也可作新版本候选侧（两轮交替）。"},
					{Name: "slot_b（对等槽）", Desc: "与 slot_a 对等；先 deploy.roll 起完整新版本并验活，或作为旧版本接流侧。"},
				},
				LaneNote: "promote_weight 映射：候选（新）槽 = weight%，旧槽 = 100-weight%。候选槽由会话 deploy.roll 落在哪一槽决定（A/B 交替，不假定 slot_b）。异常：promote_weight 0% 收回。办结要求新槽已到 100%（旧槽可随后缩 0）。",
			},
			WhenToUse: []string{
				"有多槽基础设施，希望「先起整版、再整体切量」，不把未验证流量打到新版本",
				"multi_slot 档案没声明放量方式（没写 IntendedSessionType）时的默认方式",
				"希望按 0%→N%→100% 人工确认每一步",
			},
			TypicalFlow: []string{
				"初始：slot_a v1 全量接流，slot_b 0",
				"deploy.roll → slot_b 起完整新版本（v2）并验活",
				"promote_weight 0%→25%→50%→100%（每步观察）",
				"deploy.roll → slot_a 缩容到 0（旧版本退场）",
				"ack_verify → complete",
				"下一轮：slot_b 接流，新版本起在 slot_a（A/B 交替）",
			},
			Prerequisites: "lane 内 slot_a + slot_b，均为 standard multi_slot（intended_session_type=slot_rollout）；共用 gateway_ref/LB。",
			AvoidWhen: []string{
				"只想拿少部分流量先抽检、再升主槽 → 金丝雀",
				"人控每批实例个数迁移 → 蓝绿分批",
				"需白名单先验、不切主流量 → 在发版策略里勾选灰度白名单验证阶段",
			},
			CompareWith: []GuideCompare{
				{Name: "金丝雀", Note: "金丝雀先给 canary 验证槽少部分流量抽检，收尾把权重调回 0%；灰度滚动先把整版新对等槽放量到 100%，旧槽退场。"},
				{Name: "蓝绿分批", Note: "蓝绿分批人控副本 +N/-N，权重跟就绪自动走；灰度滚动人控权重百分比，副本一次起满。"},
				{Name: "灰度白名单验证（阶段）", Note: "同名不同物：阶段用白名单打临时验证槽、不切主流量、可能回收；本方式是真切主流量、部署最终状态。"},
			},
		},
		{
			SessionType:    string(SESSION_CANARY),
			Tagline:        "canary 验证槽渐进接流，stable 主版本池稳态收尾",
			IndustryAnalog: "对标 Argo Rollouts / Istio：stable + canary 双池，按 LB 权重 5%→100% 渐进放量",
			Summary:        sessionGoal + " 典型：stable（主版本池）跑当前主版本；canary（金丝雀验证槽）先部署新版本并接入少部分流量抽检；通过后把 stable 升到新版本，再把权重调回 0% 由主版本池承接全量，最后可缩容金丝雀验证槽。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内 2 个标准单元：stable（主版本池）+ canary（金丝雀验证槽），必须",
				Description:  "release_shape=multi_slot、intended_session_type=canary；两槽挂同一 LB。权重由会话 promote_weight 记在 lane 级：canary=weight%，stable=100-weight%。",
				Roles: []GuideDeployUnitRole{
					{Name: "stable（主版本池）", Desc: "主版本池；金丝雀验证通过后升到新版本，并收回 100% 流量。"},
					{Name: "canary（金丝雀验证槽）", Desc: "金丝雀验证槽，先部署新版本并接少量流量抽检；收尾权重回 0% 后可缩容。"},
				},
				LaneNote: "promote_weight 映射：canary=weight%，stable=100-weight%。异常回滚：promote_weight 0%。办结要求权重已回 0%，不强制曾到 100%。",
			},
			WhenToUse: []string{
				"生产用少部分流量先验新版本，再升主槽并收回流量",
				"有监控体系，每步调权前可人工确认",
				"与蓝绿分批（控实例个数）区分；白名单先验是会话的灰度白名单验证阶段",
			},
			TypicalFlow: []string{
				"初始：stable v1×N，canary 0",
				"deploy.roll → canary（v2，拉起少量副本）",
				"promote_weight 5%～20% → 观察错误率/延迟（不必放到 100%）",
				"抽检通过后 deploy.roll → stable 升到 v2",
				"promote_weight 0% → 流量收回已升级的主版本池",
				"可选：deploy.roll → canary 缩容至 0",
				"ack_verify → complete",
			},
			Prerequisites: "lane 内 stable + canary，均为 standard multi_slot（intended_session_type=canary）；共用 gateway_ref/LB。",
			AvoidWhen: []string{
				"人控每批实例个数迁移 → 蓝绿分批",
				"希望新槽整版就绪后放量到 100% 再退旧槽 → 灰度滚动",
				"需白名单先验 → 发版策略的灰度白名单验证阶段",
				"单槽 rolling 即可 → 直发",
			},
			CompareWith: []GuideCompare{
				{Name: "Argo Rollouts", Note: "setWeight 对应 promote_weight；常见是小步放量后 promote stable，而非必须先到 100%。"},
				{Name: "蓝绿分批", Note: "蓝绿分批调两侧实例个数；金丝雀调 LB 权重百分比。"},
				{Name: "灰度滚动", Note: "灰度滚动把新对等槽整版放到 100% 后收旧槽；金丝雀只给少部分流量抽检，权重最后回 0%。"},
			},
		},
		{
			SessionType:    string(SESSION_GRAY),
			Tagline:        "灰度白名单验证阶段：临时验证槽 + 白名单，不切主流量",
			IndustryAnalog: "对标「先让选定用户打到候选，再另选正式方式承接主流量」；验证槽克隆当前主流量槽，会话办结或取消时释放",
			Summary:        "这是发版策略打开的灰度白名单验证阶段，不能单独新建。进入该阶段时系统克隆当前承接主流量的标准槽，自动创建临时验证槽。白名单已生效并在临时槽测通入口后，点确认验证，再完成灰度。主版本在同一场会话的正式阶段发出，全部发完才关闭。本阶段不切主流量，验证槽可能回收。",
			DeployUnitSpec: &GuideDeployUnitSpec{
				CountSummary: "同一泳道内 2 个标准部署单元（金丝雀：stable + canary；灰度滚动：slot_a + slot_b），必须",
				Description:  "lane 内预置标准双槽（multi_slot）。灰度白名单验证槽**不要求预置**——进入该阶段时由系统克隆当前有流量的标准槽自动创建，会话办结或取消后释放。",
				Roles: []GuideDeployUnitRole{
					{Name: "标准主槽", Desc: "capacity_class=standard，release_shape=multi_slot；金丝雀泳道为 stable、灰度滚动泳道为 slot_a/slot_b。灰度白名单验证阶段不动它。"},
					{Name: "标准对侧槽", Desc: "与主槽同泳道、同为 standard multi_slot；正式方式选定后才用于升版或切流。"},
				},
				LaneNote: "必须选择 lane_id。无需手工创建灰度白名单验证槽（validation/gray）。预发槽（pre_release）属于会话的预发阶段，用直发。",
			},
			WhenToUse: []string{
				"发版策略勾选了灰度白名单验证阶段，需要选定用户先打到候选",
				"希望验证槽随会话自动创建，办结或取消时释放",
			},
			TypicalFlow: []string{
				"发版单波次进入灰度白名单验证 → 系统克隆当前主流量槽，自动 provision 临时验证槽",
				"deploy.roll → 临时验证槽（新版本）",
				"apply_whitelist 限制验证范围",
				"ack_verify 确认灰度白名单验证通过",
				"完成验证，进入正式。主版本在正式阶段发出，会话这时才可以关闭",
			},
			Prerequisites: "lane 内恰好 2 个 standard multi_slot 单元（金丝雀：stable + canary；灰度滚动：slot_a + slot_b）。不要求、也不需预置灰度白名单验证槽。",
			AvoidWhen: []string{
				"只想按百分比放量、不需要白名单 → 正式方式选金丝雀",
				"想先把整版新槽放量到 100% 再退旧槽 → 正式方式选灰度滚动",
				"只想按批迁移实例 → 正式方式选蓝绿分批",
				"单槽滚动即可、策略未开灰度白名单验证 → 正式方式选直发",
			},
			CompareWith: []GuideCompare{
				{Name: "蓝绿分批", Note: "蓝绿是正式方式：持久 blue/green 双集群按批迁移。灰度白名单验证阶段只做白名单，不代替蓝绿。"},
				{Name: "金丝雀", Note: "金丝雀是正式方式：multi_slot 权重渐进。灰度白名单验证阶段用白名单，不在这里切主流量。"},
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
				"需槽位切流 → 灰度滚动 / 金丝雀 / 蓝绿分批（白名单先验走发版策略的灰度白名单验证阶段）",
			},
			CompareWith: []GuideCompare{
				{Name: "Ansible serial", Note: "逐台推进；批进度由 deploy.continue_batch 表达。"},
			},
		},
	}
}
