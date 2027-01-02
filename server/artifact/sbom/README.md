# SBOM 业务领域

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 SBOM 子域的业务设计基线。新增组件模型、身份规则、视图或 API 前先更新这里。

## 业务定位

SBOM（Software Bill of Materials）描述一个 artifact 里有哪些组件。本子域把上报的 SBOM 组件规范化成**跨 artifact 可复用的组件主数据**，维护 artifact × component 关联，并组合组件级安全结论。它不拥有原始 evidence，也不修改 finding 原始 verdict。

## 核心概念

- `SBOMComponentMaster`（`mflow_sbom_components`）：规范化组件主数据。`identity_hash` 是 64 位十六进制稳定身份（无 `sha256:` 前缀）。
  - purl 非空：身份基于 purl；
  - purl 为空：以 `type + name + version` 兜底。
- `ArtifactSBOMComponentLink`（`mflow_artifact_sbom_component_links`）：artifact 与组件主数据的多对多关系，带 `artifact_digest`、`evidence_id`、`indexed_at`；`UNIQUE(artifact_id, component_id)` 防止同一 artifact 重复组件。
- `ArtifactSBOMComponent`（旧表 `mflow_artifact_sbom_components`）：**Deprecated legacy**，仅作回滚/回填来源，不再是读路径。启动时 `BackfillLegacySBOMComponents` 幂等回填，已有规范 links 的 artifact 跳过。
- `SBOMComponentHit`：查询结果组件视图，新增 `component_id`（规范化主数据 id），保留原 filters / total / limit / 排序 / 响应字段。
- `ArtifactSBOMSecurityView`：按 artifact 最新 SBOM 组件 + 成功 finding snapshot 组合的安全视图，含组件级 `verdict` / `effective_verdict`、finding、disposition、summary、snapshot/hash 信息。它是**组合读模型**，不是持久事实。

## 业务规则与不变量

1. 同一 purl 的组件跨 artifact 共享一个 master、各 artifact 只有 link；同一 artifact 重复上报同一 purl 去重并合并 hashes。
2. purl 不同，即使 name/version 相同，也不合并。组件身份以 identity hash 为唯一键。
3. evidence 上报 SBOM 组件后触发 `IndexArtifactSBOM`；索引在当前 evidence 上下文内重建该 artifact 的 links，不做全局删组件。
4. 原始 findings 与 raw verdict 不可被 SBOM 子域改写。`effective_verdict` 仅在读取视图时根据 Assessment 的 active disposition 计算；pending/expired/revoked 不生效。
5. `warn` 只表示保留告警但不按阻断处理，`not_affected` 表示人工评估无影响；二者都不删除 finding，也不等于全局组件免疫。
6. 组件列表按 namespace 隔离。

## 数据所有权

- 自有：`mflow_sbom_components`、`mflow_artifact_sbom_component_links`
- 兼容/回滚：`mflow_artifact_sbom_components`（legacy source only）
- 组合读取：Assessment 的 `mflow_artifact_sbom_finding_dispositions`。当前 `QueryArtifactSBOMSecurity` 直接读取该表；后续要严格隔离可迁至 query/service 端口（见架构 review）。

## API 入口

- `GET /artifact/sbom-components`：组件查询（name/version/purl/artifact/service/environment 等）
- `POST /artifact/{id}/sbom-index`：按当前 artifact 证据重新索引 SBOM 组件
- `GET /artifact/{id}/sbom-security`：SBOM 组件 + finding + 安全结论组合视图
- disposition 的创建/查询/审批/撤销属于 Assessment API（`/artifact/{id}/sbom-dispositions...`）

## 依赖与协作

- 依赖 core `artifact` 共享类型、datasource。
- 不 import `artifact/impl` / `artifact/api` / mdeploy。
- SBOM 拥有「组件清单」；Findings 拥有「漏洞事实」；Assessment 拥有「人工评估标签」；本视图只做组合。
- 证据入库触发索引由 Evidence 子域调用 SBOM 的公开 Service 完成；SBOM 不反写 Evidence 表。

## 扩展指引

- 新增组件字段/身份规则必须考虑 backfill 兼容；`IdentityHash` 规则变化视为不兼容迁移。
- 新增安全聚合字段，先判断是 `ArtifactSBOMSecurityView` 的组合字段还是新子域事实；不要直接把 UI 展示字段写进 master。
- 新 API 放在 `sbom/api`，路由委托仍由 core artifact api 统一注册 `/artifact` 根路径。
