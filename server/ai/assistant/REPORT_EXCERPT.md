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
- coverage 含 `metrics.diff_rate` / `line_rate` 时，规则回答会提示用 `get_report_excerpt` 读增量报告文末「待补测行 / AI digest」  
- 页内 `/assistant/chat` 规则引擎：`ExplainArtifactQuality`  
- 前端：制品详情 Hero「问助手」  

## MCP

| Tool | 后端 |
|------|------|
| `get_report_excerpt` | `POST /assistant/report-excerpt` |
| `get_context_pack`（`artifact_quality`） | `POST /assistant/context-pack` |
