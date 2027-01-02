# Findings 业务领域

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Findings 子域的业务设计基线。新增 finding 语义、快照/基线规则或 API 前先更新这里。

## 业务定位

Findings 把工具证据转成可比较、可回溯的漏洞/问题事实：按 evidence 懒索引 snapshot，记录 fingerprint 的首次发现时间，维护有期限的存量 finding baseline，并支持按 CVE/vulnerability 反查受影响 artifact。它是安全结论的事实基础，不负责质量档位和人工评估。

## 核心概念

- `ArtifactFindingSnapshot`（`mflow_artifact_finding_snapshots`）：按 `evidence_id` 的懒加载 finding 快照。
  - 支持 `sast` / `sca` / `image_scan`；其他 kind 标为 `unsupported`。
  - 优先使用 finding normalizer 的 plugin evidence 结构化 findings；核心计算 fingerprint。
  - 状态：`succeeded|unsupported|error`。找不到可用 normalizer 时是 error 而不是隐式成功。
  - 保存规范化 `Finding`，不持久化源码 `Code` 等敏感原始字段。
- `ArtifactFindingFirstSeen`（`mflow_artifact_finding_first_seen`）：按 namespace / service / environment / kind / fingerprint(+version) 记录首次、最近出现；时间用 evidence `recorded_at`，不是索引时间。
- `ArtifactFindingBaseline`（`mflow_artifact_finding_baselines`）：某 service × environment × kind 的一组**有期限接受的存量 finding 快照**。
  - 作用域 namespace/service/environment/kind；同一作用域同时只允许一个 active baseline。
  - Entries 保存 fingerprint / fingerprint_version / severity 等用于匹配；来源是 source artifact/evidence。
  - 最长 90 天；有 owner/reason；可 revoke；status 在读取时计算 `active|revoked|expired`。
  - **不修改原始证据和 snapshot**，只影响 quality evaluation 的 effective counts（已接受的存量不计为“新增”）。
- `FindingFingerprintVersion` 当前 `v1`；指纹规则变更必须升版本，旧 baseline 不能直接匹配新指纹。
- 漏洞反查：`QueryArtifactsByVulnerability` 从成功的 finding snapshot 查 CVE/OSV/GHSA，返回命中的 artifact/digest；不会懒生成 snapshot。

## 业务规则与不变量

1. snapshot 是证据的派生读模型；同一 evidence 只对应一个 snapshot，存在则复用。
2. `ArtifactFindingBaseline` 是 baseline 不是永久豁免；到期/撤销后不再影响评估，必须可审计（owner/reason/revoked_by 等）。
3. 原始 finding 与 raw verdict 永远保留；人工判定由 Assessment 表达，Findings 不修改。
4. `ApplyFindingBaselines` 只替换适用证据的“新增未接受”有效计数；失败时不得减少原计数（保留 warning）。
5. 反查只读成功 snapshot 事实；没有成功 snapshot 不返回命中。

## 数据所有权与 API

自有表：`mflow_artifact_finding_snapshots`、`mflow_artifact_finding_baselines`、`mflow_artifact_finding_first_seen`。

API：

- `GET /artifact/finding-baselines`
- `POST /artifact/finding-baselines`
- `POST /artifact/finding-baselines/{id}/revoke`
- 漏洞反查经 core 的 `POST /artifact/runtime-exposures/security-impact` 对外提供（composed query）

## 依赖与协作

- 依赖 core `artifact` 共享类型。
- `EvidenceReader` 端口用于读取证据列表，不 import Evidence impl。
- Policy 的质量评估调用 `ApplyFindingBaselines`；Assessment 对同一个 fingerprint 做人工标签；上层视图把两者和 SBOM 组件组合。

## 扩展指引

- 新工具 finding 先通过 `plugin` evidence normalizer schema 接入，不随意新增核心 evidence kind。
- 修改 fingerprint 计算必须同步升 `FindingFingerprintVersion`、评估旧 baseline，并记录迁移策略。
- baseline 时长/审批规则属于业务约束，改之前更新本 README 和相关测试。
