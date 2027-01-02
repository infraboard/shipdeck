# Evidence 业务领域

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Evidence 子域的业务设计基线。新增证据 kind、状态、报告能力或 plugin 契约前先更新这里。

## 业务定位

Evidence 是构建/测试/扫描工具事实的统一入口：接收上报、按 evidence kind 存结构化字段、保存多份报告引用，并提供 evidence bundle 查询和报告对象读取。它是后续 SBOM、Findings、Policy、Attestation 的输入事实；不负责计算质量门禁结论。

## 核心概念

- `EVIDENCE_KIND`（12 类）：`unit_test`、`coverage`、`code_quality`、`sast`、`sca`、`image_scan`、`sbom`、`signature`、`provenance`、`iac_plan`、`plugin`、`misc`。新工具优先走 `plugin`，不要新增核心 kind。
- `EvidenceMeta`：所有证据公共字段（id、artifact_id、digest、namespace、service、build、tool、status、summary、report refs、recorded_at 等）。
- `EVIDENCE_STATUS`：`succeeded|failed|error|skipped`，表示**工具执行/上报态**，不是质量门禁或验签结论。例：signature 已上报但 `verified=false` 仍可 succeeded。
- `ArtifactEvidenceBundle`：某 artifact 的证据聚合。`Latest` 每 kind 优先成功证据（无成功则回落最新），`Items` 默认是各 kind 最新项，`History` 可返回历史窗口。
- `EvidenceReport` / `reports`：一份 evidence 可挂多份命名报告；`raw_ref` 指向主报告或按约定的主报告，`report-url` / `report` 提供 presigned URL 或反向代理读取。
- `PluginManifest`：`plugin_name` + `schema` 的契约（metrics、metric_types、inputs、scopes、enabled 等）；plugin evidence 上报先按 manifest 校验 metrics 键。
- `PluginEvidence`：通用插件证据，承载 `plugin_name`、`plugin_version`、`schema`、`metrics`、`findings_ref`；finding normalizer 的 schema 是可识别的约定。

## 业务规则与不变量

1. artifact_id 与 digest 至少一个；namespace 隔离；tool status 与门禁结果分离。
2. 上报支持幂等（`IdempotencyKey`）；报告通过 `EvidenceReport` 对象管理，默认只用主报告读取。
3. 上报 plugin evidence 时按 `PluginManifest` 校验；`schema` + plugin_name 决定 metrics 契约。
4. `SBOMComponentsSchema` 的 plugin evidence 成功后会触发 `sbom.Service.IndexArtifactSBOM`；索引失败不使证据上报失败。
5. `ListArtifactEvidence` 的 Latest 优先 succeeded；不要用 history 窗口代替默认最新语义。
6. 删除 artifact/GC 只清理属于 artifact 的证据；digest 仍被其他 artifact 引用时不按 digest 清理。
7. Evidence 不计算 finding snapshot、不执行 quality gate、不验签；它们分别归 Findings / Policy / Attestation。

## 数据所有权

自有表（按 kind 分表）：`mflow_artifact_unit_tests`、`mflow_artifact_coverage`、`mflow_artifact_code_qualities`、`mflow_artifact_sasts`、`mflow_artifact_scas`、`mflow_artifact_image_scans`、`mflow_artifact_sboms`、`mflow_artifact_signatures`、`mflow_artifact_provenances`、`mflow_artifact_iac_plans`、`mflow_artifact_plugin_evidence`、`mflow_artifact_evidence_misc`。

关联表：`mflow_artifact_evidence_reports`、`mflow_artifact_plugin_manifests`。

## API 入口

- `POST /artifact/evidence/{kind}`：上报证据
- `GET /artifact/{id}/evidence`：证据 bundle
- `POST /artifact/evidence/upload-url`、`GET /artifact/evidence/{evidence_id}/report-url`、`GET /artifact/evidence/{evidence_id}/report`
- `GET|POST /artifact/plugin-manifests`

## 依赖与协作

- 依赖 core artifact 类型/查询；`ArtifactReader` 提供 DescribeArtifact，不 import core impl。
- 通过公开 Service 调用 SBOM 索引；不修改 SBOM 表之外的派生结果。
- Findings 从证据读 snapshot 输入；Policy 读 EvidenceSummary 评估；Attestation 读 signature/provenance 证据。

## 扩展指引

- 新指标先扩 plugin manifest + schema；只有平台稳定的一等证据才新增核心 kind，并同步 evidence_kind、summary、auto-migrate、API 文档。
- 修改 status 语义时必须区分 tool execution status 与 gate/verification 结果。
- 报告路径/多报告规则、幂等键、对象存储读取权限都走本子域的公开 Service/API。
