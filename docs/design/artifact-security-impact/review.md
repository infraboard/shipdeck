# Review

## 阶段 review：概要设计（01）

- 设计依据：用户选定的下一 backlog —— CVE/SBOM 联动查询。
- 范围：复用现有 artifact 证据索引与 exposure 读模型，新增只读编排端点，不新增表/扫描器。
- 结论：通过，进入详细设计。

## 阶段 review：详细设计（02）

- 设计依据：为 CVE/SBOM 安全信号提供只读影响面入口，并复用 `artifactexposure.Query` 的 exact/entrypoint 口径。
- 接口：`POST /artifact/runtime-exposures/security-impact`；vulnerability_id 与 component_* 二选一。
- 数据：不新增表；CVE 只读已成功的 finding snapshot（SCA/image_scan），SBOM 复用现有组件索引；
  响应带 warnings，明确“未索引/未命中 ≠ 不受影响”。
- 无新权限码；复用 `mdeploy.artifact_exposure:read`；无新分页模型，exposure 复用 Query 的 page fields。
- 结论：通过，进入实施。

## 阶段 review：实施

- `flow/artifact/security_lookup.go`：`QueryArtifactsByVulnerabilityRequest` / `ArtifactVulnerabilityMatch` /
  `FindingMatchesVulnerability`（CveIds 与 RuleId，大小写不敏感）。
- `flow/artifact/impl/security_lookup.go`：读取成功 snapshot，按 indexed_at 降序去重，按 digest 补 artifact；
  无写入。`interface.go` 增加服务方法。
- `flow/artifact/api/security_impact.go` + `api.go`：实现 handler、请求/响应类型与路由；
  component 模式走 `QuerySBOMComponents`，vulnerability 模式走新方法；过滤 service/environment，digest 去重后
  调 exposure Query；>200 digest 返回 400；无 digest 返回空 `QueryResponse` 不伪造错误；调用现有审计 helper。
- 前端：`flow.js` 增加 `ArtifactRuntimeExposureSecurityImpact`；SBOM 搜索结果每条增加 `运行暴露面 →` 链接到
  制品详情 `?tab=exposure`。
- 测试：新增 `security_lookup_test.go`（CveIds/RuleId/大小写/空值）与 SQLite `impl/security_lookup_test.go`
  （CveIds SCA 命中、image_scan RuleId 命中、错误 snapshot 排除、artifact 元数据补齐、校验错误）；
  `go test ./server/flow/artifact/...` PASS。
- 真实 API smoke（admin，default）：component_name=openssl/version=3.0 → 200，matches=1，带 artifact/digest/evidence/
  component 字段并返回 exposures（该 digest 无部署→ summary 全 0，属于候选不存在）；同一请求带该服务环境过滤→
  matches=1，带不存在环境→ matches=0；vulnerability_id 查询在本地 finding snapshot=0 时→200 matches=[] + warning；
  同时给 vulnerability + component → 400，空信号 → 400，无 token → 401。
- 偏差：无；CVE 匹配覆盖率受现有 snapshot 索引限制，已通过固定 warning 和设计文档披露。
- 整体 review：需求范围内的 SBOM 联动与 CVE 查询路径均实现；未新增扫描/索引/表；既有 exposure 口径未改。
