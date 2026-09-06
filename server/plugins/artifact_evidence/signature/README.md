# 签名校验上报（`signature`）

> **阶段：P3** — 通用插件（**不绑语言**）。  
> 证据 kind：`signature` · 工具：`cosign`（或解析 `{verified,identity,scheme}` JSON）  
> 设计：[flow/artifact DESIGN §12](../../../flow/artifact/DESIGN.md) · [本目录总览](../README.md)

## 行为

1. `report_path` → 解析校验结果 JSON  
2. 否则：`cosign verify`（可选 `--key` / keyless identity）对 `target_image`  
3. 度量：`scheme`, `identity`, `verified`  
4. 校验失败仍上报 `verified=false` 且 Job 默认成功；档位可开 `require_gate_passed` 要求 verified

## 本地调试

```bash
cd server/plugins/artifact_evidence
docker build --pull=false -f signature/Dockerfile -t signature:latest .

# 仅解析报告
echo '{"scheme":"cosign","identity":"ci","verified":true}' > /tmp/sig.json
docker run --rm --network host \
  -v /tmp/sig.json:/tmp/sig.json \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=YOUR_TOKEN \
  -e digest=sha256:demo \
  -e service_id=demo-svc \
  -e report_path=/tmp/sig.json \
  -e dry_run=true \
  signature:latest
```

导入 Job：`signature.json`；联调设 `dry_run=false`。
