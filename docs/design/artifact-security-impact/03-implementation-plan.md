# 实施计划

1. [x] 设计文档已提交（01/02/03 本目录）。
2. [ ] `server/flow/artifact/security_lookup.go` + `interface.go`。
   - 类型、Normalize/Validate、`FindingMatchesVulnerability`。
   - 验证：`go test ./server/flow/artifact`。
3. [ ] `server/flow/artifact/impl/security_lookup.go` + SQLite tests。
   - 验证：`go test ./server/flow/artifact/impl ./server/flow/artifact`。
4. [ ] `server/flow/artifact/api/security_impact.go` + route。请求/响应类型仅在 api 包。
   - 复用手工 `recordRuntimeExposureAudit` 与 `queryStringList` 等 helper（可抽公用）。
   - 验证：`go test ./server/flow/artifact/api`。
5. [ ] 前端 `flow.js` API wrapper + SBOM 搜索页直达暴露面 tab / 调 impact。
   - 验证：`npm run type-check` + build。
6. [ ] 本地 smoke：existing SBOM row → component impact；非法请求 400；vulnerability 无 snapshot 200 空 + warning；
   `go test ./...`/vet；更新 review、提交推送。
