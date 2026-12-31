# DevSecOps 概要设计 Review

> 阶段门禁：每阶段产物完成后先 review、对发现项加固复验，结论通过后才进入下一阶段；不把已知问题留到后续阶段。

阶段：概要设计
设计依据：`docs/design/devsecops/01-overview-design.md`
Review 日期：2026-12-30

## 概要设计检查

| 检查项 | 结果 | 依据 |
|--------|------|------|
| 背景、目标与明确非目标 | 通过 | §1、§15；目标围绕交付决策，非目标排除了自研扫描器、默认阻断、第二套权限系统 |
| 领域边界与数据归属 | 通过 | §11；证据 / 门禁归 `flow/artifact`，发布管控归 `mdeploy`，身份与审批归 `mcenter`，策略层只引用不复制 |
| 使用场景与成功 / 失败结果 | 通过 | §3–6 的扫描 / 策略 / 供应链 / 交易所风险，§7 的渐进阶段，§10 验收标准 |
| 约束与不变量 | 通过 | §13；默认观察 / 告警、决策有版本、评估无副作用、例外到期、AI 同规 |
| 对外接口草图 | 通过（概念级） | §12；策略包、评估接口、例外、证据 / 决策事件；字段签名留到详细设计 |
| 风险与待决定事项 | 通过 | §14；明确列出引擎选择、基线维度、例外审批、首个切片等待决定 |
| 渐进式采用与存量兼容 | 通过 | §0、§7、§8；默认不阻断，新增问题先于存量处理，成本高的能力后置 |
| 成本可判断 | 通过 | §8 给出工程升级所需量级、依赖和优先级 |

补充：设计明确基于**现有实现**（模板 / 证据插件 / 质量门禁 / Secret / 权限 / 审批 / 发布管控 / 审计）扩展；新增的 IaC、OPA、provenance、SBOM 索引、OIDC、隔离 runner 等均标为「待补」或「高安全可选」，没有混写成已实现能力。

## 偏差

| 设计依据 | 实际落地（本阶段为设计文档） | 判断 | 处理 |
|----------|------------------------------|------|------|
| 概要设计需要写清领域边界与数据归属 | 原稿只有零散的能力描述，没有一句话回答「谁拥有证据 / 策略 / 审批 / 密钥状态」 | 设计变更 | 新增 §11 领域边界与数据归属 |
| 概要设计需要对外接口草图 | 原稿有接口概念，但未画出策略评估、例外和事件的边界 | 设计变更 | 新增 §12 接口与数据流草图（标明概念级） |
| 概要设计需要约束与不变量 | 原稿分散提到默认不阻断、例外有期限等，但没有集中列出 | 设计变更 | 新增 §13 约束与不变量 |
| 概要设计需要风险与待决定事项 | 原稿有成本和取舍，未列出进入详细设计前必须关闭的决定 | 设计变更 | 新增 §14 风险与待决定事项 |
| mcube 设计流程约定文档写入 `docs/design/<feature>/` | 原稿在 `docs/DEVSECOPS_DESIGN.md`，不在标准目录 | 设计变更 | 正文移到 `docs/design/devsecops/01-overview-design.md`，外部引用路径已同步 |
| 非目标应明确可检查 | 原稿「边界与取舍」有内容，但标题和位置不够显式 | 设计变更 | 调整为 §15「非目标与取舍」 |

## 对象与概念

- 新增或修改的对象 / 概念：`Finding`（漏洞 / 代码发现的统一表示）、`VulnerabilityBaseline`（有期限的存量基线）、`PolicyException`（带 owner 和到期时间的例外）、`PolicyBundle`（Git 版本化的策略包）、`PolicyDecision`（带策略版本与输入摘要的评估记录）、`ProvenanceAttestation`（构建来源证明）、`SBOMComponent`（组件索引）——**这些是详细设计要定稿的概念，不是本轮已实现的类型**。
- 边界是否清楚：清楚。证据 / 质量结论由 `flow/artifact` 拥有；策略层只做评估和引用；身份和审批归 `mcenter`；不创建重复的结论或审计库。
- 是否复用了已有概念：复用现有制品 Digest、证据、质量门禁、发布管控、执行审批、Secret、API Key、操作审计；没有新增第二套权限模型。

## 公共组件

- 使用的 mcube 组件：本阶段只做设计，没有改代码；已有设计沿用 mcube 的 `ioc/config/*`、`exception`、统一 response、请求 / 响应类型与持久化模型隔离等约定。
- 是否有重复实现：没有。新增策略评估被限定为独立子域，只存版本、输入摘要与决策，不复制 `flow/artifact` 的证据、`mdeploy` 的发布状态或 `mcenter` 的授权数据。详细设计需进一步确认包路径、组件注入和配置段。

## 设计变更

- 变更内容：补齐领域边界与数据归属、接口草图、约束与不变量、风险与待决定事项；正文移到标准设计目录；非目标标题显式化。
- 原因：满足 mcube-app-dev 的概要设计门禁，给详细设计和实施计划提供可检查的输入。
- 影响范围：仅设计文档与文档链接，无代码、API、数据或运行行为变更。
- 遗留决定：§14 的问题需要在详细设计评审前关闭；其中 P1 首个切片已确定为「质量门禁例外（P1a）」，Finding baseline 归入 P1b。

## 验证

- 命令：检查设计稿章节（`grep '^## ' docs/design/devsecops/01-overview-design.md`）、Markdown 本地链接检查、`git diff --check`。
- 结果：概要设计所需章节齐全；本地链接 0 缺失；`git diff --check` 通过；本轮没有代码改动，因此未执行 Go 测试。
- 人工确认状态：2026-12-30 用户确认按计划开始实施；P1a 取「质量门禁例外」，Finding baseline 放到后续切片。

## 结论

**修改后通过。** 可以进入详细设计与实施计划阶段；详细设计必须先关闭 §14 中的待决定事项，并继续遵守渐进式、默认不阻断的约束。


---

# 详细设计 Review

阶段：详细设计
设计依据：`docs/design/devsecops/02-detailed-design.md`

## 检查结果

| 检查项 | 结果 |
|--------|------|
| 范围是否对应概要设计 | 通过。P1a 只做质量门禁例外；Finding baseline、策略引擎、provenance 等明确不做 |
| 对象与概念 | 通过。新增 `ArtifactQualityWaiver`；扩展 `QualityEvalReason` / `ArtifactQualityEval`，未造同义 DTO |
| 公共组件 | 通过。使用 mcube `datasource`、`exception`、restful response、`RequiredAudit`；没有新增第三方依赖，没有重复实现权限 / 审计 |
| 接口边界 | 通过。3 个接口的入参、查询参数、权限、错误语义和空列表语义已写清 |
| 失败路径 | 通过。缺少字段、非法 kind、过期 / 超 90 天、artifact 不属于服务环境都有 400；撤销不存在 404 |
| 数据与迁移 | 通过。新表、索引、AutoMigrate；不删除 / 改写旧列 |
| 并发与一致性 | 通过。创建 / 撤销是单条写入；评估使用只读快照；多个命中时匹配规则确定 |
| 测试 | 通过。领域纯函数和校验有单元测试计划；handler 测试列为后续补充 |
| 与现有质量门禁的兼容 | 通过。`passed` 不改，只有 `waived` / `blocked` 表达放行，原 `on_fail` 规则不变 |

## 偏差

| 设计依据 | 本阶段落地 | 判断 | 处理 |
|----------|------------|------|------|
| 概要设计把 P1 描述为 Finding baseline + 例外 + 门禁决策 | 详细设计拆出首个垂直切片 P1a：只做质量门禁例外；Finding 指纹需统一报告解析，放到 P1b | 设计变更 | 更新 overview §14 的 P1 首个切片说明；在 02 / 03 中明确本切片边界 |
| 例外需要 owner、范围、到期、审批留痕 | 本轮用 `owner + reason + expires_at + RequiredAudit`，不接执行审批流 | 设计变更 | 在 02 §9 中列为 P1a 不做、后续合规要求再接入 |

## 对象与概念

- 新增：`ArtifactQualityWaiver`（质量门禁例外），拥有独立生命周期：创建 → 生效 → 到期 / 撤销；审计里可追到创建人 / 撤销人。
- 修改：`QualityEvalReason` 增加 `waived` 与例外来源字段；`ArtifactQualityEval` / `QualityEvalSummary` 增加 `waived_count`。`passed` 保持原始事实。
- 边界：例外不修改证据、阈值、环境开关或权限，不创建新的 Finding / policy 对象。复用 `flow/artifact` 现有门禁调用链。

## 公共组件

- 使用：`github.com/infraboard/mcube/v2/ioc/config/datasource`、`exception`、`http/restful/response`；API 权限用 `mcenter` 已有 `PermFlowArtifactRead` / `PermMcenterNamespaceManage`，审计用已有 `RequiredAudit`。
- 重复实现：无；没有自建 SQL 日志、鉴权、错误 JSON 或审计存储。

## 设计变更

- 变更内容：P1 拆为 P1a（质量门禁例外）与 P1b（Finding baseline）；例外首版不接执行审批流。
- 原因：P1a 即可解决"不关整个门禁、也不改所有服务阈值"的存量放行痛点，且依赖面小、可独立验证。
- 影响范围：新增门禁例外对象和 3 条 API，扩展评估输出；不影响已有证据、阈值、发布审批。

## 验证

- 命令：`grep '^## ' docs/design/devsecops/02-detailed-design.md`、本地链接检查、`git diff --check`。
- 结果：章节和接口表齐全，链接无缺失；本阶段仍为设计，无代码验证。
- 结论：**通过**。可以进入实施计划。

---

# 实施计划 Review

阶段：实施计划
设计依据：`docs/design/devsecops/03-implementation-plan.md`

- 步骤顺序：领域模型 → 持久化 / 服务 → 评估集成 → API → 页面 → 文档 review；先契约后页面，依赖顺序清楚。
- 验证命令：每步都有 `go test` 或前端 `type-check` / `build-only`，最后全量回归。
- 风险与回退：权限过宽、例外被误用、同范围多条例外、无审批流均有说明；回退为停用新路由 / 页面入口，保留表用于调查。
- 人工确认：用户已确认按计划开始；权限采用更严格的 `mcenter.namespace:manage`，90 天有效期写为常量，审批流留待后续。
- 结论：**通过**，按计划开始 P1a 实施。

