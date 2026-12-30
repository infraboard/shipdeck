# DevSecOps 实施计划（P1a：质量门禁例外）

设计依据：`docs/design/devsecops/02-detailed-design.md`
约束：默认观察 / 告警，不开启全局阻断；例外必须有 owner、原因、到期时间；不修改证据或阈值。

## 步骤

1. **领域模型与校验**
   - 新增 `server/flow/artifact/quality_waiver.go`：`ArtifactQualityWaiver`、`CreateArtifactQualityWaiverRequest`、查询 / 撤销请求、`ApplyQualityWaivers`、`MatchQualityWaiver`。
   - 新增 `quality_waiver_test.go`，覆盖必填、90 天上限、过期、stale / revoked / artifact-specific / general 匹配。
   - 验证：`gofmt -w server/flow/artifact/quality_waiver*.go`，`go test ./server/flow/artifact/...`。

2. **持久化与服务**
   - 新增 `server/flow/artifact/impl/quality_waiver.go`：创建（校验 artifact 归属）、列表（`active_only`）、撤销。
   - `impl.go` 的 AutoMigrate 加 `ArtifactQualityWaiver`；表名 `mflow_artifact_quality_waivers`。
   - Service interface 加 3 个方法。
   - 验证：同上的 `go test`；手工审查无新表 / 字段破坏旧表。

3. **评估集成**
   - `QualityEvalReason` 增加 `waived` 等字段，`ArtifactQualityEval` / `QualityEvalSummary` 增加 `waived_count`。
   - `EvaluateQuality` 失败后查询有效例外并匹配；全部失败项被豁免时 `result=warn`、`blocked=false`；仍有未豁免失败时沿用原 `on_fail`。
   - 验证：`go test ./server/flow/artifact/...`；逐条对照 02 §6。

4. **API**
   - `GET /quality-waivers`、`POST /quality-waivers`、`POST /quality-waivers/{id}/revoke`。
   - 读接口 `flow.artifact:read`；写接口 `mcenter.namespace:manage` + `RequiredAudit(true)`，不开放 API Key 旁路。
   - 路由放在 `/{id}` 动态路由之前。
   - 验证：`go test`；用现有鉴权中间件元数据审查；列出典型 400 / 404 场景。

5. **页面**
   - `web/src/api/flow.js` 加三个 API client 方法。
   - `AppArtifactDetailPage.vue`：显示已豁免项、生效例外列表；空间管理员可从失败项打开申请弹窗；支持撤销。
   - 申请时默认 `artifact_id=当前制品`，需要更宽范围时通过 API 传空 `artifact_id`（后续补 UI）。
   - 验证：`npm --prefix web run type-check`；`npm --prefix web run build-only`（如环境允许）。

6. **文档与阶段 review**
   - 补充 `review.md` 的详细设计、实施计划、实施阶段 review；记录偏差与验证。
   - 不修改 overview 的边界；本切片与 overview 的 Finding baseline 差异在此备案。

## 依赖与顺序

- 步骤 1→2→3 必须先完成，API 和页面才有稳定契约。
- 前端可以和 API 最后联调；未通过 `type-check` 不提交。
- 不引入新的第三方 Go / 前端依赖。

## 人工确认节点

- 创建 / 撤销接口的权限要求（空间管理员）是否有异议；当前按更严的 `mcenter.namespace:manage` 执行。
- 90 天有效期上限是否满足业务；如需调整，只改 `MaxQualityWaiverDuration`。
- 审批流是否必须在 P1 接入；本轮先使用 owner + 到期 + 审计，已有执行审批对象留待后续。

## 风险与回退

- 风险：例外被误用。缓解：默认制品级范围、必填原因 / 负责人 / 期限、页面显式显示 waived、撤销入口、审计。
- 风险：同范围多条例外导致歧义。缓解：确定性匹配：制品级优先，通用按最新创建优先；后续可加唯一约束。
- 回退：停用三条新 API 路由并撤销页面入口即可恢复旧行为；新表可保留用于调查。禁止把例外设置为永久。

---

# P1b Finding baseline 实施计划

设计依据：`02-detailed-design.md` 的「P1b：Finding baseline 详细设计」。
开始条件：P1b 详细设计 review 通过。开始前不写 P1b 代码。

## 步骤

