# Go SAST 上报（`go_sast`）

> **阶段：P2b** — 已实现 gosec + 解析 + 上报。  
> 证据 kind：`sast` · 工具：`gosec`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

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
