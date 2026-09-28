package airesource

func baseline(kind, audience, consume, title, body string) *Resource {
	return &Resource{
		ID:          BaselineID(kind, audience, LogicalNameDefault),
		OwnerScope:  OwnerScopeRole,
		Kind:        kind,
		LogicalName: LogicalNameDefault,
		Audience:    audience,
		Consume:     consume,
		Title:       title,
		Body:        stringsTrimNL(body),
		Revision:    1,
		Enabled:     true,
	}
}

func withGrantHint(r *Resource, hint string) *Resource {
	if r != nil {
		r.GrantHint = hint
	}
	return r
}

func stringsTrimNL(s string) string {
	n := len(s)
	for n > 0 && (s[n-1] == '\n' || s[n-1] == '\r') {
		n--
	}
	return s[:n]
}

// BaselineResources 平台内置角色基线（不入库）。
func BaselineResources() []*Resource {
	return []*Resource{
		baseline(KindStandard, AudienceAll, ConsumeBoth, "全员交付底线", bodyStandardAll),
		baseline(KindStandard, AudienceDev, ConsumeBoth, "研发作业规范", bodyStandardDev),
		baseline(KindStandard, AudienceTest, ConsumeBoth, "测试作业规范", bodyStandardTest),
		baseline(KindStandard, AudienceOps, ConsumeBoth, "运维作业规范", bodyStandardOps),
		baseline(KindPlaybook, AudienceAll, ConsumeLive, "如何问 ShipDeck", bodyPlaybookAll),
		baseline(KindPlaybook, AudienceDev, ConsumeLive, "研发提问手册", bodyPlaybookDev),
		baseline(KindPlaybook, AudienceTest, ConsumeLive, "测试提问手册", bodyPlaybookTest),
		baseline(KindPlaybook, AudienceOps, ConsumeLive, "运维提问手册", bodyPlaybookOps),
		baseline(KindSkill, AudienceAll, ConsumeBoth, "全员交付技能", bodySkillAll),
		withGrantHint(baseline(KindSkill, AudienceDev, ConsumeBoth, "研发交付技能", bodySkillDev), "needs_purpose=L2"),
		baseline(KindSkill, AudienceTest, ConsumeBoth, "测试交付技能", bodySkillTest),
		withGrantHint(baseline(KindSkill, AudienceOps, ConsumeBoth, "运维交付技能", bodySkillOps), "needs_purpose=L3"),
	}
}

func BaselineByID(id string) *Resource {
	for _, r := range BaselineResources() {
		if r != nil && r.ID == id {
			return r
		}
	}
	return nil
}

const bodyStandardAll = `## 全员底线（不可删除）

- 不要把 API Key、Secret 写入仓库、规则文件或聊天记录。
- 不要让 Agent 跳过质量门禁或绕过人工审批。
- 高危操作（切流量、破门禁、签发新 Key）回控制台，等人确认。
- 日常在 IDE 问 ShipDeck；审批、开钥匙、值班看控制台。
`

const bodyStandardDev = `## 研发

- 覆盖率、SAST、SCA 不过关时，不要催「先上线再说」。
- 改应用 / 流水线 / Job **定义**需要对应档位（L2）；默认只读 Key 请回控制台或请管理员升档。
- 问失败任务时带上任务 Id；优先用 shipdeck 的失败语境，不要臆造日志。
- 补测对着未覆盖行，而不是只加空测试。
`

const bodyStandardTest = `## 测试

- 先看质量报告与门禁，再决定是否复跑核验批。
- 可以触发核验跑批；不要写发布、不要切流量。
- 没有证据不要催发布。
`

const bodyStandardOps = `## 运维

- 先看发布会话与当前阶段，再动手。
- 切流量、扩缩、回滚等必须等人批；Agent 收到 202 pending 时停下来，把审批链接给人。
- 默认只读时只查状态；写操作回控制台或使用已授权的运维智能体。
`

const bodyPlaybookAll = `## 何时问平台

失败任务、门禁、覆盖率、SAST/SCA、发布状态 → 用 shipdeck 工具（先 get_my_capabilities）。

## 何时回控制台

升档、切流量、破门禁、签发新 Key、审批。

## 可直接说

- 这个空间有哪些共享资源
- 我是研发 / 测试 / 运维，列出我的规范
- 把全员底线全文给我
`

const bodyPlaybookDev = `## 研发可问

- 用 shipdeck 查失败任务 Id，总结原因
- 列出未覆盖行，帮我补测
- 按空间研发规范检查这次改动
`

const bodyPlaybookTest = `## 测试可问

- 查制品门禁和质量报告
- 按测试规范看能不能催发布
`

const bodyPlaybookOps = `## 运维可问

- 列出当前发布会话
- 按运维规范看切流量要不要等人
`

const bodySkillAll = `# 全员交付技能

## 何时用
接线 MCP、查空间共享资源、安装作业套装之前。

## 步骤
1. 先 get_my_capabilities，确认当前档位与建议作业角色。
2. 用 search_space_ai_resources 看 all + 当前作业角色。
3. 需要钉到工作区时说「我是研发 / 测试 / 运维，安装对应套装」。
4. 不要把 API Key 写入规则或技能文件。
`

const bodySkillDev = `# 研发交付技能

## 何时用
改应用、改流水线定义、补测试、查失败任务之前。

## 步骤
1. search_space_ai_resources audience=dev，先对齐本项目规范。
2. 失败任务用 get_context_pack，不要臆造日志。
3. 覆盖率 / SAST / SCA 不过关时不要催「先上线」。
4. 改定义需要 L2；默认只读 Key 请回控制台。
`

const bodySkillTest = `# 测试交付技能

## 何时用
看门禁、质量报告、决定是否复跑核验批。

## 步骤
1. search_space_ai_resources audience=test。
2. 先看报告与门禁，再决定复跑。
3. 可以触发核验跑批；不要写发布、不要切流量。
4. 没有证据不要催发布。
`

const bodySkillOps = `# 运维交付技能

## 何时用
看发布会话、切流量、回滚之前。

## 步骤
1. search_space_ai_resources audience=ops。
2. 先看当前阶段，再动手。
3. 切流量 / 扩缩 / 回滚必须等人批；收到 202 pending 时停下来。
4. 默认只读时只查状态。
`
