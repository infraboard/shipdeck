# Go 单元测试上报（`go_unit_test`）

> **阶段：P2b** — 已实现跑工具 + 解析 + 上报。  
> 证据 kind：`unit_test` · 工具：`go_test`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 行为

1. `report_path` 有值 → 按 `go test -json` NDJSON 解析  
2. 否则在 `workspace` 执行：`go test {packages} -json -count=1`（默认 `packages=./...`）  
3. 度量：`total, passed, failed, skipped, pass_rate, duration_ms`  
4. `POST …/artifact/evidence/unit_test`（`dry_run=true` 时只打印）  
5. 写 `/tmp/output.env`；有失败用例时进程 exit 1（证据仍会上报 `status=failed`）

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_unit_test/Dockerfile -t go_unit_test:latest .

# 挂载有 go.mod 的工程；先 dry_run
docker run --rm --network host \
  -v "$PWD/../../..:/workspace" -w /workspace \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=YOUR_TOKEN \
  -e digest=sha256:demo \
  -e service_id=demo-svc \
  -e namespace=default \
  -e workspace=/workspace \
  -e packages=./plugins/artifact_evidence/go/go_unit_test \
  -e dry_run=true \
  go_unit_test:latest
```

无 Docker 时：

```bash
cd go/go_unit_test && go test ./...
# 本机跑插件（需已设置环境变量）
go run . 
```

## 导入 Job

选择 `go_unit_test.json`；联调请设 `dry_run=false`。
