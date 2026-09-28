# Rust CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 完整 Rust 镜像 CI |

## 拓扑

```text
clone
  ├─ rust_unit / rust_cov / rust_lint / rust_sast / rust_sca   （并行）
  └─→ build → push → register
                      ├─ image_scan / sbom / sign
```

导入 Job：`git_clone`、五项 `rust_*`、镜像与登记 Job；Secret `devops_api_token`、`registry`。插件见 `plugins/artifact_evidence/rust/`。