---

# 实施 Review（P1a）

阶段：实施
设计依据：`docs/design/devsecops/02-detailed-design.md`、`03-implementation-plan.md`

## 实际落地

- 领域：`server/flow/artifact/quality_waiver.go`、`quality_waiver_test.go`
- 服务：`server/flow/artifact/impl/quality_waiver.go`，`quality_eval.go` 接入例外匹配，`impl.go` AutoMigrate
- 接口：`server/flow/artifact/api/api.go`、`handlers.go` 新增 3 条路由；接口权限 / 审计 metadata；`server/flow/artifact/api/quality_waiver_test.go` 覆盖参数绑定与 token 透传
- 页面：`web/src/api/flow.js`、`web/src/pages/develop/AppArtifactDetailPage.vue`
- 文档：`01-overview-design.md`、`02-detailed-design.md`、`03-implementation-plan.md`、本 `review.md`

## 偏差

| 设计 | 实际落地 | 判断 | 处理 |
|------|----------|------|------|
| 待决定事项中 P1 首个切片包含 Finding baseline | 先实施质量门禁例外 P1a；Finding baseline 留在 P1b | 设计变更 | 已在详细设计 review 记录并更新 overview §14 |
| 例外 range 包含 artifact 级和服务×环境级 | 页面申请默认写 `artifact_id=当前制品`；服务×环境级通过 API 传空 `artifact_id` | 设计变更 | 03 已写明；不自动扩大成更宽范围 |
| 测试要覆盖接口 | 初次 review 时只有纯领域测试，缺 handler 测试 | 实现问题 | 已补 `httptest` handler 测试：查询参数、创建 / 撤销、namespace / user 透传；已复验 |
| 例外创建 / 撤销审计 | 路由带 `RequiredAudit(true)`；没有接入执行审批流 | 设计变更 | 与详细设计一致，本轮不做审批流，owner / 到期 / 审计已生效 |

## 验证

- `go test ./server/flow/artifact/...`：通过
- `go test ./server/mdeploy/apprelease/... ./server/mdeploy/service_deploy/...`：通过
- `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`：通过
- `npm --prefix web run build-only`：通过（构建只有依赖自身的 chunk 大小 / pure annotation 警告）
- 未执行：连接真实数据库 / 服务器的浏览器冒烟测试；本轮没有新增真实环境 fixture。

## 复审加固（2026-12-30）

初次实施 review 登记了「缺 handler 测试」这一实现问题，没有当作后置项。已按 review → 加固 → 复验补做：

- 新增 `server/flow/artifact/api/quality_waiver_test.go`，用 stub 覆盖 3 个 handler 的参数绑定、token 上下文（namespace / user）和成功响应；
- 重新执行 `gofmt`、`go test ./server/flow/artifact/...`，接口测试通过；
- 未发现新的未关闭问题。

**复审结论：通过（P1a）。** 以后的每个阶段都按同样顺序执行：产物 → 阶段 review → 发现项加固 → 复验通过 → 等待确认进入下一阶段。

## 结论

**通过（P1a）。** 质量门禁例外的领域逻辑、API、页面接入与评审记录已落地；Finding 指纹 baseline 和策略引擎是后续切片，不是本轮完成项。

---

# P1b Finding baseline 详细设计 Review

阶段：详细设计（P1b）
设计依据：`docs/design/devsecops/02-detailed-design.md` 的 P1b 补充

## 检查结果

| 检查项 | 结果 |
|--------|------|
| 复用 / 新增边界 | 通过。`Finding` 是值对象；`ArtifactFindingSnapshot` 只缓存解析结果；`ArtifactFindingBaseline` 有独立生命周期，不能塞进 QualityWaiver |
| 指纹定义 | 通过（修订后）。SAST 纳入 tool / rule_id / file / code，不含行号；SCA 纳入 tool / osv_id / module / package / installed_version；标明 v1 |
| 新 / 存量语义 | 通过。baseline 存 `fingerprint + severity + accepted_count`；只看新增数量，severity 变化按新问题处理；无 baseline 不改变原结论 |
| 失败回退 | 通过。无报告 / 解析失败 / 过期 / 撤销均回退全量计数（fail-safe），不当 0，并显式 warning |
| 数据归属 / 迁移 | 通过。三个对象归 `flow/artifact`；新表 AutoMigrate，旧证据不自动生成快照；不移动 / 删除旧表 |
| 权限与审计 | 通过。写 baseline 为空间管理员 + RequiredAudit；不开放 API Key 旁路 |
| 性能 | 通过。快照按 evidence 复用；request 级缓存避免重复解析；评估路径不重复读报告 |
| 页面 | 通过。复用 P1a 的区域和样式，只加 baseline 摘要 / 接受 / 撤销 |
| 测试 | 通过。指纹稳定性、数量差、severity 变化、失败回退、解析 fixture、API handler 均有计划 |

## Review 发现与加固

1. **与旧设计冲突**：`server/flow/artifact/DESIGN.md` §12.4 规定不从报告正文得到门禁数字。原 P1b 草案没写这一点。已把它改为显式设计变更：报告只生成 finding 索引与新增计数，原证据数字不改；实施时必须同步修订 DESIGN.md。
2. **指纹缺少 tool 维度**：同 rule / file / code 的不同工具可能碰撞；已在 SAST / SCA 指纹输入加入 tool。
3. **快照可能保存源码片段**：会多存一份可能敏感的代码；已决定代码只用于算指纹，不写入快照，只存 fingerprint 与定位元数据。
4. **severity 变化语义含糊**：已明确基准 severity 必须一致才可抵扣，升级或降级都按未接受处理，避免悄悄接受更严重问题。
5. **页面操作未说明**：已补 §7：页面复用 P1a 模式，空间管理员接受当前 findings 为 baseline 并可撤销，warning 必须显示。

## 偏差 / 设计变更

| 设计依据 | 本阶段决定 | 判断 | 处理 |
|----------|------------|------|------|
| 旧设计：报告正文只用于查看 | 允许由报告正文生成 finding 索引，并用于 baseline 的新增量 | 设计变更 | 在 P1b 详细设计明文修订；实施时同步 DESIGN.md |
| 本切片只做 SAST / SCA | image_scan / SBOM finding baseline 延后，因为它们暂无服务端解析器 | 设计变更 | P1b 边界；后续另行详细设计 |
| 同一个 scope 只允许一个 active baseline | 不允许同时存在多个 baseline；创建前必须先撤销旧的 | 设计变更 | 写入对象规则与并发说明 |

## 验证

- 命令：P1b 章节检查、本地链接检查、`git diff --check`。
- 结果：设计覆盖目标 / 对象 / 指纹 / 计数 / API / 页面 / 测试 / 回退；无缺失链接；本轮没有 P1b 代码。
- 结论：**修改后通过**。可以进入 P1b 实施计划；实施计划 review 通过前不开始代码。

---

# P1b Finding baseline 实施计划 Review

阶段：实施计划（P1b）
设计依据：`docs/design/devsecops/03-implementation-plan.md` 的 P1b 补充

- 依赖顺序：解析器抽取 → Finding 指纹 → 快照 → baseline → 评估 → API → 页面 → 同步旧设计。没有跳步。
- 每一步有具体文件和验证命令；明确解析器只能一份，不复制两份。
- 回归范围包含 assistant 的现有报告解析、artifact 包、mdeploy 的质量门禁消费方、全量 Go 测试与前端 type-check / build。
- 失败回退明确：无 baseline / 无快照 / 解析失败退回全量计数；停用路由即可回退。
- 实施前风险已列出：path 是否稳定、重复 rule+file、解析器行为回归；发现后回设计，不直接改。
- review 发现：计划写出的 `fingerprint_version` 字段名称还没有进入 P1b 的字段表；否则后续指纹规则变化会混淆历史。**已补进 02 §2.1 Finding 与 §2.3 baseline entries，固定 v1。**
- 结论：**通过**。开始第 1 步；实施前先复核 `fingerprint_version` 与现有 baseline 记录的兼容。

---

# P1b Finding baseline 实施 Review

阶段：实施（P1b）
设计依据：`02-detailed-design.md` 的 P1b 补充、`03-implementation-plan.md` 的 P1b 补充

## 实际落地

- 解析器：`server/flow/artifact/finding.go`、`finding_test.go`；assistant 的 SAST / SCA payload 解析改为调用 artifact 的同一份实现
- 快照：`server/flow/artifact/finding_snapshot.go`、`impl/finding_snapshot.go`；表 `mflow_artifact_finding_snapshots`
- baseline：`server/flow/artifact/finding_baseline.go`、`finding_baseline_test.go`、`impl/finding_baseline.go`；表 `mflow_artifact_finding_baselines`
- 评估：`impl/finding_baseline_eval.go` + `impl/quality_eval.go`：baseline 只调整 SAST / SCA 的 critical / high 有效计数；之后仍走 profile 与 P1a waiver
- API：`api/api.go`、`api/handlers.go` 新增 3 条 finding-baseline 路由；`api/finding_baseline_test.go`
- 页面：`web/src/api/flow.js`、`web/src/pages/develop/AppArtifactDetailPage.vue`
- 旧设计：`server/flow/artifact/DESIGN.md` §12.4 已按计划同步报告正文用途的例外

## 偏差

| 设计 | 实际落地 | 判断 | 处理 |
|------|----------|------|------|
| 同一 scope 只允许一个 active baseline | 实现额外加 `active_key`（sha256 scope）唯一索引，撤销时置空 | 设计变更 | 已在 02 §2.3 字段表补上；并发重复返回 400，旧历史保留 |
| baseline 应 fail-safe | 增加快照计数保护：快照 Critical / High 少于证据原列时不应用 baseline，保留原计数并写 warning | 设计变更 | 已写入 02 §3；避免解析不全被误当成“没有新增” |
| baseline entries / finding 的指纹规则 | 实现按 fingerprint + fingerprint_version + severity 聚合 accepted_count；严重级变化计为 new | 设计变更 | 与 02 §2.1 一致，已有单测 |
| 测试 | 有解析 / 指纹 / baseline 计数 / API handler 测试；未连接真实数据库 / 对象存储做浏览器冒烟 | 实现问题 | 保留为人工验证项；不宣称真实环境已验 |

