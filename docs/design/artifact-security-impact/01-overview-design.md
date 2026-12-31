# 制品安全信号 → 运行时暴露面：概要设计

状态：候选 backlog（用户已选），Read/Only 查询，不改现有暴露面读模型。

## 目标

在已有 `artifact/runtime-exposures` 之上，增加一个「安全信号 → 影响面」的只读入口：

1. 给出漏洞标识（CVE / OSV / GHSA 等 `vulnerability_id`）：列出**已建立 finding snapshot** 的
   SCA / image_scan 证据命中的 artifact；
2. 给出 SBOM 组件（name/purl + 可选 version）：列出**已建立 SBOM 组件索引**的 artifact；
3. 用命中 artifact 的 digest 复用现有 `artifactexposure.Query`，返回同一份暴露面摘要与部署/实例。

## 非目标

- 不扫描、不生成 finding 或 SBOM；不新增 finding / SBOM 解析器。
- 不新增暴露面快照、表、索引或长期影响面记录；不改变 `artifactexposure` 的匹配口径。
- 不把「没有命中」解释为「不受影响」：只代表**当前已索引**的数据没有匹配。
- 不做 CVE 严重度排序、修复建议、资产生命周期、跨空间查询。
- 不补历史时间点影响面（沿用当前态 exposure）。

## 领域边界

- `flow/artifact` 拥有 artifact、finding snapshot 与 SBOM 组件索引。新增服务内只读查询
  `QueryArtifactsByVulnerability`，只匹配 `ArtifactFindingSnapshot.status=succeeded` 的
  SCA / image_scan 的 `Finding.CveIds`（大小写不敏感）或 `Finding.RuleId`（image_scan 的 CVE 常在 RuleId）。
  SBOM 复用既有 `QuerySBOMComponents`。
- `mdeploy/artifact_exposure` 拥有运行态 exposure 读模型；复用 `Query`，不复制 exact 判定。
- API handler 只做协议转换与编排：artifact 结果 → digest 列表 → 调用 exposure Query。

## 使用场景

- 安全事件响应：拿到 CVE 后，一次请求看到受影响 artifact / digest，以及哪些服务、环境、部署单元、入口、实例。
- 供应链投毒：拿到包名/版本/purl 后，一次请求看到哪些制品用了它、是否正在运行。
- 请求无法精确归因时，`warnings` 明确说明索引覆盖限制；无匹配返回 200 + 空结果，不是成功声称不受影响。

## 对外接口草图

`POST /api/devops-server/v1/artifact/runtime-exposures/security-impact`

请求二选一（不能同时给两组）：`vulnerability_id` 或 `component_name` / `component_purl`（可选 `component_version`）。
可选 `service_id`、`environment_ids`、exposure 的 `include_instances` / `include_inactive` / `page_number` / `page_size`。

响应含 `source`、`matches`（artifact/digest/环境/证据/组件或漏洞上下文）、`exposures`（原 QueryResponse）、`warnings`。
权限复用 `mdeploy.artifact_exposure:read`；成功调用仍写 `artifact.exposure_queried` 审计（沿用现有 helper）。

## 约束与风险

- CVE 匹配只覆盖已经成功生成的 finding snapshot；未建立快照/未索引的历史证据会漏报，响应必须给出 warning。
- SBOM 查询沿用现有 500 条上限；超出时返回 `warnings`，不悄无声息当成全量。
- 命中 digest > 200 时 400，要求缩小 service/environment 过滤；避免无界 exposure 查询。
- Read-only、无事务；无并发写；所有数据来自当前 artifact/SBOM/finding 状态。
