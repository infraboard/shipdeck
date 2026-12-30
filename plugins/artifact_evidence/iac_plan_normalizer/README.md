# iac_plan_normalizer — IaC plan / Trivy config 通用证据 Job

读取 Trivy config 的 JSON 报告以及可选 Terraform/OpenTofu plan JSON，输出 `PluginEvidence`：
`critical / high / medium / low / findings_count / plan_digest / plan_changes / target`。

这不是核心内嵌的 IaC 解析器；核心只需注册 manifest，用 `kind=plugin` + `plugin_schema=devsecops/iac_plan@v1`
的 `metric_thresholds` 做门禁（例如 critical <= 0，high <= 0）。

## Manifest

```json
{"plugin_name":"shipdeck-iac-normalizer","schema":"devsecops/iac_plan@v1",
 "metrics":["critical","high","medium","low","findings_count","plan_digest","plan_changes","target"],
 "metric_types":{"critical":"number","high":"number","medium":"number","low":"number","findings_count":"number","plan_changes":"number","plan_digest":"string","target":"string"}}
```

## 输入

- `report_path`: Trivy config JSON 报告（必填）
- `plan_path`: Terraform/OpenTofu plan JSON（可选，用于 plan digest / 资源变更数）
- 公共 `server_url / api_token / artifact_id / pipeline_task_id`

注意：当前只覆盖证据归一化与阈值接入；「plan 通过才允许 apply」的流水线强制约束还没实现。
