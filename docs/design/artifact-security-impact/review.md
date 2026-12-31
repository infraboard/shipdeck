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

## 补充 review：真实 CVE 夹具与前端验证

### 真实 CVE 路径（本地 MySQL）

- 通过平台 API 给 artifact `c4d6cf03-...` 上报注册插件 `shipdeck-findings` 的 `devsecops/image_scan_findings@v1`
  plugin evidence（findings 含 `vulnerability_id=CVE-2027-4242`）；首次用错插件名返回 400（验证了 manifest 门禁），
  改用已注册 manifest 后 200。
- 通过 `POST /artifact/finding-baselines`（kind=image_scan）触发懒建 finding snapshot；snapshot
  status=succeeded、findings=1；验证后已 revoke baseline（active_key NULL），snapshot 保留。
- `POST /artifact/runtime-exposures/security-impact {"vulnerability_id":"CVE-2027-4242"}` → 200，
  matches=1（artifact/digest/service/env/evidence_id=b41b..., kind=image_scan, tool=trivy），带 warning；
  revoke baseline 后再查仍 matches=1。说明 CVE 匹配、snapshot 只读与真实 SQL/JSON 路径成立。
- 该验证为本地 DB 写入了一个 plugin evidence 与 finding snapshot 夹具（不是新表）；没有改代码表结构。

### 前端与 Chrome

- 新页面 `/develop/artifacts/security-impact`（路由 `ArtifactSecurityImpact`，两模式：按漏洞标识 / 按 SBOM 组件）：
  - 漏洞模式输入 CVE-2027-4242 收到 1 个 match：页面「命中制品 1 / 命中 digest 1」，显示 warning、evidence/image_scan、
    点击「查看完整暴露面 →」跳到 `/develop/artifacts/<id>?tab=exposure`；
  - 组件模式输入 openssl → 1 hit（openssl@3.0、purl、evidence），显示 0 exact/0 unresolved 的暴露摘要；
  - headless Chrome 无 runtime exception。
- SBOM 搜索页有「漏洞 / 组件影响面」入口与每行「运行暴露面 →」链接；制品列表页有「安全影响面」入口。
- 验证：`npm run type-check` PASS、`npm run build-only` PASS（页面加入后复跑）。

## 结论

CVE/SBOM 联动查询（API + 服务 + 前端入口）已完整实现；真实 SBOM 路径、真实 CVE fixture、
权限/校验/空结果 warning 均验证。整体 review 通过。