1. **解析器复用与 Finding 归一化**
   - 把 `server/ai/assistant` 的 SAST / SCA 报告 JSON 解析抽成 `flow/artifact` 可复用的纯函数；assistant 改为调用同一份，行为不变。
   - 新增 `ArtifactFinding` 值对象和 fingerprint v1 计算；SAST 指纹用 `tool + rule_id + file + code`，SCA 用 `tool + osv_id + module + package + installed_version`，不含行号。
   - 单测：行号移动不变、字段变化会变、SCA 版本变化会变、重复片段按数量处理。
   - 验证：`go test ./server/ai/assistant/... ./server/flow/artifact/...`。

2. **Finding 快照**
   - 新表 `mflow_artifact_finding_snapshots`；按 evidence 存解析结果（不存代码片段、不存报告正文），记录 `succeeded / unsupported / error`。
   - 懒索引：创建 baseline 或评估遇到无快照的 evidence 时，通过现有报告读取路径解析并写入；同一 evidence 复用快照；失败不丢证据，不把失败当 0。
   - 成功快照按 evidence 幂等替换；同一请求内用缓存避免重复解析。
   - 验证：解析 fixture、空结果、无报告、异常 JSON、12 MiB 上限；`go test`。

3. **Baseline 对象与服务**
   - 新表 `mflow_artifact_finding_baselines`；entries JSON 存 `fingerprint + severity + accepted_count` 和展示定位快照；同一服务×环境×kind 只允许一个 active baseline。
   - `CreateFindingBaseline`：只读 source artifact 的 latest success evidence，生成 entries（客户端不能传 entries）；`List`；`Revoke`。
   - 有效期 90 天，owner / reason 必填；写入审计（沿用现有 `RequiredAudit`）。
   - 验证：领域校验、fake / handler 测试、同名范围冲突、过期 / 撤销；`go test`。

4. **评估接入**
   - 读取 active baseline；为 latest evidence 取快照；按 `fingerprint + severity` 的 accepted_count 计算 new；用 new 的 critical / high 数送给原 `EvaluateAgainstProfile` 的对应阈值；其他规则不变。
   - `sast` / `sca` 的 reason 加 baseline 字段，`ArtifactQualityEval` 加 `finding_baselines` 摘要；无 baseline / 无快照继续原全量计数（fail-safe）。
   - 保留顺序：baseline → profile 评估 → P1a waiver；waiver 仍可覆盖剩余失败项。
   - 审计路径只读评估不能写大量记录；快照写只在缺失时发生。
   - 验证：纯函数表驱动测试覆盖存量+新增、severity 变化、多数量、到期 / 撤销、快照失败；`go test ./server/flow/artifact/... ./server/mdeploy/...`。

5. **API**
   - `POST /artifact/finding-baselines`、`GET /artifact/finding-baselines`、`POST /artifact/finding-baselines/{id}/revoke`；路由放在 `/{id}` 之前。
   - 读 `flow.artifact:read`；写 `mcenter.namespace:manage` + `RequiredAudit(true)`；不开放 API Key 写入。
   - handler 测试：query / path / token namespace 和 user 透传，400 / 404。
   - 验证：`go test ./server/flow/artifact/...`。

6. **页面**
   - 制品详情质量证据页：展示 baseline 摘要（已接受 / 新增 / 到期 / warning）；空间管理员可「接受当前问题为基线」并撤销；复用 P1a 的 modal / list 样式。
   - 无 baseline 不改变当前 UI；有 baseline 但无法解析时显式提示且继续按原始计数。
   - 验证：`npm --prefix web run type-check`、`build-only`。

7. **同步旧设计、review**
   - 更新 `server/flow/artifact/DESIGN.md` §12.4：允许「从报告正文生成 finding 索引」，并写清不影响原证据计数；否则 P1b 与原设计冲突。
   - 写 P1b 详细设计 / 实施计划 / 实施 review 和验证证据；未通过前不进入下一步。
   - 不再新增无关的 policy / OPA / provenance 工作。

## 依赖与风险

- Step 1 必须先把解析器抽好再做 snapshot；否则会复制一套解析逻辑。
- 指纹 v1 是对外可见语义，测试固定后不可无记录修改；需要改动时升 `fingerprint_version`。
- 读取报告在评估路径上只允许一次懒索引；失败时保持 fail-safe（原始计数、不阻塞解析），并显示 warning。
- 工期不确定项：各语言 SAST / SCA 报告的 `file` 是否稳定、是否存在多个相同 rule+file 的片段；实现前用 fixture 验证，若不稳定在当前切片记录处理方式。
- 回退：停用 baseline 路由和页面入口，保留快照表；评估无 active baseline 即回到 P1a 行为。

## 停止点

