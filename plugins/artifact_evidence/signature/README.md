# 签名校验上报（`signature`）

> **阶段：P3** — 通用插件（**不绑语言**）。  
> 证据 kind：`signature` · 工具：`cosign`（或解析 `{verified,identity,scheme}` JSON）  
> 设计：[flow/artifact DESIGN §12](../../../server/flow/artifact/DESIGN.md) · [本目录总览](../README.md)

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：`scheme`、`identity`、`verified`。`report_path` 是验签结果 JSON，只用来算这三列。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，上传验签留下的本地文件（若有）。本插件不另画一版页面。
- 平台按文件格式打开，不从报告正文里取通过或失败。

## 行为

1. `report_path` → 解析校验结果 JSON  
2. 否则：`cosign verify`（可选 `--key` / keyless identity）对 `target_image`  
4. 度量：`scheme`, `identity`, `verified`  
5. **两层结果要分开看**：  
   - **上报**：`status=succeeded` = 插件跑完并写入证据（含报告日志）  
   - **校验**：`metrics.verified` = cosign 是否验签通过；失败仍上报 `verified=false`  
6. Job 默认不因验签失败而失败；档位可开 `require_verified` / `require_gate_passed` 卡发布  
7. 本地 demo 未配置 `cosign_key` / `certificate_identity` 时，keyless 会报错并记为「未验证」——属预期，不是「没对接上报」

## 本地调试

```bash
cd plugins/artifact_evidence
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
