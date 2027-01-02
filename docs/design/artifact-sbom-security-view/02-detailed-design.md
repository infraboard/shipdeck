# 详细设计

## 数据/接口

- `artifact.SbomEvidence` 新增 `SBOMSha256 string`（gorm column `sbom_sha256`，JSON `sbom_sha256`，可空）。
- `artifact.ReportEvidenceRequest` 新增 `SBOMSha256`；Normalize trim/小写并接受裸 64-hex（补 `sha256:` 前缀）；Validate 只接受 `sha256:<64 hex>`；
  非 SBOM 或空值不校验；写入 SBOM 行，并进入 `summarizeSbom` metrics。
- 新 `GET /api/devops-server/v1/artifact/{id}/sbom-security`，权限 `flow.artifact:read`（与 SBOM 查询一致）。
- 新请求 `QueryArtifactSBOMSecurityRequest{ArtifactId,Namespace}`；新服务方法
  `QueryArtifactSBOMSecurity(ctx, in) (*ArtifactSBOMSecurityView, error)`。

响应（均为 artifact domain 的类型，HTTP 直接返回）：

```json
{
  "artifact_id": "art-1", "digest": "sha256:...",
  "sbom_evidence_id": "ev-x", "format": "cyclonedx",
  "sbom_sha256": "sha256:...", "components_sha256": "sha256:...",
  "component_count": 20,
  "summary": {"total": 20, "vulnerable": 1, "attention": 0, "no_known_finding": 7, "unassessed": 12},
  "finding_snapshots": [{"evidence_id": "...", "kind": "image_scan", "tool": "trivy", "recorded_at": "..."}],
  "components": [{
    "name": "openssl", "version": "3.0.7", "type": "library", "purl": "pkg:...",
    "verdict": "vulnerable", "highest_severity": "CRITICAL",
    "findings": [{"cve_ids":["CVE-..."], "severity":"CRITICAL", ...}]
  }],
  "warnings": ["..."]
}
```

`verdict` 枚举（常量）：
- `vulnerable`：命中至少一个 CRITICAL / HIGH finding；
- `attention`：命中 MEDIUM / LOW / 未知严重级；
- `no_known_finding`：有成功的 SCA/image_scan snapshot 但当前组件无匹配；
- `unassessed`：没有成功的 finding snapshot，安全结论未知。

## 判定算法

1. 调 `QuerySBOMComponents`（namespace, artifact_id, limit 500）取当前组件列表，按展示顺序。
2. query `ArtifactFindingSnapshot`：同一 namespace/artifact，`status=succeeded`，kind ∈ {sca,image_scan}，按
   `recorded_at DESC`；按 kind 取最新一条 snapshot 组成覆盖集。
3. 对每个组件，遍历覆盖集 findings：`Package` 或 `Module` 与组件名匹配（大小写不敏感，支持 `/` 后缀模块名），
   `InstalledVersion` 与组件版本匹配（大小写不敏感，可忽略 `v` 前缀）。匹配分为 above verdict。
4. `finding_snapshots` 返回参与覆盖的最新 snapshot；若为空 → 所有组件 `unassessed` 并 warning。
5. `components_sha256`：按 name/version/purl/type/supplier/hashes 排序后的规范 JSON 求 SHA-256；用于组件展示快照。
   `sbom_sha256`：取最新成功 `SbomEvidence`（同 artifact）的 `sbom_sha256`；没有就不提供并 warning。
6. 即使 `sbom_sha256` 缺失，也不伪造；UI 必须显示「未绑定」。

## 兼容与边界

- 旧 SBOM evidence 没有 `sbom_sha256` 仍可读写，空串；新字段可选以不破坏历史。
- 只读 snapshot，不触发 finding 归一化。若没有 snapshot，UI 显示未评估并解释；安全团队可先走既有 baseline/eval。
- limit 500 来自现有 `QuerySBOMComponents`；超出在 warnings 中说明。
- 不新增表；AutoMigrate 给 `mflow_artifact_sboms` 增加可空列；无数据回填。

## 文件与测试

- `server/flow/artifact/sbom_security.go`：新类型、verdict 常量、匹配 helper。
- `server/flow/artifact/impl/sbom_security.go`：view 查询实现。
- `server/flow/artifact/interface.go`：服务方法。
- `server/flow/artifact/api/sbom_security.go` + api.go route：handler。
- `server/flow/artifact/impl/sbom_security_test.go`：SQLite 组件/verdict/无 snapshot/hash/校验测试。
- `web/src/api/flow.js` + `AppArtifactDetailPage.vue` + 新 `AppArtifactSBOMSecurityPanel.vue`：tab 展示 verdict/hash/warnings。
- 验证：`go test ./server/flow/artifact/...`、`go vet ./...`、`npm run type-check`、`npm run build-only`、真实 API smoke。