P1b 详细设计 + 本计划先 review；review 通过后才开始步骤 1。若 step 1 发现解析器抽取会改变 assistant 原来行为，回详细设计修订，不直接改。

---

# P1c image_scan baseline 实施计划

1. 将 `image-scan-data` payload 解析和 `FindingsFromImageScanPayload` 放进 artifact 现有 finding 解析器，assistant 的 `parseImageScanPayload` 改为调用同一份实现。
2. `ParseFindingsReport`、快照类型、baseline 请求校验、评估循环、页面候选 kind 增加 `image_scan`。
3. 补 fingerprint / parser 单测（fixed_version 不影响指纹、installed_version 影响指纹），运行 artifact 与 assistant 回归。
4. 更新文档 / review；不做 SBOM baseline，不新增表。
5. 验证：`go test ./server/flow/artifact/... ./server/ai/assistant/...`、`go test ./...`、`npm --prefix web run type-check`、`build-only`。

---

# P1d 质量门禁决策留痕实施计划

1. `ArtifactQualityEval` 加 `profile_updated_at`、`evidence`；在解析 latest 后与 profile 取得后填充。
2. `GateSnapshotItem` 加可选 `quality_eval`；`evaluateStageGates` 在 `eval` 成功时保存完整结果；旧字段保留。
3. 应用发版详情门禁列显示策略摘要，tooltip 展示完整 reasons / baseline / waiver / evidence。
4. Review 重点：decision snapshot 不丢失败原因、策略更新后旧快照不被覆盖、旧 release JSON 兼容。
5. 验证：`go test ./server/flow/artifact/... ./server/mdeploy/apprelease/...`、全量 `go test ./...`、`npm type-check`、`build-only`。

---

# P1e 首次发现时间实施计划

1. 新增 `ArtifactFindingFirstSeen` 模型与 AutoMigrate；snapshot 增加 `recorded_at`。
2. 在 snapshot 成功索引后按 evidence recorded_at 记录 / 更新 earliest / latest；失败只记录日志。
3. baseline 创建时填 entries 的 `first_seen_at`，summary 算 `oldest_first_seen_at`；页面显示。
4. 用 sqlite 集成测试覆盖最早 / 最近 / 旧证据回填；全量 Go + 前端验证。

---

# P2a DAST 默认验证轨实施计划

1. `DefaultTracksForEnv`：将 high + 已配置 DAST location 的 security 轨改为 required。
2. `TracksForPhase`：pre 阶段在 high/critical 且已配置 security location 时生成 pre 的 required security 轨；热修不生成。
3. 更新并新增 `tracks_test.go` / `phases_test.go` 的 default 行为断言。
4. 全量测试、type-check、build；review 记录明确它只影响新建发版单的默认轨，不改已存在发版单。

---

# P3a SBOM 组件索引实施计划

1. `sbom_component.go`：归一化 SBOMComponent、解析 sbom-data / CycloneDX / SPDX、索引表与查询请求 / 结果。
2. `impl/sbom_component.go`：最新 sbom evidence 读报告 → 事务重建 rows；查询筛选与制品上下文；`ReportEvidence` case SBOM 成功后自动索引（失败只日志）。
3. API：`GET /artifact/sbom-components`（read）、`POST /artifact/{id}/sbom-index`（manage）；添加 handler 测试。
4. 测试：parser / SQLite query / handler；全量 Go 与前端回归。
5. 已知边界写出：插件产品报告 500 条上限、尚未做运行实例关联 / UI 入口。

---

# P3b Provenance 证据实施计划

1. 增加 `EVIDENCE_PROVENANCE` 到 evidence kind 枚举、catalog、EvidenceTable；增加 `ProvenanceEvidence` 模型和 `ProvenanceMaterial` 值对象。
2. `ReportEvidenceRequest` 增加 subject_digest / predicate_type / builder_id / build_type / materials；`ReportEvidence` 校验 subject 与 artifact digest 一致并落表。
3. 接入 EvidenceSummary / listAllEvidenceKinds / object storage 查找 / delete/gc / AutoMigrate / QualityRule.RequireGatePassed 的 verified 判断。
4. 测试：kind / table 映射、verified false/true 的门禁结果；全量 Go 与前端回归。
5. 不给默认四档加 provenance 规则、不实现内置签名或验签；将签署器 / 校验器列为后续外部接口。

---

# P2b IaC Plan 证据实施计划

