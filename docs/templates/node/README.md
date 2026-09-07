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
- `node_sast` 依赖工程已产出 Semgrep/ESLint 报告（或显式 `report_path`）

## 导入前准备

导入 Job：`git_clone`、`image_build`、`image_push`、`register_artifact`、五项 `node_*`、`image_scan` / `sbom` / `signature`；Secret `devops_api_token`、`registry`。

仅镜像可用 [`../_shared/ci-image.pipeline.json`](../_shared/ci-image.pipeline.json)。
