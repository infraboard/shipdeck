# Assessment 业务领域（人工安全评估）

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Assessment 子域的业务设计基线。新增评估决策、审批规则或 effective verdict 语义前先更新这里。

## 业务定位

Assessment 记录安全团队对 **具体 artifact + finding fingerprint** 的人工安全评估。原始漏洞与原始 verdict 永远保留；评估只是带期限、需审批、可撤销的标签，通过 `effective_verdict` 表达当前是否按告警或“无影响”处理。

> 使用「人工安全评估」术语；不要用「豁免 / bypass」替代这些语义。

## 核心概念

- `ArtifactSBOMFindingDisposition`（`mflow_artifact_sbom_finding_dispositions`）：一条人工安全评估。
  - 绑定 namespace / artifact_id / artifact_digest / finding_fingerprint，冗余 vulnerability_id、severity、component 信息用于展示与筛选。
  - `decision`：`warn`（保留风险告警，不按 block 处理）或 `not_affected`（经评估无影响）。
  - 必填 owner、reason、expires_at；最长 90 天。
  - `approval_status`：pending / approved；创建人为 creator，审批必须是另一名有权限的空间管理员。
  - 撤销/到期不删除记录；status 在读取时计算 `pending|active|expired|revoked`。
- `ArtifactSBOMFindingView` / `ArtifactSBOMSecurityView`：组合读取时附加 disposition 与 `effective_verdict`。
- `Verdict`（原始）与 `EffectiveVerdict`：前者始终保留原始 finding/风险结论；只有 active 的人工评估会改变后者。`warn` 只降低处置强度，不消除风险。

## 业务规则与不变量

1. 创建前必须有当前 artifact 的 SBOM security view，并且 finding fingerprint 存在。
2. 同一 artifact + fingerprint 不允许同时存在 pending/active 的评估；revoked/expired 后可重新申请。
3. 创建人不能自审批；审批来自 API 权限 `mcenter.namespace:manage` 的另一用户。
4. 到期时间不能无限；`MaxSBOMDispositionDuration = 90 days`。
5. 只有在 active（已审批且未到期未撤销）时 disposition 才对 `effective_verdict` 生效；pending/expired/revoked 不生效。
6. 撤销/到期只影响后续读取的 effective 视图，不修改历史 finding/verdict。
7. 评估不跨组件/跨 artifact 全局生效，只绑定具体 finding fingerprint。

## 数据所有权与 API

自有表：`mflow_artifact_sbom_finding_dispositions`。

API：

- `GET /artifact/{id}/sbom-dispositions`（读）
- `POST /artifact/{id}/sbom-dispositions`（创建，flow.artifact:manage）
- `POST /artifact/{id}/sbom-dispositions/{disposition_id}/approve`（空间管理员）
- `POST /artifact/{id}/sbom-dispositions/{disposition_id}/revoke`（空间管理员）

## 依赖与协作

- 通过 artifact core 兼容 facade 调用 SBOM 安全视图（`QueryArtifactSBOMSecurity`）校验 finding fingerprint 并读取原始 verdict；这样避免 assessment↔sbom 的 package 循环依赖。
- Finding 事实由 Findings 子域拥有；SBOM 组件由 SBOM 子域拥有；本子域只写自己的 disposition 表。
- SBOM security 组合视图通过 `assessment.Service.QuerySBOMDispositions` 读取 disposition 并产生 effective verdict，不直接查评估表。

## 扩展指引

- 新 decision 必须明确：是否改变原始 verdict、是否仅 effective、是否可阻断、审批和到期规则。
- 不要新增“永久评估”或覆盖审计历史的字段；所有 effective 判断从原始事实 + 当前状态推导。
- 审批、撤销、重复检查必须在同一业务事务/规则中保持不变量。