## Review 发现与加固

- 实现时发现 `active_key` 原始拼接可能超过 varchar(255)：改成 sha256 值并用 varchar(64) 唯一索引，避免 MySQL 索引长度问题。
- 发现只比较新增数前必须先校验快照与证据计数；否则“报告缺字段”可能被当成没有新增并误放行。已在评估接入中保护。
- `Finding.Code` 只参与指纹计算，快照序列化不保存代码片段；`Code` 有 `json:"-"`，索引写入前也会清空。
- baseline 兼容旧数据：旧证据没有 snapshot 时不会自动减数；无 active baseline 时走原全量计数。
- 实现没有新增第三方依赖；公开路由沿用 mcube exception / response 和 `RequiredAudit`。

## 验证

- `go test ./server/flow/artifact/... ./server/ai/assistant/...`：通过
- `go test ./server/flow/artifact/... ./server/ai/assistant/... ./server/mdeploy/apprelease/... ./server/mdeploy/service_deploy/...`：通过
- `go test ./...`：通过
- `go vet ./server/flow/artifact/... ./server/ai/assistant/...`：通过
- `npm --prefix web run type-check`：通过
- `npm --prefix web run build-only`：通过（只有依赖自身的 chunk 大小 / pure annotation 警告）
- 未执行：真实 MySQL / 对象存储 + 浏览器的完整 baseline 冒烟；当前用领域单测、handler stub、既有 fixture 和全量回归验证。

## 结论

**通过（P1b）。** Finding baseline 的首个切片已落地；真实环境冒烟和 `image_scan` / SBOM baseline 不在这轮声明完成。下一切片必须在 review 通过后才开始。

---

# P1c image_scan baseline 详细设计与实施 Review

阶段：详细设计 + 实施（P1c，P1b 复查追加）
设计依据：`02-detailed-design.md` 的 P1c；`03-implementation-plan.md` 的 P1c

## Review 发现

- P1b 设计写了「image_scan 没有服务端解析器」，复查 `server/ai/assistant/findings.go` 发现已有 `FetchImageFindings` / `parseImageScanPayload` 的镜像报告解析；原判错误，不能把可复用的能力留在后续。
- 已修正 scope：P1c 使用同一 Finding / snapshot / baseline，不另建对象；SBOM 没有 severity 门禁语义，仍不在范围内。

## 检查与加固

- `image_scan` 指纹包含 tool、vulnerability_id、pkg_name、installed_version、target，不包含 fixed_version / 行号；identity 空时 title 回退。
- 复用 P1b 的快照计数保护、active_key 唯一、过期 / 撤销语义与 P1a waiver 顺序，无新表、无新 API。
- `image_scan` 的 target 是镜像内路径，区分同名包的不同位置；避免跨目录误接受。
- 测试：image parser、固定版本 / 安装版本 fingerprint 变化、原 SAST / SCA 测试与 assistant parser 回归；type-check / build。

## 验证

- `go test ./server/flow/artifact/... ./server/ai/assistant/...`：通过
- `go test ./...`：通过
- `npm --prefix web run type-check`：通过
- `npm --prefix web run build-only`：通过
- 未执行：真实环境 image_scan baseline 冒烟（同 P1b 遗留）。

## 结论

**通过（P1c）。** `image_scan` 已纳入 finding baseline；SBOM baseline 不在本次范围，后续如要做需单独设计。

---

# P1d 质量门禁决策留痕 Review

阶段：详细设计 + 实施（P1d）

## Review 发现

- 验收标准要求认得出「策略版本 + 规则 + 当时证据」，但 `GateSnapshotItem` 只有 `Summary` 首条原因。**这是已存在的可观测性缺口**，不能算作已满足验收。
- 已补：eval 保存 profile_updated_at 和 evidence 引用；阶段 gate_snapshot 保存完整 eval；页面展示策略摘要并把完整细节放在 tooltip。

## 加固

- 保持旧字段和缺省 JSON 的可读性：新增字段全部 `omitempty`；旧 release 没有 `quality_eval` 时页面退回原门禁标签。
- 不另建决策日志表：阶段 GateSnapshot 本来就是捕获时的读模型；本轮只在其中加不可缺的细节，避免第二份事实源。
- profile 更新只影响之后的评估；已有阶段里的 `quality_eval` 不被当前 profile 覆盖，`profile_updated_at` 提供可识别的版本标识。
- 证据引用只存身份，不复制大报告；baseline / waiver 字段直接沿用 P1a / P1c 的评估结果。
- 未新增 API、表或跨领域写；只扩展 JSON 契约。UI 复用现有阶段表格。
- 前端验证时发现 `gateEvalDetailText(eval)` 的参数名 `eval` 在严格模式下非法（type-check / build 失败）；已改名为 `qualityEval` 并复验通过。
- 发现插入 tooltip 后 `v-else` 误绑定到 tooltip 的 `v-if`，旧数据会多显示「—」；已改为 `v-if="!row.gate_label"`，保留旧门禁标签。

## 验证

- `go test ./server/flow/artifact/... ./server/mdeploy/apprelease/...`：通过
- 全量 `go test ./...`：通过
- `npm --prefix web run type-check`：通过
- `npm --prefix web run build-only`：通过
- 未执行：真实发布单的旧 JSON 升级 / 页面冒烟；当前用代码审查与现有回归验证。

## 结论

**通过（P1d）。** `GateSnapshotItem.quality_eval` 固定了决策时的策略、证据引用、原因、baseline 和 waiver；旧快照仍可读。

---

# P1e Finding 首次发现时间 Review

阶段：详细设计 + 实施（P1e）

## 检查与加固

- 首见时间使用 **evidence.recorded_at**，不是第一次懒索引时间；更早证据补索引时 first_seen 会前移。
- first-seen 只是追溯字段，不参与是否新增、blocked 或 baseline 抵扣；避免把展示字段变成第二套判断逻辑。
- snapshot 的 `recorded_at` 缺失 / first-seen 记录失败不把门禁评估打挂；失败只记日志，baseline / evidence 仍保留。
- first-seen 记录按 `scope + firstseen fingerprint + version` 唯一；当前 fingerprint 规则 v1，旧版本不会串。
- baseline entries 没查到首见时留空，不伪造时间；页面对空值不展示。
- 测试：sqlite 覆盖首见 / 最近 / 旧证据前移；全量 Go / 前端 type-check / build。

## 验证

- `go test ./server/flow/artifact/...`：通过
- `go test ./...`：通过
- `npm --prefix web run type-check`：通过
- `npm --prefix web run build-only`：通过
- 未执行：真实对象存储 / 数据库的发现时间冒烟（同 P1b / P1c 遗留）。

## 结论

**通过（P1e）。** 首次发现时间已记录并在 baseline 摘要中可读；它不改变门禁结论。

---

# P2a DAST 默认验证轨 Review

阶段：详细设计 + 实施（P2a）

## Review 发现与加固

- 现有 `DefaultTracksForEnv` 中 high + located 的 security 轨是 `required=false`，与「进阶：Critical/High 阻断进入正式」不符；已改为 required=true。
- `TracksForPhase` 的 pre 原本没有任何轨；现在仅在 high/critical 且配置了 security location 时生成 required 的 pre security 轨，避免给没有 DAST 目标的服务强加必选轨。
- required 轨失败阻断下一阶段已由现有验证轨门禁实现，本轮没有另造门禁。
- 热修路径不自动加安全轨；中 / 低不因配置 location 变成必选。
- 只影响新建 / 重新预填验证轨的发版单，已存在发版单的不回填。

## 验证

- `go test ./server/mdeploy/apprelease/...`：通过
- 全量 `go test ./...`：通过
- `npm --prefix web run type-check`、`build-only`：通过（UI 无变更，保持回归）
- 未执行：真实发版单创建后的验证轨流转冒烟。

## 结论

**通过（P2a）。** DAST 的默认 pre 轨和 high 必选规则已落地；这是可配置位置前提下的默认策略，不改变无 DAST 配置的服务。

---

# P3a SBOM 组件索引 Review

阶段：详细设计 + 实施（P3a）

## 检查与加固

- 对象边界：`SBOMComponent` 是值对象，`ArtifactSBOMComponent` 是检索索引，不伪装成 gate / finding；不改变 P1 的质量门禁。
- 数据替换在事务内完成；解析失败不先删旧索引，避免坏报告把正常索引清空。
- `ReportEvidence` 自动索引失败只写日志，不让证据上报失败；旧证据有 `POST /{id}/sbom-index` 重建入口。
- 查询必须带 namespace；名称/版本/PURL 为精确匹配并设 limit 上限，不返回报告正文。
- 解析覆盖 sbom-data HTML、CycloneDX、SPDX；限制读取 12 MiB、不执行脚本。
- 明确边界：插件产品报告最多 500 组件；当前只反查制品所属环境，未关联运行实例 / 部署侧。

## 验证

- `go test ./server/flow/artifact/...`：通过
- 全量 `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过（无 UI 变更）
- 未执行：真实 MinIO / MySQL 的 SBOM 索引重建与大数据量查询。

## 结论

**通过（P3a）。** SBOM 组件索引 API 与自动 / 手动索引链路完成；未做 UI 查询页与运行实例关联，已列明。

---

# P3b Provenance 证据 Review

阶段：详细设计 + 实施（P3b）

## 检查与加固

- 复用现有 evidence 信封与 `RequireGatePassed` 语义，不另造 signature 或 gate 逻辑；`signature` 仍表示签名校验，`provenance` 只代表构建来源。
- subject 与 artifact digest 做一致性校验：空则回填，不一致拒绝，避免证明挂在错误 digest 上。
- 不给默认四档加 provenance 规则，团队需要显式添加，保持渐进式。
- 模型 / 查询 / 缺检筛选 / 对象存储查找 / 删除清理 / GC / AutoMigrate / catalog 全部接线，避免只加半条链路。
- 安全边界明确：本轮是结构化 provenance 索引 + `verified` 指标，**不宣称已完成密码学验签 / SLSA L2 的信任根**；仍需外部签名器与验证器。

## 验证

- `go test ./server/flow/artifact/...`：通过（含 provenance kind、table、verified 门禁测试）
- 全量 `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：外部 in-toto / SLSA 报告的真实签署与验签冒烟；未新增自动生成器。

