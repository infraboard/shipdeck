# 详细设计

## 表

新表 `mflow_artifact_sbom_finding_dispositions`（AutoMigrate 自动建）：

- identity/context: id, namespace, artifact_id, artifact_digest, component_name/version/purl,
  finding_fingerprint, vulnerability_id, severity
- decision: `decision` (`warn` | `not_affected`), owner, reason, ticket, expires_at
- lifecycle: `approval_status` (`pending` | `approved`), created_by/create_at, approved_by/approved_at,
  revoked_by/revoked_at；读取时 FillStatus 得到 `pending|active|expired|revoked`
- `Status` JSON 字段 `gorm:"-"`，不持久化

约束逻辑由服务层保证：同 artifact+fingerprint 未过期未撤销的 pending/active 记录最多 1 条。

## 服务接口（artifact.Service）

```go
CreateSBOMDisposition(ctx, *CreateSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
QuerySBOMDispositions(ctx, *QuerySBOMDispositionsRequest) (*ArtifactSBOMFindingDispositionSet, error)
ApproveSBOMDisposition(ctx, *ApproveSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
RevokeSBOMDisposition(ctx, *RevokeSBOMDispositionRequest) (*ArtifactSBOMFindingDisposition, error)
```

- Create：先调用 `QueryArtifactSBOMSecurity` 验证 fingerprint 确实属于当前最新 snapshot 的某个组件 finding；从 view 推导
  artifact digest/component 字段/vulnerability_id/severity；初始 approval_status=pending。
- Approve：按 id+namespace+artifact_id 找；已撤销/过期拒绝；已批准幂等返回；`created_by == approved_by` 拒绝。
- Revoke：设置 revoked_at/by，立即不再生效。
- Query：可按 artifact；`active_only=true` 仅未撤销、未过期、已批准。

## API

- `GET /api/devops-server/v1/artifact/{id}/sbom-dispositions?active_only=true|false`（flow.artifact:read）
- `POST /api/devops-server/v1/artifact/{id}/sbom-dispositions`（flow.artifact:manage）
  - body：`finding_fingerprint`, `decision`, `owner`, `reason`, `ticket`, `expires_at`；created_by 来自 token。
- `POST .../{disposition_id}/approve`（namespace manage；approved_by 来自 token）
- `POST .../{disposition_id}/revoke`（namespace manage；revoked_by 来自 token）

错误：findings 不存在/格式无效 → 400；重复 pending/active → 400；找不到 disposition → 404；创建人自审批 → 400；
无 token → 401；无权限由 middleware 拒绝。

## 「生效」语义

- `ArtifactSBOMFindingView` 增加 `disposition`（该 finding 最新一条人工安全评估，包括 pending/expired/revoked）和
  `effective_verdict`（只有 active disposition 才改写；否则为原 severity 映射的 vulnerable/attention）。
- `ArtifactSBOMComponentSecurity` 增加 `effective_verdict`；原 `verdict` 不变。
- 组件 effective 聚合：任一 finding vulnerable → vulnerable；否则 attention → attention；warn → warn；全部 not_affected →
  not_affected；无 snapshot/unassessed/no_known_finding 维持原值。
- 前端「SBOM 与安全结论」同时显示原始 summary 和「人工安全评估后」计数，并展开每个 finding 显示人工安全评估状态、owner、到期、原因。
- 仅有 active 才影响 effective；pending 在 UI 显示待审批，审批按钮调用 approve；active/任何状态可撤销。

## 测试

- SQLite：`TestSBOMDispositionLifecycleAndEffectiveVerdict` 覆盖 create pending → 自审批拒绝 → bob 审批 → effective warn →
  active_only list=1 → revoke → 回原 verdict 且 active list=0。
- 既有 SBOM security 测试全部保留。
- 真实 API smoke：create/approve/revoke + 无效 fingerprint/自审批 400 + effective 变化；前端 Chrome Tab 显示人工安全评估。
