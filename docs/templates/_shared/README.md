# 共享：仅镜像 CI

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 跨语言薄模板（无源码证据） |
| [artifact-promote.pipeline.json](./artifact-promote.pipeline.json) | 跨环境晋升：推同一 digest，再登记到目标环境 |

## 拓扑

```text
clone → build → push → register → [并行] image_scan / sbom / sign
```

`workspace_affinity=pipeline`：clone→build→push 同 Agent。

## 导入前准备

1. **Job**：`git_clone`、`image_build`、`image_push`、`register_artifact`、`image_scan`、`sbom`、`signature`
2. **Secret**
   - `devops_api_token`：`value` + `metadata.server_url`
   - `registry`（可选）：推送凭证
3. 步骤默认 `env_name=dev`，导入后改成实际 Agent 环境
4. 生产将运行参数 `dry_run=false`

完整导入清单（含语言证据）：[`../IMPORT.md`](../IMPORT.md)。

## 语言目录（均为完整 CI）

| 目录 | catalog | 说明 |
|------|---------|------|
| [`../go/`](../go/) | golang | 完整：源码证据 + 镜像链路 |
| [`../java/`](../java/) | java | 完整 |
| [`../node/`](../node/) | nodejs | 完整 |
| [`../python/`](../python/) | python | 完整 |

若不需要语言源码证据，直接导入本目录薄模板即可。