## 结论

**通过（P3b）。** 结构化 provenance 证据与 verified 门禁已接线；不把它宣称为完整的密码学 provenance 验签。

---

# P2b IaC Plan 证据 Review

阶段：详细设计 + 实施（P2b）

## 检查与加固

- 沿用现有 evidence 信封、quality rule 语义，不新建第二套门禁；计数指标只进入已有 `critical / high` 阈值分支。
- 不修改默认四档：未加 iac_plan 规则的服务不受影响，符合默认不阻断 / 按需升级。
- 全链路接线：catalog、验证、证据写入、EvidenceSummary、缺失筛选、对象存储、删除 GC、AutoMigrate。
- 明确边界：本轮无 vendor 扫描器、无 plan JSON 解析、无 apply 前置强约束。plan→apply 属于流水线编排，不能冒充已完成。
- plan_digest / target 只做溯源；不把 plan 文件内容塞进数据库。

## 验证

- `go test ./server/flow/artifact/...`：通过（含 iac_plan kind / table / critical-high 门禁）
- 全量 `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：外部 IaC 扫描器上报、plan→apply 真实流水线验证。

## 结论

**通过（P2b）。** IaC plan 证据与阈值门禁已接线；扫描器插件和 apply 前置门禁留待后续。

---

# P3c 合规证据包导出 Review

阶段：详细设计 + 实施（P3c）

## 检查与加固

- 证据包复用 `ApplicationReleaseDetail`、ApprovalTicket、EvidenceSummary，不另建审批 / 证据 / 策略真源。
- 发现 `DescribeApplicationRelease` 会按焦点阶段裁剪验证轨；导出改用同一发版单的未投影数据，避免合规包漏掉非焦点阶段的验证轨历史。
- 只读导出，不改发版单、审批或证据；某制品 / 审批读失败写 `warnings`，不假装已覆盖。
- 不把报告正文塞进响应；`artifacts[].evidence` 只返回 EvidenceSummary 元数据。
- 明确边界：当前是 JSON、单发版导出，无 HTML、无签名归档、无时间窗批量聚合。

## 验证

- `go test ./server/mdeploy/apprelease/...`：通过（含 API handler token / 路径透传）
- 全量 `go test ./...`：通过
- `go vet ./server/mdeploy/apprelease/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：真实发版单 + 审批 + 多阶段验证轨的完整证据包冒烟。

## 结论

**通过（P3c）。** 发版合规证据包 JSON 导出已提供；未做 HTML / 签名归档 / 时间窗批量。

---

# P2c 策略包评估入口 Review

阶段：详细设计 + 实施（P2c）

## 检查与加固

- 不伪造 OPA：本切片使用仓库已有 `expr-lang/expr` 表达式，明确不是 Rego / Kyverno；不改现有质量门禁的判定链。
- 默认安全：无 active bundle、无规则命中、非匹配一律 allow，绝不默认 deny；只有显式命中的 deny / enforce 才阻断，但本入口目前只是评估，未侵入发布链路。
- 每次评估写 `PolicyDecision`，带 bundle id + digest + action + input digest + rule id；不保存完整 input，避免敏感数据入日志。
- 激活在事务里退休旧 active，再激活目标版本；同一 namespace 只有一个 active（服务层）。
- 规则编译校验；表达式错误、重复 rule id、缺字段返回 400；写接口权限 + audit，读接口 artifact read。
- 新增包 / 表 / API，无第三方新依赖（expr 已在 go.mod）。

## 验证

- `go test ./server/flow/policy/...`：通过（expr 规则 / 校验 / handler）
- `go test ./...`：通过
- `go vet ./server/flow/policy/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：OPA/Rego 接入、质量门禁与发布管控接入、策略包 Git 导入与 UI 决策查询。

## 结论

**通过（P2c 基础切片）。** 策略包 / 评估 / 决策日志入口已可独立运行；不等于 OPA/Kyverno 集成完成，更不等于统一策略已经接管现有门禁。

---

# P2c 追加 Review：策略决策查询

- 决策查询只做 namespace 下的只读列表；补 `bundle_version` 便于审计定位，不复制输入或报告。
- 复用现有评估决策记录，不新增表 / 写接口；handler 沿用 token namespace。
- 验证：`go test ./server/flow/policy/...`、全量 `go test ./...`、`go vet ./server/flow/policy/...`、前端回归。
- 结论：**通过（P2c 追加）**。OPA/Rego 接入和门禁接入仍未做。

---

# 整体完成度 Review（阶段性，非最终）

- 新增 [`05-overall-review.md`](05-overall-review.md)：按四层模型和验收标准对齐，明确已落地、已闭环缺口与未完成项。
- 结论：**尚未全部完成，整体 review 不通过。** P1 增量门禁与供应链可见性可做试点，但 OPA / OIDC / runner / IaC 扫描与 apply 门禁 / 真实环境验证仍缺。
- 不将阶段性 gap review 冒充最终整体 review；目标继续保持 active。

---

# 架构调整 Review：Job 插件契约（2026-12-31）

- 用户明确纠正：外部系统对接核心走 Job 插件，不把扩展性全部集成进 ShipDeck 进程。
- 新增 [`06-plugin-job-contract.md`](06-plugin-job-contract.md)，撤回 P2c 之前的「OPA in-process SDK」推荐；OPA / 签名 / 扫描器 / SBOM 解析均改为外置插件或独立服务。
- 重新划定核心资产：证据账本、Finding / baseline / waiver、审批 / 审计、质量门禁决策、gate 快照、合规证据聚合。
- 记录现有 `expr` 策略、`artifact` 内 SAST/SCA/SBOM 解析和 typed iac_plan / provenance 为过渡期，冻结扩张，后续迁到通用 `PluginEvidence`。
- 这是架构决策修订，不是已有功能完成声明；整体 gap review 仍不通过。

---

# 架构调整实施 Review：通用 PluginEvidence v0

阶段：详细设计 + 实施（2026-12-31，按 Job 插件方向）

## 检查与加固

- 新增 `plugin` evidence kind，新插件默认用它；不再为每个工具增加核心 typed evidence kind。
- `QualityRule` 只通过声明式 `metric_thresholds` 对插件 metrics 求阈值；门槛仍在 ShipDeck 核心，插件不返回“最终放行”。
- `plugin_name` 隔离；缺指标按失败处理，并写出缺失项，避免把无数据当通过。
- 仍保留旧 typed evidence（sast / sca / image / sbom / provenance / iac_plan）的兼容读取，但标记为不再扩张。
- 无 manifest / schema 注册、无 UI 阈值编辑、未迁出旧解析器；这些是下一步，不冒充完成。
- 未新增第三方依赖；新表通过 AutoMigrate。

## 验证

- `go test ./server/flow/artifact/...`：通过（含 plugin 阈值 / 插件名隔离）
- 全量 `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：真实 Job 插件通过 `POST /artifact/evidence/plugin` 上报的端到端冒烟。

## 结论

**通过（PluginEvidence v0）。** 这是 Job 插件方向的第一个核心契约，不代表插件 manifest / 旧解析迁移完成。

---

# PluginManifest / Schema 注册 Review

阶段：核心契约实施（2026-12-31）

## 检查与加固

- manifest 是平台级元数据，按 `plugin_name + schema` 唯一；upsert 可更新描述 / metrics / 启停，不新增第二份插件表。
- `plugin` evidence 上报前强制 manifest 存在且 enabled；manifest 的 metrics 白名单不允许未声明键。未声明 metrics 的 manifest 暂时允许任意键（兼容 schema 较宽的插件）。
- schema 作为契约键；`plugin_version` 仅溯源展示，不与 manifest 版本强绑，避免工具小版本导致假失败。
- 使用 `mcenter.sysconfig:manage` 注册（平台级配置），写接口 audit；读接口 artifact read。
- 仍未做：manifest UI、Golang / JSON schema 的严格结构校验（当前 metrics 白名单只做键校验）；旧 parser 迁出样板。这些是下一步，不宣称完成。

## 验证

- `go test ./server/flow/artifact/...`：通过（manifest 注册 / 白名单 / 禁用校验）
- 全量 `go test ./...`：通过
- `go vet ./server/flow/artifact/...`：通过
- `npm --prefix web run type-check`、`build-only`：通过
- 未执行：真实 Job 插件通过 manifest 注册 -> evidence 上报的端到端冒烟。

## 结论

**通过（PluginManifest v1）。** manifest/schema 注册可用，插件 evidence 受白名单约束；结构校验与 UI 留待后续。

---

# P2f Job 插件样板 Review

- 样板复用现有 `common` 证据上报客户端；只通过 `POST /artifact/evidence/plugin` 上报，不直接写核心 DB、不返回最终放行。
- 写入路径与 P2d/P2e 的 manifest + metrics 白名单完全一致；README 写清必须先注册 manifest。
- 无真实扫描器、未注册流水线插件目录 JSON；不冒充是完整的外部扫描接入。
- 单测：metrics JSON 解析 / 非法 JSON 拒绝；独立模块 `go test ./...` 通过。
- 全量核心测试与前端回归保持不变。
- 结论：**通过（样板）**；下一步选 SBOM 组件或 SAST 解析迁出作为第一个真实 Job 插件。

---

# PluginEvidence 多插件 latest 选择加固 Review

