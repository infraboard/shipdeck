# 实施计划

1. [x] `sbom_disposition.go`：新表模型、decision/status、请求类型与校验。
2. [x] `interface.go` 服务方法；`impl/sbom_disposition.go` 创建/列表/审批/撤销。
3. [x] `impl/impl.go` AutoMigrate 新表；测试 AutoMigrate。
4. [x] `impl/sbom_security.go` 挂载 disposition、计算 effective verdict；`sbom_security.go` 类型扩展。
5. [x] API routes + handler；权限：读 `flow.artifact:read`，写/审/撤 `mcenter.namespace:manage`。
6. [x] 前端 `flow.js` + SBOM panel：人工安全评估按钮、modal、审批/撤销、effective summary。
7. [x] 单测 + 真实 API + Chrome + 全量 test/vet/type-check/build；更新 review/提交。
