# finding_normalizer — SAST / SCA / image_scan findings Job 插件

读取报告正文的 `sast-findings-data` / `sca-findings-data` / `image-scan-data` JSON 锚点，把原始 findings 数组作为
`PluginEvidence.metrics.findings` 上报。核心用同一份 Finding 指纹规则计算 fingerprint、建 snapshot、做 baseline 比较。

## 运行参数

- `finding_kind`: `sast` | `sca` | `image_scan`
- `report_path`: 对应 scanner 生成的报告文件路径（含 JSON 锚点或纯 JSON）
- 公共 `server_url / api_token / artifact_id / pipeline_task_id`

## Manifest 示例

分别注册三种 schema（或者每次只注册实际使用的）：

```json
{"plugin_name":"shipdeck-findings","schema":"devsecops/sast_findings@v1",
 "metrics":["finding_kind","tool","findings","findings_count"],
 "metric_types":{"finding_kind":"string","tool":"string","findings_count":"number"}}
```

SCA / image_scan 用 `devsecops/sca_findings@v1` / `devsecops/image_scan_findings@v1`。

核心评估首次需要某个 finding snapshot 时，会优先查对应 schema 的最新成功 PluginEvidence（evidence.recorded_at 不早于原始证据），
没有插件证据时才保留旧的报告解析 fallback。下一步目标是在真实环境验证后删除旧 core parser。
