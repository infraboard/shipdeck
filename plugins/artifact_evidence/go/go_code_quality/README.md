# Go 代码质量上报（`go_code_quality`）

> **阶段：P2b** — 已实现 golangci-lint + 解析 + 上报。  
> 证据 kind：`code_quality` · 工具：`golangci_lint`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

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