1. 增加 `EVIDENCE_IAC_PLAN` 和 `IacPlanEvidence`；请求增加 plan_digest / target；`ReportEvidence` 写表并生成 metrics。
2. 接入 EvidenceTable、catalog、EvidenceSummary、listAllEvidenceKinds、object storage lookup、delete / GC、AutoMigrate。
3. 质量门禁把 iac_plan 纳入 critical / high 阈值类别；不写入默认四档。测试 clean / critical 两种结果。
4. 后续（不在本切片）：扫描器插件、pipeline apply 前置门禁、plan JSON 解析。更新文档与 review；全量测试 / 前端回归。

---

# P3c 合规证据包实施计划

1. `apprelease/compliance.go`：ExportComplianceEvidenceRequest、ComplianceArtifactEvidence、ComplianceEvidencePackage。
2. `impl/compliance_evidence.go`：按发版聚合详情（不裁剪验证轨）、approval tickets、绑定制品最新 EvidenceSummary；失败进 warnings。
3. API：`GET /application_release/{id}/evidence-package`，read 权限；handler 测试 token namespace 透传。
4. 不新增表 / 不新增写接口；文档说明不包含 HTML / 签名证书 / 时间窗批量导出。
5. 全量 Go 与前端回归。

---

# P2c 策略包评估入口实施计划

1. 新包 `server/flow/policy`：PolicyBundle / PolicyRule / PolicyDecision 与 expr 规则纯求值。
2. 服务：创建 / 查询 / 启用（namespace 唯一 active） / 评估并写决策；AutoMigrate 两表。
3. API：`/devsecops_policy/policy-bundles`、`.../{id}/activate`、`.../evaluate`；read 与 namespace-manage 权限、写操作 audit。
4. 注册到 flow registry；测试 expr 求值 / 校验 / handler；全量回归。
5. 明确不接现有 gate，不声称 OPA；后续另行接入。

## P2c 追加：决策日志查询

- 新增 `QueryPolicyDecisions` 服务方法与 `GET /api/devops-server/v1/devsecops_policy/decisions`（namespace + action 过滤，按 evaluated_at 倒序，limit 默认 100 / 最大 500）。
- 决策记录增加 `bundle_version`，保留已有 `bundle_id` / `bundle_digest`。
- 权限复用 `flow.artifact:read`；只读，不改评估结果。

---

# P2d 通用 PluginEvidence v0 实施计划（已完成）

1. `artifact/plugin_evidence.go`：PluginEvidence 模型与 generic metrics。
2. `ReportEvidenceRequest` 增加 plugin 字段；ReportEvidence / summary / list / 缺失筛选 / object storage / delete GC / AutoMigrate 全链路。
3. `QualityRule` 增加 `plugin_name` 与 `metric_thresholds`；`evaluateRule` 对 EVIDENCE_PLUGIN 通用求值。
4. 测试：阈值 pass/fail、plugin_name 隔离；全量回归。
5. 下一步：manifest / schema 注册、UI 阈值编辑、首个旧 parser 迁出样板。

---

# P2e PluginManifest / Schema 注册（已完成）

1. `PluginManifest`（plugin_name + schema 唯一）与 Register / Query 请求模型。
2. `RegisterPluginManifest` / `QueryPluginManifests` 服务、AutoMigrate；`POST/GET /artifact/plugin-manifests`。
3. ReportEvidence 的 `EVIDENCE_PLUGIN` 校验 manifest enabled 与 metric 白名单。
4. 测试 SQLite manifest upsert / validate / disabled；全量回归。
5. 下一步：UI 注册入口、manifest 的 schema 版本兼容策略、把第一个旧 parser 迁出为 Job 插件。

## P2f Job 插件样板（已完成）

- 新增 `plugins/artifact_evidence/plugin_sample`：common config + plugin 字段 → `POST /artifact/evidence/plugin` 的最小 Job。
- 独立 `go.mod`、Dockerfile、README、metrics JSON 单测。
- 不新增平台插件目录 JSON / 不迁旧解析器；后续把 SBOM 组件或 SAST 解析作为第一个真实迁移。

## P1f 例外审批流（已完成）

1. 模型增加 approval_status / approved_by / approved_at；旧数据空值兼容。
2. CreateQualityWaiver 创建 pending；ApproveQualityWaiver 服务 + 自批禁止 + 已撤销/过期保护。
3. API `POST /quality-waivers/{id}/approve`，权限 namespace manage + audit。
4. UI 待审批列表 + 批准按钮；创建成功提示改为待另一管理员审批；列表过滤 active/pending。
5. 测试：pending 不活跃、自批 400、另一管理员批准后 active、active_only 列表、HTTP 转接。
