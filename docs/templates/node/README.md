# Node.js CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 完整 Node.js 镜像 CI |

## 拓扑

```text
clone
  ├─ node_unit / node_cov / node_lint / node_sast / node_sca   （并行）
  └─→ build → push → register
                      ├─ image_scan / sbom / sign
```

- `node_unit` 失败阻断；其它源码证据 `continue`
- `node_sast`：优先读报告；否则尝试 `npx semgrep`；仍无报告则 `status=skipped`（不挡流水线）
- Node 证据 Job 会在缺 `node_modules` 时自动 `npm ci` / `npm install`

## 导入前准备

导入 Job：`git_clone`、`image_build`、`image_push`、`register_artifact`、五项 `node_*`、`image_scan` / `sbom` / `signature`；Secret `devops_api_token`、`registry`。

铺路契约（`depth=0` / `environment_id` / 产品报告）：见 [EVIDENCE_REPORT_E2E.md](../EVIDENCE_REPORT_E2E.md)。

仅镜像可用 [`../_shared/ci-image.pipeline.json`](../_shared/ci-image.pipeline.json)。
