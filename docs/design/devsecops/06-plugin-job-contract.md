# DevSecOps 外部能力接入：Job 插件契约（架构决策）

状态：ACCEPTED（用户 2026-12-31 明确要求）
决策：**外部能力优先用 Job 插件接入；ShipDeck 核心只保留契约、事实与决策，不把扫描器 / 策略语言 / 签名 / 身份提供方嵌入进程。**

## 为什么

- 扫描器、规则库、SBOM 解析、cosign、OPA/Kyverno 的版本节奏和 ShipDeck 不同；嵌入进程后升级、依赖冲突、资源占用和回滚都被核心发布绑定。
- 新增一种扫描器不应改 Go 枚举、表、summary、门禁 switch 然后再发一版核心。扩展性应来自契约，不来自核心分支增长。
- 插件在独立 Job 中运行，可以单独设置镜像、资源、超时、网络、重试和隔离等级。
- ShipDeck 的差异在领域数据：制品 / digest / 服务 / 环境 / baseline / waiver / 审批 / 审计。这些仍是核心资产。

## 分层

### ShipDeck 核心（长期进程）

- 身份、权限、执行审批、审计；
- Artifact / Evidence 账本、Finding / baseline / waiver、证据引用；
- 质量门禁与 gate 决策（确定性、可复算）；
- 插件 manifest、运行记录、证据 schema 注册；
- UI、合规证据包、策略/决策查询。

### Job 插件（独立容器 / Job）

- 真实扫描器、SBOM 生成与解析、IaC plan 扫描、DAST；
- provenance 生成、cosign 签名 / 验签、外部漏洞情报同步；
- Policy bundle 拉取与校验（policy evaluation 可以是独立评估服务，不在核心进程内嵌 SDK）；
- 只输出结果，**不直接写核心数据库**，不决定最终放行。

### 同步薄适配器（仅在请求关键路径）

- OIDC / 云 STS 换短期凭据、Secret 解析等必须同步、低延迟的能力；
- 用可替换接口或独立 credential broker，不塞进 artifact / 策略领域逻辑；
- 不自建身份提供方、不自己在核心进程里实现密码学验签。

## 插件契约（v1 草案）

**Manifest**（插件自身声明，随插件镜像 / JSON 发布）：

```json
{
  "name": "checkov-iac",
  "plugin_version": "1.0.0",
  "outputs": [{"kind": "iac_plan", "schema": "devsecops/iac_plan@v1"}],
  "metrics": ["critical", "high", "findings_count"],
  "inputs": ["digest", "repo_url", "commit", "config_ref"],
  "scopes": ["artifact.evidence:write", "artifact.report:upload"],
  "timeout_seconds": 600
}
```

**Job input**：`job_id`、制品 / 服务 / 环境上下文、digest、仓库 / 配置引用、本次 scoped token、幂等键。凭证由调度器注入，日志脱敏；不传长期 Secret。

**Job output**：

- 通过 `POST /artifact/evidence/{kind}` 上报摘要和 metrics；或上传通用插件结果 JSON；
- 原始报告传对象存储，只回 `raw_ref`；
- 返回 `plugin / plugin_version / schema / status / metrics / findings_ref / report_refs / idempotency_key`；
- 失败可重试，重试必须幂等；插件不可绕过核心授权或直接改其他领域的数据。

**核心校验**：只接受已注册 schema；metrics 与 schema 对齐；status 为 succeeded 才能作为成功证据；不信任插件给的"最终放行"字段。

## 通用证据的方向

- 共享契约用**通用 `PluginEvidence`**：`plugin / plugin_version / schema / status / summary / metrics(object) / findings_ref / report_refs / input_digest / idempotency_key`。
- 核心六项原生证据（unit / coverage / code_quality / sast / sca / image_scan）保持现有强类型；新增第三方工具**不再默认新增核心 `evidence kind`**。
- 门禁规则应对声明式 metrics 字段求阈值，而不是每接一个扫描器就加 Go switch 分支。
- 当前 P2b `iac_plan`、P3b `provenance` 等类型是过渡期类型；后续迁移到通用插件证据 schema，不继续扩张。
- 迁移完成前保留兼容读取；新插件默认走通用证据。

## 现有自研的去留

