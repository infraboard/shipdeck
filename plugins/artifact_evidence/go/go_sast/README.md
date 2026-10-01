# Go SAST 上报（`go_sast`）

> **阶段：P2b** — 已实现 gosec + 解析 + 上报。  
> 证据 kind：`sast` · 工具：`gosec`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

## 行为

1. `report_path` → 解析 gosec JSON  
2. 否则：`gosec -fmt=json -no-fail {packages}`（默认 `./...`）  
3. 度量：`critical, high, medium, low, findings_count`（gosec 无 CRITICAL 时主要落在 high/medium/low）  
4. 扫描完成即 `status=succeeded`（有 findings 不 fail Job；门禁看平台 Profile）  
5. `dry_run=true` 默认只打印

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_sast/Dockerfile -t go_sast:latest .
```

导入 Job：`go_sast.json`；联调设 `dry_run=false`。
