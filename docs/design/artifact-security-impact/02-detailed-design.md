# 详细设计

## 包与依赖方向

- `server/flow/artifact/security_lookup.go`：新请求/结果类型与纯匹配函数。
- `server/flow/artifact/interface.go`：新增 `QueryArtifactsByVulnerability`。
- `server/flow/artifact/impl/security_lookup.go`：只读 snapshot 查询 + artifact 元数据补齐。
- `server/flow/artifact/api/security_impact.go`：新 handler 与 API 请求/响应类型（协议层）。
- `server/flow/artifact/api/api.go`：新路由（放静态 `/runtime-exposures/...` 边界）。
- `web/src/api/flow.js`：新增 security-impact wrapper。
- `web/src/pages/develop/ArtifactSecurityImpactPage.vue` + `router/index.ts`：安全影响面页面（漏洞 / 组件两种模式）；
  展示 matches、warnings 与每个 digest 的 exposure 摘要，并可跳制品暴露面 tab。
- `ArtifactSBOMSearchPage.vue` / `AppArtifactList.vue`：进入安全影响面的入口；SBOM 行保留「运行暴露面 →」直达。

依赖：api → artifact Service + artifactexposure.Service；impl → artifact domain + datasource。不 import 对方 impl。

## API

`POST /api/devops-server/v1/artifact/runtime-exposures/security-impact`

请求字段（JSON）：

```json
{
  "vulnerability_id": "CVE-2024-1234",
  "component_name": "openssl",
  "component_version": "3.0.7",
  "component_purl": "pkg:deb/debian/openssl@3.0.7",
  "service_id": "svc-1",
  "environment_ids": ["env-1"],
  "include_instances": false,
  "include_inactive": false,
  "page_number": 1,
  "page_size": 50
}
```

规则：`vulnerability_id` 与任何 component 字段必须二选一；component 模式必须给 `component_name` 或
`component_purl`。全部 trim；`vulnerability_id` 最大 128。其他过滤复用 exposure Query 的 Normalize/Validate。
没有匹配返回 200：`matches=[]`、`exposures.items=[]` 且 `warnings` 提示索引限制；错误用 `exception`：
缺/混用信号 400、命中 digest 超 200 400，读取失败直接返回错误。无新错误码。

响应：

```json
{
  "generated_at": "2027-01-01T02:30:00Z",
  "source": "vulnerability",
  "matches": [{
    "artifact_id": "art-1", "digest": "sha256:...",
    "service_id": "svc-1", "environment_id": "env-1",
    "evidence_id": "ev-1", "evidence_kind": "image_scan", "tool": "trivy"
  }],
  "exposures": { "generated_at": "...", "items": [] },
  "warnings": ["仅匹配已成功建立 finding snapshot 的 SCA/image_scan 证据"]
}
```

SBOM 模式的 match 填充 `component_name/component_version/purl`、`evidence_id`；其余同上。

## 服务接口

```go
QueryArtifactsByVulnerability(ctx, *QueryArtifactsByVulnerabilityRequest) (*ArtifactVulnerabilityMatchSet, error)
```

`Normalize` trim；`Validate` 要求 namespace + vulnerability_id（≤128）。返回按 artifact_id 升序的
`ArtifactVulnerabilityMatch`（ArtifactId/Digest/ServiceId/EnvironmentId/EvidenceId/EvidenceKind/Tool）。
匹配：对每条 status=succeeded 且 kind ∈ {sca,image_scan} 的 snapshot，格式化受信任的 typed `Findings`，
`strings.EqualFold` 任一 CveIds 或 RuleId 即命中；同一 artifact 只保留最新（indexed_at DESC）一条。
不匹配 SAST（没有 CVE 语义）。不新增表，不写数据库，不懒生成 snapshot。

## 编排逻辑（API handler）

- `source=vulnerability`：调新 artifact service 查询 → 得到 matches。
- `source=sbom_component`：调 `QuerySBOMComponents(Namespace, Name, Version, Purl, ServiceId, Limit=500)` →
  得到 hits，并映射 matches；`set.Total > len(items)` 时 warnings 说明截断。
- 可选 `service_id` 在 SBOM 查询用已有过滤，在 vulnerability matches 上按字段后过滤；`environment_ids`
  对 matches 后过滤，剩余的 digest 再传给 exposure Query（那里也做同样的环境过滤）。
- 去重 digest，空 digest 不进 exposure；digest 超 `artifactexposure.MaxDigests` 返回 400。
- 有 digest 时调 `artifactexposure.Query`；无 digest 时返回空的 `QueryResponse`。
- 最后调用现有 `recordRuntimeExposureAudit`（payload 仍不含实例明细），`response.Success`。
- 成功响应 `generated_at` 取 exposure response 时间（无 exposure 则为 now）；`exposures` 字段始终是一个
  `QueryResponse` 信封（便于前端复用）。

## 覆盖限制（必须可见）

- vulnerability 模式固定附带 warning：「仅匹配已成功建立 finding snapshot 的 SCA/image_scan 证据；未索引的证据可能漏报」。
- component 模式在 SBOM 查询 total 超过 500 时附带 warning；始终提示结果只基于当前 SBOM 组件索引。
- 空 match 不证明不受影响；warning 明示"未命中不代表不受影响"。

## 测试计划

- `server/flow/artifact/security_lookup_test.go`：纯 `FindingMatchesVulnerability` 大小写、CveIds、RuleId。
- `server/flow/artifact/impl/security_lookup_test.go`：SQLite AutoMigrate；命中 CveIds 的 SCA、命中 RuleId 的
  image_scan、同 artifact 去重取最新、无匹配空集、校验错误；不写库。
- 真实 API smoke：现有 SBOM 索引一条；component 查询 200 且有 match；非法请求 400；
  vulnerability 查询 200（本地无 snapshot，matches=[]，warning 存在）。
- `go test ./...`、`go vet ./...`；不改既有 exposure 测试。

## 实施计划 / 回退

1. 设计文档（本目录）提交 → review。
2. 加 artifact 接口/实现/test → `go test ./server/flow/artifact/...` → review。
3. 加 API types/handler/route + frontend API/link → 单测/类型检查/真实 smoke → review。
4. 更新 review.md、实现计划勾选、提交推送；出问题只需回退新路由/handler，不影响既有 exposure API/表。
