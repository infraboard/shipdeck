# Go 覆盖率上报（`go_coverage`）

> **阶段：P2b** — 已实现跑工具 + 解析 + 上报。  
> 证据 kind：`coverage` · 工具：`go_cover`  
> 设计：[flow/artifact DESIGN §12](../../../../server/flow/artifact/DESIGN.md) · [本目录总览](../../README.md)

## 行为

1. `report_path` 有值 → 识别 coverprofile（`mode:`）或 `go tool cover -func` 文本  
2. 否则在 `workspace` 执行：`go test {packages} -coverprofile=… -covermode=set -count=1`  
3. 度量：`line_rate`（语句覆盖）；`branch_rate` 暂为 0；`diff_rate` 在提供 `base_ref` 时由 **coverprofile ∩ git diff** 计算（仅统计报告中出现的改动行）  
4. 有 `base_ref` 时生成 **IDE 风格 HTML 增量报告**（绿/红行 gutter + 内嵌 JSON + 文末 AI digest），优先作为证据全文；制品页「查看增量覆盖」抽屉解析展示  
5. `POST …/artifact/evidence/coverage`  
6. 写 `/tmp/output.env`

### 增量覆盖率（`diff_rate`）

| 参数 | 说明 |
|------|------|
| `base_ref` | 基线（如 `origin/main` / merge-base SHA）；**空则不算增量** |
| `compare_ref` | 对比端，默认 `HEAD` |

要求：`workspace` 为 git 工作树，容器内有 `git`。diff 失败只打日志，不阻断全量 `line_rate` 上报。

产品：自研为平台兜底；Codecov/Sonar 等另做对接插件。报告交互对齐 IDE / MR「绿覆盖 / 红未覆盖」。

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
  -e base_ref=HEAD~1 \
  -e dry_run=true \
  go_coverage:latest
```

```bash
cd go/go_coverage && go test ./...
```

## 导入 Job

选择 `go_coverage.json`；联调请设 `dry_run=false`。