| 现有 | 处置 |
|------|------|
| `artifact/finding.go` 的 SAST/SCA/image 报告解析（按评测宽）、`sbom_component.go` 报告解析 | 长期迁到插件；核心只接受归一化 findings / components；过渡期保留 |
| `provenance` evidence / `signature` evidence 结构 | 保留核心证据模型；生成和验签由 cosign/in-toto Job 完成 |
| `PolicyBundle` / `PolicyDecision` / `expr` 引擎 | 契约和决策记录可保留；expr 冻结为内部小规则原型，不再扩成通用策略平台；正式策略引擎外置（OPA/Rego 服务） |
| 质量门禁、baseline、waiver、first_seen、gate snapshot、合规证据包 | 核心自研，保留 |
| OIDC / 云凭证 | 外部 IdP / STS + 薄适配器；不自建 |
| runner 隔离 | Kubernetes Job 或现有 CI runner 设施 + NetworkPolicy；核心下发 Job spec，不自研调度器 |

## 实施顺序（替代之前"把更多能力放核心"的路线）

1. 冻结新增核心 evidence kind 的趋势；补 `PluginManifest` / `PluginEvidence` 契约与 schema 注册。
2. 把一个已有解析器（优先 SBOM 或 SAST）迁成 Job 插件输出，验证通用证据通路；核心旧解析保留兼容。
3. 将 `expr` 策略原型外置到独立评估服务（OPA/Rego 为首选），核心只保存策略版本与决策日志。
4. provenance / signature / IaC / DAST / runner 都按 Job 插件接入；不再做进程内 SDK 集成。
5. 用真实 MySQL / MinIO / 浏览器做插件链路冒烟；通过后再更新整体 review。

## 非目标

- 不新造插件运行时；优先用现有 Kubernetes Job / Agent / 仓库插件镜像机制。
- 不让插件成为事实源；最终决策和审计只在 ShipDeck。
- 不为每个工具在核心增加一个 Go struct / 表 / switch 分支。

## 实现进度 v0（2026-12-31）

已落地通用证据的第一刀：

- 新增 `EVIDENCE_KIND = "plugin"` 与 `PluginEvidence`（表 `mflow_artifact_plugin_evidence`）：
  `plugin_name / plugin_version / schema / metrics / findings_ref`，仍复用 `EvidenceMeta`。
- 上报仍走 `POST /artifact/evidence/plugin`，请求增加 `plugin_name / plugin_version / schema / plugin_metrics / findings_ref`。
- `QualityRule` 新增可选 `plugin_name` 与 `metric_thresholds`（`metric / op / value`，支持 gte/gt/lte/lt/eq/ne）；只对 `EVIDENCE_PLUGIN` 的声明式 metrics 生效。
  - 规则指定 `plugin_name` 时，只匹配对应插件；错插件规则不会误套。
  - 缺指标、阈值不满足会失败并写出缺哪个指标 / 实际值 / 期望。
- evidence kind 校验、EvidenceTable、列表 / 缺失筛选、对象存储查找、删除 / GC、AutoMigrate、catalog 全链路接线。
- 未做：插件 manifest/schema 注册 API、UI 编辑 `metric_thresholds`、把旧 SBOM/SAST 解析迁成插件的样板、插件 Job 调度注册。下一步先补 manifest/schema 注册。

### 与原 typed evidence 的关系

`EVIDENCE_PLUGIN` 是新增外部插件的默认接入方式；现有 `sast / sca / image_scan / sbom / provenance / iac_plan` 仍用原 typed 结构作兼容读取。
不再为每个新工具添加新 kind；旧 typed 只做迁移，不扩张。

## 实现进度 v1：Manifest / Schema 注册

- 新增平台级 `PluginManifest` 表 `mflow_artifact_plugin_manifests`：`plugin_name + schema` 唯一；字段 `description / plugin_version / metrics / inputs / scopes / enabled / created_by / created_at / updated_at`。
- API：`GET /artifact/plugin-manifests`（read）与 `POST /artifact/plugin-manifests`（平台系统配置权限 + audit；按 `plugin_name + schema` upsert，可启停）。
- `plugin` evidence 上报校验：manifest 必须存在且 enabled；`plugin_metrics` 的每个键必须在 manifest 的 `metrics` 白名单中（manifest 未声明 metrics 时允许任意键）。
- evidence 的 `plugin_version` 继续随记录上报用于溯源；manifest 的 `schema` 是稳定契约键，不随工具版本变。
- 已接入 artifact Service 接口、AutoMigrate、API handler；测试 SQLite 校验 manifest 启停与未声明 metric 拒绝。

## 实现进度 v2：Job 插件样板

- 新增 `plugins/artifact_evidence/plugin_sample`：最小可运行的通用 PluginEvidence Job 样板。
- 输入：现有 `server_url / api_token / artifact_id` 等公共配置 + `plugin_name / plugin_schema / plugin_version / plugin_metrics(JSON) / findings_ref`。
- 输出：`POST /artifact/evidence/plugin`，核心按 manifest 校验并落 PluginEvidence；不运行任何真实安全检查。
- README 写明必须先注册 manifest、哪些 metrics 键会受白名单校验、样例运行方式。
- 有独立的 `go.mod` / Dockerfile / 单测；仍未迁移旧 SAST/SCA/SBOM 解析器，未接 pipeline 导入模板。

