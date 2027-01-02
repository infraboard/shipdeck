# Review

## 概要 / 详细设计

- 对齐用户要求：基于现有 `mflow_artifact_sbom_components`，在制品详情 tab 展示组件及安全结论；
  设计保留外部平台接入位，但不做 webhook；SBOM 内容 hash 与 digest 绑定。
- 关键口径：`no_known_finding` ≠ 安全，`unassessed` 不给“安全”结论；`sbom_sha256` 是原报告声明 hash，
  `components_sha256` 是平台当前组件索引 hash，两者不混称。
- 结论：设计通过，进入实施。

## 实施 Review

- `evidence_request.go` 新增 `sbom_sha256` 字段与校验：接受 `sha256:<64hex>`（裸 64-hex 在 Normalize 时补前缀）；
  `SbomEvidence` 新增持久列 `sbom_sha256`，`summarizeSbom`/evidence bundle 的 metrics 也带出。
- 新服务 `QueryArtifactSBOMSecurity` + 新 API `GET /api/devops-server/v1/artifact/{id}/sbom-security`：
  - 返回 digest、最新 SBOM evidence 的 hash/format/id、`components_sha256`、`summary`、`conclusion`、`finding_snapshots`、
    component 级 `verdict` / `highest_severity` / findings、warnings。
  - 组件安全结论按最新成功 SCA/image_scan snapshot 的 package/module + installed_version 匹配；
    无 snapshot → `unassessed`；无匹配 → `no_known_finding`；Critical/High → `vulnerable`；其余 → `attention`。
  - 不懒创建 snapshot；`sbom_sha256` 缺失、无 snapshot、组件超过 500 时均有明确 warning。
  - `components_sha256` 为按 name/version/type/purl/supplier/hashes 排序后的规范 JSON 摘要；不冒充原 SBOM 文件 hash。
- 测试：
  - `TestQueryArtifactSBOMSecurityVerdictsAndHash`（SQLite）：2 组件 → 1 vulnerable（openssl CRITICAL）+ 1 attention（zlib LOW）；
    sbom_sha256 / components_sha256 存在；conclusion=vulnerable。
  - `TestQueryArtifactSBOMSecurityUnassessedWithoutSnapshot`：无 snapshot → 组件 unassessed。
  - `TestFindingMatchesSBOMComponentAndVerdict`、`TestReportEvidenceSBOMSha256Binding`（裸 hex 规范化、非法 hash 拒绝、空 hash 兼容）。
  - `go test ./server/flow/artifact/...` PASS；`npm run type-check` PASS。
- 真实 API smoke（2027-01-02）：
  - c4d6...（有真实 image_scan finding snapshot `CVE-2027-4242`）通过插件上报 2 个组件（openssl 1.0.0 / zlib 1.2.11）；
    GET sbom-security → 200，结论 vulnerable，1 vulnerable（CRITICAL，CVE-2027-4242）+ 1 no_known_finding，无 unassessed。
  - 上报 kind=sbom 且带 `sbom_sha256=sha256:bbbb...` 的新 evidence 后：
    `GET .../sbom-security` 返回 sbom_sha256、sbom_evidence_id、components_sha256；warning 不再提示未绑定 hash。
  - 非法 `sbom_sha256` 返回 400（`sbom_sha256 must be sha256:<64 lowercase hex>`）；无 token 401。
- 前端：制品详情 Tab 改为「SBOM 与安全结论」；新增 `AppArtifactSBOMSecurityPanel.vue`，展示 digest/SBOM hash/组件索引 hash、
  摘要、warning、组件 verdict、finding（CVE/严重级/修复版本），不再只是无结论的组件列表。
  - Chrome `?tab=sbom` 深链：显示 2 组件，有高危漏洞 1、当前未发现 1、CRITICAL、CVE-2027-4242、SBOM 内容 SHA-256 与
    组件索引 SHA-256 可见；无 runtime exception。
- 偏差：实现允许裸 64-hex（归一化为 sha256: 前缀），比条款“只接受 sha256:”更宽容且等价；`components_sha256` 是组件索引
  摘要不是原报告 hash，响应字段/UI 分名显示并在设计文档中明确，不影响不可变绑定语义。
- 整体 review：结论口径（no_known_finding ≠ 安全、unassessed 不得给安全结论）、hash 字段、旧数据兼容均闭环；通过。
