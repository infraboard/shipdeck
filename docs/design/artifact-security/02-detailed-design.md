# 详细设计

## 1. Context map

```text
                       Artifact Security (capability / product facade)
                      ┌────────────────────────────────────────────┐
                      │  Query/Facade: /artifact/... HTTP API      │
                      │  - ArtifactSecurityView / security-impact   │
                      └───────────────┬────────────────────────────┘
                                      │ compose (read + orchestrate)
    ┌──────────────┬──────────────────┼──────────────┬───────────────┐
    ▼              ▼                  ▼              ▼               ▼
 Artifact        Evidence           SBOM          Findings      Attestation
 (identity)   (envelope/report)  (components)   (snapshot/baseline) (provenance/signature)
    │              │                  │              │               │
    │              └──────┬───────────┴──────────────┴───────────────┘
    │                     ▼
    │               Assessment (manual finding labels)
    │                     │
    └───────────────► Policy & Gate (profile/eval/waiver; later enforcement)
                          │
                          ▼
                     Exposure (mdeploy read model; by digest)
```

外部平台支撑：flow/pipeline 生成 artifact/evidence，mcenter/namespace/serviceaccount 提供 OIDC/身份，
mdeploy 提供部署与运行实例；它们**不被** artifact 吸收。

## 2. Bounded contexts / 一级业务对象

| 子域 | 聚合根/对象 | 拥有 | 不负责 |
|---|---|---|---|
| Artifact | AppArtifact | 制品 id、digest、repository/tag/name/platform/lifecycle、retention | 证据内容、漏洞判断、部署 |
| Evidence | EvidenceEnvelope（按 kind 的 summary）、EvidenceReport、PluginManifest | 证据上报/历史/报告文件、plugin evidence 校验、对象存储 | SBOM 解释、finding/评估、门禁结论 |
| SBOM | SBOMSnapshot + ComponentInventory（component master + link） | 组件索引、purl/component identity、sbom_sha256、components_sha256、SBOM 安全视图 | 扫描器本身、CVE 生命周期、发布 |
| Findings | FindingSnapshot / FindingBaseline / FirstSeen | finding 归一化快照、first-seen、baseline、CVE 反查 | 人工风险决策、门禁阈值 |
| Assessment | SBOM finding assessment | finding 人工安全评估标签：warn/not_affected、pending/approve/revoke、owner/expiry | 不修改原始 finding；不直接判部署 |
| Attestation | ProvenanceEvidence / SignatureEvidence / (future) TransparencyRecord | 来源证明、签名验证结果、透明日志 claim | 镜像扫描、质量策略、CI 身份 |
| Policy & Gate | QualityProfile/EnvSettings/SpacePolicy/QualityEval/Waiver | 质量规则、评估快照、豁免、未来发布 block 决策 | 不生成证据 |
| Exposure | ExposureQuery/ReadModel | 以 digest 查部署/实例/入口的只读 view | 不拥有集群、不写部署状态 |

Question-mark/decision: Assessment 可以是独立一级对象，不合并进 Findings；因为人工评估有自己的审批/过期/状态和
Owner（安全团队），其 lifecycle 不同于扫描事实。Assessment 的 key 仍是 finding fingerprint + artifact，避免"组件全局 label"。

## 3. 依赖规则（硬约束）

1. `api` 只做协议转换与编排；不直接访问数据库；不 import 子域 `impl`。
2. `artifact` core（identity）不依赖任何子域；子域可依赖 core 的 ID/value types。
3. 同一子域内可使用 datasource；跨子域只通过服务接口调用；不可 import 其他领域 `impl`。
4. 跨域读可以由 **Query/ReadModel** 通过公开接口/只读投影完成，不允许写别人表；写操作由 owner 子域执行。
5. `mdeploy` 的 Exposure 不被 Artifact 包 import `impl`；由 port/API facade 调用。
6. `security-impact`、`ArtifactSBOMSecurityView` 等是 Query/Application 编排，不成为新聚合根/新持久事实。
7. 禁止循环依赖；`go list`/依赖守门测试阻断非法 import。

## 4. 目标文件布局（建议，Go 包名在实施时按依赖可行性微调）

```text
server/artifact/                 # 顶层领域模块（与 mdeploy 同级；原 server/flow/artifact）
  *.go                           # shared kernel: identity, enum, EvidenceMeta, request/response types
  evidence/                      # Evidence subdomain
  sbom/                          # SBOM subdomain
  finding/                       # Findings subdomain
  assessment/                    # Assessment subdomain
  attestation/                   # Attestation read subdomain
  policy/                        # Policy/Gate subdomain
  api/                           # HTTP 路由 / 协议转换（路径不变）
  impl/                          # legacy artifact.Service facade（兼容层）
  bootstrap/                     # 仅注册 api/impl，避免 package artifact import cycle
```

约束：
- 顶层模块名 `server/artifact`；原本的子域路径改为 `server/artifact/<subdomain>`。
- 根 package 仍是 shared kernel；`api`/`impl`/各子域都 import 根 package，因此根 package 不能再 import 这些子域。
- 旧 `artifact.Service` 保留为 facade/deprecated alias，逐步 delegate 到子域 service，最后再删除（兼容层，不是业务实现）。
- `/artifact/...` 路径和 JSON 字段不变，不新起 public API prefix；子域不各自暴露 HTTP 路由（仍是 Artifact Security facade）。
- 现有表名不改；新表采用 `mflow_artifact_<subdomain>_...` 或更清晰前缀，配合迁移。
- `server/main.go` 导入 `server/artifact/bootstrap`；`server/flow/registry.go` 不再注册 artifact。


