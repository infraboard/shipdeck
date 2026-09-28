# 制品报告摘录 + artifact_quality（P2）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §5.2 / §9.4

## 报告摘录 API

`POST /api/devops-server/v1/assistant/report-excerpt`  
权限：`ai.assistant:read`（OpenAPI，可用 `ai_reader` Key）

### 请求

```json
{
  "namespace": "mobile_app",
  "evidence_id": "ev-xxx",
  "max_chars": 8192
}
```

- `evidence_id` 必填  
- `max_chars` 默认 8192，上限 65536  
- 经 `OpenEvidenceReport` 读 `raw_ref`；截断优先保留尾部，并做与日志相同的脱敏  
- **不**把全文塞进 Context Pack  

### 响应

```json
{
  "evidence_id": "ev-xxx",
  "has_report": true,
  "excerpt": "…",
  "truncated": true,
  "chars": 8192,
  "content_type": "text/plain",
  "report_uri": "/api/devops-server/v1/artifact/evidence/ev-xxx/report"
}
```

无 `raw_ref` 时：`has_report=false`，`excerpt` 为空（非 404）。

审计：`assistant.report_excerpt`（只记 evidence_id / chars / subject，不存全文）。

## artifact_quality surface

- Catalog 已启用  
- `POST /assistant/context-pack`：`surface=artifact_quality`，`resource_id`=制品 Id  
- Pack：`resources.artifact` + `quality_eval` + `evidences[]`（summary / metrics / report_uri / has_report）+ SCM；**无报告全文**  
- coverage 含 `metrics.diff_rate` / `line_rate` 时，规则回答会提示用 `list_uncovered_lines` 取结构化未覆盖清单  
- 页内 `/assistant/chat` 规则引擎：`ExplainArtifactQuality`  
- 前端：制品详情 Hero「问助手」  

## 未覆盖行清单 API（结构化）

`POST /api/devops-server/v1/assistant/uncovered-lines`

```json
{ "evidence_id": "ev-xxx", "limit": 80, "max_files": 40 }
```

返回 `files[].path` / `uncovered_lines` / 可选 `sample_texts`，按未覆盖行数降序。AI 补测应优先本接口，而不是截断 HTML。

## 镜像漏洞明细

`POST /api/devops-server/v1/assistant/image-findings`

Body 示例：`{ "evidence_id": "ev-xxx", "severities": "CRITICAL,HIGH", "limit": 80 }`。

返回 `package_fixes[]`（按包升级建议：当前版本 → 修复版本 / fix_hint）与 `findings[]`（CVE 明细）。页内「查看漏洞明细」与 MCP `list_image_findings` 同源；勿只盯 critical/high 计数。

## SAST 问题明细

`POST /api/devops-server/v1/assistant/sast-findings`

Body 示例：`{ "evidence_id": "ev-xxx", "severities": "HIGH,MEDIUM", "limit": 80 }`。

返回 `rule_fixes[]`（按规则聚合）与 `findings[]`（规则 / file:line / fix_hint）。页内「查看 SAST 明细」与 MCP `list_sast_findings` 同源；勿只盯 high/medium 计数。

## SCA 依赖漏洞明细

`POST /api/devops-server/v1/assistant/sca-findings`

Body 示例：`{ "evidence_id": "ev-xxx", "severities": "CRITICAL,HIGH", "limit": 80 }`。

返回 `module_fixes[]`（按模块升级建议）与 `findings[]`（OSV / 模块 / 修复版本 / 调用点）。页内「查看 SCA 明细」与 MCP `list_sca_findings` 同源。

## MCP

| Tool | 后端 |
|------|------|
| `get_report_excerpt` | `POST /assistant/report-excerpt` |
| `list_uncovered_lines` | `POST /assistant/uncovered-lines` |
| `list_image_findings` | `POST /assistant/image-findings` |
| `list_sast_findings` | `POST /assistant/sast-findings` |
| `list_sca_findings` | `POST /assistant/sca-findings` |
| `get_context_pack`（`artifact_quality`） | `POST /assistant/context-pack` |