## 加固：多插件共用 kind=plugin 时的 latest 选择

- 发现 `ArtifactEvidenceBundle.Latest` 按 `kind` 只保留一条，多个 Job 插件都写 `EVIDENCE_PLUGIN` 时会被覆盖。
- 修复：评估前把每个 `plugin_name + schema` 的最新成功 PluginEvidence 作为额外 key 放进 `effectiveLatest`；`QualityRule` 增加 `plugin_schema`，与 `plugin_name` 一起选择证据。
- 指定了 plugin_name/schema 但找不到对应证据时返回缺失：不再退回可能属于别的插件的 `latest["plugin"]`。
- 单测覆盖：同一 kind 下多个 schema 的证据选择、指定 schema 缺证据必须失败。

## Manifest 指标类型加固

- `PluginManifest` / `RegisterPluginManifestRequest` 增加 `metric_types`：`number|bool|string`。
- 声明了类型的 metric 在上报时校验值类型；类型不合法或类型 key 未在 metrics 声明时注册直接 400。
- 未声明类型的 metrics 仍只做白名单键校验（兼容过渡）；不冒充完整 JSON Schema 校验。

## 实现进度 v3：第一个 SBOM 解析器迁出

- 新增 `plugins/artifact_evidence/sbom_components` Job：读取 SBOM 报告（sbom-data / CycloneDX / SPDX），解析组件并作为
  `PluginEvidence`（schema `devsecops/sbom_components@v1`）上报 `components` + `component_count`。
- 核心 `IndexArtifactSBOM` 优先读取该 schema 最新成功的 PluginEvidence 的 metrics；有组件时直接建索引，不再读原报告。
- **v4（2026-12-31）已删除 core SBOM parser 及旧 `sbom` 报告 fallback**：`IndexArtifactSBOM` 现在只认 `devsecops/sbom_components@v1` 的插件证据；没有插件证据返回 400。旧制品需要重新运行 `sbom_components` 插件才能建立索引。
- `ReportEvidence(kind=plugin, schema=devsecops/sbom_components@v1)` 成功后自动触发该制品 SBOM 组件索引重建；`ReportEvidence(kind=sbom)` 不再自动解析报告建索引。
- 插件独立 `go mod` / Dockerfile / README / parser 单测；核心仅保留 `SBOMComponentsFromPluginMetrics` 读取结构化组件并建索引。
- 仍缺：SAST/SCA/镜像解析迁出、完整 UI 入口和真实环境冒烟。

## 实现进度 v4：Findings Normalizer Job

- 新增 `plugins/artifact_evidence/finding_normalizer`：读取 SAST / SCA / image_scan 报告的 JSON 锚点，输出 `PluginEvidence.metrics.findings`。
- schemas：`devsecops/sast_findings@v1`、`devsecops/sca_findings@v1`、`devsecops/image_scan_findings@v1`；`finding_kind` 选择 parser。
- 核心 `ensureFindingSnapshot` 只查询对应 schema 最新成功 PluginEvidence（recorded_at 不早于原证据），从 metrics 取结构化 findings 并计算 fingerprint；**旧 core finding report fallback 已删除**。没有插件证据时 snapshot 报错并提示运行 Job。
- 插件输出原始 finding 字段，fingerprint 仍在核心计算，避免每个插件各自维护哈希口径。
- SAST/SCA/image 的 payload 解析器移回 `server/ai/assistant` 仅用于报告明细查看；`artifact` 不再解析报告正文、不再有 finding fallback。AI 明细路径不参与 baseline。

## 实现进度 v5：IaC Normalizer Job

- 新增 `plugins/artifact_evidence/iac_plan_normalizer`：读取 Trivy config JSON（必需）和可选 Terraform plan JSON，输出通用 PluginEvidence。
- metrics：critical / high / medium / low / findings_count / plan_digest / plan_changes / target；schema `devsecops/iac_plan@v1`。
- 核心无需新增 Go 类型：manifest 注册后用 `kind=plugin` + `plugin_schema` + `metric_thresholds` 设阈值。
- 空 Results 的 Trivy 报告拒绝输出零 finding（避免误通过）；plan_digest 为 sha256。
- 仍未实现：`plan 通过才允许 apply` 的流水线强制约束、真实 Trivy/plan 端到端；README 不把它说成完整 IA C 落地。