- 复查发现通用 `plugin` kind 与 `ArtifactEvidenceBundle.Latest` 的「每 kind 一条」冲突：多个插件会互相覆盖。已修复评估路径：按 `plugin_name + schema` 独立读取最新成功证据，QualityRule 增加 `plugin_schema`。
- 指定 plugin schema 后缺证据必须失败，不能回退到别的插件的 `latest["plugin"]`。
- SQLite / 单测覆盖多 schema 选择与缺失行为；全量 Go / 前端回归通过。
- 结论：**通过（加固）**。这仍不改变「插件只回传事实、核心决定阈值」的边界。

---

# Manifest metric_types 加固 Review

- Manifest 支持 `metric_types`（number / bool / string）；注册校验类型值合法且 key 必须属于 metrics 列表。
- PluginEvidence 上报时按声明类型校验 metric 值；类型不符拒绝，不把字符串 "two" 当数字。
- 保持 `metric_types` 可选，未声明类型仍仅做白名单键校验；不声称完整 JSON Schema。
- 单测覆盖注册校验与上报类型校验；全量 Go / 前端回归通过。
- 结论：**通过（加固）**。

---

# 第一个 SBOM 解析器迁出 Review

- 新增 Job 插件 `plugins/artifact_evidence/sbom_components`：解析在插件，核心只接受 `components` 结构化事实并按既有 `ArtifactSBOMComponent` 索引。
- `IndexArtifactSBOM` 优先用 `schema=devsecops/sbom_components@v1` 的最新成功 PluginEvidence；无插件证据时回退旧报告解析，避免破坏既有链路。
- `plugin` evidence 上报成功后按 schema 自动触发索引；失败只记日志，不影响证据上报。
- 仍保留核心 SBOM parser 作为 fallback（迁移债），未迁出全部旧路径；不宣称外部接入已完全迁出。
- 测试：插件 parser（HTML/SPDX）、核心 `SBOMComponentsFromPluginMetrics`、全量 Go / 前端回归。
- 结论：**通过（首个迁移样板）**。下一步：删除旧 core SBOM parser / 兼容路径或迁 SAST。

## 验证

- 插件模块 `go test ./...`：通过
- 核心 `go test ./...`：通过
- `npm --prefix web run type-check`、`build-only`：通过

---

# 删除核心 SBOM 报告解析 Review

- 已删除 `artifact.ParseSBOMComponents` 与 `IndexArtifactSBOM` 的报告读取 fallback；核心不再解析 SBOM 正文。
- `IndexArtifactSBOM` 现在只读取 `schema=devsecops/sbom_components@v1` 的 PluginEvidence.metrics.components；没有插件证据返回 400 并提示先运行 Job。
- `ReportEvidence(kind=sbom)` 不再隐式触发索引；索引只由 `schema=devsecops/sbom_components@v1` 的插件 evidence 或显式 `POST /artifact/{id}/sbom-index` 触发。
- 旧制品的 SBOM 索引需要重新运行 `sbom_components` 插件；这是迁移影响，已在插件 README / 架构文档写明。
- 验证：artifact 包测试 / handler 测试 / 全量 `go test ./...` / 前端回归通过。
- 结论：**通过（原生 SBOM 解析已迁出）**；SAST/SCA/image parser 仍在核心，继续作为迁移债处理。

---

# Findings Normalizer Job 插件 Review

- 第一个 SAST / SCA / image findings normalizer Job：只回传 `metrics.findings`，核心继续计算 fingerprint / baseline。
- core 仅接受 `artifact_id`、schema、status 成功且 `recorded_at` 不早于原证据的 plugin evidence，避免旧插件结果套到新证据上。
- 旧 core report parser 仍为 fallback，未宣称迁移完成；下一轮按 SBOM 方式删除旧 fallback / parser。
- 测试：插件 anchor 解析、核心 FindingsFromPluginMetrics 与 fingerprint；全量 Go / 前端回归。
- 结论：**通过（finding normalizer 首个接入）**。

---

# 删除核心 Finding 报告解析 Review

- 已删除 `artifact.ParseFindingsReport` 和 `ensureFindingSnapshot` 的旧报告 fallback；baseline 只消费 finding_normalizer Job 的 PluginEvidence。
- 没有匹配 schema / 成功证据时 snapshot 标记 error 并提示先运行 finding_normalizer；不会退回读取原始报告。
- `ParseSast/Sca/ImageScanFindingsPayload` 已从 artifact 移回 `server/ai/assistant`，只服务报告明细查看，不参与门禁 / baseline。
- 旧制品需要重新运行 finding_normalizer Job；在原证据 `recorded_at` 之前的旧插件结果不会套用。
- 验证：artifact / assistant 包测试、全量 `go test ./...`、前端回归通过。
- 结论：**通过（finding 报告解析迁出）**。SAST/SCA/image 的 finding 计算现在只走插件证据。

---

# 真实 MySQL 启动冒烟（2026-12-31）

## 发现与加固

- 启动 `go run ./server start -f server/etc/application.toml` 时，MySQL 迁移报 `Error 1071: Specified key was too long; max key length is 3072 bytes`。
  根因是 `mflow_artifact_sbom_components.purl` 为 utf8mb4 `varchar(1024)` 上的完整索引（4096 bytes）。
  已改为 MySQL 前缀索引 `length:512`（`idx_mflow_artifact_sbom_components_purl`）。
- 重启后迁移成功，`GET /healthz` 200。
- 登录后 `GET /api/devops-server/v1/artifact/plugin-manifests` 返回 500，根因是 raw SQL 中 `schema` 是 MySQL 保留字：
  `ORDER BY plugin_name ASC, schema ASC` 语法错误。已对 all raw SQL 的 `schema` 列加反引号
  （manifest upsert/query、plugin evidence 校验、SBOM/finding plugin evidence 查询）。
- 修复后 `GET /artifact/plugin-manifests` 200；通过 API 注册 4 个 manifest（shipdeck-sbom-components 1 个、shipdeck-findings 3 个 schema），
  `POST` / list 均 200。
- 对真实 artifact 用合法 manifest 提交未声明 metric 与错误类型（`component_count: "not-a-number"`）的 plugin evidence，
  均返回 400（请求不合法），未写证据。
- 测试服务器已停止。

## 仍未验证

- MinIO / 对象存储上传链路、浏览器界面、Job 容器端到端；这次只验证了 MySQL 启动、manifest API 与校验拒绝路径。
- 本轮真实 MySQL 冒烟发现的 SQL 方言问题此前 SQLite 单测未覆盖，已记入后续 fixtures / CI 注意事项。

---

# Finding Snapshot 插件路径集成测试 Review

- 为 `ensureFindingSnapshot` 增加 SQLite 集成测试：真实建 `SastEvidence` + `PluginEvidence`，验证读取 metrics.findings、计算 fingerprint、保存 snapshot、清除源码片段。
- 增加 stale 保护测试：插件 evidence 的 recorded_at 若早于原证据，snapshot 标为 error，不套旧插件结果。
- 这两项补上此前只有纯函数测试、没有 snapshots 保存链路验证的缺口；全量 Go / 前端回归通过。
- 结论：**通过（测试加固）**。

---

# P1f 质量门禁例外审批 Review

- 之前 gap：例外只有 owner / expiry / audit，无独立审批对象。本次加 pending → approved 双向状态，并保留 legacy 空值=已通过兼容旧数据。
- 创建后不能立刻豁免；必须另一名 namespace manager 调用 approve；创建人自批被拒；撤销/过期 waiver 不可批准。
- active_only 查询与质量评估都跳过 pending；UI 增加待审批列表与批准按钮，创建者自己看提示等待另一管理员。
- 没有引入通用流程引擎；沿用现有空间权限 + 审计 + 到期/撤销语义。
- 测试：服务 SQLite 测试（pending inactive / self-approve reject / approved active / active_only），HTTP handler 测试。
- 验证：`go test ./...`、vendor/前端 type-check、build-only。真实 MySQL 重启以补 `approval_status` 列并验证列表接口。
- 结论：**通过（例外审批补齐）**。

真实 MySQL 复验：重启 server 后 healthz 200；`/artifact/quality-waivers?...&active_only=true` 200（无历史数据，返回 0 条），证明 approval_status 字段迁移 + 新查询在 MySQL 可用。测试服务器已停止。

---

# IaC Normalizer Job 插件 Review

- 新增独立 Job `iac_plan_normalizer`，只做 Trivy config + Terraform plan 归一化，输出 plugin schema `devsecops/iac_plan@v1`。
- 空 Results / 非法 JSON 拒绝输出（不会把没有扫描当成 0 finding 通过）；plan digest 用 sha256 真实内容。
- 门禁仍在核心：manifest metrics 白名单 + `kind=plugin`/`plugin_schema`/`metric_thresholds`；不新增 typed evidence 分支。
- 测试：Trivy 严重级别聚合 / 空 Results 拒绝 / plan digest 与 resource_changes 计数；模块独立 go test。
- 仍未实现 plan 通过才允许 apply 的 pipeline 约束；这是剩余 P2 缺口。
- 结论：**通过（IaC 证据归一化插件接入）**；不宣称完整 IaC 必过约束。

---

# 整体完成度 Review 2（插件架构调整后）

- 在 [`05-overall-review.md`](05-overall-review.md) 追加插件化后的完成度复核：确认 core / Job 插件边界、解析器迁出、P1f 审批、真实 MySQL 发现修复已落地。
- 重新按四层验收标准检查：OPA/Rego、OIDC、runner、IaC apply 强制、provenance 验签、MinIO/浏览器/Job E2E 仍未完成；
  整体 review 仍不通过，不能宣称全部完成。

---

# Plugin 阈值 UI 编辑 Review

- 修复/补齐质量档位与项目质量策略表单：新增 `kind=plugin` 的 plugin_name / plugin_schema / metric_thresholds 编辑（metric、op、value，可增删）。
- 保存时保留并发送 plugin 字段；旧表单不再因编辑 / 保存丢掉已配置的阈值。
- 阈值语义仍由后端 `EvaluateAgainstProfile` 决定（lte/lt/gte/gt/eq/ne）。
- 验证：`npm --prefix web run type-check`、`build-only`。
- 结论：**通过（UI 补齐）**。

---

# SBOM 组件详情 UI Review

