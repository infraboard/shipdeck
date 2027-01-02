# 实施计划

1. [x] `server/flow/artifact` 类型与 `ReportEvidenceRequest.SBOMSha256` 校验；`SbomEvidence` 新列；summarizeSbom metrics。
2. [x] `impl/sbom_security.go` QueryArtifactSBOMSecurity，分类/匹配/components_sha256；SQLite tests。
3. [x] API `GET /artifact/{id}/sbom-security`；handler；route。
4. [x] 前端 detail SBOM tab → 新 panel：component verdict + summary + hash + finding evidence + warnings。
5. [x] 真实 API smoke + Chrome；`go test ./...` / vet / type-check / build；更新 review、提交。
6. [x] 文档保留未来：外部平台 URL/project/component ID 不入本轮实现；只做 design note。
