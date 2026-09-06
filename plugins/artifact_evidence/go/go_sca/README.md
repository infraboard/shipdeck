# Go SCA 依赖漏洞上报（`go_sca`）

> **阶段：P2b** — 已实现 govulncheck + 解析 + 上报。  
> 证据 kind：`sca` · 工具：`govulncheck`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 行为

1. `report_path` → 解析 `govulncheck -json` 流  
2. 否则：`govulncheck -json {packages}`  
3. 度量：按 Finding 引用的 OSV 分级计数 + `component_count`（trace 中 module 去重）  
4. 有漏洞时工具常非 0 exit，仍上报 `succeeded`

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_sca/Dockerfile -t go_sca:latest .
```

导入 Job：`go_sca.json`；联调设 `dry_run=false`。