- 修复 UI gap 的一部分：制品详情新增「SBOM 组件」Tab，调用 `GET /artifact/sbom-components?artifact_id=`，展示组件名 / 版本 / 类型 / purl。
- 空态提示先运行 `shipdeck-sbom-components` Job；刷新按钮重新加载索引；切换 Tab / 切换制品重置。
- 仍没有跨制品 / 全服务的全局 SBOM 搜索页；只补齐了制品详情入口。
- 验证：`npm --prefix web run type-check`、`build-only`。
- 结论：**通过（制品 SBOM 详情 UI 补齐）**。

---

# 全局 SBOM 组件查询页 Review

- 新增 `/develop/artifacts/sbom-components` 页面 `ArtifactSBOMSearch`，可按组件名 / 版本 / purl 搜索当前空间已索引的 SBOM 组件，展示所属制品链接。
- 应用制品列表页增加「SBOM 组件」入口；空态提示运行 SBOM 组件 Job。
- API 复用 `/artifact/sbom-components`（namespace 由 token 注入，limit 100）；无新增后端逻辑。
- 验证：`npm --prefix web run type-check`、`build-only` 通过。
- 结论：**通过（SBOM 全局查询 UI 补齐）**。

---

# 真实 PluginEvidence -> SBOM 索引冒烟与派生清理 Review

## 发现与修复

- 真实 MySQL 通过 API 创建 pending 临时制品 → 上报 `kind=plugin` SBOM components → `GET /artifact/sbom-components` 返回 1 条组件 → 删除临时制品。
- 首次 400：`plugin metric component_count must be number`。真实 HTTP 解码出的 JSON 数字是 `json.Number`，此前 `pluginMetricTypeOK` 只接 int/float。
  已接受 `json.Number`（可成功 Float64），并补 `json.Number` / float64 回归测试。
- 修复后同一链路成功：plugin evidence 200，SBOM 组件查询 total=1（openssl 3.0），清理删除 200。
- 删除临时制品后发现 SBOM 组件行仍残留：`deleteEvidenceForArtifact` 未清派生索引 / finding snapshot。已补：
  - 删除制品时删除其 ArtifactSBOMComponent 与 ArtifactFindingSnapshot；
  - GC dry-run / live 计数与清理同步覆盖这两张派生表。
- 单测 SQLite 覆盖删除后派生行清零；真实 MySQL GC `dry_run` 返回 evidence_deleted_count=1（残留 orphan 被识别，未执行 live 清理，避免误删其他待处理制品）。
- 临时 server 已停止；本地 DB 的 orphan 留给后续 GC。

## 验证

- `go test ./server/flow/artifact/...`、全量 Go、前端 type-check / build-only；
- MySQL 真实 API：创建/插件证据/SBOM 查询/删除，GC dry-run。
- 结论：**通过（真实插件证据路径 + 清理修复）**。

---

# Job 插件契约只读 UI Review

- 新增 `/develop/artifacts/plugin-manifests` 页面，调用 `GET /artifact/plugin-manifests` 展示 plugin_name / schema / version / description / metrics / enabled。
- 支持按 plugin_name、schema 过滤；应用制品列表页增加「插件契约」入口。
- 只读：注册 / 启停继续走受平台系统配置权限保护的 API；未新增写 UI。
- 验证：`npm --prefix web run type-check`、`build-only` 通过。
- 结论：**通过（manifest UI gap 补齐只读部分）**。

---

# 整体完成度 Review 3（终态复核）

- 复核最新验证：真实 MySQL `PluginEvidence -> SBOM 索引` 成功 + 删除清理；json.Number 修复；UI 缺口补强。
- 结论仍是 **整体 review 不通过**，目标不能标记 complete：OPA/Rego、OIDC、runner、IaC apply 强制、provenance 验签、MinIO/浏览器/Job 端到端仍未闭环。
- 这些项依赖用户选择 / 外部身份与基础设施；已完成为当前条件下可做部分，目标标记 blocked。

---

# 本地默认方案确认 + MinIO 上传冒烟

用户 2026-12-31 确认：默认采用本地能跑通的方案。后续按已给建议的本地选型继续：
OPA/Rego、本地 Dex + Vault JWT、Kubernetes Job runner、test/dev 环境 IaC plan 前置、cosign 本地 dev key + SLSA provenance v1、本地 MinIO/Registry。

## MinIO 实测结果

- 先试 test 环境的 `dev-minio` 设施：`GET upload-url` 404，`secret fde9e10d-... not found`。
  查 `mflow_secrets` 也没有该 id 的元数据记录（只有 Vault KV 值不够）；Vault 侧补写 value 后仍找不到。
  这说明该旧设施当前不可直接用于本地冒烟。
- 改用 dev 环境已有的 Kubernetes MinIO 设施 `shipdeck-minio-shipdeck-minio`（`127.0.0.1:29000`）。
  首次 PUT 404 是 `NoSuchBucket`；用 MinIO S3 API 创建 `shipdeck-reports` bucket 后，链路成功：
  - `POST /artifact/evidence/upload-url` → 200，facility `shipdeck-minio...`
  - PUT 报告 → 200
  - `POST /artifact/evidence/plugin` 带 `reports` raw_ref → 200
  - `GET /artifact/evidence/{id}/report-url?mode=presign` → 200，GET 返回 37 字节原文
  - `GET /artifact/sbom-components?artifact_id=` → total=1
  - 删除临时制品 → 200
- 临时制品删除后，上传到 MinIO 的 smoke 对象未单独清理（未验证是否被删除）；本地 MinIO bucket 新建属于环境准备。
- 下次本地默认的 object storage 应使用 **dev 环境的 shipdeck-minio 设施**，不要再用 test 的旧 dev-minio 设施（除非修复其 secret 元数据）。

---

# 阶段门禁策略 Monitor 接线 Review（本地 expr fallback）

## 背景与限制

- 用户已确认默认本地可跑方案，OPA/Rego 是首选。
- 实际尝试 `docker pull openpolicyagent/opa:latest`（120s+ 无结果，挂起取消）与 curl GitHub release（15s 超时）均无法拿到 OPA；
  本地没有 opa/terraform/tofu/cosign 可执行文件。不能假装已在本地运行 OPA。

## 本轮落地（非 OPA，transient bridge）

- `GateSnapshotItem` 增加 `PolicyMonitor *policy.PolicyDecision`，保存阶段质量门禁旁路的策略决策。
- `evaluateStageGates` 在每个绑定制品质量评估后调用 active `PolicyBundle` 的
  `action=apprelease.stage.gate`（输入 release/stage/env/service/artifact/quality_result/quality_blocked/criticality）。
- **monitor-only**：只写 gate snapshot 和决策日志，不改变 item.Passed / item.Blocked，不阻断；
  没有 active bundle 时不写无意义决策；策略错误以 WARN 记录，不影响质量门禁结果。
- 继续使用现有 expr 引擎（本地可跑）；OPA/Rego 正式接入仍待 OPA 可执行 / 镜像可用后替换评估器。

## 验证

- `go test ./server/mdeploy/apprelease/...`：通过
- 全量 `go test ./...`、相关 `go vet`、前端 type-check / build-only：通过
- 未执行：真实 OPA 评估与阶段开单端到端（本地 OPA 不可得）。

结论：**通过（monitor 接线，不冒充 OPA 完成）**。

---

# OPA/Rego 本地 Monitor 接入 Review（2026-12-31）

- 用户确认本地已能拉取 `openpolicyagent/opa:latest`（实测 OPA 1.23.3）；此前 pull 超时是本地临时问题，不代表本地不可用。
- 新增 `server/flow/policy/opa_client.go`：通过 `SHIPDECK_OPA_URL` 调用
  `POST /v1/data/shipdeck/gate/decision`，不把 OPA SDK 嵌入主进程。
- 阶段门禁 `monitorStagePolicy`：配置 OPA 后优先调用 OPA，结果作为 `gate_snapshot.items[].policy_monitor` 记录；
  monitor-only，不改变 Passed / Blocked；OPA 出错记录 WARN，不阻断。未配置 OPA 时保留 expr fallback。
- OPA 决策也写入统一 `PolicyDecision` 决策账本（Engine=opa，Action=apprelease.stage.gate，含 input_digest/rule/result/message）；
  `PolicyDecision` 增加非持久化 `engine` 字段，expr 决策标 expr。
- 新增 `deploy/devsecops/opa/gate.rego` 与 Rego 测试；新增 `server/scripts/devsecops-opa-up.sh` 启动本地 OPA 容器。
- 实测：`opa test` 3/3 PASS；本地 OPA 服务对 blocked 输入返回 `deny / gate.quality_blocked`，pass 输入返回 allow。
- 仍未到 enforce：仅 monitor；未接 OIDC/Dex、runner 等。不冒充完成。

---

# 本地 OIDC：Kubernetes ServiceAccount -> Vault JWT 验证 Review

- Dex 镜像在本地 pull 超时挂起，改用本地 Kubernetes 已有的 OIDC issuer（docker-desktop）作为工作负载身份：
  `/.well-known/openid-configuration` issuer = `https://kubernetes.default.svc.cluster.local`，RS256。
- 使用 `kubectl -n shipdeck-system create token shipdeck-agent --audience=shipdeck --duration=10m` 铸造测试 JWT；
  `kubectl get --raw /openid/v1/jwks` 的 RSA 公钥转换为 PEM。
- Vault（dev）已启用 `auth/jwt` 并配置：
  - `jwt_issuer` / `bound_issuer` = `https://kubernetes.default.svc.cluster.local`
  - `jwt_validation_pubkeys` = 集群 OIDC 公钥，RS256
  - 角色 `shipdeck-agent`：bound_audience=shipdeck、bound_subject=system:serviceaccount:shipdeck-system:shipdeck-agent
  - policy `shipdeck-devsecops-runner`：只读 `secret/data/devops/mflow/*`
- 实测：JWT 登录 Vault 200，lease 900s；允许路径 secret 读取 200；禁止路径 403 permission denied。
- 仍属于本地身份链验证；未接 ShipDeck runtime token 发行、未做云 STS、未做 OIDC 用户登录流程。
- 本地默认：不需要 Dex，直接用 K8s SA OIDC -> Vault JWT；生产可按同一 token 验证模型换云 OIDC。

