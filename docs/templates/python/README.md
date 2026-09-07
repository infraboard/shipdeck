# Python CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 完整 Python 镜像 CI |

## 拓扑

```text
clone
  ├─ python_unit / python_cov / python_lint / python_sast / python_sca   （并行）
  └─→ build → push → register
                      ├─ image_scan / sbom / sign
```

- `python_unit` 失败阻断；其它源码证据 `continue`

## 导入前准备

导入 Job：`git_clone`、`image_build`、`image_push`、`register_artifact`、五项 `python_*`、`image_scan` / `sbom` / `signature`；Secret `devops_api_token`、`registry`。

仅镜像可用 [`../_shared/ci-image.pipeline.json`](../_shared/ci-image.pipeline.json)。
