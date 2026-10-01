# 镜像扫描上报（`image_scan`）

> **阶段：P2b** — 通用插件（**不绑语言**），已实现 Trivy + 解析 + 上报。  
> 证据 kind：`image_scan` · 工具：`trivy`  
> 设计：[flow/artifact DESIGN §12](../../../server/flow/artifact/DESIGN.md) · [本目录总览](../README.md)

## 为什么不放进 `go/`

扫的是 OCI 镜像；任意语言流水线可挂本 Job。

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

## 行为

1. `report_path` → 解析 trivy JSON  
2. 否则：`trivy image --format json --exit-code 0 {target_image}`  
3. 度量：`critical, high, medium, low, target_image`  
4. 有漏洞仍 `succeeded`（`--exit-code 0`）；门禁看平台档位

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f image_scan/Dockerfile -t image_scan:latest .

docker run --rm --network host \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=YOUR_TOKEN \
  -e digest=sha256:demo \
  -e service_id=demo-svc \
  -e target_image=alpine:3.14 \
  -e dry_run=true \
  image_scan:latest
```

构建需本机有 `aquasec/trivy:0.58.1`（或构建期可拉取）。仅解析报告时可不跑 trivy。

导入 Job：`image_scan.json`；联调设 `dry_run=false`。