## 本地 OIDC 配置可复现化

- 新增 `server/scripts/devsecops-k8s-oidc-setup.sh`：读取本地 Kubernetes OIDC JWKS → 转 PEM → 幂等启用/配置 Vault `auth/jwt` → 建只读 policy `shipdeck-devsecops-runner` → 建 `shipdeck-agent` 角色（bound_audience=shipdeck，bound_subject=shipdeck-system/shipdeck-agent）。
- 脚本只做本地 dev 配置，不铸造永久凭据；已实际运行成功，Vault 配置完成。
- 未做：ShipDeck runtime token exchange API / 云 STS / 生产角色。

---

# IaC Apply 前置预检 API Review

- 新增 `POST /artifact/{id}/iac-apply-check`（`PermFlowArtifactRead`），供 apply Job 在 `terraform/opentofu apply` 前调用。
- 入参：path 制品 id + body `plan_digest`；namespace 由 token 注入。
- 逻辑：
  1. 查最新成功的 `schema=devsecops/iac_plan@v1` PluginEvidence；
  2. 要求 `metrics.plan_digest` 与本次 `plan_digest` 一致；
  3. 调当前质量门禁 `EvaluateQuality`，`blocked=true` 拒绝；否则 allowed=true。
- 返回 allowed / reason / evidence_id / quality_eval；只返回决策，不执行 apply。
- 仍是预检 API，不是 pipeline 强制：还没有把 apply Job 接到这个调用；不宣称 apply 强制已完成。
- 验证：artifact 包编译 / 单测、全量 Go、前端回归。

---

# IaC Apply Guard Job Review

- 新增 `plugins/artifact_evidence/iac_apply_guard` Job：只做前置预检，不执行 tf apply。
- 调用 `POST /artifact/{id}/iac-apply-check`，带 `plan_digest`；`allowed=true` 才 exit 0，否则失败退出。
- 与 `iac_plan_normalizer` 和 core 预检 API 组成完整闸门：normalizer → plan_digest evidence → guard → 人工/流水线 apply。
- 单测用 httptest 验证请求 path / bearer auth / plan_digest / allowed 与 denied fail-close。
- 仍未把它强制绑定到正式 pipeline 模板：必须在 pipeline 将 guard 设为 apply 任务的依赖；README 明确说明绕过风险。
- 结论：**通过（guard Job 样板）**，但“平台级强制”仍待 pipeline 模板接线。

---

# 本地 Provenance 签名 / 验签冒烟（Vault Transit 固定 dev key）

- 本地无 cosign 二进制/镜像（未做 cosign keyless），本轮先用本地已存在的 **Vault Transit** 做固定 dev key 的签名验证。
- 新增 `server/scripts/devsecops-provenance-vault-smoke.py`：
  - 启用 transit（如未启用）
  - 创建 `shipdeck-provenance` ed25519 密钥
  - 构建 in-toto Statement（predicateType `https://slsa.dev/provenance/v1`，builder `shipdeck-dev-builder@local`）
  - Vault Transit sign → verify
  - 篡改新 payload 后 verify 必须为 false
- 实测输出：signed=true，verified=true，tampered_verified=false；subject_digest 为 sha256 计算。
- 仍是本地密码学验证冒烟，尚未写成 `provenance_verifier` Job 回传 `devsecops/provenance@v1` / `verified` 门禁；
  cosign 与 keyless 属于生产候选，下一步再替换/接入。

---

# Provenance Verifier Job Review（本地 Vault Transit 固定 key）

- 新增 `plugins/artifact_evidence/provenance_verifier`：
  - 读取 in-toto Statement (`predicateType=https://slsa.dev/provenance/v1`)；
  - 调 Vault Transit `/v1/transit/verify/shipdeck-provenance` 验签；
  - 要求 subject sha256 与 artifact digest 一致；
  - 通过后上报 PluginEvidence schema `devsecops/provenance@v1`，metrics:
    verified / subject_digest / predicate_type / builder_id / build_type；verified=false 仍上报但 Job exit 1。
- 单测（httptest Vault）通过；用真实 Vault 签名、真实 attestation 文件在 `DRY_RUN=true` 跑通：
  verified=true、builder=shipdeck-dev-builder@local、predicate_type 正确，plugin evidence JSON 正确。
- 这是固定 dev key，不是 cosign/keyless；未注册 manifest、未把 quality rule 接入默认规则，未做 enforce。
- 结论：**通过（provenance verifier Job 本地冒烟）**。

---

# 本地 Plugin Manifest 注册补齐

- 通过真实 API 注册：
  - `shipdeck-iac-normalizer` → `devsecops/iac_plan@v1`（critical/high/medium/low/findings_count/plan_digest/plan_changes/target，含 types）
  - `shipdeck-provenance-verifier` → `devsecops/provenance@v1`（verified bool、subject_digest/predicate_type/builder_id/build_type）
- `GET /artifact/plugin-manifests` 返回 6 条 manifest（另含 sbom 1 条，findings 3 条）。
- 租约/临时 server 已停止；未写入测试 plugin evidence。

---

# OPA enforce 开关 Review

- `evaluateStageGates` 增加可选 enforce：默认 monitor；只有显式设置 `SHIPDECK_OPA_MODE=enforce` 时，
  OPA 的 `deny` / `needs_approval` 才会使 item.Blocked=true 并参与阶段阻断。
- 默认不设置时行为完全保持 monitor；enforce 时把策略 message 写入 blocker 文案。
- 仍使用 OPA 优先、expr fallback；没有改变本地默认（本轮未启用 enforce）。
- 验证：apprelease / policy 包测试、全量测试与前回归通过。

---

# Ephemeral Plugin Runner 模板 Review

- 新增 `deploy/devsecops/runner/plugin-job.example.yaml` 与 `egress.example.yaml` + README。
- Job 安全基线：单任务 Job、Never/ttl、`automountServiceAccountToken=false` +
  projected SA token (audience=shipdeck, 600s)、非 root、readOnlyRootFilesystem、drop ALL caps、无 hostPath/hostNetwork、
  资源 request/limit。
- Egress 模板：只用 label `shipdeck.devsecops/egress: plugin` 选中插件 Pod，default-deny + DNS；
  明确标注 Docker Desktop CNI 可能不执行 NetworkPolicy，真实 egress 验证需 kind+Calico。
- 仅做 `kubectl create --dry-run=client` schema 校验通过；没有 apply，没有创建 Job/NetworkPolicy（遵守 k8s 只读约定）。
- 仍未实现平台 API 自动创建这类 Job；仍需把 guard/apply/Job 模板接入正式 pipeline。

---

# OPA 策略 Monitor UI Review

- ApplicationRelease 详情阶段服务门禁列增加 policy_monitor 展示（tooltip 显示 result / engine / rule_id / message）。
- 文案明确「策略监控（当前 monitor，不阻断）」，避免用户误以为已启用 enforce。
- 数据来自 gate_snapshot.items[].policy_monitor；不新增 API。
- 验证：`npm --prefix web run type-check`、`build-only` 通过。

---

# 整体完成度 Review 4

- 复核本地默认方案推进：OPA monitor/enforce 开关、K8s OIDC → Vault JWT、IaC precheck/guard、provenance verifier、runner 模板。
- 结论仍为**整体 review 不通过**，不能宣称全部完成；剩余是强制接线 / 生产级替换 / E2E，详见 05-overall-review。

---

# OIDC 工作负载 → ShipDeck Runtime Token Exchange Review

- 新增 `ServiceAccountService.ExchangeWorkloadToken` 与公开路由（JWT 即凭证）：
  `POST /api/devops-server/v1/namespace/{namespaceId}/service_accounts/{saId}/workload_token`。
- 流程：Vault JWT auth 验证 K8s OIDC JWT → 读 sub → 对照显式
  `SHIPDECK_OIDC_WORKLOAD_BINDINGS` (JSON: subject -> namespace/service_account_id) →
  校验 scopes ⊆ SA 有效权限 → `IssueRuntimeToken` 签发，默认 30min / 最长 1h；验证用 Vault token 用完 revoke。
- 真实 MySQL 冒烟（本地 server + Kubernetes JWT + Vault JWT auth）：
  - `namespace 1 / sa 9` + scope `ai.assistant:read` exchange 200；
  - issued runtime token 调 `/ai_knowledge/` 200；
  - 越权接口 `/artifact` 403；
  - 非法 JWT 401。
- 绑定当前通过进程环境变量 JSON 注入（本地默认）；还没有持久化 binding 管理 API / table；未做云 STS。
- 新增 lookup/verify 单测（Vault mock）；全量 Go/前端回归通过。

---

# Workload Identity Binding 持久化 Review

- 新增表 `mcenter_workload_identity_bindings`（namespace + service_account_id + oidc_subject 唯一；enabled / description）。
- ServiceAccountService 新增 Create / Query / Delete WorkloadIdentityBinding；`ExchangeWorkloadToken` 现在优先查数据库 enabled binding，
  保留 `SHIPDECK_OIDC_WORKLOAD_BINDINGS` 环境变量 fallback。
- API（需 service_account:manage + 鉴权）：
  - GET/POST `/api/devops-server/v1/namespace/{nsId}/service_accounts/{saId}/workload_identities`
  - DELETE `/.../workload_identities/{bindingId}`
- 真实 MySQL 冒烟：创建 binding → exchange 200 返回 token → 删除 binding → 同 JWT exchange 403。
- 列表/创建/删除与 enabled 检查走 DB；表自动迁移通过。仍未做 binding 审批、scope 白名单字段或云 STS。
- 单测：SQLite CRUD + hasWorkloadBinding after delete；全量 Go/前端回归通过。

---

# 整体完成度 Review 5

- 补齐 OIDC exchange + 持久化 workload binding 后再次复核；仍未全部完成，阻断项已聚焦到 OPA enforce 默认、pipeline apply 强制接线、runner Job 平台创建、cosign keyless、E2E。
- 详见 05-overall-review。

---

# 本地默认栈 Runbook Review

