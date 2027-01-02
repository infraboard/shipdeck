# 实施计划

1. [x] 设计文档已提交（01/02/03 本目录）。
2. [x] `server/artifact/security_lookup.go` + `interface.go`。
   - 类型、Normalize/Validate、`FindingMatchesVulnerability`。
   - 验证：`go test ./server/artifact`。
3. [x] `server/artifact/artifact/impl/security_lookup.go` + SQLite tests。
   - 验证：`go test ./server/artifact/artifact/impl ./server/artifact`。
4. [x] `server/artifact/artifact/api/security_impact.go` + route。请求/响应类型仅在 api 包。
   - 复用手工 `recordRuntimeExposureAudit` 与 `queryStringList` 等 helper（可抽公用）。
   - 验证：`go test ./server/artifact/artifact/api`。
5. [x] 前端 `flow.js` API wrapper + `ArtifactSecurityImpactPage`（漏洞/组件两种模式）+ SBOM/制品列表入口 + 行内暴露面链接。
   - 验证：`npm run type-check` + build。
6. [x] 本地 smoke：existing SBOM row → component impact；非法请求 400；vulnerability 无 snapshot 200 空 + warning；
   `go test ./...`/vet；更新 review、提交推送。
