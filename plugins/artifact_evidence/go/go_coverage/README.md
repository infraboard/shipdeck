# Go 覆盖率上报（`go_coverage`）

> **阶段：P2b** — 已实现跑工具 + 解析 + 上报。  
> 证据 kind：`coverage` · 工具：`go_cover`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 行为

1. `report_path` 有值 → 识别 coverprofile（`mode:`）或 `go tool cover -func` 文本  
2. 否则在 `workspace` 执行：`go test {packages} -coverprofile=… -covermode=set -count=1`  
3. 度量：`line_rate`（语句覆盖）；`branch_rate` / `diff_rate` 暂为 0（go cover 不直接提供）  
4. `POST …/artifact/evidence/coverage`  
5. 写 `/tmp/output.env`

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_coverage/Dockerfile -t go_coverage:latest .

docker run --rm --network host \
  -v "$PWD/../../..:/workspace" -w /workspace \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=YOUR_TOKEN \
  -e digest=sha256:demo \
  -e service_id=demo-svc \
  -e namespace=default \
  -e workspace=/workspace \
  -e packages=./plugins/artifact_evidence/go/go_coverage \
  -e dry_run=true \
  go_coverage:latest
```

```bash
cd go/go_coverage && go test ./...
```

## 导入 Job

选择 `go_coverage.json`；联调请设 `dry_run=false`。
