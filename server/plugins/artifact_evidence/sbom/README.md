# SBOM 上报（`sbom`）

> **阶段：P3** — 通用插件（**不绑语言**）。  
> 证据 kind：`sbom` · 工具：`trivy`（或解析已有 CycloneDX/SPDX）  
> 设计：[flow/artifact DESIGN §12](../../../flow/artifact/DESIGN.md) · [本目录总览](../README.md)

## 行为

1. `report_path` → 解析 CycloneDX / SPDX JSON  
2. 否则：`trivy image --format cyclonedx|spdx-json --exit-code 0 {target_image}`  
3. 度量：`format`, `component_count`  
4. 门禁默认按存在性；档位可勾选必检

## 本地调试

```bash
cd server/plugins/artifact_evidence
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
