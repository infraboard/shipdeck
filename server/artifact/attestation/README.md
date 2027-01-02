# Attestation 业务领域

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Attestation 子域的业务设计基线。新增证明类型、验证状态或透明日志前先更新这里。

## 业务定位

Attestation 提供 artifact 的 **provenance / signature 验证状态只读视图**：某 artifact 当前最新的构建来源证明、签名证据以及上报的 verified 布尔值。本子域不执行密码学验签，不拥有原始证据表，也不负责质量门禁。

## 核心概念

- `AttestationView`：`artifact_id`、`digest`、`provenance`（最新 provenance EvidenceSummary）、`signature`（最新 signature EvidenceSummary）、`provenance_verified`、`signature_verified`。
- `ProvenanceEvidence`（`mflow_artifact_provenances`）：构建来源证明（SLSA / in-toto 的索引），包含 subject_digest、predicate_type、builder_id、build_type、materials、verified。
- `SignatureEvidence`（`mflow_artifact_signatures`）：签名校验证据（scheme、identity、verified 等）；`verified` 由上报/外部验证器给出。
- 缺失状态：没有对应 evidence 时字段为 nil，verified=false；不能把「没有上报」当成验证通过。

## 业务规则与不变量

1. 只读：不写 evidence、不改变 verified 值，不执行签名算法或证书链验证。
2. 验证状态来自该 artifact 最新 evidence bundle 的 provenance / signature 项；不是全局 digest 聚合结果。
3. `verified` 是证据上报方/验证器给出的布尔事实；Core/Policy 可以消费，但不得凭空改成 true。
4. 透明日志、签名策略等未来能力应作为本子域新增概念，不要塞进 Evidence 或 Policy。
5. 术语：provenance = 构建来源证明；signature = 签名/验签证据；Attestation 视图不是“制品可信”本身。

## API 入口

- `GET /api/devops-server/v1/artifact/{id}/attestation`（权限 `flow.artifact:read`）

返回 `AttestationView`。原有 `/artifact/{id}/evidence` 仍可拿原始证据明细。

## 依赖与协作

- `EvidenceReader` 端口：调用 Evidence 的 `ListArtifactEvidence` 获取 bundle；不 import Evidence impl。
- GORM 类型 `ProvenanceEvidence` / `SignatureEvidence` 仍在 core artifact 共享契约包（与 EvidenceMeta 耦合），但逻辑所有权归 Attestation。
- Policy 使用 evidence metrics（例如 verified）是独立门禁规则；Attestation 提供状态视图，不直接判断门禁。

## 扩展指引

- 新增证明类型（如透明日志）先定义在 `interface.go` 的 view/概念中，再扩 evidence kind 与 probe；保持“只读视图”与“验证执行”边界清晰。
- 不要在本域引入数据库主表；若未来有内部验证任务/缓存，先写设计并明确持久所有权。
- API 目前共用 `/artifact` 根路由，handler 在 `api/`，由 core artifact api 代理注册。
