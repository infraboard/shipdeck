# SBOM 上报（`sbom`）

> **阶段：P3** — 通用插件（**不绑语言**）。  
> 证据 kind：`sbom` · 工具：`trivy`（或解析已有 CycloneDX/SPDX）  
> 设计：[flow/artifact DESIGN §12](../../../server/flow/artifact/DESIGN.md) · [本目录总览](../README.md)

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

## 行为

1. `report_path` → 解析 CycloneDX / SPDX JSON  
2. 否则：`trivy image --format cyclonedx|spdx-json --exit-code 0 {target_image}`  
3. 度量：`format`, `component_count`  
4. 门禁默认按存在性；档位可勾选必检

## 本地调试

```bash
cd plugins/artifact_evidence
docker build --pull=false -f sbom/Dockerfile -t sbom:latest .

docker run --rm --network host \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=YOUR_TOKEN \
  -e digest=sha256:demo \
  -e service_id=demo-svc \
  -e target_image=alpine:3.14 \
  -e dry_run=true \
  sbom:latest
```

导入 Job：`sbom.json`；联调设 `dry_run=false`。
