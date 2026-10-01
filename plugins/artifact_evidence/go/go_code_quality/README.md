# Go 代码质量上报（`go_code_quality`）

> **阶段：P2b** — 已实现 golangci-lint + 解析 + 上报。  
> 证据 kind：`code_quality` · 工具：`golangci_lint`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

## 行为

1. `report_path` → 解析 golangci-lint JSON  
2. 否则：`golangci-lint run --out-format=json {packages}`  
3. 度量：`smell_count`；`score = max(0, 100-smells)`；`rating` A–E；`gate_status` passed/failed；`dimensions.by_linter`  
4. `duplication_pct` 暂为 0（本工具不提供）

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_code_quality/Dockerfile -t go_code_quality:latest .
```

导入 Job：`go_code_quality.json`；联调设 `dry_run=false`。