约束：
- 若 Go 包循环阻止直接移动，先抽 `sharedkernel`（ArtifactRef/Digest/EvidenceKind/Severity）而不是复制类型；
- 旧 `artifact.Service` 保留为 facade/deprecated alias，逐步 delegate 到子域 service，最后再删除；
- `/artifact/...` 路径和 JSON 字段不变，不新起 public API prefix；子域不各自暴露 HTTP 路由（仍是 Artifact Security facade）。
- 现有表名不改；新表采用 `mflow_artifact_<subdomain>_...` 或更清晰前缀，配合迁移。

## 5. 各子域契约（方向性，实施时再画精确 Go 接口）

- **Artifact core**：Create/Register/Update/Get/Query/Delete/Deprecate/Yank/Pin；retention；`ArtifactRef{ID,Digest}`。
- **SBOM**：`QueryComponents`、`GetArtifactSecurityOverview`、`IngestComponents`(内部/由 evidence 编排触发)、
  `GetComponentByPurl`。拥有 component master + artifact link，`sbom_sha256`/`components_sha256`。
- **Findings**：`EnsureSnapshot`、`QueryArtifactsByVulnerability`、`GetSnapshot`、baseline/first-seen。
- **Assessment**：`Create`（pending，owner/reason/expiry）→ `Approve`（另一人）→ `Revoke`；
  读时按 finding fingerprint attach `disposition`/`effective_verdict`。不写原始 finding。
- **Attestation**：provenance/signature（后续透明日志）独立输入；`verified` 由受信 verifier 产出，不由 UI/调用方任意覆盖。
- **Policy & Gate**：质量档位/eval/waiver；未来用 effective verdict、attestation、SBOM 状态决定 block/warn/allow。
- **Exposure port**：`QueryByDigest(ns,digests,...) -> QueryResponse`；由 mdeploy 实现。

## 6. 数据所有权与规范化重点

- 现有 `mflow_artifact_sbom_components` 是 artifact×component 关联 + 展开组件字段，**不是**规范化组件主数据；
  同一 component version 被多 artifact 引用会重复多行。
- 建议 SBOM 目标（后续实施）：
  - `mflow_sbom_components`：`id`, `identity_hash`（64 hex） unique，purl/type/name/version/supplier/hashes，
    first/last seen；identity 用 canonical purl（无 purl 时 fallback type+name+version；当前 SBOMComponent 无独立 namespace 字段），不能只用 name+version。
  - `mflow_artifact_sbom_component_links`：`artifact_id + component_id` unique、`evidence_id`、`artifact_digest`；
    `(component_id, artifact_id)` 索引。
  - `replaceSBOMComponents` 变为「upsert component master + 重建该 artifact 的 links」；同一 artifact 去重。
  - 现有 `mflow_artifact_sbom_components` 作为兼容视图/旧表过渡，API 响应字段保持兼容。
- 所有权表（现有）：
  - Artifact：`mflow_app_artifacts`、retention 等
  - Evidence：`mflow_artifact_<kind>` typed evidence、plugin evidence、evidence report、plugin manifest
  - SBOM：sbom components (current), evidence SBOM hash/view
  - Findings：finding snapshot/baseline/first_seen
  - Assessment：sbom_finding_dispositions
  - Policy：quality profiles/env/space policy/eval/waiver
  - Exposure：mdeploy service instances/deploy units，**只读**
- 事务：单子域内可事务；Evidence ingest → SBOM index 目前是同步后处理，保留「evidence 成立优先，index 失败只记录」；
  后续可改成领域事件/outbox，禁止跨子域分布式事务。
- Assessment 审核只在读时派生 `effective_verdict`，不复制到 finding 表；过期/撤销自然回退。

## 7. API 兼容与迁移策略

- **接口兼容**：所有现有 `/api/devops-server/v1/artifact/...` URL/响应字段不变。
- **分阶段收窄**：
  1. 先引入新子域包和接口（只迁移实现，不改调用方）；
  2. `artifact.Service` 保留方法，用 thin adapter delegate 到新 service；
  3. API handler 逐批迁移到新 service；旧 facade 标记 deprecated；
  4. 调用方清零后移除旧方法。
- 包类型迁移若产生 cycle：优先把共享 value types 下沉 sharedkernel；不要通过类型 aliases 让子域反向依赖根。
- 数据库：首阶段不重命名现有表；SBOM 规范化双写/回填要按前向迁移与可回滚方案。
- 调用合同不因内部包变化改变错误码/HTTP 路径；已有 tests 是行为验收基线。

## 8. 测试与守门

- `go test ./...` + `go vet ./...`；web `type-check`/build 不受本轮包重构影响。
- 依赖守门：单测解析 import 图，断言 `artifact/sbom` 不 import `assessment/finding/policy` 等；禁止跨域 impl。
- 旧 API 合同回归：现有 handler tests + 关键 response JSON snapshot；每阶段抽 1 个真实 API smoke。
- SBOM canonicalization SQLite tests：同 component 两 artifact → 1 master + 2 links；同 artifact 重复 → 1 link；
  purl 不同同 name/version 不合并；按 fastjson 查回两个 artifact 后接 batch exposure。
- 迁移/回滚：每阶段 commit 可单独 revert；旧表/旧字段在过渡期均保留。数据回填脚本可重跑、幂等。
- 不能宣称「保证」：架构重组不等于安全能力完成；验签/透明日志/默认 fail-closed 仍按既有 backlog。