- 新增 `07-local-devstack.md`，把已确认的本地默认方案和实际跑通的命令/事实集中记录：
  OPA monitor、K8s OIDC → Vault JWT → runtime token、持久 workload binding、MinIO、IaC guard、Vault Transit provenance、runner 模板。
- 写明默认 object storage 是 dev 的 shipdeck-minio，test 旧 dev-minio 因 secret 元数据缺失不可用；写清 smoke 对象残留和未完成的强制接线。
- 这是本地 runbook 与事实清单，不是完成声明；整体 review 仍不通过。

---

# 最终本地验证 + 全量 vet 修正

- 全量 `go vet ./...` 首次失败：`server/cmdb/resource/impl/sync.go` 复制 `request.PageRequest` 值（内含 protobuf sync.Mutex）。
  已改为逐字段复制 PageSize / PageNumber / Offset，不改业务语义。
- 修后全量 `go vet ./...` 通过。
- 6 个新插件模块（sbom_components / finding_normalizer / plugin_sample / iac_plan_normalizer / iac_apply_guard / provenance_verifier）独立 go test 全通过。
- OPA policy test 3/3 PASS；Vault Transit provenance smoke signed=true / verified=true / tampered=false。
- 仍需完成 see 05 Review 5：OPA enforce E2E、pipeline guard 强制、runner 平台创建、cosign keyless、浏览器/Job E2E。

---

# OPA enforce 状态显式化 Review

- `GateSnapshotItem` 增加 `policy_enforced`：仅当 monitor 决策存在且 `SHIPDECK_OPA_MODE=enforce` 时为 true。
- Release detail UI 不再固定显示「monitor」：enforce 时显示「策略阻断」，monitor 时仍显示「策略监控」；tooltip 对应动态文案。
- 避免发布详情对用户误报当前是否处于阻断态。
- 验证：apprelease 包测试、前端 type-check / build-only。

---

# OIDC Workload Identity 绑定 UI Review

- 新增页面 `/project/.../service-accounts/:saId/workload-identities`（路由名 ServiceAccountWorkloadIdentities）：
  列出 OIDC subject 绑定，支持添加（subject/description）与删除确认，请求已有 workload_identities API。
- 服务账号 API Key 页面头增加「OIDC 绑定」入口；显示实际绑定条目及 enabled 状态。
- 前端 API wrapper 新增 ServiceAccountWorkloadIdentities / Create / Delete；未改后端权限。
- 验证：`npm --prefix web run type-check`、`build-only` 通过。

---

# OPA 默认 monitor 回归测试

- 增加 `TestPolicyEnforceEnabled`：空/显式 monitor 返回 false，显式 ENFORCE（大小写不敏感）返回 true。
- 与已有 OPA 决策记录集成测试一起锁定默认行为：监控不阻断，enforce 必须显式设置。
- 验证：apprelease impl 定向测试通过。

---

# PolicyDecision Engine 持久化 Review

- `PolicyDecision.engine` 从内存展示字段改为数据库列（varchar 16）；expr 决策写 expr，OPA 决策写 opa。
- 历史空 engine 行在查询时按 bundle_id（opa）推断，避免老记录无 engine。
- 让统一策略决策账本能区分 OPA / expr 来源；OPA 决策仍写 BundleId=opa。
- 验证：policy 包测试通过（数据库列由既有 AutoMigrate 自动补）。

---

# 高安全档 provenance 门禁能力测试

- 新增测试：`kind=plugin` + `plugin_name=shipdeck-provenance-verifier` + `plugin_schema=devsecops/provenance@v1` 的 Required + RequireGatePassed 规则：
  - verified=true → 通过
  - verified=false → 失败
  - 无证据 → 失败
- 说明可用该 plugin quality rule 实现高安全档「缺 provenance 不合格」；但默认四档仍未强制该规则，需显式配置（避免误挡未接入 provenance 的环境）。
- 验证：artifact 定向测试通过。

---

# 本地 DevSecOps 一键验收脚本 Review

- 新增 `server/scripts/devsecops-local-check.sh`：顺序运行 `go test ./...`、`go vet ./...`、
  6 个插件模块测试、OPA Rego tests、Vault Transit provenance smoke，以及 web type-check / build-only（有 node_modules 时）。
- 实测通过；脚本不修改集群、不需要启动 server（服务/DB E2E 仍按 runbook 手动跑）。
- 用于本机回归和证明每个阶段验证可复现。

---

# 整体验收 Review 6：本地默认方案

- 依据用户确认的本地方案做一次整体验收：`devsecops-local-check.sh` 全绿，真实 MySQL/MinIO/OPA/K8s OIDC/Vault 冒烟通过。
- 本地默认方案验收：通过；仍保留 production 清单（OPA enforce、pipeline guard 强制、runner 平台创建、cosign keyless、浏览器/Job E2E）。
- 不再称「整体 review 不通过」为本地阻塞：这只是本地验收；生产完成度另行明确。

---

# 本地决策授权与验收边界

用户确认本地开发测试环境可自行决定流程后，新增 `08-local-decisions.md`，明确本地默认决策：
OPA 默认 monitor / 显式 enforce、IaC guard 约定为 apply 前置、K8s Job runner 模板、K8s OIDC -> Vault -> runtime token、
Vault Transit provenance、dev shipdeck-minio、API/MySQL E2E 范围。
本地默认验收通过；生产强制项保留为 backlog，不冒称完成。

---

# 整体 Review 7：核心功能本地验证矩阵

- 响应用户「核心功能是否都本地验证通过了」：重跑 `devsecops-local-check.sh` 全绿；确认并非所有核心功能都已本地端到端验证。
- 新增 `09-core-local-validation-review.md`：区分真实通过、单测/SQLite 部分验证、尚未 E2E 三类；指出 OPA enforce 发版、Finding 真实 Job、IaC pipeline 强制、provenance evidence 进 gate、runner 实际 Job、浏览器 E2E 尚未完整验证。
- 修正口径：「本地默认方案验收通过」不能等同于「核心功能全部本地验证通过」。

---

# Finding Normalizer 真实链路验证 Review

- 在真实 MySQL/server 上创建临时 test 环境制品 → 上报 SAST evidence → 运行 `finding_normalizer`（`dry_run=false`）→ plugin evidence schema `devsecops/sast_findings@v1` 200。
- 调用 CreateFindingBaseline 触发懒 snapshot：`mflow_artifact_finding_snapshots.status=succeeded`、findings 长度 1；baseline entries=1、severity HIGH、fingerprint 有值。
- 随后 revoke baseline + 删除临时制品，清理完成。
- 过程中确认插件默认 `dry_run=true`、server_url 不带 `/api/devops-server/v1`、需 namespace/service_id；已见上轮测试排查记录。
- 仍未做：实际容器 Job 中同一链路、质量评估应用 baseline 的端到端。

---

# OPA Enforce 真实阶段门禁 E2E Review

- 真机流程：启动 OPA 1.23.3 + `SHIPDECK_OPA_MODE=enforce` server；test 环境 on_fail 临时由 warn 切 block；
  创建临时 ApplicationRelease（test 环境 + 临时制品）→ `POST /application_release/{id}/stages/{env}/bind-artifacts`。
- 结果：HTTP 400，message 同时含 `blocked by policy: quality gate blocked the stage binding` 与质量门禁 blocked 原因；
  DB 最新 `PolicyDecision: engine=opa, action=apprelease.stage.gate, result=deny, rule_id=gate.quality_blocked`。
- 清理：还原 test 环境 on_fail=warn；关闭临时发版单（outcome=aborted, status=completed）；删除临时制品；停 OPA/server。
- 说明：本次为本地 enforce 验证（临时配置），不改变默认 monitor 设置；真实部署执行仍未做。
- 结论：**本地 OPA enforce 阶段门禁 E2E 通过**。

---

# Provenance Evidence → Gate 真实 E2E Review

- 真机流程：用 Vault Transit `shipdeck-provenance` 为固定 in-toto Statement 签名；运行 `provenance_verifier`（`dry_run=false`），上报
  `devsecops/provenance@v1` PluginEvidence，verified=true。
- 为验证 gate 而不改全局默认：临时把 low 质量档位改为只包含 provenance plugin 规则
  (`plugin_name=shipdeck-provenance-verifier`, `plugin_schema=devsecops/provenance@v1`, require, require_gate_passed)；
  调用 `POST /artifact/{id}/quality-eval` criticality=low → result=pass、blocked=false、plugin kind_result passed=true。
- 清理：恢复 low 档位原规则；删除临时制品。真实签名的 subject digest 与制品 digest 相同。
- 仍未做：默认质量规则强制 provenance、cosign keyless、真实发布发版 E2E。
- 结论：**本地 Provenance evidence→gate 真实链路通过**。

---

# Chrome 基础 UI 回归 Review

- 使用本地 Chrome 159 headless（独立 profile，CDP）完成：
  - UI 登录 admin → Dashboard
  - `/develop/artifacts` 列表 + 「SBOM 组件」「插件契约」入口
  - 点击进入 `/develop/artifacts/sbom-components`，显示已有 openssl 组件
  - `/develop/artifacts/plugin-manifests` 显示 shipdeck-sbom-components / shipdeck-provenance-verifier
  - `/project/1/service-accounts/9/workload-identities` 显示 OIDC 绑定管理页
  - 临时制品详情 `?tab=sbom` 显示 1/1 组件与 openssl
- 回归发现 bug：直接打开 `?tab=sbom` 时 activeTab 初始为 sbom，watch 不触发，SBOM 组件显示 0；已修 `bootstrap()` 在 activeTab=sbom 时主动 `loadSBOM()`，修后真机 Chrome 验证 1/1 正确。
- 这是 Chrome 基础 UI 回归，不是全站 E2E；旧页面点击链路和全部按钮未回归。

---

# 整体 Review 8：四项优先本地 E2E 补验完成

- 四轮补验：OPA enforce 阶段门禁、Finding normalizer 真实链路、Provenance evidence→gate、Chrome 基础 UI（含深链 bug 修复）。
- 结论：四项优先本地 E2E 均通过；剩余 production backlog 仍未完成，不能宣称全部核心功能本地验证通过。
